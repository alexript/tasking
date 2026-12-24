package tui

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/domain"
	acp "github.com/coder/acp-go-sdk"
)

type uxAgentSession struct {
	updates   chan acp.SessionNotification
	cancelled chan struct{}
	once      sync.Once
}

func (s *uxAgentSession) Prompt(ctx context.Context, text string) (acp.PromptResponse, error) {
	s.updates <- acp.SessionNotification{Update: acp.UpdateAgentMessageText(text)}
	if strings.Contains(text, "stream") {
		s.updates <- acp.SessionNotification{Update: acp.UpdateAgentMessageText("first stream chunk")}
		s.updates <- acp.SessionNotification{Update: acp.StartToolCall("fixture-call", "Read fixture")}
		s.updates <- acp.SessionNotification{Update: acp.UpdateAgentMessageText("second stream chunk")}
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
			session := &uxAgentSession{updates: make(chan acp.SessionNotification, 16), cancelled: make(chan struct{})}
			contextText := ""
			if id != "" {
				contextText, err = acpclient.EntityContext(a.Service, id, false)
				if err != nil {
					return nil, nil, nil, err
				}
			}
			return &contextPromptSession{promptSession: session, context: contextText}, session.updates, func() error {
				session.close()
				return nil
			}, nil
		}
	}
}
