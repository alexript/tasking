package tui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestLifecycleActionsAndTrash(t *testing.T) {
	app, task := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.Application.SetScreen(screen)
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone))
	entity, _ := app.Service.Get(task.ID)
	if entity.CompletedAt == nil || !strings.Contains(app.Details.GetText(true), "done") {
		t.Fatal("complete action did not update entity and details")
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone))
	entity, _ = app.Service.Get(task.ID)
	if entity.CompletedAt != nil || entity.ReopenedAt == nil {
		t.Fatal("reopen action failed")
	}
	if details := app.Details.GetText(true); !strings.Contains(details, "Reopened at:") || !strings.Contains(details, entity.ReopenedAt.UTC().Format(time.RFC3339)) {
		t.Fatalf("reopened details = %q", details)
	}

	app.ConfirmDelete(task.ID)
	app.finishDelete(task, false)
	entity, _ = app.Service.Get(task.ID)
	if entity.DeletedAt != nil {
		t.Fatal("cancel confirmation deleted entity")
	}
	app.ConfirmDelete(task.ID)
	app.finishDelete(task, true)
	entity, _ = app.Service.Get(task.ID)
	if entity.DeletedAt == nil {
		t.Fatal("delete marker is missing")
	}
	if _, err := os.Stat(storage.EntityPath(app.Service.Root(), task.ID)); err != nil {
		t.Fatal("delete removed file")
	}
	if len(app.Service.Tree(task.ID)) != 0 {
		t.Fatal("deleted entity remains in tree")
	}

	trash := app.ShowTrash()
	screen.SetSize(100, 20)
	trash.Layout.SetRect(0, 0, 100, 20)
	trash.Layout.Draw(screen)
	if content := simulationText(screen, 100, 20); !strings.Contains(content, "[deleted]") || !strings.Contains(content, "Task title") {
		t.Fatalf("trash content = %q", content)
	}
	if len(trash.ids) != 1 || trash.ids[0] != task.ID {
		t.Fatalf("trash IDs = %#v", trash.ids)
	}
	trash.List.SetCurrentItem(0)
	if err := trash.RestoreSelected(); err != nil {
		t.Fatal(err)
	}
	entity, _ = app.Service.Get(task.ID)
	if entity.DeletedAt != nil || len(app.Service.Tree(task.ID)) != 1 {
		t.Fatal("restore did not return entity to tree")
	}
	trash.Close()
	if got := domain.EntityState(app.Service.Entities(), task.ID); got != domain.StateReady {
		t.Fatalf("restored state = %s", got)
	}
}

func TestTrashListsAndRestoresDeletedBranchChildren(t *testing.T) {
	app, task := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.Application.SetScreen(screen)
	child, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindSubtask, Title: "Delete child", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.Delete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	trash := app.ShowTrash()
	defer trash.Close()
	screen.SetSize(100, 20)
	trash.Layout.SetRect(0, 0, 100, 20)
	trash.Layout.Draw(screen)
	content := simulationText(screen, 100, 20)
	if !strings.Contains(content, "Task title") || !strings.Contains(content, "Delete child") {
		t.Fatalf("trash content = %q", content)
	}
	if len(trash.ids) != 2 || trash.ids[0] != task.ID || trash.ids[1] != child.ID {
		t.Fatalf("trash IDs = %#v", trash.ids)
	}
	trash.List.SetCurrentItem(1)
	if err := trash.RestoreSelected(); err != nil {
		t.Fatal(err)
	}
	if got := app.Service.Tree(""); len(got) == 0 || len(app.Service.Tree(task.ID)) != 1 {
		t.Fatalf("restored tree = %#v", got)
	}
	childEntity, _ := app.Service.Get(child.ID)
	if childEntity.DeletedAt != nil {
		t.Fatal("child still marked deleted")
	}
}

func TestToggleReopensComputedDoneContainerWithoutMarker(t *testing.T) {
	app, task := newTestApp(t)
	if err := app.Service.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	story, err := app.Service.Get(task.ParentID)
	if err != nil {
		t.Fatal(err)
	}
	story.CompletedAt = nil
	if _, err := storage.WriteEntityAtomic(app.Service.Root(), story, nil); err != nil {
		t.Fatal(err)
	}
	if err := app.Service.Reload(); err != nil {
		t.Fatal(err)
	}
	app.Select(story.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone))
	loaded, _ := app.Service.Get(story.ID)
	if loaded.CompletedAt != nil || loaded.ReopenedAt == nil {
		t.Fatalf("computed-done TUI reopen = %#v", loaded)
	}
	if details := app.Details.GetText(true); !strings.Contains(details, "Reopened at:") {
		t.Fatalf("computed-done details = %q", details)
	}
}

func TestCompleteSubtaskAfterEditingResultRealEventLoop(t *testing.T) {
	app, task := newTestApp(t)
	subtask, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindSubtask, Title: "Needs result", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	app.selectNode(subtask.ID)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(120, 40)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	defer func() {
		app.Application.Stop()
		select {
		case err := <-runDone:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("application did not stop")
		}
		screen.Fini()
	}()
	within := func(check func() bool, message string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			if check() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		selected := uiValue(app, func() domain.ID { return app.selected })
		status := uiValue(app, func() string { return app.Status.GetText(true) })
		t.Fatalf("%s (selected %s, status %q)", message, selected, status)
	}

	within(func() bool {
		return uiValue(app, func() bool { return app.Application.GetFocus() == app.Tree })
	}, "tree did not receive startup focus")
	app.Application.QueueUpdateDraw(func() { app.selectNode(subtask.ID) })
	within(func() bool {
		return uiValue(app, func() bool { return app.selected == subtask.ID })
	}, "subtask was not selected")
	screen.InjectKey(tcell.KeyRune, 'x', tcell.ModNone)
	within(func() bool {
		return uiValue(app, func() bool {
			return strings.Contains(app.Status.GetText(true), "result must contain non-whitespace text")
		})
	}, "missing-result error was not shown")
	if completed := uiValue(app, func() bool { entity, _ := app.Service.Get(subtask.ID); return entity.CompletedAt != nil }); completed {
		t.Fatal("subtask completed without a result")
	}

	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.activeForm != nil }) }, "edit form did not open")
	form := uiValue(app, func() *EntityForm { return app.activeForm })
	for range 3 {
		screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	}
	within(func() bool { return uiValue(app, func() bool { return app.Application.GetFocus() == form.result }) }, "focus did not reach Result")
	for _, char := range "Completed through TUI" {
		screen.InjectKey(tcell.KeyRune, char, tcell.ModNone)
	}
	screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.Application.GetFocus() == form.saveButton }) }, "focus did not reach Save")
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.activeForm == nil }) }, "result form did not save")
	if result := uiValue(app, func() string { entity, _ := app.Service.Get(subtask.ID); return entity.Result }); result != "Completed through TUI" {
		t.Fatalf("saved result = %q", result)
	}

	screen.InjectKey(tcell.KeyRune, 'x', tcell.ModNone)
	within(func() bool {
		return uiValue(app, func() bool { entity, _ := app.Service.Get(subtask.ID); return entity.CompletedAt != nil })
	}, "subtask did not complete after saving its result")
}
