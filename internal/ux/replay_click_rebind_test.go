package ux

import (
	"context"
	"testing"
)

func TestRebindRecordedActionMapsControlledClickByRelativeOffset(t *testing.T) {
	previous := UXSnapshot{Page: "regression-plan-form", Width: 120, Height: 40, Controls: []ControlSnapshot{{
		ControlID: "regression-plan-form.cases", Role: "list", Bounds: Rectangle{X: 2, Y: 24, Width: 70, Height: 8}, Enabled: true, Visible: true,
	}}}
	current := UXSnapshot{Page: "regression-plan-form", Width: 120, Height: 40, Controls: []ControlSnapshot{{
		ControlID: "regression-plan-form.cases", Role: "list", Bounds: Rectangle{X: 6, Y: 27, Width: 70, Height: 8}, Enabled: true, Visible: true,
	}}}
	step := Step{
		Number: 1, Expectation: "open case",
		Action: Action{Click: &ClickAction{ControlID: "regression-plan-form.cases", X: 12, Y: 27, Button: "left"}},
		Before: &previous, After: &previous,
	}
	got := rebindRecordedAction(step, current)
	if got.Click == nil {
		t.Fatal("rebound click is nil")
	}
	if got.Click.ControlID != "" {
		t.Fatalf("execution click kept control_id %q, want coordinate-only click", got.Click.ControlID)
	}
	if got.Click.X != 16 || got.Click.Y != 30 || got.Click.Button != "left" {
		t.Fatalf("rebound click = %+v, want (16,30)", got.Click)
	}
	if step.Action.Click.X != 12 || step.Action.Click.Y != 27 || step.Action.Click.ControlID != "regression-plan-form.cases" {
		t.Fatalf("recorded step mutated: %+v", step.Action.Click)
	}

	missing := rebindRecordedAction(step, UXSnapshot{Controls: []ControlSnapshot{{
		ControlID: "other", Bounds: Rectangle{X: 1, Y: 1, Width: 10, Height: 2}, Visible: true, Enabled: true,
	}}})
	if missing.Click == nil || missing.Click.ControlID != "regression-plan-form.cases" || missing.Click.X != 12 || missing.Click.Y != 27 {
		t.Fatalf("missing control fallback = %+v, want original click with control_id", missing.Click)
	}
}

func TestReplayReportExecutesMappedCoordinatesForControlledClick(t *testing.T) {
	root := replayProject(t)
	previous := UXSnapshot{Page: "regression-plan-form", Width: 120, Height: 40, Controls: []ControlSnapshot{{
		ControlID: "regression-plan-form.cases", Label: "Cases", Role: "list",
		Bounds: Rectangle{X: 0, Y: 20, Width: 80, Height: 8}, Enabled: true, Visible: true,
	}}}
	current := previous
	current.Controls = []ControlSnapshot{{
		ControlID: "regression-plan-form.cases", Label: "Cases", Role: "list",
		Bounds: Rectangle{X: 4, Y: 23, Width: 80, Height: 8}, Enabled: true, Visible: true,
	}}
	source := replaySourceReport("RPT-SRC")
	source.Steps = []Step{{
		Number: 1, Expectation: "open case row", Before: &previous, After: &previous,
		Action: Action{Click: &ClickAction{ControlID: "regression-plan-form.cases", X: 10, Y: 23, Button: "left"}},
	}}
	if _, err := NewStore(root).Save(source); err != nil {
		t.Fatal(err)
	}
	driver := &replaySnapshotDriver{snapshot: current}
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })
	outcome, err := ReplayReport(t.Context(), manager, root, source.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(driver.received) != 1 || driver.received[0].Click == nil {
		t.Fatalf("driver received = %+v", driver.received)
	}
	executed := driver.received[0].Click
	if executed.X != 14 || executed.Y != 26 || executed.ControlID != "" {
		t.Fatalf("executed click = %+v, want coordinate click at (14,26)", executed)
	}
	saved := outcome.Current.Steps[0].Action.Click
	if saved == nil || saved.ControlID != "regression-plan-form.cases" || saved.X != 14 || saved.Y != 26 {
		t.Fatalf("saved replay click = %+v, want re-attached control_id at (14,26)", saved)
	}
}
