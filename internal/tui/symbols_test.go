package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestNerdFontAndPortableRendering(t *testing.T) {
	t.Setenv("LC_ALL", "en-US")
	t.Cleanup(func() {
		applyBorderStyle(false)
		_ = l10n.SetLocale(l10n.DefaultLocale)
	})
	for _, mode := range []string{"never", "always"} {
		t.Run(mode, func(t *testing.T) {
			app, _ := newTestApp(t)
			app.Config.Values["nerdfont"] = mode
			app.ApplyPreferences()
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(140, 40)
			app.Layout().SetRect(0, 0, 140, 40)
			app.Layout().Draw(screen)
			screen.Show()
			content := simulationText(screen, 140, 40)
			form := app.ShowCreate(domain.KindEpic, "")
			saveLabel := form.saveButton.GetLabel()
			form.cancel()
			if mode == "always" {
				for _, wanted := range []string{"╭", "╮", "╰", "╯"} {
					if !strings.Contains(content, wanted) {
						t.Errorf("Nerd Font screen does not contain %q:\n%s", wanted, content)
					}
				}
				for _, unwanted := range []string{kindIcons[domain.KindEpic], kindIcons[domain.KindTask], stateIcons[domain.StateReady]} {
					if strings.Contains(content, unwanted) {
						t.Errorf("fixed tree markers contain Nerd Font symbol %q", unwanted)
					}
				}
				if !strings.Contains(app.Actions.Hints(), iconForAction(ActionSettings)) || !strings.Contains(saveLabel, iconSave) {
					t.Fatalf("action icons are missing: hints = %q, save = %q", app.Actions.Hints(), saveLabel)
				}
			} else {
				for _, unwanted := range []string{kindIcons[domain.KindEpic], stateIcons[domain.StateReady], "╭", "╮", "╰", "╯"} {
					if strings.Contains(content, unwanted) {
						t.Errorf("portable screen contains %q:\n%s", unwanted, content)
					}
				}
				for _, wanted := range []string{"┌", "┐", "└", "┘", "EPI", "TSK"} {
					if !strings.Contains(content, wanted) {
						t.Errorf("portable screen does not contain %q", wanted)
					}
				}
				if strings.Contains(app.Actions.Hints(), iconForAction(ActionSettings)) || strings.Contains(saveLabel, iconSave) {
					t.Fatal("portable labels contain Nerd Font icons")
				}
			}
		})
	}
}

func TestNerdFontSettingAppliesAndRestoresImmediately(t *testing.T) {
	t.Setenv("LC_ALL", "en-US")
	t.Cleanup(func() { applyBorderStyle(false) })
	app, _ := newTestApp(t)
	app.Config.Values["nerdfont"] = "never"
	app.ApplyPreferences()
	settings := app.ShowSettings()
	settings.NerdFont.SetCurrentOption(2)
	if err := settings.ApplySession(); err != nil {
		t.Fatal(err)
	}
	if tview.Borders.TopLeft != '╭' || !strings.Contains(settings.saveButton.GetLabel(), iconSave) || !strings.Contains(app.Actions.Hints(), iconForAction(ActionSettings)) {
		t.Fatal("Nerd Font was not applied immediately")
	}
	settings.NerdFont.SetCurrentOption(1)
	if err := settings.ApplySession(); err != nil {
		t.Fatal(err)
	}
	if tview.Borders.TopLeft != tview.BoxDrawingsLightDownAndRight || strings.Contains(settings.saveButton.GetLabel(), iconSave) {
		t.Fatal("portable rendering was not restored")
	}
}

func TestCentralSymbolWidths(t *testing.T) {
	for _, symbols := range []map[domain.Kind]string{kindIcons} {
		for _, symbol := range symbols {
			if width := tview.TaggedStringWidth(symbol); width <= 0 || width > 2 {
				t.Errorf("symbol %q width = %d", symbol, width)
			}
		}
	}
	for _, symbol := range actionIcons {
		if width := tview.TaggedStringWidth(symbol); width <= 0 || width > 2 {
			t.Errorf("symbol %q width = %d", symbol, width)
		}
	}
	for _, symbol := range stateIcons {
		if width := tview.TaggedStringWidth(symbol); width <= 0 || width > 2 {
			t.Errorf("symbol %q width = %d", symbol, width)
		}
	}
}
