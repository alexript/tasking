package acpclient

import (
	"context"
	"testing"
	"time"

	acp "github.com/coder/acp-go-sdk"
)

func TestInitializeTimeoutAndHungProcessCleanup(t *testing.T) {
	binary := buildTestAgent(t)
	for iteration := 0; iteration < 3; iteration++ {
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
		_, err := Start(ctx, AgentConfig{Command: binary, Env: map[string]string{"ACP_DELAY_INIT": "1"}})
		cancel()
		if err == nil {
			t.Fatal("initialize timeout was ignored")
		}
		agent, err := Start(context.Background(), AgentConfig{Command: binary, Env: map[string]string{"ACP_IGNORE_STDIN": "1"}})
		if err != nil {
			t.Fatal(err)
		}
		started := time.Now()
		_ = agent.Close()
		if time.Since(started) < 1500*time.Millisecond {
			t.Fatal("hung process was closed without kill timeout")
		}
		if agent.cmd.ProcessState == nil {
			t.Fatal("hung process was not reaped")
		}
		select {
		case <-agent.Connection.Done():
		default:
			t.Fatal("ACP connection remains open")
		}
	}
}

func TestPromptDeadlineAndSubsequentOperation(t *testing.T) {
	agent, err := Start(context.Background(), AgentConfig{Command: buildTestAgent(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer agent.Close()
	session, err := agent.NewSession(context.Background(), t.TempDir(), []acp.McpServer{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	response, err := session.Prompt(ctx, "wait")
	if err == nil && response.StopReason != acp.StopReasonCancelled {
		t.Fatalf("deadline response = %#v", response)
	}
	response, err = session.Prompt(context.Background(), "still alive")
	if err != nil || response.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("subsequent response = %#v, error = %v", response, err)
	}
}
