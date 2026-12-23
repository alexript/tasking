package ux

import "testing"

func keyStep(number int, key string) Step {
	return Step{Number: number, Expectation: "state", Action: Action{Key: &KeyAction{Key: key}}, After: &UXSnapshot{Width: 80, Height: 24}}
}

func clickStep(number int) Step {
	return Step{Number: number, Expectation: "state", Action: Action{Click: &ClickAction{ControlID: "c1"}}, After: &UXSnapshot{Width: 80, Height: 24}}
}

func TestReportMetricsCountsReturnsDeadlocksAndRuleFindings(t *testing.T) {
	report := Report{
		GoalAchieved: true,
		Steps: []Step{
			keyStep(1, "Down"),
			keyStep(2, "Down"),
			keyStep(3, "Escape"),
			keyStep(4, "Up"),
			clickStep(5),
			clickStep(6),
			keyStep(7, "Left"),
		},
		Findings: []Finding{
			{Origin: FindingOriginRule, ID: "f1"},
			{Origin: FindingOriginRule, ID: "f2"},
			{Origin: FindingOriginAgent, ID: "f3"},
		},
	}
	metrics := ReportMetrics(report)
	if !metrics.GoalAchieved || metrics.Steps != 7 || metrics.Returns != 3 || metrics.Deadlocks != 2 || metrics.RuleFindings != 2 {
		t.Fatalf("metrics = %+v", metrics)
	}
}

func TestReportMetricsEmptyReport(t *testing.T) {
	metrics := ReportMetrics(Report{})
	if metrics != (Metrics{}) {
		t.Fatalf("metrics = %+v, want zero", metrics)
	}
}
