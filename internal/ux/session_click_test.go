package ux

import (
	"context"
	"testing"
)

type controlSnapshotDriver struct {
	fakeSessionDriver
	controls []ControlSnapshot
}

func (d *controlSnapshotDriver) Snapshot(context.Context) (UXSnapshot, error) {
	return UXSnapshot{
		Page: "main", Width: 80, Height: 24,
		Controls: append([]ControlSnapshot(nil), d.controls...),
	}, nil
}

func clickRecordingManager(t *testing.T, controls ...ControlSnapshot) (*SessionManager, Session) {
	t.Helper()
	driver := &controlSnapshotDriver{controls: controls}
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) {
		return driver, nil
	})
	started, err := manager.Start(t.Context(), sessionScenario(5), Persona{ID: "newcomer"}, SessionOptions{})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() { _ = manager.Shutdown(context.Background()) })
	return manager, started
}

func TestActionRecordsClickControlIDFromCoordinates(t *testing.T) {
	manager, session := clickRecordingManager(t,
		ControlSnapshot{
			ControlID: "entity-form.title", Label: "Title", Role: "field",
			Bounds: Rectangle{X: 2, Y: 3, Width: 40, Height: 1}, Enabled: true, Visible: true,
		},
	)
	step, err := manager.Action(t.Context(), session.ID, "focus title", Action{
		Click: &ClickAction{X: 10, Y: 3},
	})
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	if step.Action.Click == nil || step.Action.Click.ControlID != "entity-form.title" {
		t.Fatalf("recorded click = %+v, want control_id entity-form.title", step.Action.Click)
	}
	if step.Action.Click.X != 10 || step.Action.Click.Y != 3 {
		t.Fatalf("recorded coordinates = (%d,%d), want (10,3)", step.Action.Click.X, step.Action.Click.Y)
	}
}

func TestActionKeepsProvidedClickControlID(t *testing.T) {
	manager, session := clickRecordingManager(t,
		ControlSnapshot{
			ControlID: "entity-form.title", Label: "Title", Role: "field",
			Bounds: Rectangle{X: 2, Y: 3, Width: 40, Height: 1}, Enabled: true, Visible: true,
		},
	)
	step, err := manager.Action(t.Context(), session.ID, "save", Action{
		Click: &ClickAction{ControlID: "entity-form.save"},
	})
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	if step.Action.Click == nil || step.Action.Click.ControlID != "entity-form.save" {
		t.Fatalf("recorded click = %+v, want control_id entity-form.save", step.Action.Click)
	}
}

func TestActionRecordsCoordinateClickOutsideControlsUnchanged(t *testing.T) {
	manager, session := clickRecordingManager(t,
		ControlSnapshot{
			ControlID: "entity-form.title", Label: "Title", Role: "field",
			Bounds: Rectangle{X: 2, Y: 3, Width: 40, Height: 1}, Enabled: true, Visible: true,
		},
	)
	step, err := manager.Action(t.Context(), session.ID, "click empty area", Action{
		Click: &ClickAction{X: 70, Y: 20},
	})
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	if step.Action.Click == nil || step.Action.Click.ControlID != "" {
		t.Fatalf("recorded click = %+v, want no control_id", step.Action.Click)
	}
}

func TestActionRecordsNonClickActionsUnchanged(t *testing.T) {
	manager, session := clickRecordingManager(t)
	step, err := manager.Action(t.Context(), session.ID, "navigation", Action{
		Key: &KeyAction{Key: "Down"},
	})
	if err != nil {
		t.Fatalf("action: %v", err)
	}
	if step.Action.Key == nil || step.Action.Key.Key != "Down" || step.Action.Click != nil {
		t.Fatalf("recorded action = %+v, want key Down only", step.Action)
	}
}
