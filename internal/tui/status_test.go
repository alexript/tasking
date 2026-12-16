package tui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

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
