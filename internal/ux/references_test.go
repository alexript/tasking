package ux

import (
	"errors"
	"testing"
	"time"
)

func referencesTestReport(id, personaID, scenarioID string, version int, replayOf string) Report {
	return Report{
		ID: id, ReportVersion: CurrentReportVersion, PersonaID: personaID, ScenarioID: scenarioID,
		ScenarioVersion: version, FixtureVersion: CurrentFixtureVersion, RulesVersion: CurrentRulesVersion,
		StartedAt:  time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC),
		FinishedAt: time.Date(2026, 1, 1, 10, 5, 0, 0, time.UTC),
		EndReason:  "goal", Summary: "done",
		Criteria:         []CriterionResult{{CriterionID: "c1", Achieved: true}},
		ReplayOfReportID: replayOf,
	}
}

func referencesTestBaseline(name string, report Report) BaselineSource {
	return BaselineSource{
		Name: name,
		Path: BaselineDirectory + "/" + name + ".json",
		Baseline: Baseline{
			Name: name, SourceReportID: report.ID,
			Report: report,
		},
	}
}

func TestBuildReferencesUsages(t *testing.T) {
	baseline := referencesTestBaseline("checkout", referencesTestReport("RPT-2", "newcomer", "create-first-task", 1, ""))
	older := referencesTestBaseline("alpha", referencesTestReport("RPT-1", "newcomer", "create-first-task", 1, ""))
	older.Baseline.Report.FixtureVersion = 1
	other := referencesTestBaseline("other", referencesTestReport("RPT-3", "experienced", "find-and-edit-task", 1, ""))
	reports := []ListedReport{
		{ID: "RPT-5", Report: referencesTestReport("RPT-5", "newcomer", "create-first-task", 2, "RPT-2")},
		{ID: "RPT-4", Report: referencesTestReport("RPT-4", "newcomer", "create-first-task", 1, "")},
		{ID: "RPT-6", Error: errors.New("corrupt")},
	}

	refs := BuildReferences([]BaselineSource{baseline, other, older}, reports)

	personaUsages := refs.Usages(ResourcePersona, "newcomer")
	if len(personaUsages) != 4 {
		t.Fatalf("persona usages = %d, want 4: %+v", len(personaUsages), personaUsages)
	}
	if personaUsages[0].Source != ReferenceBaseline || personaUsages[0].Name != "alpha" {
		t.Fatalf("first persona usage must be baseline alpha: %+v", personaUsages[0])
	}
	if personaUsages[1].Name != "checkout" || personaUsages[2].Name != "RPT-4" || personaUsages[3].Name != "RPT-5" {
		t.Fatalf("usages must be baselines by name then reports by id: %+v", personaUsages)
	}
	if personaUsages[0].Version != 1 || personaUsages[0].ID != "newcomer" || personaUsages[0].ScenarioID != "create-first-task" || personaUsages[0].ReportID != "RPT-1" {
		t.Fatalf("persona baseline usage must carry report context: %+v", personaUsages[0])
	}

	scenarioUsages := refs.Usages(ResourceScenario, "create-first-task")
	if len(scenarioUsages) != 4 {
		t.Fatalf("scenario usages = %d, want 4", len(scenarioUsages))
	}
	if scenarioUsages[0].Version != 1 || scenarioUsages[0].FixtureVersion != 1 || scenarioUsages[0].RulesVersion != CurrentRulesVersion {
		t.Fatalf("scenario usage must pin versions: %+v", scenarioUsages[0])
	}
	if scenarioUsages[3].Version != 2 || scenarioUsages[3].ReplayOf != "RPT-2" {
		t.Fatalf("report usage must carry version and replay link: %+v", scenarioUsages[3])
	}
	if usages := refs.Usages(ResourcePersona, "experienced"); len(usages) != 1 || usages[0].Name != "other" {
		t.Fatalf("experienced persona must be referenced by other only: %+v", usages)
	}
	if unknown := refs.Usages(ResourcePersona, "unknown"); len(unknown) != 0 {
		t.Fatalf("unknown persona must have no usages: %+v", unknown)
	}
}

func TestBuildReferencesBaselineAndReportViews(t *testing.T) {
	baseline := referencesTestBaseline("checkout", referencesTestReport("RPT-2", "newcomer", "create-first-task", 1, ""))
	replay := referencesTestReport("RPT-5", "newcomer", "create-first-task", 2, "RPT-2")
	refs := BuildReferences([]BaselineSource{baseline}, []ListedReport{
		{ID: "RPT-2", Report: baseline.Baseline.Report},
		{ID: "RPT-5", Report: replay},
	})

	info, ok := refs.Baseline("checkout")
	if !ok {
		t.Fatal("baseline checkout must be indexed")
	}
	if info.PersonaID != "newcomer" || info.ScenarioID != "create-first-task" || info.ScenarioVersion != 1 {
		t.Fatalf("baseline view must pin resources: %+v", info)
	}
	if info.ReportID != "RPT-2" || info.Path != BaselineDirectory+"/checkout.json" {
		t.Fatalf("baseline view must keep path and source report: %+v", info)
	}
	if _, ok := refs.Baseline("missing"); ok {
		t.Fatal("unknown baseline must not resolve")
	}

	report, ok := refs.Report("RPT-5")
	if !ok {
		t.Fatal("report RPT-5 must be indexed")
	}
	if report.ReplayOf != "RPT-2" || report.ScenarioVersion != 2 {
		t.Fatalf("report view must keep replay and version: %+v", report)
	}
	if _, ok := refs.Report("RPT-9"); ok {
		t.Fatal("unknown report must not resolve")
	}

	if names := refs.BaselineNames(); len(names) != 1 || names[0] != "checkout" {
		t.Fatalf("baseline names = %v, want [checkout]", names)
	}
	ids := refs.ReportIDs()
	if len(ids) != 2 || ids[0] != "RPT-2" || ids[1] != "RPT-5" {
		t.Fatalf("report ids = %v, want ascending [RPT-2 RPT-5]", ids)
	}
	if using := refs.BaselinesUsingReport("RPT-2"); len(using) != 1 || using[0] != "checkout" {
		t.Fatalf("baselines using RPT-2 = %v, want [checkout]", using)
	}
	if using := refs.BaselinesUsingReport("RPT-5"); len(using) != 0 {
		t.Fatalf("RPT-5 has no baselines: %v", using)
	}
	if replays := refs.ReplaysOfReport("RPT-2"); len(replays) != 1 || replays[0] != "RPT-5" {
		t.Fatalf("replays of RPT-2 = %v, want [RPT-5]", replays)
	}
}

func TestBuildReferencesSkipsAndDeduplicates(t *testing.T) {
	baseline := referencesTestBaseline("checkout", referencesTestReport("RPT-2", "newcomer", "create-first-task", 1, ""))
	duplicate := baseline
	reports := []ListedReport{
		{ID: "RPT-2", Report: referencesTestReport("RPT-2", "newcomer", "create-first-task", 1, "")},
		{ID: "RPT-2", Report: referencesTestReport("RPT-2", "experienced", "find-and-edit-task", 1, "")},
		{ID: "RPT-3", Error: errors.New("corrupt")},
		{ID: "", Report: Report{}},
	}

	refs := BuildReferences([]BaselineSource{baseline, duplicate}, reports)

	if names := refs.BaselineNames(); len(names) != 1 {
		t.Fatalf("duplicate baseline names must deduplicate: %v", names)
	}
	if len(refs.ReportIDs()) != 1 || refs.ReportIDs()[0] != "RPT-2" {
		t.Fatalf("duplicate and unreadable reports must be skipped: %v", refs.ReportIDs())
	}
	report, _ := refs.Report("RPT-2")
	if report.PersonaID != "newcomer" {
		t.Fatalf("first report entry must win: %+v", report)
	}
	if usages := refs.Usages(ResourcePersona, "experienced"); len(usages) != 0 {
		t.Fatalf("second duplicate report must not be indexed: %+v", usages)
	}
	if usages := refs.Usages(ResourceScenario, "find-and-edit-task"); len(usages) != 0 {
		t.Fatalf("second duplicate report must not be indexed: %+v", usages)
	}
}

func TestBuildReferencesEmptyAndNilLookups(t *testing.T) {
	refs := BuildReferences(nil, nil)
	if len(refs.BaselineNames()) != 0 || len(refs.ReportIDs()) != 0 {
		t.Fatal("empty input must build an empty index")
	}
	if usages := refs.Usages(ResourcePersona, "newcomer"); len(usages) != 0 {
		t.Fatal("empty index must return no usages")
	}
	var nilRefs *References
	if usages := nilRefs.Usages(ResourcePersona, "newcomer"); len(usages) != 0 {
		t.Fatal("nil index must return no usages")
	}
	if _, ok := nilRefs.Baseline("checkout"); ok {
		t.Fatal("nil index must not resolve baselines")
	}
	if _, ok := nilRefs.Report("RPT-1"); ok {
		t.Fatal("nil index must not resolve reports")
	}
	if nilRefs.BaselineNames() == nil {
		t.Fatal("nil index baseline names must be an empty slice")
	}
	if nilRefs.ReportIDs() == nil {
		t.Fatal("nil index report ids must be an empty slice")
	}
	if using := nilRefs.BaselinesUsingReport("RPT-1"); using == nil || len(using) != 0 {
		t.Fatal("nil index baselines using report must be an empty slice")
	}
	if replays := nilRefs.ReplaysOfReport("RPT-1"); replays == nil || len(replays) != 0 {
		t.Fatal("nil index replays must be an empty slice")
	}
}
