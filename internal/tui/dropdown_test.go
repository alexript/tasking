package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestDropDownViewIndicatorAndBehavior(t *testing.T) {
	app, _ := newTestApp(t)
	app.Config.Values["nerdfont"] = "never"
	app.ApplyPreferences()
	dropDown := tview.NewDropDown().SetLabel("Kind:").SetOptions([]string{"A very long current value with END-MARKER", "second"}, nil)
	dropDown.SetCurrentOption(0)
	item := app.formItem(dropDown)
	if _, ok := item.(*dropDownView); !ok {
		t.Fatalf("drop-down decorator = %T", item)
	}
	if _, ok := app.formItem(tview.NewInputField()).(*dropDownView); ok {
		t.Fatal("input field received a drop-down decorator")
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(30, 4)
	item.SetRect(0, 0, 30, 1)
	item.Draw(screen)
	char, _, style, _ := screen.GetContent(29, 0)
	if char != '▼' {
		t.Fatalf("drop-down indicator = %q", char)
	}
	foreground, _, _ := style.Decompose()
	if foreground != app.ColorTheme.Muted {
		t.Fatalf("indicator color = %v, want %v", foreground, app.ColorTheme.Muted)
	}
	app.Application.SetFocus(dropDown)
	item.Draw(screen)
	_, _, style, _ = screen.GetContent(29, 0)
	foreground, _, _ = style.Decompose()
	if foreground != app.ColorTheme.Highlight {
		t.Fatalf("focused indicator color = %v, want %v", foreground, app.ColorTheme.Highlight)
	}

	handler := item.InputHandler()
	setFocus := func(primitive tview.Primitive) { app.Application.SetFocus(primitive) }
	handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
	item.Draw(screen)
	if content := simulationText(screen, 30, 4); !strings.Contains(content, "> A very long") {
		t.Fatalf("initial option is not marked:\n%s", content)
	}
	handler(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), setFocus)
	screen.Clear()
	item.Draw(screen)
	if content := simulationText(screen, 30, 4); !strings.Contains(content, "> second") {
		t.Fatalf("highlighted option is not marked:\n%s", content)
	}
	handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
	if index, value := dropDown.GetCurrentOption(); index != 1 || value != "second" {
		t.Fatalf("keyboard selection = %d %q", index, value)
	}
	app.Config.Values["nerdfont"] = "always"
	app.ApplyPreferences()
	item.Draw(screen)
	char, _, _, _ = screen.GetContent(29, 0)
	if char != dropDownNerdFontIcon {
		t.Fatalf("Nerd Font indicator = %q", char)
	}
}

func TestDropDownIndicatorsOnAllScreens(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		app, _ := newTestApp(t)
		app.Config.Values["nerdfont"] = "never"
		app.ApplyPreferences()
		screen := tcell.NewSimulationScreen("UTF-8")
		if err := screen.Init(); err != nil {
			t.Fatal(err)
		}
		screen.SetSize(size.width, size.height)
		app.Layout().SetRect(0, 0, size.width, size.height)
		form := app.ShowCreate(domain.KindEpic, "")
		app.Layout().Draw(screen)
		if content := simulationText(screen, size.width, size.height); !strings.Contains(content, "▼") {
			t.Fatalf("entity form has no drop-down indicator:\n%s", content)
		}
		form.cancel()
		settings := app.ShowSettings()
		screen.Clear()
		app.Layout().Draw(screen)
		if content := simulationText(screen, size.width, size.height); strings.Count(content, "▼") < 4 {
			t.Fatalf("settings do not show drop-down indicators:\n%s", content)
		}
		settings.Close()
		search := app.ShowSearch()
		screen.Clear()
		app.Layout().Draw(screen)
		minimum := 4
		if size.width == 80 {
			minimum = 2
		}
		if content := simulationText(screen, size.width, size.height); strings.Count(content, "▼") < minimum {
			t.Fatalf("search does not show drop-down indicators:\n%s", content)
		}
		for _, dropDown := range []*tview.DropDown{search.group, search.sort} {
			app.Application.SetFocus(dropDown)
			screen.Clear()
			app.Layout().Draw(screen)
			if content := simulationText(screen, size.width, size.height); !strings.Contains(content, "▼") {
				t.Fatalf("focused search drop-down has no indicator:\n%s", content)
			}
		}
		search.Close()
		screen.Fini()
	}
}

func TestDropDownSelectionMarkerRealEventLoop(t *testing.T) {
	app, task := newTestApp(t)
	app.Config.Values["nerdfont"] = "never"
	app.ApplyPreferences()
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
		case err := <-runDone:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("application did not stop")
		}
		screen.Fini()
	}()

	var form *EntityForm
	app.Application.QueueUpdateDraw(func() {
		form = app.ShowCreate(domain.KindSubtask, task.ID)
		app.Application.SetFocus(form.kind)
	})
	waitForMarker := func(wanted string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			content := uiValue(app, func() string { return simulationText(screen, 120, 40) })
			if strings.Contains(content, wanted) {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		content := uiValue(app, func() string { return simulationText(screen, 120, 40) })
		t.Fatalf("screen does not contain %q:\n%s", wanted, content)
	}

	screen.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
	waitForMarker("> bug")
	screen.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
	waitForMarker("> epic")
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	type currentOption struct {
		index int
		value string
	}
	current := func() currentOption {
		return uiValue(app, func() currentOption {
			index, value := form.kind.GetCurrentOption()
			return currentOption{index: index, value: value}
		})
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		option := current()
		if option.index == 0 && option.value == "epic" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	option := current()
	t.Fatalf("confirmed option = %d %q, want epic", option.index, option.value)
}
