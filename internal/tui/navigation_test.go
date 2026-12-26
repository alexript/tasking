package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/l10n"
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

func TestConfirmDeleteButtonsAreSeparatedAndSafeToClick(t *testing.T) {
	app, task := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(120, 40)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	defer func() {
		app.Application.Stop()
		select {
		case <-runDone:
		case <-time.After(3 * time.Second):
		}
		screen.Fini()
	}()
	// within polls check until it succeeds. The check runs inside the UI
	// event loop: tview primitives such as Pages are not safe to read from
	// the test goroutine while the loop handles input.
	within := func(check func() bool, message string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			result := make(chan bool, 1)
			app.Application.QueueUpdateDraw(func() { result <- check() })
			if <-result {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal(message)
	}
	openModal := func() {
		t.Helper()
		app.Application.QueueUpdateDraw(func() { app.ConfirmDelete(task.ID) })
		within(func() bool {
			page, _ := app.Pages.GetFrontPage()
			return page == "confirm-delete"
		}, "confirm-delete modal did not open")
	}
	// Locate the rendered Delete and Cancel labels and verify a visible gap.
	buttonRow := func() (string, int) {
		content := simulationText(screen, 120, 40)
		for y, line := range strings.Split(content, "\n") {
			if strings.Contains(line, l10n.Tr("tui.delete")) && strings.Contains(line, l10n.Tr("tui.cancel")) {
				return line, y
			}
		}
		return "", -1
	}
	click := func(x, y int) {
		screen.InjectMouse(x, y, tcell.Button1, tcell.ModNone)
		screen.InjectMouse(x, y, tcell.ButtonNone, tcell.ModNone)
	}
	deleted := func() bool {
		entity, err := app.Service.Get(task.ID)
		return err == nil && entity.DeletedAt != nil
	}

	openModal()
	row, y := buttonRow()
	if y < 0 {
		t.Fatalf("delete/cancel buttons are not visible on one row:\n%s", simulationText(screen, 120, 40))
	}
	deleteLabel := l10n.Tr("tui.delete")
	cancelLabel := l10n.Tr("tui.cancel")
	deleteX := strings.Index(row, deleteLabel)
	cancelX := strings.Index(row, cancelLabel)
	if gap := cancelX - (deleteX + len(deleteLabel)); gap < 4 {
		t.Fatalf("buttons are not separated: gap = %d cells, row = %q", gap, row)
	}

	// Clicking Cancel must close the modal without deleting.
	click(cancelX+len(cancelLabel)/2, y)
	within(func() bool {
		page, _ := app.Pages.GetFrontPage()
		return page == "main"
	}, "clicking Cancel did not close the modal")
	if deleted() {
		t.Fatal("clicking Cancel deleted the entity")
	}

	// Enter with the default focus (Cancel) must not delete either.
	openModal()
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	within(func() bool {
		page, _ := app.Pages.GetFrontPage()
		return page == "main"
	}, "Enter did not close the modal")
	if deleted() {
		t.Fatal("Enter with default Cancel focus deleted the entity")
	}

	// Clicking Delete confirms the deletion.
	openModal()
	row, y = buttonRow()
	if y < 0 {
		t.Fatal("buttons disappeared before the Delete click")
	}
	deleteX = strings.Index(row, deleteLabel)
	click(deleteX+len(deleteLabel)/2, y)
	within(deleted, "clicking Delete did not delete the entity")
}
