package tui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestQuitBindingActsOutsideTreeFocus(t *testing.T) {
	app, _ := newTestApp(t)
	ready := app.ShowReady()
	if focus := app.Application.GetFocus(); focus != ready.Table {
		t.Fatalf("ready focus = %T", focus)
	}
	if !app.quitBindingActive() {
		t.Fatal("quit binding is inactive on the ready screen")
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone)); event != nil {
		t.Fatal("q was not consumed outside the tree focus")
	}
	app.Application.SetFocus(app.Tree)
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone)); event != nil {
		t.Fatal("q was not consumed on the tree focus")
	}
}

func TestQuitBindingTypesInsideTextInputs(t *testing.T) {
	app, _ := newTestApp(t)
	screen := app.ShowSearch()
	if focus := app.Application.GetFocus(); focus != screen.Query {
		t.Fatalf("search focus = %T", focus)
	}
	if !acceptsRuneInput(screen.Query) {
		t.Fatal("search query does not accept rune input")
	}
	if app.quitBindingActive() {
		t.Fatal("quit binding is active while the search input owns focus")
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone)); event == nil {
		t.Fatal("q was consumed by the quit binding inside the search input")
	}
	app.activeSearch.Close()

	app.handleKey(tcell.NewEventKey(tcell.KeyInsert, 0, tcell.ModNone))
	if app.activeForm == nil {
		t.Fatal("entity form did not open")
	}
	if focus := app.Application.GetFocus(); !acceptsRuneInput(focus) {
		t.Fatalf("form focus = %T does not accept rune input", focus)
	}
	if app.quitBindingActive() {
		t.Fatal("quit binding is active while the entity form owns focus")
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone)); event == nil {
		t.Fatal("q was consumed by the quit binding inside the entity form")
	}
	app.activeForm.close()
}

func TestOtherBindingsStayOutsideTreeFocus(t *testing.T) {
	app, _ := newTestApp(t)
	app.ShowReady()
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'u', tcell.ModNone)); event == nil {
		t.Fatal("navigation action was consumed outside the tree focus")
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 's', tcell.ModNone)); event == nil {
		t.Fatal("settings action was consumed outside the tree focus")
	}
	if app.activeSettings != nil {
		app.activeSettings.Close()
		t.Fatal("settings opened outside the tree focus")
	}
}
