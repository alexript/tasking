package tui

import (
	"os"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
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
	if entity.CompletedAt != nil {
		t.Fatal("reopen action failed")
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
