package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
)

func seedUXBaselineReport(t *testing.T, app *App, id string) ux.Report {
	t.Helper()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	report := ux.Report{
		ID: id, ReportVersion: ux.CurrentReportVersion, PersonaID: "researcher", ScenarioID: "checkout",
		ScenarioVersion: ux.CurrentScenarioVersion, FixtureVersion: ux.CurrentFixtureVersion, RulesVersion: ux.CurrentRulesVersion,
		StartedAt: now, FinishedAt: now, Summary: "Checkout flow research", GoalAchieved: true, EndReason: "finished",
		Steps: []ux.Step{
			{Number: 1, Expectation: "menu opens", Action: ux.Action{Key: &ux.KeyAction{Key: "Down"}}, After: &ux.UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "one"}},
			{Number: 2, Expectation: "menu opens", Action: ux.Action{Key: &ux.KeyAction{Key: "Down"}}, After: &ux.UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "one"}},
			{Number: 3, Expectation: "back", Action: ux.Action{Key: &ux.KeyAction{Key: "Escape"}}, After: &ux.UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "two"}},
		},
		Findings: []ux.Finding{
			{ID: "fnd-high", Origin: ux.FindingOriginAgent, Category: "usability", Severity: "high", ScenarioID: "checkout", Screen: "main",
				Expected: "hint", Actual: "none", Impact: "confusion", Suggestion: "add hint", EvidenceIDs: []string{"action-log"}},
			{ID: "fnd-medium", Origin: ux.FindingOriginRule, RuleID: "RULE-1", RulesVersion: ux.CurrentRulesVersion, Category: "contrast", Severity: "medium", ScenarioID: "checkout", Screen: "main",
				Expected: "4.5", Actual: "3.2", Impact: "readability", EvidenceIDs: []string{"action-log"}},
		},
		Evidence: []ux.Evidence{
			{ID: "action-log", Kind: "steps"},
		},
		Events: []ux.ServiceEvent{},
		Criteria: []ux.CriterionResult{
			{CriterionID: "crit-cart", Achieved: false, EvidenceIDs: []string{"action-log"}},
			{CriterionID: "crit-menu", Achieved: true, Actual: "menu", EvidenceIDs: []string{"action-log"}},
		},
	}
	if _, err := ux.NewStore(app.Service.Root()).Save(report); err != nil {
		t.Fatal(err)
	}
	return report
}

func seedUXBaseline(t *testing.T, app *App, name, reportID string, copySnapshots bool) {
	t.Helper()
	if _, err := app.Service.SaveUXBaseline(t.Context(), name, reportID, copySnapshots); err != nil {
		t.Fatal(err)
	}
}

func selectBaselineEntry(t *testing.T, screen *UXResourcesScreen, name string) {
	t.Helper()
	for index := range screen.List.GetItemCount() {
		if text, _ := screen.List.GetItemText(index); text == name {
			screen.List.SetCurrentItem(index)
			screen.preview()
			return
		}
	}
	t.Fatalf("baseline %q is not listed", name)
}

func TestUXBaselineBrowserPreviewAndDetail(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	report := seedUXBaselineReport(t, app, "RPT-TEST-1")
	seedUXBaseline(t, app, "checkout-baseline", report.ID, false)

	screen := app.ShowUXResources()
	selectBaselineEntry(t, screen, "checkout-baseline")
	preview := screen.Preview.GetText(true)
	for _, wanted := range []string{
		"ID: checkout-baseline", "Source report: RPT-TEST-1", "Persona: researcher", "Scenario: checkout",
		"Versions: scenario", "Date: 2026-12-18 12:00", "Goal achieved: yes", "Snapshots: no", "Related:",
	} {
		if !strings.Contains(preview, wanted) {
			t.Fatalf("baseline preview misses %q:\n%s", wanted, preview)
		}
	}

	screen.OpenSelected()
	detail := app.activeUXBaseline
	if detail == nil {
		t.Fatalf("open did not show the baseline viewer, editor = %#v", app.activeResource)
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline" {
		t.Fatalf("front page = %s", page)
	}
	text := detail.View.GetText(true)
	for _, wanted := range []string{
		"Source report: RPT-TEST-1", "Versions: scenario", "Goal achieved: yes", "Snapshots: no",
		"Metrics: steps 3 · returns 1 · deadlocks 1 · rule findings 1", "Hashes: json",
		"Summary", "Checkout flow research", "Criteria (2)", "✓ crit-menu", "✗ crit-cart",
		"Findings (2)", "● high · fnd-high", "fingerprint:", "Evidence (5)", "action-log", "steps.jsonl",
		"Related reports:", "RPT-TEST-1 (source)", "Related baselines: none",
	} {
		if !strings.Contains(text, wanted) {
			t.Fatalf("baseline detail misses %q:\n%s", wanted, text)
		}
	}
	high := strings.Index(text, "fnd-high")
	medium := strings.Index(text, "fnd-medium")
	if high < 0 || medium < 0 || high > medium {
		t.Fatalf("findings are not ordered by severity:\n%s", text)
	}
	if strings.Contains(text, app.Service.Root()) {
		t.Fatalf("baseline detail leaks an absolute path:\n%s", text)
	}

	detail.handleInput(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if app.activeUXBaseline != nil {
		t.Fatal("close did not reset the baseline viewer")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-resources" {
		t.Fatalf("front page after close = %s", page)
	}
}

func TestUXBaselineViewerRejectsBrokenBaseline(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResource(t, app, ".tasking/ux/baselines/broken.json", "{\"name\":\"broken\",\"source_report_id\":\"rep-1\",\"report\":{\"id\":\"rep-2\"}}"+"\n")
	screen := app.ShowUXResources()
	selectBaselineEntry(t, screen, "broken")
	if !strings.Contains(screen.Preview.GetText(true), "broken.json") {
		t.Fatalf("broken baseline preview = %s", screen.Preview.GetText(true))
	}
	screen.OpenSelected()
	if app.activeUXBaseline != nil {
		t.Fatal("broken baseline opened the viewer")
	}
}

func TestUXBaselineViewerNavigation(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	first := seedUXBaselineReport(t, app, "RPT-TEST-1")
	seedUXBaseline(t, app, "checkout-baseline", first.ID, false)
	replay := seedUXBaselineReport(t, app, "RPT-TEST-2")
	replay.ReplayOfReportID = first.ID
	if _, err := ux.NewStore(app.Service.Root()).Save(replay); err != nil {
		t.Fatal(err)
	}
	seedUXBaseline(t, app, "checkout-replay", replay.ID, true)

	screen := app.ShowUXResources()
	selectBaselineEntry(t, screen, "checkout-baseline")
	screen.OpenSelected()
	detail := app.activeUXBaseline
	if detail == nil {
		t.Fatal("open did not show the baseline viewer")
	}

	detail.handleInput(tcell.NewEventKey(tcell.KeyRune, 'b', tcell.ModNone))
	if next := app.activeUXBaseline; next == nil || next.name != "checkout-replay" {
		t.Fatalf("next baseline navigation = %#v", next)
	}
	text := app.activeUXBaseline.View.GetText(true)
	if !strings.Contains(text, "Replay of: RPT-TEST-1") || !strings.Contains(text, "Snapshots: yes") || !strings.Contains(text, "RPT-TEST-2 (source)") {
		t.Fatalf("replay baseline detail =\n%s", text)
	}

	app.activeUXBaseline.handleInput(tcell.NewEventKey(tcell.KeyRune, 'p', tcell.ModNone))
	if form := app.activePersonaForm; form == nil || !strings.Contains(form.path, "personas/researcher.yaml") {
		t.Fatalf("persona navigation = %#v", form)
	}
	app.activePersonaForm.cancel()
	if page, _ := app.Pages.GetFrontPage(); page != "ux-resources" {
		t.Fatalf("front page after persona close = %s", page)
	}

	selectBaselineEntry(t, screen, "checkout-baseline")
	screen.OpenSelected()
	app.activeUXBaseline.handleInput(tcell.NewEventKey(tcell.KeyRune, 's', tcell.ModNone))
	if form := app.activeScenarioForm; form == nil || !strings.Contains(form.path, "scenarios/checkout.yaml") {
		t.Fatalf("scenario navigation = %#v", form)
	}
	app.activeScenarioForm.cancel()
	screen.Close()
}

func TestUXBaselineRelatedBaselinesSharedScenario(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	first := seedUXBaselineReport(t, app, "RPT-TEST-1")
	seedUXBaseline(t, app, "checkout-baseline", first.ID, false)
	other := seedUXBaselineReport(t, app, "RPT-OTHER")
	other.ScenarioID = "explore"
	if _, err := ux.NewStore(app.Service.Root()).Save(other); err != nil {
		t.Fatal(err)
	}
	seedUXBaseline(t, app, "explore-baseline", other.ID, false)

	baseline, err := app.Service.LoadUXBaseline("checkout-baseline")
	if err != nil {
		t.Fatal(err)
	}
	related := app.relatedBaselines(baseline)
	if len(related) != 0 {
		t.Fatalf("related baselines = %v, want none for a single-scenario project", related)
	}
	if _, err := app.Service.SaveUXBaseline(context.Background(), "checkout-second", first.ID, false); err != nil {
		t.Fatal(err)
	}
	related = app.relatedBaselines(baseline)
	if len(related) != 1 || related[0] != "checkout-second" {
		t.Fatalf("related baselines = %v", related)
	}
}
