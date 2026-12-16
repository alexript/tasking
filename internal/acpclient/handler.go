package acpclient

import (
	"context"

	acp "github.com/coder/acp-go-sdk"
)

type Handler struct {
	updates chan acp.SessionNotification
}

func NewHandler() *Handler {
	return &Handler{updates: make(chan acp.SessionNotification, 128)}
}

func (h *Handler) Updates() <-chan acp.SessionNotification { return h.updates }

func (h *Handler) CompleteElicitation(context.Context, acp.CompleteElicitationNotification) error {
	return acp.NewMethodNotFound("not_implemented")
}
func (h *Handler) CreateElicitation(context.Context, acp.CreateElicitationRequest) (acp.CreateElicitationResponse, error) {
	return acp.CreateElicitationResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (h *Handler) ReadTextFile(context.Context, acp.ReadTextFileRequest) (acp.ReadTextFileResponse, error) {
	return acp.ReadTextFileResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (h *Handler) WriteTextFile(context.Context, acp.WriteTextFileRequest) (acp.WriteTextFileResponse, error) {
	return acp.WriteTextFileResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (h *Handler) RequestPermission(context.Context, acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	return acp.RequestPermissionResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (h *Handler) SessionUpdate(ctx context.Context, params acp.SessionNotification) error {
	select {
	case h.updates <- params:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (h *Handler) CreateTerminal(context.Context, acp.CreateTerminalRequest) (acp.CreateTerminalResponse, error) {
	return acp.CreateTerminalResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (h *Handler) KillTerminal(context.Context, acp.KillTerminalRequest) (acp.KillTerminalResponse, error) {
	return acp.KillTerminalResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (h *Handler) TerminalOutput(context.Context, acp.TerminalOutputRequest) (acp.TerminalOutputResponse, error) {
	return acp.TerminalOutputResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (h *Handler) ReleaseTerminal(context.Context, acp.ReleaseTerminalRequest) (acp.ReleaseTerminalResponse, error) {
	return acp.ReleaseTerminalResponse{}, acp.NewMethodNotFound("not_implemented")
}
func (h *Handler) WaitForTerminalExit(context.Context, acp.WaitForTerminalExitRequest) (acp.WaitForTerminalExitResponse, error) {
	return acp.WaitForTerminalExitResponse{}, acp.NewMethodNotFound("not_implemented")
}

var _ acp.Client = (*Handler)(nil)
