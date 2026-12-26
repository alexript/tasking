package ux

import "testing"

func hittestSnapshot(controls ...ControlSnapshot) UXSnapshot {
	return UXSnapshot{Page: "test", Width: 120, Height: 40, Controls: controls}
}

func hittestControl(id string, rect Rectangle, visible, enabled bool) ControlSnapshot {
	return ControlSnapshot{
		ControlID: id, Label: id, Role: "field", Bounds: rect, Visible: visible, Enabled: enabled,
	}
}

func TestControlAtPointFindsContainingControl(t *testing.T) {
	snapshot := hittestSnapshot(
		hittestControl("form.title", Rectangle{X: 2, Y: 1, Width: 40, Height: 1}, true, true),
		hittestControl("form.save", Rectangle{X: 2, Y: 20, Width: 10, Height: 1}, true, true),
	)
	control, found := ControlAtPoint(snapshot, 5, 20)
	if !found || control.ControlID != "form.save" {
		t.Fatalf("expected form.save, got %q (found=%v)", control.ControlID, found)
	}
}

func TestControlAtPointPrefersSmallestOverlappingControl(t *testing.T) {
	snapshot := hittestSnapshot(
		hittestControl("form", Rectangle{X: 0, Y: 0, Width: 80, Height: 30}, true, true),
		hittestControl("form.title", Rectangle{X: 2, Y: 1, Width: 40, Height: 1}, true, true),
	)
	control, found := ControlAtPoint(snapshot, 10, 1)
	if !found || control.ControlID != "form.title" {
		t.Fatalf("expected nested form.title, got %q (found=%v)", control.ControlID, found)
	}
}

func TestControlAtPointSkipsInvisibleAndDisabledControls(t *testing.T) {
	snapshot := hittestSnapshot(
		hittestControl("form.hidden", Rectangle{X: 2, Y: 1, Width: 40, Height: 1}, false, true),
		hittestControl("form.disabled", Rectangle{X: 2, Y: 1, Width: 40, Height: 1}, true, false),
		hittestControl("form.active", Rectangle{X: 2, Y: 3, Width: 40, Height: 1}, true, true),
	)
	if _, found := ControlAtPoint(snapshot, 5, 1); found {
		t.Fatal("expected no control over invisible/disabled bounds")
	}
	control, found := ControlAtPoint(snapshot, 5, 3)
	if !found || control.ControlID != "form.active" {
		t.Fatalf("expected form.active, got %q (found=%v)", control.ControlID, found)
	}
}

func TestControlAtPointMissesAllControls(t *testing.T) {
	snapshot := hittestSnapshot(
		hittestControl("form.title", Rectangle{X: 2, Y: 1, Width: 40, Height: 1}, true, true),
	)
	if _, found := ControlAtPoint(snapshot, 100, 35); found {
		t.Fatal("expected no control outside all bounds")
	}
}

func TestControlAtPointIgnoresZeroAreaControls(t *testing.T) {
	snapshot := hittestSnapshot(
		hittestControl("form.empty", Rectangle{X: 2, Y: 1, Width: 0, Height: 0}, true, true),
	)
	if _, found := ControlAtPoint(snapshot, 2, 1); found {
		t.Fatal("expected zero-area control to be ignored")
	}
}
