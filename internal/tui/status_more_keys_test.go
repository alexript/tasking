package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
)

func TestStatusOverflowSuffixMatchesRealHelpKeyBehavior(t *testing.T) {
	app, _ := newTestApp(t)
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()

	drawStatus := func(width int) string {
		simulation.Clear()
		simulation.SetSize(width, 1)
		app.Status.SetRect(0, 0, width, 1)
		app.Status.Draw(simulation)
		simulation.Show()
		row := ""
		for x := 0; x < width; x++ {
			ch, _, _, _ := simulation.GetContent(x, 0)
			if ch != 0 {
				row += string(ch)
			}
		}
		return row
	}

	// Settings: hints fit normal width or overflow without `?`; pressing `?` must not open help.
	app.ShowSettings()
	if app.frontPage() != "settings" {
		t.Fatalf("frontPage = %q, want settings", app.frontPage())
	}
	app.Status.SetHints(app.hints())
	row := drawStatus(40)
	if strings.Contains(row, "?") {
		t.Fatalf("settings overflow status advertises ?: %q", row)
	}
	routeRune(app, '?')
	if app.frontPage() != "settings" {
		t.Fatalf("? on settings opened help despite non-help footer: %s", app.frontPage())
	}

	// Main: overflow status includes the localized more_keys suffix with ?, and ? opens Help.
	app2, _ := newTestApp(t)
	simulation2 := tcell.NewSimulationScreen("UTF-8")
	if err := simulation2.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation2.Fini()
	app2.Status.SetHints(app2.hints())
	simulation2.Clear()
	simulation2.SetSize(60, 1)
	app2.Status.SetRect(0, 0, 60, 1)
	app2.Status.Draw(simulation2)
	simulation2.Show()
	mainRow := ""
	for x := 0; x < 60; x++ {
		ch, _, _, _ := simulation2.GetContent(x, 0)
		if ch != 0 {
			mainRow += string(ch)
		}
	}
	if !strings.Contains(mainRow, "?") || !strings.Contains(mainRow, strings.TrimSpace(l10n.Tr("tui.more_keys"))) {
		t.Fatalf("main overflow status lost ? more-keys suffix: %q", mainRow)
	}
	routeRune(app2, '?')
	if app2.frontPage() != "help" {
		t.Fatalf("? on main did not open help: %s", app2.frontPage())
	}
	routeRune(app2, '?')
	if app2.frontPage() != "main" {
		t.Fatalf("? on help did not close help back to main: %s", app2.frontPage())
	}
}

func TestFitHintsModeSuffix(t *testing.T) {
	long := strings.Repeat("a ", 50)
	withHelp := fitHintsMode(long, 40, true)
	if !strings.Contains(withHelp, "?") {
		t.Fatalf("help overflow missing ?: %q", withHelp)
	}
	plain := fitHintsMode(long, 40, false)
	if strings.Contains(plain, "?") || !strings.HasSuffix(plain, "… ") {
		t.Fatalf("non-help overflow suffix = %q, want plain ellipsis", plain)
	}
	if got := fitHintsMode("short", 40, false); got != "short" {
		t.Fatalf("non-overflow text changed: %q", got)
	}
}
