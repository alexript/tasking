package acpclient

import (
	"context"
	"testing"
	"time"

	acp "github.com/coder/acp-go-sdk"
)

func TestSessionsPromptCancelAndRestart(t *testing.T) {
	agentBinary := buildTestAgent(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	root := t.TempDir()
	agent, err := StartSecure(ctx, AgentConfig{Command: agentBinary}, root, func(context.Context, PermissionRequest) (bool, error) {
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer agent.Close()
	session, err := agent.NewSession(ctx, root, []acp.McpServer{})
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
	_ = agent.Close()
	agent, err = StartSecure(ctx, AgentConfig{Command: agentBinary}, root, func(context.Context, PermissionRequest) (bool, error) {
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	session, err = agent.NewSession(ctx, root, []acp.McpServer{})
	if err != nil {
		t.Fatal(err)
	}
	response, err = session.Prompt(ctx, "after restart")
	if err != nil || response.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("restart response = %#v, error = %v", response, err)
	}
	if err := agent.Close(); err != nil {
		t.Fatal(err)
	}
}
