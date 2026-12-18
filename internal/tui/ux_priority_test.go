package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/ux"
)

func TestUXClickPriorityFocusesInput(t *testing.T) {
	driver := startTestUXDriver(t)
	performUXAction(t, driver, t.Context(), ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, t.Context(), ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	formSnapshot, err := driver.Snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range formSnapshot.Controls {
		if (control.ControlID == "entity-form.kind" || control.ControlID == "entity-form.parent") && !strings.Contains(control.Label, "▼") {
			t.Errorf("selector %s has no indicator: %q", control.ControlID, control.Label)
		}
	}
	performUXAction(t, driver, t.Context(), ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.title", Button: "left"}})
	performUXAction(t, driver, t.Context(), ux.Action{Text: &ux.TextAction{Text: "Created task"}})
	performUXAction(t, driver, t.Context(), ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.priority", Button: "left"}})
	snapshot, err := driver.Snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.FocusControlID != "entity-form.priority" {
		t.Fatalf("focus = %q, cursor = %#v", snapshot.FocusControlID, snapshot.Cursor)
	}
	performUXAction(t, driver, t.Context(), ux.Action{Text: &ux.TextAction{Text: "invalid"}})
	snapshot, err = driver.Snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range snapshot.Controls {
		if control.ControlID == "entity-form.priority" && !strings.Contains(control.Value, "invalid") {
			t.Fatalf("priority value = %q", control.Value)
		}
	}
	foundBackspace := false
	for _, binding := range snapshot.Bindings {
		if binding.ID == "editing.backspace" && binding.Enabled {
			foundBackspace = true
		}
	}
	if !foundBackspace {
		t.Fatal("Backspace is not observable in form bindings")
	}
	for range len("invalid") {
		performUXAction(t, driver, t.Context(), ux.Action{Key: &ux.KeyAction{Key: "Backspace"}})
	}
	snapshot, err = driver.Snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range snapshot.Controls {
		if control.ControlID == "entity-form.priority" && control.Value != "20" {
			t.Fatalf("restored priority = %q", control.Value)
		}
	}
	performUXAction(t, driver, t.Context(), ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.save", Button: "left"}})
	snapshot, err = driver.Snapshot(t.Context())
	if err != nil || snapshot.Page != "main" {
		t.Fatalf("save after correction = %#v, %v", snapshot, err)
	}
}
