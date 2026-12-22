package mcpserver

import (
	"context"
	"errors"
	"path/filepath"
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

func TestBuildUXReportKeepsEveryCriterion(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	final := &ux.UXSnapshot{
		Page: "main", Width: 80, Height: 24, Text: "main",
		Controls: []ux.ControlSnapshot{{ControlID: "main.entities", Visible: true, Value: "TSK-1"}},
	}
	errorSnapshot := &ux.UXSnapshot{Page: "entity-form", Width: 80, Height: 24, Text: "Error: invalid"}
	session := ux.Session{
		ID: "UXS-01ARZ3NDEKTSV4RRFFQ69G5FAT", PersonaID: "newcomer",
		Scenario: ux.Scenario{ID: "create-first-task", Version: 1, Fixture: ux.Fixture{Version: 1}, SuccessCriteria: []ux.SuccessCriteria{
			{ID: "invalid_priority_rejected", Expected: "Error:"},
			{ID: "hierarchy_created", ControlID: "main.entities"},
			{ID: "created_task_visible", Expected: "Created task"},
		}},
		StartedAt: time.Now(), FinishedAt: time.Now(), EndReason: "finished", Initial: ux.UXSnapshot{Page: "main", Width: 80, Height: 24}, Final: final,
		Steps: []ux.Step{{
			Number: 1, Timestamp: time.Now(), Expectation: "Show validation error",
			Action: ux.Action{Key: &ux.KeyAction{Key: "Enter"}}, After: errorSnapshot,
		}},
	}
	report := ux.BuildReport(session, "summary", false)
	if len(report.Criteria) != 3 {
		t.Fatalf("criteria before save = %#v", report.Criteria)
	}
	store := ux.NewStore(t.TempDir())
	if _, err := store.Save(report); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(report.ID)
	if err != nil || len(loaded.Criteria) != 3 {
		t.Fatalf("criteria after save = %#v, %v", loaded.Criteria, err)
	}
	for _, criterion := range loaded.Criteria {
		if criterion.CriterionID == "invalid_priority_rejected" {
			if !criterion.Achieved || len(criterion.EvidenceIDs) != 1 || criterion.EvidenceIDs[0] != "screen-step-000001-after" {
				t.Fatalf("transient criterion = %#v", criterion)
			}
		}
	}
}

func TestHierarchyCriterionRequiresCreatedTask(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	scenario, err := ux.LoadScenario(root, "create-first-task")
	if err != nil {
		t.Fatal(err)
	}
	var criterion ux.SuccessCriteria
	for _, candidate := range scenario.SuccessCriteria {
		if candidate.ID == "hierarchy_created" {
			criterion = candidate
		}
	}
	if criterion.ControlID != "main.details" || criterion.Expected != "Created task" {
		t.Fatalf("hierarchy criterion = %#v", criterion)
	}
	initial := ux.UXSnapshot{Page: "main", Controls: []ux.ControlSnapshot{{ControlID: "main.details", Visible: true, Value: "No entities"}}}
	if achieved, _ := ux.EvaluateCriterionAt(criterion, initial); achieved {
		t.Fatal("empty tree satisfied hierarchy_created")
	}
	created := ux.UXSnapshot{Page: "main", Controls: []ux.ControlSnapshot{{ControlID: "main.details", Visible: true, Value: "Created task"}}}
	if achieved, _ := ux.EvaluateCriterionAt(criterion, created); !achieved {
		t.Fatal("created task did not satisfy hierarchy_created")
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
