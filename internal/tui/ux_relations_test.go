package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/ux"
)

func selectResourceByID(t *testing.T, screen *UXResourcesScreen, kind ux.ResourceKind, id string) bool {
	t.Helper()
	for index, summary := range screen.summaries {
		if summary.Kind == kind && uxResourceIDOrName(summary) == id {
			screen.List.SetCurrentItem(index)
			screen.preview()
			return true
		}
	}
	return false
}

func seedRelationsSet(t *testing.T, app *App) {
	t.Helper()
	persona, err := ux.PersonaTemplate("researcher", "Researcher")
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, app, ".tasking/ux/personas/researcher.yaml", string(persona))
	scenario, err := ux.ScenarioTemplate("checkout", "Checkout flow")
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, app, ".tasking/ux/scenarios/checkout.yaml", string(scenario))

	source := ux.Report{
		ID: "RPT-1", ReportVersion: ux.CurrentReportVersion, PersonaID: "researcher", ScenarioID: "checkout",
		ScenarioVersion: 2, FixtureVersion: 3, RulesVersion: ux.CurrentRulesVersion,
		StartedAt:  time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC),
		FinishedAt: time.Date(2026, 12, 20, 10, 5, 0, 0, time.UTC),
		Summary:    "Run", EndReason: "finished",
		Steps: []ux.Step{}, Findings: []ux.Finding{}, Evidence: []ux.Evidence{{ID: "action-log", Kind: "steps"}},
		Events: []ux.ServiceEvent{}, Criteria: []ux.CriterionResult{{CriterionID: "task-created", Achieved: true}},
	}
	if _, err := ux.NewStore(app.Service.Root()).Save(source); err != nil {
		t.Fatal(err)
	}
	replay := source
	replay.ID = "RPT-2"
	replay.ReplayOfReportID = "RPT-1"
	if _, err := ux.NewStore(app.Service.Root()).Save(replay); err != nil {
		t.Fatal(err)
	}

	baseline := `{"name":"checkout-baseline","source_report_id":"RPT-1","report":{"id":"RPT-1","persona_id":"researcher","scenario_id":"checkout","scenario_version":2,"fixture_version":3,"rules_version":1}}` + "\n"
	seedUXResource(t, app, ".tasking/ux/baselines/checkout-baseline.json", baseline)
}

func TestUXRelationsPersonaOpensBaselineAndReport(t *testing.T) {
	app, _ := newTestApp(t)
	seedRelationsSet(t, app)

	screen := app.ShowUXResources()
	screen.List.SetCurrentItem(0)
	screen.preview()
	preview := screen.Preview.GetText(true)
	if !strings.Contains(preview, "checkout-baseline") || !strings.Contains(preview, "checkout@2 · fixture 3 · rules 1") || !strings.Contains(preview, "RPT-1") {
		t.Fatalf("persona preview misses references:\n%s", preview)
	}

	screen.showRelations()
	relations := app.activeUXRelations
	if relations == nil {
		t.Fatal("relations screen not opened")
	}
	drawn := drawResourceScreen(t, app)
	for _, wanted := range []string{"Related: researcher", "Enter open", "checkout-baseline", "RPT-1"} {
		if !strings.Contains(drawn, wanted) {
			t.Fatalf("relations screen misses %q:\n%s", wanted, drawn)
		}
	}
	if got, _ := relations.List.GetItemText(0); got != "Baselines checkout-baseline" {
		t.Fatalf("first relation = %q", got)
	}

	relations.List.SetCurrentItem(0)
	relations.openSelected()
	if app.activeUXBaseline == nil || app.activeUXRelations != nil {
		t.Fatalf("baseline must open from relations: baseline=%v relations=%v", app.activeUXBaseline, app.activeUXRelations)
	}
	app.activeUXBaseline.Close()
	if app.activeUXResources == nil {
		t.Fatal("closing the baseline must return to the browser")
	}

	screen.showRelations()
	relations = app.activeUXRelations
	if relations == nil {
		t.Fatal("relations screen not reopened")
	}
	if got, _ := relations.List.GetItemText(1); got != "Report RPT-1" {
		t.Fatalf("second relation = %q", got)
	}
	relations.List.SetCurrentItem(1)
	relations.openSelected()
	if app.activeUXReport == nil || app.activeUXRelations == nil {
		t.Fatalf("report must open over relations: report=%v relations=%v", app.activeUXReport, app.activeUXRelations)
	}
	drawn = drawResourceScreen(t, app)
	if !strings.Contains(drawn, "RPT-1") || !strings.Contains(drawn, "Esc close") {
		t.Fatalf("report viewer misses content:\n%s", drawn)
	}
	app.activeUXReport.Close()
	if app.activeUXRelations == nil {
		t.Fatal("closing the report must return to the relations screen")
	}

	app.activeUXRelations.Close()
	if app.activeUXRelations != nil || app.activeUXResources == nil {
		t.Fatalf("closing relations must return to the browser: relations=%v browser=%v", app.activeUXRelations, app.activeUXResources)
	}
}

func TestUXRelationsBaselineListsResourcesAndMissing(t *testing.T) {
	app, _ := newTestApp(t)
	seedRelationsSet(t, app)
	ghost := `{"name":"ghost-baseline","source_report_id":"RPT-1","report":{"id":"RPT-1","persona_id":"ghost","scenario_id":"checkout","scenario_version":2,"fixture_version":3,"rules_version":1}}` + "\n"
	seedUXResource(t, app, ".tasking/ux/baselines/ghost-baseline.json", ghost)
	if err := app.Service.ArchiveUXResource(context.Background(), ".tasking/ux/personas/researcher.yaml"); err != nil {
		t.Fatal(err)
	}

	screen := app.ShowUXResources()
	if !selectResourceByID(t, screen, ux.ResourceBaseline, "checkout-baseline") {
		t.Fatal("baseline not listed")
	}
	screen.showRelations()
	relations := app.activeUXRelations
	if relations == nil {
		t.Fatal("relations screen not opened")
	}
	var primaries []string
	for index := 0; index < relations.List.GetItemCount(); index++ {
		primary, secondary := relations.List.GetItemText(index)
		primaries = append(primaries, primary)
		if index == 0 {
			if !strings.Contains(primary, "archived") || !strings.Contains(secondary, "archive/personas/researcher.yaml") {
				t.Fatalf("archived persona entry = %q, %q", primary, secondary)
			}
		}
	}
	want := []string{
		"Personas researcher · archived",
		"Scenarios checkout",
		"Report RPT-1",
		"Report RPT-2",
	}
	if len(primaries) != len(want) {
		t.Fatalf("entries = %v, want %v", primaries, want)
	}
	for index, wanted := range want {
		if primaries[index] != wanted {
			t.Fatalf("entry %d = %q, want %q", index, primaries[index], wanted)
		}
	}
	relations.List.SetCurrentItem(3)
	relations.preview()
	if _, secondary := relations.List.GetItemText(3); !strings.Contains(secondary, "replay of RPT-1") {
		t.Fatalf("replay secondary misses replay link: %q", secondary)
	}
	if _, scenarioSecondary := relations.List.GetItemText(1); !strings.Contains(scenarioSecondary, "checkout@2 · fixture 3 · rules 1") || !strings.Contains(scenarioSecondary, "Path:") {
		t.Fatalf("scenario entry secondary = %q", scenarioSecondary)
	}

	if !selectResourceByID(t, screen, ux.ResourceBaseline, "ghost-baseline") {
		t.Fatal("ghost baseline not listed")
	}
	screen.showRelations()
	relations = app.activeUXRelations
	primary, _ := relations.List.GetItemText(0)
	if !strings.Contains(primary, "Personas ghost") || !strings.Contains(primary, "missing") {
		t.Fatalf("missing persona entry = %q", primary)
	}
	relations.List.SetCurrentItem(0)
	relations.openSelected()
	if app.activeUXRelations != nil {
		t.Fatal("relations must close before reporting the broken reference")
	}
}

func TestUXRelationsSkillDoesNothing(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResource(t, app, ".agents/skills/ux-researcher/loop.md", "# Session loop\n\nStart, act, observe, finish.\n")
	screen := app.ShowUXResources()
	screen.List.SetCurrentItem(0)
	screen.showRelations()
	if app.activeUXRelations != nil {
		t.Fatal("skills must not open the relations screen")
	}
}
