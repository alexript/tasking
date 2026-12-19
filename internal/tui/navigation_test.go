package tui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestActionsWorkOutsideTreeFocusOnMainPage(t *testing.T) {
	app, _ := newTestApp(t)
	// A mouse click or focus elsewhere must not disable the global actions:
	// the main page owns them regardless of which of its panels has focus.
	app.Application.SetFocus(app.Details)
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone)); event != nil {
		t.Fatal("ready action was not consumed while the details panel had focus")
	}
	if app.activeReady == nil {
		t.Fatal("ready screen did not open")
	}
	app.activeReady.Close()
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone)); event != nil {
		t.Fatal("quit action was not consumed while the details panel had focus")
	}
}

func TestActionsAreScopedToTheMainPage(t *testing.T) {
	app, _ := newTestApp(t)
	app.ShowSearch()
	if page, _ := app.Pages.GetFrontPage(); page != "search" {
		t.Fatalf("front page = %q", page)
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone)); event == nil {
		t.Fatal("q was consumed by the quit binding outside the main page")
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone)); event == nil {
		t.Fatal("ready action was consumed outside the main page")
	}
	app.activeSearch.Close()

	app.handleKey(tcell.NewEventKey(tcell.KeyInsert, 0, tcell.ModNone))
	if app.activeForm == nil {
		t.Fatal("entity form did not open")
	}
	if focus := app.Application.GetFocus(); !acceptsRuneInput(focus) {
		t.Fatalf("form focus = %T does not accept rune input", focus)
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone)); event == nil {
		t.Fatal("q was consumed by the quit binding inside the entity form")
	}
	app.activeForm.close()
}

func TestOtherBindingsStayOutsideMainPage(t *testing.T) {
	app, _ := newTestApp(t)
	app.ShowReady()
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'u', tcell.ModNone)); event == nil {
		t.Fatal("navigation action was consumed outside the main page")
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 's', tcell.ModNone)); event == nil {
		t.Fatal("settings action was consumed outside the main page")
	}
	if app.activeSettings != nil {
		app.activeSettings.Close()
		t.Fatal("settings opened outside the main page")
	}
}

func TestConfirmDeleteClosesOnEscapeWithoutDeleting(t *testing.T) {
	app, task := newTestApp(t)
	app.Select(task.ID)
	if modal := app.ConfirmDelete(task.ID); modal == nil {
		t.Fatal("confirm-delete modal did not open")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "confirm-delete" {
		t.Fatalf("front page = %q", page)
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)); event == nil {
		t.Fatal("escape was consumed at the application level")
	}
	modal := app.Pages.GetPage("confirm-delete")
	if modal != nil {
		modal.InputHandler()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), func(p tview.Primitive) {
			app.Application.SetFocus(p)
		})
	}
	if page, _ := app.Pages.GetFrontPage(); page != "main" {
		t.Fatalf("front page after escape = %q", page)
	}
	if _, err := app.Service.Get(task.ID); err != nil {
		t.Fatalf("escape deleted the entity: %v", err)
	}
}
