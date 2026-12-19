package tui

import (
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestHotkeysSurviveMouseFocusRealEventLoop(t *testing.T) {
	app, _ := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(120, 40)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	defer func() {
		app.Application.Stop()
		if err := <-runDone; err != nil {
			t.Fatal(err)
		}
	}()
	barrier := func() {
		app.Application.QueueUpdateDraw(func() {})
	}
	within := func(deadline time.Duration, check func() bool, message string) {
		t.Helper()
		timeout := time.Now().Add(deadline)
		for time.Now().Before(timeout) {
			if check() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal(message)
	}
	focused := func() tview.Primitive {
		var focus tview.Primitive
		app.Application.QueueUpdateDraw(func() { focus = app.Application.GetFocus() })
		return focus
	}
	readyOpen := func() bool {
		var open bool
		app.Application.QueueUpdateDraw(func() { open = app.activeReady != nil })
		return open
	}

	barrier()
	within(5*time.Second, func() bool { return focused() == app.Tree }, "focus did not reach the tree at startup")

	// Hotkeys must work right after startup with the tree focused.
	screen.InjectKey(tcell.KeyRune, 'r', tcell.ModNone)
	within(5*time.Second, readyOpen, "hotkey r did not open the ready screen at startup")

	// Return to the main page and click inside the details panel.
	app.Application.QueueUpdateDraw(func() {
		app.activeReady.Close()
	})
	within(5*time.Second, func() bool { return focused() == app.Tree }, "focus did not return to the tree after closing ready")
	screen.InjectMouse(60, 5, tcell.Button1, tcell.ModNone)
	screen.InjectMouse(60, 5, 0, tcell.ModNone)
	barrier()
	within(5*time.Second, func() bool {
		focus := focused()
		return focus != nil && focus != app.Tree
	}, "the mouse click did not move the focus away from the tree")

	// Hotkeys must still work after the click moved the focus.
	screen.InjectKey(tcell.KeyRune, 'r', tcell.ModNone)
	within(5*time.Second, readyOpen, "hotkeys stopped reacting after a mouse click moved the focus")
	app.Application.QueueUpdateDraw(func() {
		app.activeReady.Close()
	})
}
