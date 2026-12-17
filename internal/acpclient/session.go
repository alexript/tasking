package acpclient

import (
	"context"
	"fmt"

	acp "github.com/coder/acp-go-sdk"
)

type Session struct {
	ID    acp.SessionId
	agent *Agent
}

func (a *Agent) NewSession(ctx context.Context, cwd string, servers []acp.McpServer) (*Session, error) {
	response, err := a.Connection.NewSession(ctx, acp.NewSessionRequest{Cwd: cwd, McpServers: servers})
	if err != nil {
		return nil, fmt.Errorf("create ACP session: %w", err)
	}
	if a.Secure != nil {
		if err := a.Secure.registerSession(response.SessionId); err != nil {
			return nil, fmt.Errorf("create ACP session: %w", err)
		}
	}
	return &Session{ID: response.SessionId, agent: a}, nil
}

func (s *Session) Prompt(ctx context.Context, text string) (acp.PromptResponse, error) {
	if s.agent.Secure != nil {
		cleanup, err := s.agent.Secure.beginPrompt(s.ID, ctx)
		if err != nil {
			return acp.PromptResponse{}, err
		}
		defer cleanup()
	}
	return s.agent.Connection.Prompt(ctx, acp.PromptRequest{
		SessionId: s.ID, Prompt: []acp.ContentBlock{acp.TextBlock(text)},
	})
}

func (s *Session) Cancel(ctx context.Context) error {
	if s.agent.Secure != nil {
		s.agent.Secure.cancelPrompt(s.ID)
	}
	return s.agent.Connection.Cancel(ctx, acp.CancelNotification{SessionId: s.ID})
}
