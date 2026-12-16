package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
)

func TestNavigationActions(t *testing.T) {
	app, task := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.Application.SetScreen(screen)
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'u', tcell.ModNone))
	if app.selected == task.ID || app.Service.Tree(app.selected)[0].Entity.Kind != domain.KindStory {
		t.Fatalf("parent selection = %s", app.selected)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'u', tcell.ModNone))
	if app.Service.Tree(app.selected)[0].Entity.Kind != domain.KindEpic {
		t.Fatalf("root parent selection = %s", app.selected)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone))
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone))
	if app.selected != task.ID {
		t.Fatalf("child selection = %s, want %s", app.selected, task.ID)
	}
	second, err := app.Service.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Dependency", ParentID: app.Service.Tree(task.ID)[0].Entity.ParentID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.AddDependencies(t.Context(), task.ID, []domain.ID{second.ID}); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'd', tcell.ModNone))
	if app.selected != second.ID {
		t.Fatalf("dependency selection = %s", app.selected)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'b', tcell.ModNone))
	if app.selected != task.ID {
		t.Fatalf("blocked selection = %s", app.selected)
	}
	if hints := app.Status.GetText(true); !strings.Contains(hints, "parent") || !strings.Contains(hints, "quit") {
		t.Fatalf("hints = %q", hints)
	}
}

func TestActionRegistryRejectsConflicts(t *testing.T) {
	registry := NewActionRegistry()
	if err := registry.Register(Action{ID: "first", Label: "First", Keys: []KeyBinding{runeBinding('x')}, Run: func() {}}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(Action{ID: "second", Label: "Second", Keys: []KeyBinding{runeBinding('x')}, Run: func() {}}); err == nil {
		t.Fatal("expected duplicate key error")
	}
	if err := registry.Register(Action{ID: "first", Label: "First", Keys: []KeyBinding{runeBinding('y')}, Run: func() {}}); err == nil {
		t.Fatal("expected duplicate action error")
	}
	if registry.Handle(tcell.NewEventKey(tcell.KeyRune, 'z', tcell.ModNone)) {
		t.Fatal("unknown key was handled")
	}
}
