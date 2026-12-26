package tui

import (
	"context"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/ux"
)

// Regression (BUG-01MASKW380B0RGTQHN8FJCZ9N3): a click restore rebuilds the
// trash list while tview handles the mouse event, and tview assigns the
// clicked index to currentItem after the selected callback returns. That
// left the selection out of range, so keyboard restore (Enter/r) silently
// stopped working after a click. The clamping list wrapper keeps the
// current item valid after every mouse event.
func TestTrashKeyboardRestoreAfterClick(t *testing.T) {
	fixture := func() ux.Fixture {
		fixture := testUXFixture()
		fixture.Entities = append(fixture.Entities,
			ux.FixtureEntity{ID: "delparent", Kind: "story", Title: "Deleted parent", ParentID: "epic", State: "deleted"},
			ux.FixtureEntity{ID: "indep", Kind: "task", Title: "Independent child", ParentID: "delparent", State: "deleted", Priority: 20},
			ux.FixtureEntity{ID: "inherited", Kind: "task", Title: "Inherited child", ParentID: "delparent", State: "ready", Priority: 20},
		)
		return fixture
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	deletedCount := func(app *App) int {
		t.Helper()
		count := 0
		for _, entity := range app.Service.Entities() {
			if entity.DeletedAt != nil {
				count++
			}
		}
		return count
	}
	// r restores the remaining record after a click restore.
	driver, err := StartUXDriver(ctx, fixture(), UXDriverOptions{Width: 120, Height: 40, Locale: "en-US"})
	if err != nil {
		t.Fatalf("StartUXDriver(): %v", err)
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "t"}})
	// Click the nested Inherited child record: its nearest deleted ancestor
	// (Deleted parent) is restored and the trash list shrinks.
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{X: 20, Y: 5}})
	if count := deletedCount(driver.App); count != 1 {
		t.Fatalf("deleted after click = %d, want 1", count)
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "r"}})
	if count := deletedCount(driver.App); count != 0 {
		t.Fatalf("deleted after click+r = %d, want 0 (keyboard restore dead)", count)
	}
	if err := driver.Close(ctx); err != nil {
		t.Fatalf("Close(): %v", err)
	}
	// Enter restores the remaining record after a click restore.
	driver, err = StartUXDriver(ctx, fixture(), UXDriverOptions{Width: 120, Height: 40, Locale: "en-US"})
	if err != nil {
		t.Fatalf("StartUXDriver(): %v", err)
	}
	defer driver.Close(ctx)
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "t"}})
	// Click the last record (Independent child) so the trailing currentItem
	// assignment lands past the end of the rebuilt list.
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{X: 20, Y: 6}})
	if count := deletedCount(driver.App); count != 1 {
		t.Fatalf("deleted after second click = %d, want 1", count)
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Enter"}})
	if count := deletedCount(driver.App); count != 0 {
		t.Fatalf("deleted after click+Enter = %d, want 0 (keyboard restore dead)", count)
	}
}
