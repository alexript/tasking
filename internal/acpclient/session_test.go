package acpclient

import (
	"context"
	"testing"
	"time"

	acp "github.com/coder/acp-go-sdk"
)

func TestSessionsPromptCancelAndReconnect(t *testing.T) {
	manager := NewManager(AgentConfig{Command: buildTestAgent(t)})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	agent, err := manager.Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	session, err := agent.NewSession(ctx, t.TempDir(), []acp.McpServer{})
	if err != nil {
		t.Fatal(err)
	}
	response, err := session.Prompt(ctx, "hello")
	if err != nil || response.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("prompt response = %#v, error = %v", response, err)
	}
	update := <-agent.Handler.Updates()
	if update.SessionId != session.ID {
		t.Fatalf("update = %#v", update)
	}

	promptResult := make(chan struct {
		response acp.PromptResponse
		err      error
	}, 1)
	go func() {
		response, err := session.Prompt(context.Background(), "wait")
		promptResult <- struct {
			response acp.PromptResponse
			err      error
		}{response, err}
	}()
	<-agent.Handler.Updates()
	if err := session.Cancel(ctx); err != nil {
		t.Fatal(err)
	}
	result := <-promptResult
	if result.err != nil || result.response.StopReason != acp.StopReasonCancelled {
		t.Fatalf("cancel response = %#v, error = %v", result.response, result.err)
	}
	if _, err := session.Prompt(ctx, "disconnect"); err == nil {
		t.Fatal("disconnect did not fail")
	}
	agent, err = manager.Reconnect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	session, err = agent.NewSession(ctx, t.TempDir(), []acp.McpServer{})
	if err != nil {
		t.Fatal(err)
	}
	response, err = session.Prompt(ctx, "after reconnect")
	if err != nil || response.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("reconnect response = %#v, error = %v", response, err)
	}
	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}
}
