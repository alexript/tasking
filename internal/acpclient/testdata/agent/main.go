package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"time"

	acp "github.com/coder/acp-go-sdk"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type testAgent struct {
	connection *acp.AgentSideConnection
	mcpServers []acp.McpServer
}

func (testAgent) Initialize(_ context.Context, params acp.InitializeRequest) (acp.InitializeResponse, error) {
	if os.Getenv("ACP_DELAY_INIT") != "" {
		time.Sleep(2 * time.Second)
	}
	return acp.InitializeResponse{
		ProtocolVersion: params.ProtocolVersion,
		AgentInfo:       &acp.Implementation{Name: "tasking-test-agent", Version: "1.0.0"},
		AuthMethods:     []acp.AuthMethod{},
	}, nil
}
func (testAgent) Authenticate(context.Context, acp.AuthenticateRequest) (acp.AuthenticateResponse, error) {
	return acp.AuthenticateResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (testAgent) Logout(context.Context, acp.LogoutRequest) (acp.LogoutResponse, error) {
	return acp.LogoutResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (testAgent) Cancel(context.Context, acp.CancelNotification) error { return nil }
func (testAgent) CloseSession(context.Context, acp.CloseSessionRequest) (acp.CloseSessionResponse, error) {
	return acp.CloseSessionResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (testAgent) DeleteSession(context.Context, acp.DeleteSessionRequest) (acp.DeleteSessionResponse, error) {
	return acp.DeleteSessionResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (testAgent) ListSessions(context.Context, acp.ListSessionsRequest) (acp.ListSessionsResponse, error) {
	return acp.ListSessionsResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (a *testAgent) NewSession(_ context.Context, params acp.NewSessionRequest) (acp.NewSessionResponse, error) {
	a.mcpServers = params.McpServers
	return acp.NewSessionResponse{SessionId: "session-1"}, nil
}
func (a *testAgent) Prompt(ctx context.Context, params acp.PromptRequest) (acp.PromptResponse, error) {
	text := params.Prompt[0].Text.Text
	if text == "work" {
		if err := a.workWithMCP(ctx); err != nil {
			return acp.PromptResponse{}, err
		}
	}
	if text == "disconnect" {
		os.Exit(2)
	}
	if text == "terminal" {
		created, err := a.connection.CreateTerminal(ctx, acp.CreateTerminalRequest{
			SessionId: params.SessionId,
			Command:   os.Args[0],
			Env:       []acp.EnvVariable{{Name: "ACP_AGENT_TERMINAL_HELPER", Value: "1"}},
		})
		if err != nil {
			return acp.PromptResponse{}, err
		}
		if err := a.connection.SessionUpdate(ctx, acp.SessionNotification{
			SessionId: params.SessionId, Update: acp.UpdateAgentMessageText(string(created.TerminalId)),
		}); err != nil {
			return acp.PromptResponse{}, err
		}
		<-ctx.Done()
		_, _ = a.connection.WaitForTerminalExit(context.Background(), acp.WaitForTerminalExitRequest{TerminalId: created.TerminalId})
		return acp.PromptResponse{StopReason: acp.StopReasonCancelled}, nil
	}
	if err := a.connection.SessionUpdate(ctx, acp.SessionNotification{
		SessionId: params.SessionId, Update: acp.UpdateAgentMessageText(text),
	}); err != nil {
		return acp.PromptResponse{}, err
	}
	if text == "wait" {
		<-ctx.Done()
		return acp.PromptResponse{StopReason: acp.StopReasonCancelled}, nil
	}
	return acp.PromptResponse{StopReason: acp.StopReasonEndTurn}, nil
}
func (testAgent) ResumeSession(context.Context, acp.ResumeSessionRequest) (acp.ResumeSessionResponse, error) {
	return acp.ResumeSessionResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (testAgent) SetSessionConfigOption(context.Context, acp.SetSessionConfigOptionRequest) (acp.SetSessionConfigOptionResponse, error) {
	return acp.SetSessionConfigOptionResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (testAgent) SetSessionMode(context.Context, acp.SetSessionModeRequest) (acp.SetSessionModeResponse, error) {
	return acp.SetSessionModeResponse{}, acp.NewMethodNotFound("not_implemented")
}

func (a *testAgent) workWithMCP(ctx context.Context) error {
	stdio := a.mcpServers[0].Stdio
	command := exec.Command(stdio.Command, stdio.Args...)
	command.Env = os.Environ()
	for _, variable := range stdio.Env {
		command.Env = append(command.Env, variable.Name+"="+variable.Value)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "acp-test-agent", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		return err
	}
	defer session.Close()
	picked, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "tasking_pick_work", Arguments: map[string]any{}})
	if err != nil {
		return err
	}
	data, err := json.Marshal(picked.StructuredContent)
	if err != nil {
		return err
	}
	var selection struct {
		Selected *struct {
			ID string `json:"id"`
		} `json:"selected"`
	}
	if err := json.Unmarshal(data, &selection); err != nil {
		return err
	}
	_, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "tasking_create", Arguments: map[string]any{
		"kind": "subtask", "title": "Agent subtask", "parent_id": selection.Selected.ID,
	}})
	return err
}

func main() {
	if os.Getenv("ACP_AGENT_TERMINAL_HELPER") == "1" {
		time.Sleep(10 * time.Second)
		return
	}
	agent := testAgent{}
	connection := acp.NewAgentSideConnection(&agent, os.Stdout, os.Stdin)
	agent.connection = connection
	if os.Getenv("ACP_IGNORE_STDIN") != "" {
		for {
			time.Sleep(time.Hour)
		}
	}
	<-connection.Done()
}
