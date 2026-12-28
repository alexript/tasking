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

func TestDependencyJumpPrefersBlockingDependencyAndCycles(t *testing.T) {
	app, task := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.Application.SetScreen(screen)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	first, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Ready dependency", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	blocking, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Open dependency", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.AddDependencies(t.Context(), task.ID, []domain.ID{first.ID, blocking.ID}); err != nil {
		t.Fatal(err)
	}
	if err := app.Service.Complete(t.Context(), first.ID); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	app.Select(task.ID)
	pressD := func() { app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'd', tcell.ModNone)) }
	pressD()
	if app.selected != blocking.ID {
		t.Fatalf("first d jump = %s, want blocking dependency %s", app.selected, blocking.ID)
	}
	pressD()
	if app.selected != first.ID {
		t.Fatalf("second d jump = %s, want cycle to %s", app.selected, first.ID)
	}
	pressD()
	if app.selected != blocking.ID {
		t.Fatalf("third d jump = %s, want cycle back to %s", app.selected, blocking.ID)
	}
}

func TestApplyBindingsConflictLeavesRegistryUnchanged(t *testing.T) {
	registry := NewActionRegistry()
	firstCalls := 0
	secondCalls := 0
	if err := registry.Register(Action{ID: "first", Label: "first", Keys: []KeyBinding{runeBinding('x')}, Run: func() { firstCalls++ }}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(Action{ID: "second", Label: "second", Keys: []KeyBinding{runeBinding('y')}, Run: func() { secondCalls++ }}); err != nil {
		t.Fatal(err)
	}
	err := registry.ApplyBindings(map[ActionID][]KeyBinding{
		"first": {runeBinding('x')}, "second": {runeBinding('x')},
	})
	if err == nil {
		t.Fatal("conflicting bindings were accepted")
	}
	if hints := registry.Hints(); !strings.Contains(hints, "x first") || !strings.Contains(hints, "y second") {
		t.Fatalf("hints after conflict = %q", hints)
	}
	if !registry.Handle(tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone)) || firstCalls != 1 || secondCalls != 0 {
		t.Fatalf("calls after conflict: first = %d, second = %d", firstCalls, secondCalls)
	}
}

func TestHintsForScopesActionsAndOverlayBindings(t *testing.T) {
	registry := NewActionRegistry()
	if err := registry.Register(Action{ID: "main", Label: "main action", Keys: []KeyBinding{runeBinding('m')}, Run: func() {}}); err != nil {
		t.Fatal(err)
	}
	if err := registry.RegisterScreenBindings([]ScreenBinding{
		{ID: "form", Label: "form action", Keys: []KeyBinding{runeBinding('f')}, Pages: []string{"entity-form"}, Available: func() bool { return true }},
		{ID: "legacy", Label: "legacy action", Keys: []KeyBinding{runeBinding('l')}, Available: func() bool { return true }},
		{ID: "overlay", Label: "overlay action", Keys: []KeyBinding{runeBinding('o')}, Pages: []string{"confirm-delete"}, Available: func() bool { return true }},
	}); err != nil {
		t.Fatal(err)
	}
	if hints := registry.HintsFor("main"); !strings.Contains(hints, "main action") || strings.Contains(hints, "form action") {
		t.Fatalf("main hints = %q", hints)
	}
	if hints := registry.HintsFor("entity-form"); !strings.Contains(hints, "form action") || !strings.Contains(hints, "legacy action") || strings.Contains(hints, "main action") {
		t.Fatalf("form hints = %q", hints)
	}
	if hints := registry.HintsFor("confirm-delete"); hints != "o overlay action" {
		t.Fatalf("overlay hints = %q, want only the explicit overlay binding", hints)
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
