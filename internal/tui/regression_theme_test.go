package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
)

// regressionL10nKeys lists every locale key resolved by the regression
// browser, plan viewer, run screen, and plan form.
var regressionL10nKeys = []string{
	"action.regressions",
	"tui.regressions", "tui.regression_plan_hint", "tui.regression_plan_hint_deleted", "tui.no_regression_plans",
	"tui.regression_unavailable_kind",
	"tui.regression_cases", "tui.regression_outcome", "tui.regression_updated",
	"tui.regression_not_run", "tui.regression_status_pass", "tui.regression_status_fail",
	"tui.regression_status_blocked", "tui.regression_status_skipped",
	"tui.regression_plan", "tui.regression_plan_create", "tui.regression_plan_edit",
	"tui.regression_plan_saved", "tui.regression_plan_unsaved_confirm",
	"tui.regression_plan_viewer_hint", "tui.regression_plan_deleted",
	"tui.regression_plan_deleted_viewer_hint", "tui.regression_plan_deleted_banner",
	"tui.regression_plan_deleted_reject", "tui.regression_plan_deleted_run_hint",
	"tui.regression_plan_delete_confirm", "tui.regression_plan_delete_done",
	"tui.regression_plan_restored", "tui.regression_preconditions",
	"tui.regression_steps", "tui.regression_expected", "tui.regression_disabled",
	"tui.regression_case_untitled", "tui.regression_enabled", "tui.regression_case_list_hint",
	"tui.regression_case_edit", "tui.regression_case_form_hint", "tui.regression_case_enabled",
	"tui.regression_case_title_required", "tui.regression_case_expected_required",
	"tui.regression_case_steps_required", "action.regression_case_edit", "mode.regression-case-form",
	"error.priority_nonnegative",
	"tui.regression_run_no_cases", "tui.regression_run_cases",
	"tui.regression_run_case_detail", "tui.regression_run_note",
	"tui.regression_run_hint", "tui.regression_run_disabled_case",
	"tui.regression_run_case", "tui.regression_run_overall",
	"tui.regression_run_unsaved_confirm", "tui.close_without_saving",
	"tui.title", "tui.description", "tui.save", "tui.cancel", "tui.delete",
	"tui.priority", "tui.id", "tui.preview", "tui.resource_preview",
	"error.title_required",
}

func TestRegressionStatusColorsFollowTheme(t *testing.T) {
	for _, name := range []string{"dark", "light"} {
		t.Run(name, func(t *testing.T) {
			app, _ := newTestApp(t)
			app.Config.Values["theme"] = name
			app.ApplyPreferences()
			colors := app.ColorTheme
			cases := []struct {
				status  domain.RegressionRunStatus
				enabled bool
				want    tcell.Color
			}{
				{domain.RunStatusPass, false, colors.Muted},
				{domain.RunStatusFail, false, colors.Muted},
				{domain.RunStatusPass, true, colors.Accent},
				{domain.RunStatusFail, true, colors.Error},
				{domain.RunStatusBlocked, true, colors.Highlight},
				{domain.RunStatusSkipped, true, colors.Muted},
				{domain.RunStatusNotRun, true, colors.Muted},
			}
			for _, item := range cases {
				if got := app.regressionStatusColor(item.status, item.enabled); got != item.want {
					t.Errorf("color(%s, enabled=%v) = %v, want %v", item.status, item.enabled, got, item.want)
				}
			}
		})
	}
}

func TestRegressionViewerDeletedBannerUsesThemeError(t *testing.T) {
	app, _ := newTestApp(t)
	now := time.Now().UTC()
	deleted := &domain.RegressionPlan{Title: "Login regression", DeletedAt: &now}
	text := app.regressionViewerText(deleted, 80)
	if !strings.Contains(text, semanticText(l10n.Tr("tui.regression_plan_deleted_banner"), app.ColorTheme.Error)) {
		t.Fatalf("deleted banner does not use the semantic error color:\n%s", text)
	}
}

func TestRegressionScreensResolveAllLocaleKeys(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	for _, locale := range []string{l10n.DefaultLocale, "ru-RU"} {
		t.Run(locale, func(t *testing.T) {
			if err := l10n.SetLocale(locale); err != nil {
				t.Fatal(err)
			}
			for _, key := range regressionL10nKeys {
				got := l10n.Tr(key)
				if got == key || strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(got, " "), " ")) == "" {
					t.Errorf("%s: %q did not resolve (got %q)", locale, key, got)
				}
			}
		})
	}
}

func TestRegressionBrowserSymbolsFollowNerdFont(t *testing.T) {
	t.Setenv("LC_ALL", "en-US")
	t.Cleanup(applyPortableBorders)
	icon := iconForAction(ActionRegressions)
	for _, mode := range []string{"always", "never"} {
		t.Run(mode, func(t *testing.T) {
			app, task := newTestApp(t)
			app.Config.Values["nerdfont"] = mode
			app.ApplyPreferences()
			app.Select(task.ID)
			app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
			screen := app.activeRegressions
			if screen == nil {
				t.Fatal("g did not open regression plans")
			}
			title := screen.Table.GetTitle()
			if mode == "always" {
				if !strings.Contains(title, icon) {
					t.Fatalf("nerd font title misses the regression icon: %q", title)
				}
			} else {
				if strings.Contains(title, icon) {
					t.Fatalf("portable title contains the regression icon: %q", title)
				}
				if !strings.Contains(title, strings.TrimSpace(l10n.Tr("tui.regressions"))) {
					t.Fatalf("portable title misses the localized label: %q", title)
				}
			}
			simulation := tcell.NewSimulationScreen("UTF-8")
			if err := simulation.Init(); err != nil {
				t.Fatal(err)
			}
			defer simulation.Fini()
			simulation.SetSize(120, 40)
			content := drawRegressionScreen(app, simulation)
			if !strings.Contains(content, strings.TrimSpace(l10n.Tr("tui.regressions"))) {
				t.Fatalf("browser screen misses the localized title:\n%s", content)
			}
			if mode == "never" && strings.Contains(content, icon) {
				t.Fatalf("portable screen renders the regression icon:\n%s", content)
			}
			screen.Close()
		})
	}
}

func applyPortableBorders() {
	applyBorderStyle(false)
	_ = l10n.SetLocale(l10n.DefaultLocale)
}
