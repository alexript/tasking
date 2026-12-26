package ux

import (
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func diffReport(id, scenarioID string, scenarioVersion, fixtureVersion, rulesVersion int, goal bool) Report {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	return Report{
		ID: id, ReportVersion: CurrentReportVersion, PersonaID: "researcher", ScenarioID: scenarioID,
		ScenarioVersion: scenarioVersion, FixtureVersion: fixtureVersion, RulesVersion: rulesVersion,
		StartedAt: now, FinishedAt: now, Summary: "Summary " + id, GoalAchieved: goal, EndReason: "finished",
		Steps: []Step{}, Findings: []Finding{}, Evidence: []Evidence{{ID: "action-log", Kind: "steps"}},
		Events: []ServiceEvent{}, Criteria: []CriterionResult{},
	}
}

func TestCompareBaselinesFieldsCriteriaAndFindings(t *testing.T) {
	previousReport := diffReport("RPT-OLD", "checkout", 1, 1, 1, false)
	previousReport.Criteria = []CriterionResult{
		{CriterionID: "crit-same", Achieved: true},
		{CriterionID: "crit-failed", Achieved: false},
		{CriterionID: "crit-removed", Achieved: true},
	}
	previousReport.Findings = []Finding{
		{ID: "fnd-old-1", Origin: FindingOriginRule, RuleID: "RULE-1", RulesVersion: 1, Category: "contrast", Severity: "medium", ScenarioID: "checkout", Screen: "main", Expected: "4.5", Actual: "3.2", Impact: "readability", EvidenceIDs: []string{"action-log"}},
		{ID: "fnd-both", Origin: FindingOriginRule, RuleID: "RULE-2", RulesVersion: 1, Category: "layout", Severity: "low", ScenarioID: "checkout", Screen: "main", Expected: "aligned", Actual: "shifted", Impact: "confusion", EvidenceIDs: []string{"action-log"}},
	}
	previous := Baseline{Name: "main", SourceReportID: "RPT-OLD", Report: previousReport}

	currentReport := diffReport("RPT-NEW", "checkout", 2, 2, 1, true)
	currentReport.Criteria = []CriterionResult{
		{CriterionID: "crit-same", Achieved: true},
		{CriterionID: "crit-failed", Achieved: true},
		{CriterionID: "crit-added", Achieved: false},
	}
	currentReport.Findings = []Finding{
		{ID: "fnd-both", Origin: FindingOriginRule, RuleID: "RULE-2", RulesVersion: 1, Category: "layout", Severity: "low", ScenarioID: "checkout", Screen: "main", Expected: "aligned", Actual: "shifted", Impact: "confusion", EvidenceIDs: []string{"action-log"}},
		{ID: "fnd-new-1", Origin: FindingOriginRule, RuleID: "RULE-3", RulesVersion: 1, Category: "focus", Severity: "high", ScenarioID: "checkout", Screen: "form", Expected: "visible", Actual: "hidden", Impact: "blocking", EvidenceIDs: []string{"action-log"}},
	}
	current := Baseline{Name: "main", SourceReportID: "RPT-NEW", Report: currentReport}

	diff := CompareBaselines(previous, current)
	if !diff.Source.Changed || diff.Source.Old != "RPT-OLD" || diff.Source.New != "RPT-NEW" {
		t.Fatalf("source diff = %+v", diff.Source)
	}
	if !diff.Scenario.Changed || diff.Scenario.Old != "checkout@1" || diff.Scenario.New != "checkout@2" {
		t.Fatalf("scenario diff = %+v", diff.Scenario)
	}
	if !diff.Fixture.Changed || diff.Fixture.Old != "1" || diff.Fixture.New != "2" || diff.Rules.Changed {
		t.Fatalf("version diffs = %+v %+v", diff.Fixture, diff.Rules)
	}
	if !diff.Goal.Changed || diff.Goal.Old != "false" || diff.Goal.New != "true" {
		t.Fatalf("goal diff = %+v", diff.Goal)
	}
	if len(diff.Criteria) != 3 {
		t.Fatalf("criteria changes = %+v", diff.Criteria)
	}
	if diff.Criteria[0].CriterionID != "crit-added" || diff.Criteria[0].Old != CriterionAbsent || diff.Criteria[0].New != CriterionFailed {
		t.Fatalf("added criterion = %+v", diff.Criteria[0])
	}
	if diff.Criteria[1].CriterionID != "crit-failed" || diff.Criteria[1].Old != CriterionFailed || diff.Criteria[1].New != CriterionAchieved {
		t.Fatalf("flipped criterion = %+v", diff.Criteria[1])
	}
	if diff.Criteria[2].CriterionID != "crit-removed" || diff.Criteria[2].New != CriterionAbsent {
		t.Fatalf("removed criterion = %+v", diff.Criteria[2])
	}
	if len(diff.FindingsFixed) != 1 || diff.FindingsFixed[0].FindingID != "fnd-old-1" {
		t.Fatalf("fixed findings = %+v", diff.FindingsFixed)
	}
	if len(diff.FindingsNew) != 1 || diff.FindingsNew[0].FindingID != "fnd-new-1" {
		t.Fatalf("new findings = %+v", diff.FindingsNew)
	}
	if len(diff.FindingsUnchanged) != 1 || diff.FindingsUnchanged[0].FindingID != "fnd-both" {
		t.Fatalf("unchanged findings = %+v", diff.FindingsUnchanged)
	}
	if diff.Empty() {
		t.Fatal("diff with changes reported empty")
	}
}

func TestCompareBaselinesIdenticalIsEmpty(t *testing.T) {
	report := diffReport("RPT-SAME", "checkout", 1, 1, 1, true)
	baseline := Baseline{Name: "main", SourceReportID: "RPT-SAME", Report: report}
	diff := CompareBaselines(baseline, baseline)
	if !diff.Empty() {
		t.Fatalf("identical diff = %+v", diff)
	}
}

func TestBaselineStoreUpdateResourceByteIdentityAndReplacement(t *testing.T) {
	projectRoot := t.TempDir()
	store := NewBaselineStore(projectRoot)
	first := diffReport("RPT-FIRST", "checkout", 1, 1, 1, false)
	if _, err := NewStore(projectRoot).Save(first); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save("main", first.ID, false); err != nil {
		t.Fatal(err)
	}
	jsonPath := filepath.Join(projectRoot, storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, "main.json")
	markdownPath := filepath.Join(projectRoot, storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, "main.md")
	beforeJSON, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	beforeMarkdown, err := os.ReadFile(markdownPath)
	if err != nil {
		t.Fatal(err)
	}

	// the same report rebuilds byte-identical files and writes nothing
	_, _, changed, changes, err := store.UpdateResource("main", first.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if changed || len(changes.Changes) != 0 {
		t.Fatalf("unchanged update = changed %v, changes %#v", changed, changes)
	}
	afterJSON, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	afterMarkdown, err := os.ReadFile(markdownPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(beforeJSON) != string(afterJSON) || string(beforeMarkdown) != string(afterMarkdown) {
		t.Fatal("unchanged update rewrote files")
	}

	// a different report replaces the content completely
	second := diffReport("RPT-SECOND", "checkout", 2, 1, 1, true)
	if _, err := NewStore(projectRoot).Save(second); err != nil {
		t.Fatal(err)
	}
	paths, baseline, changed, changes, err := store.UpdateResource("main", second.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || len(changes.Changes) != 2 || changes.Operation != "ux.update_baseline" {
		t.Fatalf("changed update = changed %v, changes %#v", changed, changes)
	}
	updated, err := store.Load("main")
	if err != nil {
		t.Fatal(err)
	}
	if baseline.SourceReportID != second.ID || updated.SourceReportID != second.ID || updated.Report.GoalAchieved != true {
		t.Fatalf("updated baseline = %#v", updated)
	}
	if strings.Contains(string(beforeJSON), "RPT-SECOND") {
		t.Fatal("old JSON already contained the new report")
	}
	if _, err := os.Stat(paths.JSON); err != nil {
		t.Fatal(err)
	}
}

func TestBaselineStoreUpdateResourceRequiresExistingBaseline(t *testing.T) {
	projectRoot := t.TempDir()
	report := diffReport("RPT-ANY", "checkout", 1, 1, 1, true)
	if _, err := NewStore(projectRoot).Save(report); err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, err := NewBaselineStore(projectRoot).UpdateResource("missing", report.ID, false); err == nil {
		t.Fatal("updating a missing baseline succeeded")
	}
}
