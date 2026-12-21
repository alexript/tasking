package tui

import (
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
)

func TestStageThreeKeyboardEndToEnd(t *testing.T) {
	app, original := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.Application.SetScreen(screen)
	app.Select(original.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
	app.activeForm.title.SetText("Keyboard edited")
	if err := app.activeForm.save(); err != nil {
		t.Fatal(err)
	}

	storyID := app.Service.Tree(original.ID)[0].Entity.ParentID
	app.selectNode(storyID)
	app.handleKey(tcell.NewEventKey(tcell.KeyInsert, 0, tcell.ModNone))
	app.activeForm.title.SetText("Keyboard created")
	app.activeForm.priority.SetText("4")
	if err := app.activeForm.save(); err != nil {
		t.Fatal(err)
	}
	created := app.selected
	secondStory, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Second story", ParentID: app.Service.Tree(storyID)[0].Entity.ParentID})
	if err != nil {
		t.Fatal(err)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'm', tcell.ModNone))
	selectParent(t, app.activeForm, secondStory.ID)
	if err := app.activeForm.save(); err != nil {
		t.Fatal(err)
	}

	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'D', tcell.ModNone))
	dependencyEditor := app.activeDependencies
	dependencyEditor.Search.SetText("Keyboard edited")
	selectDependencyMatch(t, dependencyEditor, original.ID)
	if err := dependencyEditor.AddSelected(); err != nil {
		t.Fatal(err)
	}
	dependencyEditor.Close()

	app.handleKey(tcell.NewEventKey(tcell.KeyRune, '/', tcell.ModNone))
	search := app.activeSearch
	search.Query.SetText("Keyboard created")
	search.Refresh()
	for row := range search.rowResults {
		search.OpenRow(row)
	}
	if app.selected != created {
		t.Fatalf("search selection = %s", app.selected)
	}
	app.Select(original.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone))
	app.Select(created)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone))
	entity, _ := app.Service.Get(created)
	if entity.CompletedAt == nil {
		t.Fatal("keyboard completion failed")
	}

	app.handleKey(tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone))
	app.finishDelete(entity, true)
	entity, _ = app.Service.Get(created)
	if entity.DeletedAt == nil {
		t.Fatal("keyboard deletion failed")
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 't', tcell.ModNone))
	trash := app.activeTrash
	for index, id := range trash.ids {
		if id == created {
			trash.List.SetCurrentItem(index)
		}
	}
	if err := trash.RestoreSelected(); err != nil {
		t.Fatal(err)
	}
	trash.Close()

	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 's', tcell.ModNone))
	settings := app.activeSettings
	settings.Scope.SetCurrentOption(1)
	selectSettingsTheme(t, settings, "dark")
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	settings.Close()

	app.flushSession()
	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	entity, _ = reopened.Service.Get(created)
	if entity.Title != "Keyboard created" || entity.ParentID != secondStory.ID || len(entity.DependsOn) != 1 || entity.DeletedAt != nil {
		t.Fatalf("reopened entity = %#v", entity)
	}
	if reopened.Config.String("theme") != "dark" || reopened.Config.Source("theme") != "project" || reopened.selected != created {
		t.Fatalf("reopened settings/session = %q/%q, selected %s", reopened.Config.String("theme"), reopened.Config.Source("theme"), reopened.selected)
	}
}
