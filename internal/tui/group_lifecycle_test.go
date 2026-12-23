package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/state"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func clickModalText(app *App, modal *tview.Modal, screen tcell.SimulationScreen, text string) bool {
	for y := 0; y < 24; y++ {
		row := ""
		for x := 0; x < 100; x++ {
			char, _, _, _ := screen.GetContent(x, y)
			row += string(char)
		}
		if index := strings.Index(row, text); index >= 0 {
			x := len([]rune(row[:index])) + len([]rune(text))/2
			consumed, _ := modal.MouseHandler()(tview.MouseLeftClick, tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone), func(p tview.Primitive) {
				app.Application.SetFocus(p)
			})
			return consumed
		}
	}
	return false
}

func TestGroupDeleteConfirmationMovesEpicsToUngrouped(t *testing.T) {
	app, epic, _, _, second, groupID := groupedApp(t)
	screen := groupFormScreen(t, app)
	app.Tree.SetCurrentNode(app.epicGroups.nodes[groupID])
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone)); event != nil {
		t.Fatal("group Delete was not consumed")
	}
	modal := app.Pages.GetPage("group-delete").(*tview.Modal)
	content := drawGroupFormScreen(app, screen)
	plain := strings.Join(strings.Fields(content), " ")
	for _, wanted := range []string{"Delete group Research? 1", "assigned epic(s)", "Ungrouped"} {
		if !strings.Contains(plain, wanted) {
			t.Fatalf("confirmation does not contain %q:\n%s", wanted, plain)
		}
	}
	if !clickModalText(app, modal, screen, "Cancel") {
		t.Fatal("cancel click was not consumed")
	}
	listing, err := app.Service.UserGroups()
	if err != nil || listing.Groups[0].DeletedAt != nil {
		t.Fatalf("cancel deleted the group: %#v, %v", listing.Groups, err)
	}

	app.Tree.SetCurrentNode(app.epicGroups.nodes[groupID])
	app.ConfirmDeleteGroup(groupID)
	modal = app.Pages.GetPage("group-delete").(*tview.Modal)
	modal.SetFocus(0)
	modal.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(p tview.Primitive) {
		app.Application.SetFocus(p)
	})
	listing, err = app.Service.UserGroups()
	if err != nil || listing.Groups[0].DeletedAt == nil {
		t.Fatalf("confirmed group delete failed: %#v, %v", listing.Groups, err)
	}
	if _, ok := app.epicGroups.groupOf(epic.ID); ok {
		t.Fatal("deleted group still contains the epic")
	}
	if len(app.epicGroups.ungrouped) != 2 || app.epicGroups.ungrouped[0] != epic.ID || app.epicGroups.ungrouped[1] != second.ID {
		t.Fatalf("ungrouped epics = %v", app.epicGroups.ungrouped)
	}
	if app.Tree.GetCurrentNode() != app.nodes[epic.ID] {
		t.Fatal("moved epic was not selected in the ungrouped section")
	}
	content = drawGroupFormScreen(app, screen)
	if !strings.Contains(content, "Ungrouped") || !strings.Contains(content, "Epic title") {
		t.Fatalf("moved epic is not visible:\n%s", content)
	}
}

func TestGroupDeleteErrorKeepsConfirmation(t *testing.T) {
	app, _, _, _, _, groupID := groupedApp(t)
	app.ConfirmDeleteGroup(groupID)
	path := filepath.Join(state.NewGroupStore().GroupsDirectory(), "groups", string(groupID)+".json")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	app.finishDeleteGroup(groupID, true)
	if !app.Pages.HasPage("group-delete") || !strings.Contains(app.Status.GetText(true), "unknown") {
		t.Fatalf("delete error lost confirmation context: %q", app.Status.GetText(true))
	}
}

func TestDeletedGroupsKeyboardAndMouseRestore(t *testing.T) {
	app, _, _, _, _, groupID := groupedApp(t)
	if err := app.Service.DeleteGroup(groupID); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	screen := groupFormScreen(t, app)
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'T', tcell.ModNone)); event != nil {
		t.Fatal("deleted groups key was not consumed")
	}
	view := app.activeGroupTrash
	if view == nil || len(view.ids) != 1 || view.ids[0] != groupID {
		t.Fatal("deleted group is missing from the list")
	}
	if content := drawGroupFormScreen(app, screen); !strings.Contains(content, "Deleted groups") || !strings.Contains(content, "Research") {
		t.Fatalf("deleted groups screen:\n%s", content)
	}
	view.Layout.GetInputCapture()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	listing, err := app.Service.UserGroups()
	if err != nil || listing.Groups[0].DeletedAt == nil {
		t.Fatal("escape restored the deleted group")
	}

	view = app.ShowDeletedGroups()
	view.Layout.GetInputCapture()(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone))
	if len(view.ids) != 0 || app.epicGroups.nodes[groupID] == nil {
		t.Fatal("keyboard restore did not return the group")
	}
	view.Close()

	if err := app.Service.DeleteGroup(groupID); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	view = app.ShowDeletedGroups()
	drawGroupFormScreen(app, screen)
	x, y, _, _ := view.List.GetInnerRect()
	consumed, _ := view.List.MouseHandler()(tview.MouseLeftClick, tcell.NewEventMouse(x+1, y, tcell.Button1, tcell.ModNone), func(p tview.Primitive) {
		app.Application.SetFocus(p)
	})
	if !consumed || len(view.ids) != 0 || app.epicGroups.nodes[groupID] == nil {
		t.Fatal("mouse restore did not return the group")
	}
}

func TestGroupDeleteHelpAndEntityDeleteRemainDistinct(t *testing.T) {
	app, task := newTestApp(t)
	group, err := app.Service.CreateGroup("Research", nil)
	if err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	app.Tree.SetCurrentNode(app.epicGroups.nodes[group.ID])
	help := app.ShowHelp()
	text := help.GetText(true)
	for _, wanted := range []string{"group.trash", "T deleted groups", "entity.delete"} {
		if !strings.Contains(text, wanted) {
			t.Fatalf("help does not contain %q:\n%s", wanted, text)
		}
	}
	help.GetInputCapture()(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	app.selectNode(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone))
	if !app.Pages.HasPage("confirm-delete") || app.Pages.HasPage("group-delete") {
		t.Fatal("entity Delete opened the wrong confirmation")
	}
}
