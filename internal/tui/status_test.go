package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/gdamore/tcell/v2"
)

func TestStatusMessagesRestoreHintsOnNextKey(t *testing.T) {
	app, _ := newTestApp(t)
	for _, showMessage := range []func(){
		func() { app.setError(errors.New("failed")) },
		func() { app.Status.SetText("Settings saved") },
		func() { app.Status.SetText("External change reloaded; unsaved form preserved") },
	} {
		showMessage()
		if app.Status.hints {
			t.Fatal("status message did not replace hints")
		}
		app.handleKey(tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone))
		if !app.Status.hints || !strings.Contains(app.Status.text, "q quit") {
			t.Fatalf("restored status = %#v", app.Status)
		}
	}
}

func TestStatusHintsProviderFollowsFrontPage(t *testing.T) {
	app, _ := newTestApp(t)
	form := app.ShowCreate(domain.KindEpic, "")
	newDrawnSimulation(t, app, 120, 40)
	if hints := app.Status.GetText(true); strings.Contains(hints, "parent") || strings.Contains(hints, "quit") {
		t.Fatalf("form shows main-page hints: %q", hints)
	}
	form.close()
	newDrawnSimulation(t, app, 120, 40)
	if hints := app.Status.GetText(true); !strings.Contains(hints, "quit") {
		t.Fatalf("main page lost its hints: %q", hints)
	}
}

func TestStatusHintsShowHelpIndicatorWhenClipped(t *testing.T) {
	app, _ := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(40, 1)

	app.Status.SetRect(0, 0, 40, 1)
	app.Status.Draw(screen)
	content := simulationText(screen, 40, 1)
	if !strings.Contains(content, "? all keys") {
		t.Fatalf("clipped hints do not point to help:\n%s", content)
	}

	help := app.ShowHelp().GetText(true)
	for _, wanted := range []string{"q quit", "u parent", "? help"} {
		if !strings.Contains(help, wanted) {
			t.Fatalf("full help does not contain %q:\n%s", wanted, help)
		}
	}
}
