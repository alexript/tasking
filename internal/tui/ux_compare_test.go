package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
)

func TestUXBaselineCompareFiltersAndPreviewsWithoutWriting(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	ancestor := seedUXBaselineReport(t, app, "RPT-COMPARE-ANCESTOR")
	source := seedUXBaselineReport(t, app, "RPT-COMPARE-SOURCE")
	current := seedUXBaselineReport(t, app, "RPT-COMPARE-CURRENT")

	regressed := source.Findings[0]
	regressed.ID = "fnd-regressed"
	regressed.Category = "focus"
	ancestor.Findings = []ux.Finding{regressed}
	if _, err := ux.NewStore(app.Service.Root()).Save(ancestor); err != nil {
		t.Fatal(err)
	}
	source.ReplayOfReportID = ancestor.ID
	if _, err := ux.NewStore(app.Service.Root()).Save(source); err != nil {
		t.Fatal(err)
	}
	seedUXBaseline(t, app, "checkout-baseline", source.ID, false)

	added := source.Findings[0]
	added.ID = "fnd-new"
	added.Category = "navigation"
	current.GoalAchieved = false
	current.ScenarioID = "other"
	current.ScenarioVersion = 2
	current.Steps = current.Steps[:1]
	current.Findings = []ux.Finding{source.Findings[0], added, regressed}
	if _, err := ux.NewStore(app.Service.Root()).Save(current); err != nil {
		t.Fatal(err)
	}
	before, err := app.Service.ReadUXResource(".tasking/ux/baselines/checkout-baseline.json")
	if err != nil {
		t.Fatal(err)
	}

	browser := app.ShowUXResources()
	selectBaselineEntry(t, browser, "checkout-baseline")
	browser.OpenSelected()
	baseline := app.activeUXBaseline
	if !strings.Contains(baseline.Footer.GetText(true), "c compare") {
		t.Fatalf("baseline footer = %q", baseline.Footer.GetText(true))
	}
	baseline.handleInput(tcell.NewEventKey(tcell.KeyRune, 'c', tcell.ModNone))
	compare := app.activeUXCompare
	if compare == nil {
		t.Fatal("compare screen was not opened")
	}
	compare.Filter.SetText(current.ID)
	if compare.List.GetItemCount() != 1 {
		t.Fatalf("filtered reports = %d", compare.List.GetItemCount())
	}
	text := compare.Preview.GetText(true)
	for _, wanted := range []string{
		"Source report: RPT-COMPARE-SOURCE", "Current report: RPT-COMPARE-CURRENT", "Goal achieved: yes → no",
		"Delta: steps -2 · returns -1 · deadlocks -1 · rule findings -1", "Incompatibilities (1)",
		"scenario: checkout@1 != other@2", "Fixed (1)", "fnd-medium", "New (1)", "fnd-new",
		"Regressed (1)", "fnd-regressed", "Unchanged (1)", "fnd-high",
	} {
		if !strings.Contains(text, wanted) {
			t.Fatalf("comparison preview misses %q:\n%s", wanted, text)
		}
	}
	if strings.Contains(strings.ToLower(text), "score") {
		t.Fatalf("comparison contains an aggregate score:\n%s", text)
	}
	drawn := drawResourceScreen(t, app)
	if !strings.Contains(drawn, "Compare baseline checkout-baseline") || !strings.Contains(drawn, "Esc close") {
		t.Fatalf("compare screen =\n%s", drawn)
	}

	compare.handleInput(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if app.activeUXCompare != nil || app.activeUXBaseline != baseline {
		t.Fatalf("close did not return to baseline: compare=%#v baseline=%#v", app.activeUXCompare, app.activeUXBaseline)
	}
	after, err := app.Service.ReadUXResource(".tasking/ux/baselines/checkout-baseline.json")
	if err != nil {
		t.Fatal(err)
	}
	if before.Version.Digest != after.Version.Digest || string(before.Content) != string(after.Content) {
		t.Fatal("comparison changed the baseline")
	}
}
