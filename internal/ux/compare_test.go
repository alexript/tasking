package ux

import (
	"strings"
	"testing"
)

func findingFor(id, category string, severity string) Finding {
	return Finding{
		ID: id, Origin: FindingOriginRule, RuleID: "RULE-1", RulesVersion: CurrentRulesVersion,
		Category: category, Severity: severity, ScenarioID: "checkout", Screen: "main",
		Expected: "expected " + id, Actual: "actual " + id, Impact: "impact", EvidenceIDs: []string{"action-log"},
	}
}

func TestCompareReportsGroupsFindingsAndMetrics(t *testing.T) {
	baseline := diffReport("RPT-BASE", "checkout", 1, 1, 1, false)
	baseline.Findings = []Finding{findingFor("fnd-1", "contrast", "medium"), findingFor("fnd-2", "layout", "low")}
	current := diffReport("RPT-CUR", "checkout", 1, 1, 1, true)
	current.Findings = []Finding{
		findingFor("fnd-1", "contrast", "medium"),
		findingFor("fnd-3", "focus", "high"),
	}
	comparison, err := CompareReports(baseline, current, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(comparison.Unchanged) != 1 || comparison.Unchanged[0].FindingID != "fnd-1" {
		t.Fatalf("unchanged = %+v", comparison.Unchanged)
	}
	if len(comparison.Fixed) != 1 || comparison.Fixed[0].FindingID != "fnd-2" {
		t.Fatalf("fixed = %+v", comparison.Fixed)
	}
	if len(comparison.New) != 1 || comparison.New[0].FindingID != "fnd-3" {
		t.Fatalf("new = %+v", comparison.New)
	}
	if len(comparison.Regressed) != 0 {
		t.Fatalf("regressed = %+v", comparison.Regressed)
	}
	if comparison.Baseline.Steps != 0 || comparison.Current.GoalAchieved != true || !comparison.Delta.GoalChanged {
		t.Fatalf("metrics = %#v delta = %#v", comparison.Baseline, comparison.Delta)
	}
	if len(comparison.Incompatibilities) != 0 {
		t.Fatalf("incompatibilities = %v", comparison.Incompatibilities)
	}
}

func TestCompareReportsDetectsRegressionThroughHistory(t *testing.T) {
	ancestor := diffReport("RPT-ANC", "checkout", 1, 1, 1, false)
	ancestor.Findings = []Finding{findingFor("fnd-1", "contrast", "medium")}
	baseline := diffReport("RPT-BASE", "checkout", 1, 1, 1, false)
	baseline.ReplayOfReportID = "RPT-ANC"
	current := diffReport("RPT-CUR", "checkout", 1, 1, 1, false)
	current.ReplayOfReportID = "RPT-BASE"
	current.Findings = []Finding{findingFor("fnd-1", "contrast", "medium")}

	comparison, err := CompareReports(baseline, current, func(reportID string) (Report, error) {
		if reportID == "RPT-ANC" {
			return ancestor, nil
		}
		return Report{}, errUnknownHistory(reportID)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(comparison.Regressed) != 1 || comparison.Regressed[0].FindingID != "fnd-1" {
		t.Fatalf("regressed = %+v", comparison.Regressed)
	}

	_, failure := CompareReports(baseline, current, func(string) (Report, error) {
		return Report{}, errUnknownHistory("broken")
	})
	if failure == nil {
		t.Fatal("history error was swallowed")
	}
}

func errUnknownHistory(id string) error {
	return &historyError{id: id}
}

type historyError struct{ id string }

func (e *historyError) Error() string { return "unknown history report " + e.id }

func TestCompareReportsIncompatibilities(t *testing.T) {
	baseline := diffReport("RPT-BASE", "checkout", 1, 1, 1, false)
	current := diffReport("RPT-CUR", "other", 2, 1, 2, false)
	comparison, err := CompareReports(baseline, current, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(comparison.Incompatibilities) != 2 ||
		!strings.Contains(comparison.Incompatibilities[0], "scenario: checkout@1 != other@2") ||
		!strings.Contains(comparison.Incompatibilities[1], "rules: 1 != 2") {
		t.Fatalf("incompatibilities = %v", comparison.Incompatibilities)
	}
}
