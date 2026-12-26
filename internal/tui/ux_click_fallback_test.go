package tui

import (
	"context"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/ux"
)

func TestUXDriverClickFallsBackToCoordinatesWhenControlMissing(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Fallback created"}})
	var clickX, clickY int
	driver.App.Application.QueueUpdateDraw(func() {
		x, y, width, height := driver.App.activeForm.Form.GetButton(0).GetRect()
		clickX, clickY = x+width/2, y+height/2
	})
	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{ControlID: "controls.renamed-away", X: clickX, Y: clickY}}); err != nil {
		t.Fatalf("click with unresolvable control_id and coordinates: %v", err)
	}
	if len(driver.App.Service.Entities()) != 3 || driver.App.activeForm != nil {
		t.Fatal("fallback coordinate click did not activate Save")
	}
}

func TestUXDriverClickBindsControlIDOverStaleCoordinates(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Layout stable"}})
	// Simulate a layout shift between recording and replay: the recorded
	// coordinates point at the Title input, while control_id still names the
	// Save button in its current position.
	var staleX, staleY int
	driver.App.Application.QueueUpdateDraw(func() {
		x, y, width, height := driver.App.activeForm.Form.GetFormItem(0).GetRect()
		staleX, staleY = x+width/2, y+height/2
	})
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.save", X: staleX, Y: staleY}})
	if len(driver.App.Service.Entities()) != 3 || driver.App.activeForm != nil {
		t.Fatal("control_id click with stale coordinates did not activate Save")
	}
}
