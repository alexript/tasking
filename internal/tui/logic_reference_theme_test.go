package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
)

func TestLogicReferenceUsesRussianLocaleAndActiveTheme(t *testing.T) {
	app, _ := newTestApp(t)
	t.Cleanup(func() { _ = l10n.SetLocale("en-US") })
	app.Config.Values["theme"] = "light"
	app.ApplyPreferences()
	if err := l10n.SetLocale("ru-RU"); err != nil {
		t.Fatal(err)
	}
	screen := app.ShowLogicReference()
	if got := screen.List.GetBorderColor(); got != app.ColorTheme.Styles.BorderColor {
		t.Fatalf("reference border = %v, want active theme %v", got, app.ColorTheme.Styles.BorderColor)
	}
	if got := screen.Details.GetBackgroundColor(); got != app.ColorTheme.Styles.PrimitiveBackgroundColor {
		t.Fatalf("details background = %v, want active theme %v", got, app.ColorTheme.Styles.PrimitiveBackgroundColor)
	}
	if title := screen.List.GetTitle(); !strings.Contains(title, "Справочник доменной логики") {
		t.Fatalf("Russian reference title = %q", title)
	}
	screen.Input.SetText("readinessRule")
	details := screen.Details.GetText(false)
	for _, wanted := range []string{"Режим: replace", "Допустимые результаты:", "Активное определение:"} {
		if !strings.Contains(details, wanted) {
			t.Fatalf("Russian hook details do not contain %q:\n%s", wanted, details)
		}
	}
	simulation := newDrawnSimulation(t, app, 80, 24)
	if content := simulationText(simulation, 80, 24); !strings.Contains(content, "доменной логи") {
		t.Fatalf("Russian reference is not rendered:\n%s", content)
	}
}
