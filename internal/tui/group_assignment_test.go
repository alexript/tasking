package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func epicGroupFormKey(app *App, form *EpicGroupForm, key tcell.Key) {
	form.Form.InputHandler()(tcell.NewEventKey(key, 0, tcell.ModNone), func(p tview.Primitive) {
		app.Application.SetFocus(p)
	})
}

func TestEpicGroupAssignmentMoveCancelAndSession(t *testing.T) {
	app, _, _, _, second, groupID := groupedApp(t)
	support, err := app.Service.CreateGroup("Support", nil)
	if err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	app.setGroupBranch(groupID, false)
	app.selectNode(second.ID)
	help := app.ShowHelp()
	if text := help.GetText(true); !strings.Contains(text, "group.assign") || !strings.Contains(text, "M assign group") {
		t.Fatalf("assignment help:\n%s", text)
	}
	help.GetInputCapture()(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'M', tcell.ModNone)); event != nil {
		t.Fatal("assignment key was not consumed")
	}
	form := app.activeEpicGroupForm
	if form == nil || len(form.groupIDs) != 3 {
		t.Fatal("assignment form did not list ungrouped and two groups")
	}
	if header := app.Header.GetText(true); !strings.HasSuffix(header, " · epic group") {
		t.Fatalf("assignment mode is not localized: %q", header)
	}
	index, _ := form.Group.GetCurrentOption()
	if index != 0 {
		t.Fatalf("initial group option = %d", index)
	}
	for index, wanted := range []string{"Ungrouped", "Research", "Support"} {
		form.Group.SetCurrentOption(index)
		_, got := form.Group.GetCurrentOption()
		if got != wanted {
			t.Fatalf("option %d = %q, want %q", index, got, wanted)
		}
	}
	form.Group.SetCurrentOption(0)
	screen := groupFormScreen(t, app)
	if content := drawGroupFormScreen(app, screen); !strings.Contains(content, "Assign epic to group") || !strings.Contains(content, "Ungrouped") {
		t.Fatalf("assignment form:\n%s", content)
	}
	epicGroupFormKey(app, form, tcell.KeyDown)
	epicGroupFormKey(app, form, tcell.KeyEnter)
	epicGroupFormKey(app, form, tcell.KeyTab)
	epicGroupFormKey(app, form, tcell.KeyEnter)
	if got, ok := app.epicGroups.groupOf(second.ID); !ok || got != groupID {
		t.Fatalf("assigned group = %s, %t", got, ok)
	}
	entity, err := app.Service.Get(second.ID)
	if err != nil || entity.ID != second.ID || entity.ParentID != second.ParentID {
		t.Fatalf("epic identity changed: %#v, %v", entity, err)
	}
	if app.Tree.GetCurrentNode() != app.nodes[second.ID] || !app.epicGroups.nodes[groupID].IsExpanded() {
		t.Fatal("assigned epic was not selected in its expanded group")
	}
	app.flushSession()
	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	if reopened.Tree.GetCurrentNode() != reopened.nodes[second.ID] || !reopened.epicGroups.nodes[groupID].IsExpanded() {
		t.Fatal("selection or group expansion was not restored")
	}
	if len(reopened.epicGroups.order) != 2 || reopened.epicGroups.order[0] != groupID || reopened.epicGroups.order[1] != support.ID {
		t.Fatalf("restored group order = %v", reopened.epicGroups.order)
	}

	form = reopened.ShowEpicGroupAssignment(second.ID)
	form.Group.SetCurrentOption(2)
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	if got, ok := reopened.epicGroups.groupOf(second.ID); !ok || got != support.ID {
		t.Fatalf("moved group = %s, %t", got, ok)
	}
	form = reopened.ShowEpicGroupAssignment(second.ID)
	form.Group.SetCurrentOption(1)
	form.cancel()
	if got, _ := reopened.epicGroups.groupOf(second.ID); got != support.ID {
		t.Fatal("cancel changed the group")
	}
	form = reopened.ShowEpicGroupAssignment(second.ID)
	epicGroupFormKey(reopened, form, tcell.KeyHome)
	epicGroupFormKey(reopened, form, tcell.KeyEnter)
	epicGroupFormKey(reopened, form, tcell.KeyTab)
	epicGroupFormKey(reopened, form, tcell.KeyEnter)
	if _, ok := reopened.epicGroups.groupOf(second.ID); ok {
		t.Fatal("ungroup did not remove membership")
	}
}

func TestEpicGroupAssignmentResizeAndRestart(t *testing.T) {
	app, _, _, _, second, groupID := groupedApp(t)
	app.selectNode(second.ID)
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'M', tcell.ModNone)); event != nil {
		t.Fatal("assignment key was not consumed")
	}
	form := app.activeEpicGroupForm
	form.Group.SetCurrentOption(1)
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		simulation.SetSize(size.width, size.height)
		app.Layout().SetRect(0, 0, size.width, size.height)
		app.Layout().Draw(simulation)
		simulation.Show()
		content := simulationText(simulation, size.width, size.height)
		if !strings.Contains(content, "Assign epic to group") || !strings.Contains(content, "Research") {
			t.Fatalf("assignment form at %dx%d:\n%s", size.width, size.height, content)
		}
		if app.activeEpicGroupForm != form || app.selected != second.ID || app.Application.GetFocus() == nil {
			t.Fatalf("resize lost form state at %dx%d", size.width, size.height)
		}
		_, option := form.Group.GetCurrentOption()
		if option != "Research" {
			t.Fatalf("resize changed group option to %q", option)
		}
	}
	if !clickFormButton(app, form.Form, 0) {
		t.Fatal("mouse Save after resize was not consumed")
	}
	if got, ok := app.epicGroups.groupOf(second.ID); !ok || got != groupID {
		t.Fatalf("assigned group after resize = %s, %v", got, ok)
	}
	app.flushSession()
	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	if got, ok := reopened.epicGroups.groupOf(second.ID); !ok || got != groupID {
		t.Fatalf("restored group = %s, %v", got, ok)
	}
	if reopened.Tree.GetCurrentNode() != reopened.nodes[second.ID] || !reopened.epicGroups.nodes[groupID].IsExpanded() {
		t.Fatal("restart lost the selected epic or expanded group")
	}
}

func TestEpicGroupAssignmentMouseSaveAndCancel(t *testing.T) {
	app, _, _, _, second, groupID := groupedApp(t)
	app.selectNode(second.ID)
	form := app.ShowEpicGroupAssignment(second.ID)
	form.Group.SetCurrentOption(1)
	screen := groupFormScreen(t, app)
	drawGroupFormScreen(app, screen)
	if !clickFormButton(app, form.Form, 0) {
		t.Fatal("mouse assignment was not consumed")
	}
	if got, ok := app.epicGroups.groupOf(second.ID); !ok || got != groupID {
		t.Fatal("mouse save did not assign the group")
	}
	form = app.ShowEpicGroupAssignment(second.ID)
	form.Group.SetCurrentOption(0)
	drawGroupFormScreen(app, screen)
	if !clickFormButton(app, form.Form, 1) {
		t.Fatal("mouse cancel was not consumed")
	}
	if got, ok := app.epicGroups.groupOf(second.ID); !ok || got != groupID {
		t.Fatal("mouse cancel changed membership")
	}
}

func TestEpicGroupTreeFiltersDeletedAndMissingMembership(t *testing.T) {
	app, _, _, _, second, groupID := groupedApp(t)
	if err := app.Service.MoveEpic(second.ID, groupID); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	version, err := app.Service.Version(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.DeleteWithVersion(t.Context(), second.ID, &version); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	if _, ok := app.epicGroups.groupOf(second.ID); ok {
		t.Fatal("deleted epic retains phantom membership")
	}
	for _, id := range app.epicGroups.epics[groupID] {
		if id == second.ID {
			t.Fatal("deleted epic remains in group contents")
		}
	}
	if app.nodes[second.ID] != nil {
		t.Fatal("deleted epic remains visible")
	}
}

func TestEpicGroupAssignmentRequiresEpic(t *testing.T) {
	app, task := newTestApp(t)
	app.selectNode(task.ID)
	if app.Actions.Available(ActionGroupAssign) {
		t.Fatal("assignment is available for a non-epic")
	}
}
