package mcpserver_test

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

func TestUXCompareClassificationsAndMetrics(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	ancestor := uxCreateReport("RPT-ANCESTOR", []ux.Finding{uxFinding("FND-C", "medium", "fp-c")})
	baseline := uxCreateReport("RPT-BASELINE", []ux.Finding{
		uxFinding("FND-A", "medium", "fp-a"), uxFinding("FND-B", "high", "fp-b"),
	})
	baseline.ReplayOfReportID = ancestor.ID
	baseline.Steps = []ux.Step{comparisonStep(1, "Down", false), comparisonStep(2, "Down", false)}
	baseline.Findings[1].Origin = ux.FindingOriginRule
	baseline.Findings[1].RuleID = "rule-b"
	baseline.Findings[1].RulesVersion = ux.CurrentRulesVersion
	current := uxCreateReport("RPT-CURRENT", []ux.Finding{
		uxFinding("FND-A2", "medium", "fp-a"), uxFinding("FND-C2", "high", "fp-c"), uxFinding("FND-D", "low", "fp-d"),
	})
	current.ScenarioID = "other-scenario"
	current.GoalAchieved = true
	current.Steps = []ux.Step{comparisonStep(1, "Escape", true), comparisonStep(2, "Up", true)}
	current.Findings[1].Origin = ux.FindingOriginRule
	current.Findings[1].RuleID = "rule-c"
	current.Findings[1].RulesVersion = ux.CurrentRulesVersion
	for _, report := range []ux.Report{ancestor, baseline, current} {
		if _, err := ux.NewStore(root).Save(report); err != nil {
			t.Fatal(err)
		}
	}
	session := connectTestServer(t, root)
	defer session.Close()
	var compared mcpserver.UXCompareOutput
	callTestTool(t, session, "tasking_ux_compare", map[string]any{
		"baseline_report_id": baseline.ID, "current_report_id": current.ID,
	}, &compared)
	assertComparisonFingerprints(t, "fixed", compared.Fixed, []string{"fp-b"})
	assertComparisonFingerprints(t, "new", compared.New, []string{"fp-d"})
	assertComparisonFingerprints(t, "regressed", compared.Regressed, []string{"fp-c"})
	assertComparisonFingerprints(t, "unchanged", compared.Unchanged, []string{"fp-a"})
	if compared.Baseline.Deadlocks != 1 || compared.Current.Returns != 2 || compared.Delta.Returns != 2 || compared.Delta.Deadlocks != -1 || !compared.Delta.GoalChanged {
		t.Fatalf("metrics = baseline %#v, current %#v, delta %#v", compared.Baseline, compared.Current, compared.Delta)
	}
	if len(compared.Incompatibilities) != 1 || !strings.Contains(compared.Incompatibilities[0], "other-scenario") {
		t.Fatalf("incompatibilities = %#v", compared.Incompatibilities)
	}
}

func comparisonStep(number int, key string, changed bool) ux.Step {
	changes := []ux.StateChange{}
	if changed {
		changes = append(changes, ux.StateChange{Path: "page", Before: "main", After: "other"})
	}
	return ux.Step{
		Number: number, Timestamp: time.Now().UTC(), Expectation: "step",
		Action: ux.Action{Key: &ux.KeyAction{Key: key}}, After: &ux.UXSnapshot{Page: "main", Width: 80, Height: 24},
		StateChanges: changes,
	}
}

func assertComparisonFingerprints(t *testing.T, name string, actual []mcpserver.UXFindingComparison, expected []string) {
	t.Helper()
	if len(actual) != len(expected) {
		t.Fatalf("%s = %#v", name, actual)
	}
	for index := range expected {
		if actual[index].Fingerprint != expected[index] {
			t.Fatalf("%s = %#v, want %#v", name, actual, expected)
		}
	}
}
