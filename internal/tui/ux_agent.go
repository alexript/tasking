package tui

import (
	"context"
	"fmt"
	"github.com/alexript/tasking/internal/storage"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/domain"
	acp "github.com/coder/acp-go-sdk"
)

type uxAgentSession struct {
	updates   chan acp.SessionNotification
	cancelled chan struct{}
	config    acpclient.AgentConfig
	secure    *acpclient.SecureHandler
	root      string
	once      sync.Once
}

func (s *uxAgentSession) Prompt(ctx context.Context, text string) (acp.PromptResponse, error) {
	s.updates <- acp.SessionNotification{Update: acp.UpdateAgentMessageText(text)}
	if strings.Contains(text, "stream") {
		s.updates <- acp.SessionNotification{Update: acp.UpdateAgentMessageText("first stream chunk")}
		s.updates <- acp.SessionNotification{Update: acp.StartToolCall("fixture-call", "Read fixture")}
		s.updates <- acp.SessionNotification{Update: acp.UpdateAgentMessageText("second stream chunk")}
	}
	for _, operation := range []string{"read", "write", "terminal", "escape"} {
		if strings.Contains(text, "permission-"+operation) {
			if err := s.performPermission(ctx, operation); err != nil {
				s.updates <- acp.SessionNotification{Update: acp.UpdateAgentMessageText(operation + ": " + err.Error())}
			} else {
				s.updates <- acp.SessionNotification{Update: acp.UpdateAgentMessageText(operation + ": allowed")}
			}
			return acp.PromptResponse{StopReason: acp.StopReasonEndTurn}, nil
		}
	}
	if strings.Contains(text, "disconnect") {
		return acp.PromptResponse{}, fmt.Errorf("fixture agent disconnected")
	}
	if strings.Contains(text, "wait") {
		select {
		case <-ctx.Done():
			return acp.PromptResponse{StopReason: acp.StopReasonCancelled}, ctx.Err()
		case <-s.cancelled:
			return acp.PromptResponse{StopReason: acp.StopReasonCancelled}, nil
		}
	}
	return acp.PromptResponse{StopReason: acp.StopReasonEndTurn}, nil
}

func (s *uxAgentSession) performPermission(ctx context.Context, operation string) error {
	switch operation {
	case "read", "escape":
		if !s.config.AllowRead {
			return fmt.Errorf("read capability is disabled")
		}
	case "write":
		if !s.config.AllowWrite {
			return fmt.Errorf("write capability is disabled")
		}
	case "terminal":
		if !s.config.AllowTerminal {
			return fmt.Errorf("terminal capability is disabled")
		}
	}
	root := s.root
	switch operation {
	case "read":
		_, err := s.secure.ReadTextFile(ctx, acp.ReadTextFileRequest{Path: filepath.Join(root, storage.ProjectDirName, storage.ConfigFileName)})
		return err
	case "write":
		_, err := s.secure.WriteTextFile(ctx, acp.WriteTextFileRequest{Path: filepath.Join(root, storage.ProjectDirName, "permission.txt"), Content: "allowed"})
		return err
	case "terminal":
		command, err := exec.LookPath("go")
		if err != nil {
			return err
		}
		created, err := s.secure.CreateTerminal(ctx, acp.CreateTerminalRequest{Command: command, Args: []string{"version"}})
		if err != nil {
			return err
		}
		if _, err := s.secure.WaitForTerminalExit(ctx, acp.WaitForTerminalExitRequest{TerminalId: created.TerminalId}); err != nil {
			return err
		}
		_, err = s.secure.ReleaseTerminal(ctx, acp.ReleaseTerminalRequest{TerminalId: created.TerminalId})
		return err
	case "escape":
		_, err := s.secure.ReadTextFile(ctx, acp.ReadTextFileRequest{Path: filepath.Join(root, "..", "outside")})
		return err
	default:
		return fmt.Errorf("unknown permission operation %q", operation)
	}
}

func (s *uxAgentSession) Cancel(context.Context) error {
	s.close()
	return nil
}

func (s *uxAgentSession) close() {
	s.once.Do(func() { close(s.cancelled) })
}

func (a *App) installUXAgentFixture() {
	agents, err := acpclient.AgentsFromConfig(a.Config)
	if err != nil || len(agents) == 0 {
		return
	}
	a.agentFactory = func(config acpclient.AgentConfig, id domain.ID) agentStart {
		failed := false
		return func(context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error) {
			if config.Command == "fail-start" && !failed {
				failed = true
				return nil, nil, nil, fmt.Errorf("fixture agent startup failed")
			}
			session := &uxAgentSession{
				updates: make(chan acp.SessionNotification, 16), cancelled: make(chan struct{}),
				config: config, secure: acpclient.NewSecureHandler(a.Service.Root(), a.authorizeAgent), root: a.Service.Root(),
			}
			contextText := ""
			if id != "" {
				contextText, err = acpclient.EntityContext(a.Service, id, false)
				if err != nil {
					return nil, nil, nil, err
				}
			}
			return &contextPromptSession{promptSession: session, context: contextText}, session.updates, func() error {
				session.close()
				session.secure.Close()
				return nil
			}, nil
		}
	}
}
