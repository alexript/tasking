package mcpserver

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type serverSessionDriver struct {
	closed atomic.Int32
}

func (d *serverSessionDriver) Perform(context.Context, ux.Action) error { return nil }
func (d *serverSessionDriver) Snapshot(context.Context) (ux.UXSnapshot, error) {
	return ux.UXSnapshot{Page: "main"}, nil
}
func (d *serverSessionDriver) Close(context.Context) error {
	d.closed.Add(1)
	return nil
}

func TestSessionErrorsPreserveCodes(t *testing.T) {
	structured := classifyError(&ux.SessionError{Code: ux.StepLimit, SessionID: "UXS-test", Err: ux.ErrStepLimit})
	if structured.Code != ux.StepLimit || structured.SessionID != "UXS-test" || len(structured.Violations) != 1 || structured.Violations[0].Rule != ux.StepLimit {
		t.Fatalf("session error = %#v", structured)
	}
}

func TestRunFinishesActiveUXSession(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	server := New(entityService, "dev")
	driver := &serverSessionDriver{}
	server.UXSessions = ux.NewSessionManager(func(context.Context, ux.Scenario, ux.Persona, ux.SessionOptions) (ux.SessionDriver, error) {
		return driver, nil
	})
	started, err := server.UXSessions.Start(t.Context(), ux.Scenario{ID: "scenario", MaxSteps: 1}, ux.Persona{ID: "persona"}, ux.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	serverTransport, _ := mcp.NewInMemoryTransports()
	done := make(chan error, 1)
	go func() { done <- server.run(ctx, serverTransport) }()
	cancel()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("MCP Run did not stop")
	}
	if _, active := server.UXSessions.Active(); active || driver.closed.Load() != 1 {
		t.Fatalf("active = %t, closed = %d", active, driver.closed.Load())
	}
	if finished, err := server.UXSessions.Finish(t.Context(), started.ID); err != nil || finished.EndReason != "server_stopped" {
		t.Fatalf("finish after server stop = %#v, %v", finished, err)
	}
}
