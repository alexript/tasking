package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestReadyScreenRankingNavigationAndExternalRefresh(t *testing.T) {
	app, task := newTestApp(t)
	bugPriority := int64(10)
	bug, err := app.Service.Create(t.Context(), service.CreateInput{
		Kind: domain.KindBug, Title: "Ready bug", Description: "Bug **details**", ParentID: task.ID, Priority: &bugPriority,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindSubtask, Title: "Excluded subtask", ParentID: task.ID}); err != nil {
		t.Fatal(err)
	}
	secondPriority := int64(20)
	second, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Second ready task", ParentID: task.ParentID, Priority: &secondPriority})
	if err != nil {
		t.Fatal(err)
	}
	blocked, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Blocked task", ParentID: task.ParentID})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.SetDependencies(t.Context(), blocked.ID, []domain.ID{bug.ID}); err != nil {
		t.Fatal(err)
	}
	done, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Done task", ParentID: task.ParentID})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.Complete(t.Context(), done.ID); err != nil {
		t.Fatal(err)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone))
	screen := app.activeReady
	if screen == nil || len(screen.entities) != 2 || screen.entities[0].ID != bug.ID || screen.entities[1].ID != second.ID {
		t.Fatalf("ready entities = %#v", screen.entities)
	}
	if details := screen.Details.GetText(true); !strings.Contains(details, "Ready bug") || !strings.Contains(details, "Bug") {
		t.Fatalf("ready details = %q", details)
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(simulation)
	simulation.Show()
	content := simulationText(simulation, 120, 40)
	for _, wanted := range []string{"Ready tasks and bugs", "Ready bug", "Second ready task"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("ready screen does not contain %q:\n%s", wanted, content)
		}
	}
	for _, unwanted := range []string{"Excluded subtask", "Blocked task", "Done task"} {
		if strings.Contains(content, unwanted) {
			t.Fatalf("ready screen contains %q:\n%s", unwanted, content)
		}
	}
	screen.OpenRow(2)
	if app.activeReady != nil || app.selected != second.ID {
		t.Fatalf("selected after open = %s, want %s", app.selected, second.ID)
	}

	screen = app.ShowReady()
	external, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	if err := external.Complete(t.Context(), bug.ID); err != nil {
		t.Fatal(err)
	}
	updated, _ := external.Get(bug.ID)
	version, _ := storage.FileVersion(storage.EntityPath(app.Service.Root(), bug.ID))
	app.queueUpdate = func(update func()) { update() }
	app.handleExternal(storage.WatchEvent{Path: storage.EntityPath(app.Service.Root(), bug.ID), Entity: updated, Version: version})
	if len(screen.entities) != 2 || screen.entities[0].ID != second.ID || screen.entities[1].ID != blocked.ID {
		t.Fatalf("ready after external completion = %#v", screen.entities)
	}
	if err := external.Complete(t.Context(), second.ID); err != nil {
		t.Fatal(err)
	}
	updated, _ = external.Get(second.ID)
	version, _ = storage.FileVersion(storage.EntityPath(app.Service.Root(), second.ID))
	app.handleExternal(storage.WatchEvent{Path: storage.EntityPath(app.Service.Root(), second.ID), Entity: updated, Version: version})
	if len(screen.entities) != 1 || screen.entities[0].ID != blocked.ID {
		t.Fatalf("newly unblocked entity = %#v", screen.entities)
	}
	if err := external.Complete(t.Context(), blocked.ID); err != nil {
		t.Fatal(err)
	}
	updated, _ = external.Get(blocked.ID)
	version, _ = storage.FileVersion(storage.EntityPath(app.Service.Root(), blocked.ID))
	app.handleExternal(storage.WatchEvent{Path: storage.EntityPath(app.Service.Root(), blocked.ID), Entity: updated, Version: version})
	if len(screen.entities) != 0 || !strings.Contains(screen.Details.GetText(true), "No ready work candidates") {
		t.Fatalf("empty ready state = %#v, %q", screen.entities, screen.Details.GetText(true))
	}
	screen.Close()
}
