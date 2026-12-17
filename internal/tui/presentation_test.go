package tui

import (
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestThemesNerdFontHelpAndKeyOverrides(t *testing.T) {
	app, task := newTestApp(t)
	app.Config.Values["theme"] = "dark"
	app.Config.Values["nerdfont"] = "always"
	app.ApplyPreferences()
	if tview.Styles.PrimitiveBackgroundColor != tcell.ColorBlack {
		t.Fatalf("theme background = %v", tview.Styles.PrimitiveBackgroundColor)
	}
	if symbol := app.symbol(domain.KindEpic); symbol != "󰙅" {
		t.Fatalf("Nerd Font symbol = %q", symbol)
	}
	help := app.ShowHelp()
	if !strings.Contains(help.GetText(true), "navigation.parent") || !strings.Contains(help.GetText(true), "Current bindings") {
		t.Fatalf("help = %q", help.GetText(true))
	}
	app.Pages.RemovePage("help")

	settings := app.ShowSettings()
	settings.Scope.SetCurrentOption(0)
	selectSettingsTheme(t, settings, "light")
	settings.NerdFont.SetCurrentOption(1)
	settings.Keys.SetText("navigation.parent: [p]\n", true)
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	settings.Close()
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'p', tcell.ModNone))
	if app.Service.Tree(app.selected)[0].Entity.Kind != domain.KindStory {
		t.Fatalf("custom parent binding selected %s", app.selected)
	}
	if tview.Styles.PrimitiveBackgroundColor != tcell.ColorWhite {
		t.Fatal("saved theme was not applied")
	}
	if app.nerdFontEnabled() {
		t.Fatal("nerdfont never was not applied")
	}
	settings.Close()
	app.ApplyPreferences()
}

func TestConfiguredKeyConflictIsRejected(t *testing.T) {
	app, _ := newTestApp(t)
	app.Config.Values["keys"] = map[string]any{
		"navigation.parent": "p", "navigation.child": "p",
	}
	if err := app.applyConfiguredKeys(); err == nil {
		t.Fatal("duplicate configured key accepted")
	}
}

func TestSessionSaveIsDebounced(t *testing.T) {
	app, task := newTestApp(t)
	var calls atomic.Int32
	app.saveSessionState = func(string, state.Session) error {
		calls.Add(1)
		return nil
	}
	for range 20 {
		app.Select(task.ID)
	}
	app.flushSession()
	if got := calls.Load(); got != 1 {
		t.Fatalf("session writes = %d, want 1", got)
	}
}

func TestPanelResizePersistsSession(t *testing.T) {
	app, _ := newTestApp(t)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, ']', tcell.ModNone))
	if app.Session.TreeProportion != 2 {
		t.Fatalf("tree proportion = %d", app.Session.TreeProportion)
	}
	app.flushSession()
	loaded, err := state.Load(app.Service.Root())
	if err != nil || loaded.TreeProportion != 2 {
		t.Fatalf("saved session = %#v, error = %v", loaded, err)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, '[', tcell.ModNone))
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, '[', tcell.ModNone))
	if app.Session.TreeProportion != 1 {
		t.Fatalf("minimum tree proportion = %d", app.Session.TreeProportion)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, ']', tcell.ModNone))
	app.flushSession()
	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	if reopened.Session.TreeProportion != 2 {
		t.Fatalf("restored tree proportion = %d", reopened.Session.TreeProportion)
	}
}

func TestSessionRestoresWithoutChangingProjectMarkdown(t *testing.T) {
	app, task := newTestApp(t)
	app.Select(task.ID)
	app.Session.TreeProportion = 3
	app.Session.DetailProportion = 4
	if err := state.Save(app.Service.Root(), app.Session); err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(app.Service.Root(), task.ID)
	before, _ := os.ReadFile(path)
	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	if reopened.selected != task.ID || reopened.Session.TreeProportion != 3 || reopened.Session.DetailProportion != 4 {
		t.Fatalf("restored session = %#v, selected = %s", reopened.Session, reopened.selected)
	}
	if !reopened.isExpanded(task.ID) {
		t.Fatal("expanded branch was not restored")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("session persistence changed project Markdown")
	}
}
