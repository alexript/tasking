package ux

import (
	"context"
	"strings"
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

func TestRebindRecordedActionKeepsCoordinateLessControlClick(t *testing.T) {
	previous := UXSnapshot{Page: "entity-form", Width: 120, Height: 40, Controls: []ControlSnapshot{{
		ControlID: "entity-form.save", Role: "button", Bounds: Rectangle{X: 40, Y: 30, Width: 12, Height: 3}, Enabled: true, Visible: true,
	}}}
	current := UXSnapshot{Page: "entity-form", Width: 120, Height: 40, Controls: []ControlSnapshot{{
		ControlID: "entity-form.save", Role: "button", Bounds: Rectangle{X: 48, Y: 33, Width: 12, Height: 3}, Enabled: true, Visible: true,
	}}}

	less := Step{
		Number: 1,
		Action: Action{Click: &ClickAction{ControlID: "entity-form.save", Button: "left"}},
		Before: &previous,
	}
	got := rebindRecordedAction(less, current)
	if got.Click == nil || got.Click.ControlID != "entity-form.save" || got.Click.X != 0 || got.Click.Y != 0 {
		t.Fatalf("coordinate-less control click rebound = %+v, want control_id preserved and zero coordinates", got.Click)
	}

	stale := Step{
		Number: 2,
		Action: Action{Click: &ClickAction{ControlID: "entity-form.save", X: 3, Y: 38}},
		Before: &previous,
	}
	gotStale := rebindRecordedAction(stale, current)
	if gotStale.Click == nil || gotStale.Click.ControlID != "entity-form.save" || gotStale.Click.X != 3 || gotStale.Click.Y != 38 {
		t.Fatalf("outside-bounds control click rebound = %+v, want original control_id action preserved", gotStale.Click)
	}

	inside := Step{
		Number: 3,
		Action: Action{Click: &ClickAction{ControlID: "entity-form.save", X: 42, Y: 31}},
		Before: &previous,
	}
	gotInside := rebindRecordedAction(inside, current)
	if gotInside.Click == nil || gotInside.Click.ControlID != "" || gotInside.Click.X != 50 || gotInside.Click.Y != 34 {
		t.Fatalf("point-inside control click rebound = %+v, want coordinate-only (50,34)", gotInside.Click)
	}
}

func TestRebindRecordedActionLegacyClickThroughHiddenMainControl(t *testing.T) {
	lines := make([]string, 40)
	for i := range lines {
		lines[i] = ""
	}
	lines[29] = "╰══════════════════════════════════════════════════════════════╯"
	lines[30] = "╭──────────────────────────── cases ───────────────────────────╮"
	text := strings.Join(lines, "\n")

	previous := UXSnapshot{Page: "regression-plan-form", Width: 120, Height: 40, Text: text, Controls: []ControlSnapshot{
		{ControlID: "main.details", Label: "Details", Role: "details", Bounds: Rectangle{X: 0, Y: 13, Width: 80, Height: 26}, Enabled: true, Visible: true},
	}}
	current := UXSnapshot{Page: "regression-plan-form", Width: 120, Height: 40, Text: text, Controls: []ControlSnapshot{
		{ControlID: "main.details", Label: "Details", Role: "details", Bounds: Rectangle{X: 0, Y: 13, Width: 80, Height: 26}, Enabled: true, Visible: false},
		{ControlID: "regression-plan-form.description", Label: "Description: ", Role: "text", Bounds: Rectangle{X: 2, Y: 5, Width: 116, Height: 5}, Enabled: true, Visible: true},
		{ControlID: "regression-plan-form.cases", Label: "cases", Role: "list", Bounds: Rectangle{X: 0, Y: 31, Width: 120, Height: 8}, Enabled: true, Visible: true},
	}}
	step := Step{
		Number: 19,
		Action: Action{Click: &ClickAction{X: 10, Y: 30, Button: "left"}},
		Before: &previous, After: &previous,
	}
	got := rebindRecordedAction(step, current)
	if got.Click == nil || got.Click.ControlID != "" {
		t.Fatalf("rebound legacy click = %+v, want coordinate-only click", got.Click)
	}
	casesBounds := current.Controls[2].Bounds
	x, y := got.Click.X, got.Click.Y
	if x < casesBounds.X || x >= casesBounds.X+casesBounds.Width || y < casesBounds.Y || y >= casesBounds.Y+casesBounds.Height {
		t.Fatalf("legacy click mapped to (%d,%d), outside shifted cases bounds %+v", x, y, casesBounds)
	}

	// A click on a plain bottom border with no control label on its recorded
	// row keeps its raw coordinates instead of snapping to a nearby list.
	borderStep := Step{
		Number: 7,
		Action: Action{Click: &ClickAction{X: 30, Y: 29, Button: "left"}},
		Before: &previous, After: &previous,
	}
	borderGot := rebindRecordedAction(borderStep, current)
	if borderGot.Click == nil || borderGot.Click.X != 30 || borderGot.Click.Y != 29 {
		t.Fatalf("border click remapped unexpectedly: %+v", borderGot.Click)
	}
}

func TestRebindRecordedActionLegacyClickWithoutBeforeAnchorsByLabelRow(t *testing.T) {
	lines := make([]string, 40)
	lines[11] = "│                     󰆓 Save     󰜺 Cancel                    │"
	lines[29] = "╰══════════════════════════════════════════════════════════════╯"
	lines[30] = "╭──────────────────────────── cases ───────────────────────────╮"
	text := strings.Join(lines, "\n")

	after := UXSnapshot{Page: "regression-plan-form", Width: 120, Height: 40, Text: text}
	current := UXSnapshot{Page: "regression-plan-form", Width: 120, Height: 40, Text: text, Controls: []ControlSnapshot{
		{ControlID: "regression-plan-form.save", Label: "󰆓 Save", Role: "button", Bounds: Rectangle{X: 48, Y: 11, Width: 10, Height: 1}, Enabled: true, Visible: true},
		{ControlID: "regression-plan-form.cancel", Label: "󰜺 Cancel", Role: "button", Bounds: Rectangle{X: 59, Y: 11, Width: 12, Height: 1}, Enabled: true, Visible: true},
		{ControlID: "regression-plan-form.cases", Label: "cases", Role: "list", Bounds: Rectangle{X: 0, Y: 31, Width: 120, Height: 8}, Enabled: true, Visible: true},
	}}

	casesStep := Step{Number: 19, Action: Action{Click: &ClickAction{X: 10, Y: 30, Button: "left"}}, After: &after}
	gotCases := rebindRecordedAction(casesStep, current)
	if gotCases.Click == nil || gotCases.Click.X != 10 || gotCases.Click.Y != 32 || gotCases.Click.ControlID != "" {
		t.Fatalf("nil-Before cases click rebound = %+v, want (10,32) coordinate click", gotCases.Click)
	}

	saveStep := Step{Number: 42, Action: Action{Click: &ClickAction{X: 51, Y: 11, Button: "left"}}, After: &after}
	gotSave := rebindRecordedAction(saveStep, current)
	if gotSave.Click == nil || gotSave.Click.X != 51 || gotSave.Click.Y != 11 || gotSave.Click.ControlID != "" {
		t.Fatalf("button row click rebound = %+v, want save button (51,11)", gotSave.Click)
	}

	// Invisible current candidates are never selected by label matching.
	current.Controls[2].Visible = false
	gotHidden := rebindRecordedAction(casesStep, current)
	if gotHidden.Click == nil || gotHidden.Click.X != 10 || gotHidden.Click.Y != 30 || gotHidden.Click.ControlID != "" {
		t.Fatalf("hidden label candidate matched: %+v, want raw (10,30)", gotHidden.Click)
	}
}
