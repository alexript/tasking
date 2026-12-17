package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/ux"
)

func TestUXDriverKeyboardCreatesEntity(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	if driver.App.activeForm == nil {
		t.Fatal("Insert did not open the entity form")
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Задача 🚀 世界"}})
	for range 4 {
		performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Enter"}})

	if driver.App.activeForm != nil {
		t.Fatal("keyboard Save left the entity form open")
	}
	entities := driver.App.Service.Entities()
	if len(entities) != 3 {
		t.Fatalf("entity count = %d, want 3", len(entities))
	}
	var created *domain.Entity
	for _, entity := range entities {
		if entity.Kind == domain.KindTask {
			created = entity
		}
	}
	if created == nil || created.Title != "Задача 🚀 世界" {
		t.Fatalf("created entity = %#v", created)
	}
	storyID, _ := driver.App.UXEntityID("story")
	if created.ParentID != storyID {
		t.Fatalf("created parent = %s, want %s", created.ParentID, storyID)
	}
}

func TestUXDriverMouseControlClickAndResize(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Mouse created"}})
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.save", Button: "left"}})
	if len(driver.App.Service.Entities()) != 3 || driver.App.activeForm != nil {
		t.Fatal("mouse click on entity-form.save did not create the entity")
	}

	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "main.entities"}})
	if driver.App.Application.GetFocus() != driver.App.Tree.TreeView {
		t.Fatalf("mouse focus = %T, want tree", driver.App.Application.GetFocus())
	}
	redrawn := make(chan struct{})
	go func() {
		driver.App.Application.QueueUpdateDraw(func() {})
		close(redrawn)
	}()
	performUXAction(t, driver, ctx, ux.Action{Resize: &ux.ResizeAction{Width: 80, Height: 24}})
	select {
	case <-redrawn:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	width, height := driver.Screen.Size()
	if width != 80 || height != 24 {
		t.Fatalf("screen size = %dx%d", width, height)
	}
	_, _, layoutWidth, layoutHeight := driver.App.Layout().GetRect()
	if layoutWidth != 80 || layoutHeight != 24 {
		t.Fatalf("layout size = %dx%d", layoutWidth, layoutHeight)
	}
	if content := simulationText(driver.Screen, 80, 24); !strings.Contains(content, "Mouse created") {
		t.Fatalf("resized screen does not contain created entity:\n%s", content)
	}
}

func TestUXDriverConsecutiveClicksActivateControls(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "First click"}})
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.save"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Second click"}})
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.save"}})
	entities := driver.App.Service.Entities()
	if len(entities) != 4 || driver.App.activeForm != nil {
		t.Fatalf("consecutive clicks created %d entities, form=%p", len(entities), driver.App.activeForm)
	}
	foundSecond := false
	for _, entity := range entities {
		if entity.Title == "Second click" && entity.Kind == domain.KindSubtask {
			foundSecond = true
		}
	}
	if !foundSecond {
		t.Fatal("second consecutive click did not activate Save")
	}
}

func TestUXDriverCoordinateClick(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Coordinate created"}})
	var clickX, clickY int
	driver.App.Application.QueueUpdateDraw(func() {
		x, y, width, height := driver.App.activeForm.Form.GetButton(0).GetRect()
		clickX, clickY = x+width/2, y+height/2
	})
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{X: clickX, Y: clickY}})
	if len(driver.App.Service.Entities()) != 3 || driver.App.activeForm != nil {
		t.Fatal("coordinate click on Save did not create the task")
	}
}

func TestUXDriverRejectsInvalidInput(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := driver.Perform(ctx, ux.Action{Key: &ux.KeyAction{Key: "NotAKey"}}); err == nil {
		t.Fatal("unknown key accepted")
	}
	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{ControlID: "missing"}}); err == nil {
		t.Fatal("unknown control accepted")
	}
	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{X: -1, Y: 0}}); err == nil {
		t.Fatal("negative click accepted")
	}
	if err := driver.Perform(ctx, ux.Action{}); err == nil {
		t.Fatal("empty action accepted")
	}
}

func startTestUXDriver(t *testing.T) *UXDriver {
	t.Helper()

	fixture := ux.Fixture{
		Version: ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{
			{ID: "epic", Kind: "epic", Title: "Epic", State: "open", Priority: 10},
			{ID: "story", Kind: "story", Title: "Story", ParentID: "epic", State: "ready", Priority: 20},
		},
	}
	driver, err := StartUXDriver(context.Background(), fixture, UXDriverOptions{Width: 120, Height: 40})
	if err != nil {
		t.Fatalf("StartUXDriver(): %v", err)
	}
	if width, height := driver.Screen.Size(); width != 120 || height != 40 {
		t.Fatalf("initial screen size = %dx%d", width, height)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := driver.Close(ctx); err != nil {
			t.Errorf("Close(): %v", err)
		}
	})
	return driver
}

func performUXAction(t *testing.T, driver *UXDriver, ctx context.Context, action ux.Action) {
	t.Helper()

	if err := driver.Perform(ctx, action); err != nil {
		t.Fatalf("Perform(%#v): %v", action, err)
	}
}
