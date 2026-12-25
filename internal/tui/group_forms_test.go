package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/state"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func groupFormScreen(t *testing.T, app *App) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Fini)
	screen.SetSize(100, 24)
	app.Layout().SetRect(0, 0, 100, 24)
	return screen
}

func drawGroupFormScreen(app *App, screen tcell.SimulationScreen) string {
	app.Layout().Draw(screen)
	screen.Show()
	return simulationText(screen, 100, 24)
}

func groupFormKey(app *App, form *GroupForm, key tcell.Key) {
	form.Form.InputHandler()(tcell.NewEventKey(key, 0, tcell.ModNone), func(p tview.Primitive) {
		app.Application.SetFocus(p)
	})
}

func clickGroupButton(app *App, form *GroupForm, index int) bool {
	return clickFormButton(app, form.Form, index)
}

func clickFormButton(app *App, form *focusedForm, index int) bool {
	button := form.GetButton(index)
	x, y, width, height := button.GetRect()
	consumed, _ := form.MouseHandler()(tview.MouseLeftClick, tcell.NewEventMouse(x+width/2, y+height/2, tcell.Button1, tcell.ModNone), func(p tview.Primitive) {
		app.Application.SetFocus(p)
	})
	return consumed
}

func TestGroupCreateFormKeyboardValidationAndCancel(t *testing.T) {
	app, _ := newTestApp(t)
	if _, err := app.Service.CreateGroup("Research", nil); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	screen := groupFormScreen(t, app)
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'G', tcell.ModNone)); event != nil {
		t.Fatal("create group key was not consumed")
	}
	form := app.activeGroupForm
	if form == nil {
		t.Fatal("create group form did not open")
	}
	if content := drawGroupFormScreen(app, screen); !strings.Contains(content, "Create group") || !strings.Contains(content, "Name:") || !strings.Contains(content, "Save") || !strings.Contains(content, "Cancel") {
		t.Fatalf("create form is incomplete:\n%s", content)
	}
	groupFormKey(app, form, tcell.KeyTab)
	groupFormKey(app, form, tcell.KeyEnter)
	if app.activeGroupForm != form || !strings.Contains(app.Status.GetText(true), "name is empty") {
		t.Fatalf("empty name did not preserve the form with an error: %q", app.Status.GetText(true))
	}
	form.Name.SetText("  research  ")
	groupFormKey(app, form, tcell.KeyEnter)
	if app.activeGroupForm != form || form.Name.GetText() != "  research  " || !strings.Contains(app.Status.GetText(true), "already exists") {
		t.Fatalf("duplicate did not preserve input: %q, status %q", form.Name.GetText(), app.Status.GetText(true))
	}
	groupFormKey(app, form, tcell.KeyEscape)
	if app.activeGroupForm != nil {
		t.Fatal("escape did not cancel the form")
	}
	listing, err := app.Service.UserGroups()
	if err != nil || len(listing.Groups) != 1 {
		t.Fatalf("groups after cancelled create = %#v, error %v", listing.Groups, err)
	}

	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'G', tcell.ModNone)); event != nil {
		t.Fatal("second create group key was not consumed")
	}
	form = app.activeGroupForm
	form.Name.SetText("  Delivery   team  ")
	groupFormKey(app, form, tcell.KeyTab)
	groupFormKey(app, form, tcell.KeyEnter)
	listing, err = app.Service.UserGroups()
	if err != nil || len(listing.Groups) != 2 || listing.Groups[1].Name != "Delivery team" {
		t.Fatalf("groups after keyboard save = %#v, error %v", listing.Groups, err)
	}
	createdID := listing.Groups[1].ID
	if app.activeGroupForm != nil || app.epicGroups.nodes[createdID] != app.Tree.GetCurrentNode() {
		t.Fatal("saved group was not selected in the refreshed tree")
	}
}

func TestGroupRenameFormAndHelp(t *testing.T) {
	app, _, _, _, _, groupID := groupedApp(t)
	other, err := app.Service.CreateGroup("Other", nil)
	if err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	app.Tree.SetCurrentNode(app.epicGroups.nodes[groupID])
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'R', tcell.ModNone)); event != nil {
		t.Fatal("rename group key was not consumed")
	}
	form := app.activeGroupForm
	if form == nil || form.Name.GetText() != "Research" {
		t.Fatal("rename form did not load the selected group")
	}
	form.Name.SetText(" other ")
	if err := form.save(); err == nil || form.Name.GetText() != " other " || app.activeGroupForm != form {
		t.Fatalf("duplicate rename error = %v, input = %q", err, form.Name.GetText())
	}
	form.Name.SetText("  Analysis  ")
	groupFormScreen(t, app)
	groupFormKey(app, form, tcell.KeyTab)
	groupFormKey(app, form, tcell.KeyEnter)
	listing, err := app.Service.UserGroups()
	if err != nil {
		t.Fatal(err)
	}
	for _, group := range listing.Groups {
		if group.ID == groupID && group.Name != "Analysis" {
			t.Fatalf("renamed group = %#v", group)
		}
		if group.ID == other.ID && group.Name != "Other" {
			t.Fatalf("other group changed = %#v", group)
		}
	}
	if app.activeGroupForm != nil || !strings.Contains(app.epicGroups.nodes[groupID].GetText(), "Analysis") {
		t.Fatal("renamed group was not refreshed")
	}

	help := app.ShowHelp()
	text := help.GetText(true)
	for _, wanted := range []string{"group.create", "group.rename", "create group", "rename group", "G create group", "R rename group"} {
		if !strings.Contains(text, wanted) {
			t.Fatalf("help does not contain %q:\n%s", wanted, text)
		}
	}
}

func TestGroupFormMouseSaveAndCancel(t *testing.T) {
	app, _ := newTestApp(t)
	screen := groupFormScreen(t, app)
	form := app.ShowCreateGroup()
	form.Name.SetText("Mouse group")
	drawGroupFormScreen(app, screen)
	if !clickGroupButton(app, form, 0) {
		t.Fatal("save click was not consumed")
	}
	listing, err := app.Service.UserGroups()
	if err != nil || len(listing.Groups) != 1 || listing.Groups[0].Name != "Mouse group" {
		t.Fatalf("groups after mouse save = %#v, error %v", listing.Groups, err)
	}

	form = app.ShowCreateGroup()
	form.Name.SetText("Discarded")
	drawGroupFormScreen(app, screen)
	if !clickGroupButton(app, form, 1) {
		t.Fatal("cancel click was not consumed")
	}
	listing, err = app.Service.UserGroups()
	if err != nil || len(listing.Groups) != 1 || app.activeGroupForm != nil {
		t.Fatalf("groups after mouse cancel = %#v, active form = %p, error %v", listing.Groups, app.activeGroupForm, err)
	}
}

func TestGroupRenameActionRequiresGroupSelection(t *testing.T) {
	app, task := newTestApp(t)
	app.selectNode(task.ID)
	if app.Actions.Available(ActionGroupRename) {
		t.Fatal("rename action is available for an entity")
	}
	group, err := app.Service.CreateGroup("Research", nil)
	if err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	app.Tree.SetCurrentNode(app.epicGroups.nodes[group.ID])
	if !app.Actions.Available(ActionGroupRename) {
		t.Fatal("rename action is unavailable for a group")
	}
	if _, ok := app.Tree.GetCurrentNode().GetReference().(state.GroupID); !ok {
		t.Fatal("test selection is not a group")
	}
}
