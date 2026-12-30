package tui

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestDependencyEditorAddRemoveAndDuplicate(t *testing.T) {
	app, task := newTestApp(t)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	second, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Dependency target", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	editor := app.ShowDependencies(task.ID)
	editor.Search.SetText("Dependency target")
	selectDependencyMatch(t, editor, second.ID)
	if err := editor.AddSelected(); err != nil {
		t.Fatal(err)
	}
	entity, _ := app.Service.Get(task.ID)
	if len(entity.DependsOn) != 1 || entity.DependsOn[0] != second.ID {
		t.Fatalf("dependencies = %#v", entity.DependsOn)
	}
	for _, match := range editor.matches {
		if match.Entity.ID == second.ID {
			t.Fatalf("already added dependency %s still offered in candidates", second.ID)
		}
	}
	if editor.Candidates.GetItemCount() != len(editor.matches) {
		t.Fatalf("candidate rows = %d, matches = %d", editor.Candidates.GetItemCount(), len(editor.matches))
	}
	selectCurrentDependency(t, editor, second.ID)
	if err := editor.RemoveSelected(); err != nil {
		t.Fatal(err)
	}
	entity, _ = app.Service.Get(task.ID)
	if len(entity.DependsOn) != 0 {
		t.Fatalf("dependencies after remove = %#v", entity.DependsOn)
	}
	editor.Close()
}

func TestDependencyEditorMouseClickRemovesClickedRow(t *testing.T) {
	app, task := newTestApp(t)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	first, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "First dependency", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Second dependency", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.AddDependencies(t.Context(), task.ID, []domain.ID{first.ID, second.ID}); err != nil {
		t.Fatal(err)
	}
	editor := app.ShowDependencies(task.ID)
	defer editor.Close()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(120, 40)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	defer func() {
		app.Application.Stop()
		if err := <-runDone; err != nil {
			t.Fatal(err)
		}
	}()

	type rectangle struct{ x, y int }
	rect := make(chan rectangle, 1)
	// SimulationScreen.Init resets the size, so resize once the event loop is
	// running and wait for the settled layout before deriving click coordinates.
	app.Application.QueueUpdateDraw(func() { screen.SetSize(120, 40) })
	deadline := time.Now().Add(5 * time.Second)
	for {
		app.Application.QueueUpdateDraw(func() {
			x, y, _, height := editor.Current.GetInnerRect()
			if height > 20 {
				rect <- rectangle{x: x, y: y}
			}
		})
		select {
		case bounds := <-rect:
			// Items render a main and a secondary line, so the second item
			// starts two rows below the list's inner top.
			screen.InjectMouse(bounds.x, bounds.y+2, tcell.ButtonPrimary, tcell.ModNone)
			screen.InjectMouse(bounds.x, bounds.y+2, tcell.ButtonNone, tcell.ModNone)
			waitForSingleDependency(t, app, task.ID, first.ID)
			return
		case <-time.After(20 * time.Millisecond):
			if time.Now().After(deadline) {
				t.Fatal("dependency editor layout did not settle")
			}
		}
	}
}

func waitForSingleDependency(t *testing.T, app *App, id domain.ID, want domain.ID) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		entity, err := app.Service.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if len(entity.DependsOn) == 1 {
			if entity.DependsOn[0] != want {
				t.Fatalf("wrong dependency removed: remaining = %#v", entity.DependsOn)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("click removed nothing: dependencies = %#v", entity.DependsOn)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestDependencyEditorSearchAcceptsShortcutRunes(t *testing.T) {
	app, task := newTestApp(t)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	target, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "rear target", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	editor := app.ShowDependencies(task.ID)
	defer editor.Close()
	handler := editor.Layout.InputHandler()
	setFocus := func(primitive tview.Primitive) { app.Application.SetFocus(primitive) }
	for _, char := range "rear" {
		handler(tcell.NewEventKey(tcell.KeyRune, char, tcell.ModNone), setFocus)
	}
	if got := editor.Search.GetText(); got != "rear" {
		t.Fatalf("search text = %q, want rear", got)
	}
	selectDependencyMatch(t, editor, target.ID)
	app.Application.SetFocus(editor.Candidates)
	handler(tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone), setFocus)
	entity, _ := app.Service.Get(task.ID)
	if len(entity.DependsOn) != 1 || entity.DependsOn[0] != target.ID {
		t.Fatalf("dependencies after add key = %#v", entity.DependsOn)
	}
	selectCurrentDependency(t, editor, target.ID)
	app.Application.SetFocus(editor.Current)
	handler(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone), setFocus)
	entity, _ = app.Service.Get(task.ID)
	if len(entity.DependsOn) != 0 {
		t.Fatalf("dependencies after remove key = %#v", entity.DependsOn)
	}
}

func TestDependencyEditorEnterAddsFilteredCandidateAndDownMovesFocus(t *testing.T) {
	app, task := newTestApp(t)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	target, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "target alpha", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	editor := app.ShowDependencies(task.ID)
	defer editor.Close()
	handler := editor.Layout.InputHandler()
	setFocus := func(primitive tview.Primitive) { app.Application.SetFocus(primitive) }
	for _, char := range "alpha" {
		handler(tcell.NewEventKey(tcell.KeyRune, char, tcell.ModNone), setFocus)
	}
	if editor.Candidates.GetCurrentItem() != 0 {
		t.Fatalf("current candidate = %d, want 0 after filter", editor.Candidates.GetCurrentItem())
	}
	handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
	entity, _ := app.Service.Get(task.ID)
	if len(entity.DependsOn) != 1 || entity.DependsOn[0] != target.ID {
		t.Fatalf("dependencies after Enter = %#v", entity.DependsOn)
	}
	app.Application.SetFocus(editor.Search)
	handler(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), setFocus)
	if app.Application.GetFocus() != editor.Candidates {
		t.Fatalf("focus after Down = %v, want Candidates", app.Application.GetFocus())
	}
	handler(tcell.NewEventKey(tcell.KeyBacktab, 0, tcell.ModNone), setFocus)
	if app.Application.GetFocus() != editor.Search {
		t.Fatalf("focus after Backtab = %v, want Search", app.Application.GetFocus())
	}
}

func TestDependencyEditorRRemovesOnlyFromCurrentList(t *testing.T) {
	app, task := newTestApp(t)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	linked, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Linked target", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	unlinked, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Unlinked target", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.AddDependencies(t.Context(), task.ID, []domain.ID{linked.ID}); err != nil {
		t.Fatal(err)
	}
	editor := app.ShowDependencies(task.ID)
	defer editor.Close()
	for _, match := range editor.matches {
		if match.Entity.ID == linked.ID {
			t.Fatalf("current dependency %s present in candidates", linked.ID)
		}
	}
	handler := editor.Layout.InputHandler()
	setFocus := func(primitive tview.Primitive) { app.Application.SetFocus(primitive) }
	app.Application.SetFocus(editor.Candidates)
	editor.Search.SetText("")
	selectDependencyMatch(t, editor, unlinked.ID)
	handler(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone), setFocus)
	entity, _ := app.Service.Get(task.ID)
	if len(entity.DependsOn) != 1 || entity.DependsOn[0] != linked.ID {
		t.Fatalf("r on candidates list changed dependencies = %#v", entity.DependsOn)
	}
	selectCurrentDependency(t, editor, linked.ID)
	app.Application.SetFocus(editor.Current)
	handler(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone), setFocus)
	entity, _ = app.Service.Get(task.ID)
	if len(entity.DependsOn) != 0 {
		t.Fatalf("r on current list did not remove dependency = %#v", entity.DependsOn)
	}
}

func TestDependencyEditorAWithCurrentFocusDoesNotAddInvisibleCandidate(t *testing.T) {
	app, task := newTestApp(t)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	target, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Quiet target", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.AddDependencies(t.Context(), task.ID, []domain.ID{target.ID}); err != nil {
		t.Fatal(err)
	}
	editor := app.ShowDependencies(task.ID)
	defer editor.Close()
	handler := editor.Layout.InputHandler()
	setFocus := func(primitive tview.Primitive) { app.Application.SetFocus(primitive) }
	app.Application.SetFocus(editor.Current)
	selectCurrentDependency(t, editor, target.ID)
	handler(tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone), setFocus)
	entity, _ := app.Service.Get(task.ID)
	if len(entity.DependsOn) != 1 || entity.DependsOn[0] != target.ID {
		t.Fatalf("a with Current focused changed dependencies = %#v", entity.DependsOn)
	}
}

func TestDependencyEditorTabCyclesFocus(t *testing.T) {
	app, task := newTestApp(t)
	editor := app.ShowDependencies(task.ID)
	defer editor.Close()
	handler := editor.Layout.InputHandler()
	setFocus := func(primitive tview.Primitive) { app.Application.SetFocus(primitive) }
	app.Application.SetFocus(editor.Search)
	handler(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone), setFocus)
	if app.Application.GetFocus() != editor.Candidates {
		t.Fatalf("focus after Tab = %v, want Candidates", app.Application.GetFocus())
	}
	handler(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone), setFocus)
	if app.Application.GetFocus() != editor.Current {
		t.Fatalf("focus after second Tab = %v, want Current", app.Application.GetFocus())
	}
	handler(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone), setFocus)
	if app.Application.GetFocus() != editor.Search {
		t.Fatalf("focus after third Tab = %v, want Search", app.Application.GetFocus())
	}
}

func TestDependencyEditorTypingWithExistingDependenciesNeverTriggersShortcuts(t *testing.T) {
	app, task := newTestApp(t)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	first, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "First dependency", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Second dependency", ParentID: storyID})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.AddDependencies(t.Context(), task.ID, []domain.ID{first.ID, second.ID}); err != nil {
		t.Fatal(err)
	}
	editor := app.ShowDependencies(task.ID)
	defer editor.Close()
	handler := editor.Layout.InputHandler()
	setFocus := func(primitive tview.Primitive) { app.Application.SetFocus(primitive) }
	for _, char := range "rara track" {
		handler(tcell.NewEventKey(tcell.KeyRune, char, tcell.ModNone), setFocus)
	}
	if got := editor.Search.GetText(); got != "rara track" {
		t.Fatalf("search text = %q, want rara track", got)
	}
	entity, _ := app.Service.Get(task.ID)
	if len(entity.DependsOn) != 2 ||
		(entity.DependsOn[0] != first.ID || entity.DependsOn[1] != second.ID) &&
			(entity.DependsOn[0] != second.ID || entity.DependsOn[1] != first.ID) {
		t.Fatalf("dependencies changed while typing = %#v", entity.DependsOn)
	}
}

func TestDependencyEditorRejectsSelfAndCycle(t *testing.T) {
	app, task := newTestApp(t)
	editor := app.ShowDependencies(task.ID)
	for _, text := range []string{"", string(task.ID)} {
		editor.Search.SetText(text)
		for _, match := range editor.matches {
			if match.Entity.ID == task.ID {
				t.Fatalf("self %s present in candidates for filter %q", task.ID, text)
			}
		}
	}
	editor.Close()

	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	second, _ := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: storyID})
	if err := app.Service.AddDependencies(t.Context(), task.ID, []domain.ID{second.ID}); err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(app.Service.Root(), second.ID)
	before, _ := os.ReadFile(path)
	cycleEditor := app.ShowDependencies(second.ID)
	cycleEditor.Search.SetText("Task title")
	selectDependencyMatch(t, cycleEditor, task.ID)
	if err := cycleEditor.AddSelected(); !errors.Is(err, domain.ErrDependencyCycle) {
		t.Fatalf("cycle error = %v", err)
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("rejected cycle changed file")
	}
	cycleEditor.Close()
}

func selectDependencyMatch(t *testing.T, editor *DependencyEditor, id domain.ID) {
	t.Helper()
	for index, match := range editor.matches {
		if match.Entity.ID == id {
			editor.Candidates.SetCurrentItem(index)
			return
		}
	}
	t.Fatalf("candidate %s not found", id)
}

func selectCurrentDependency(t *testing.T, editor *DependencyEditor, id domain.ID) {
	t.Helper()
	for index, candidate := range editor.currentIDs {
		if candidate == id {
			editor.Current.SetCurrentItem(index)
			return
		}
	}
	t.Fatalf("current dependency %s not found", id)
}
