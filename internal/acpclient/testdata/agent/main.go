package main

import (
	"context"
	"os"

	acp "github.com/coder/acp-go-sdk"
)

type testAgent struct{}

func (testAgent) Initialize(_ context.Context, params acp.InitializeRequest) (acp.InitializeResponse, error) {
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
func (testAgent) NewSession(context.Context, acp.NewSessionRequest) (acp.NewSessionResponse, error) {
	return acp.NewSessionResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (testAgent) Prompt(context.Context, acp.PromptRequest) (acp.PromptResponse, error) {
	return acp.PromptResponse{}, acp.NewMethodNotFound("not_implemented")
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

func main() {
	connection := acp.NewAgentSideConnection(testAgent{}, os.Stdout, os.Stdin)
	<-connection.Done()
}
