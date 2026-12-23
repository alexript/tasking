package ux

import "reflect"

// Metrics summarizes a report the same way for every interface: the replay
// and comparison tooling in MCP and the TUI baseline browser read the same
// counts instead of duplicating the computation.
type Metrics struct {
	GoalAchieved bool `json:"goal_achieved"`
	Steps        int  `json:"steps"`
	Returns      int  `json:"returns"`
	Deadlocks    int  `json:"deadlocks"`
	RuleFindings int  `json:"rule_findings"`
}

// ReportMetrics counts the navigation steps, repeated actions treated as
// deadlocks, escape-style returns and rule-origin findings of a report.
func ReportMetrics(report Report) Metrics {
	metrics := Metrics{GoalAchieved: report.GoalAchieved, Steps: len(report.Steps)}
	for _, finding := range report.Findings {
		if finding.Origin == FindingOriginRule {
			metrics.RuleFindings++
		}
	}
	for index, step := range report.Steps {
		if step.Action.Key != nil {
			switch step.Action.Key.Key {
			case "Up", "Left", "Backtab", "Esc", "Escape":
				metrics.Returns++
			}
		}
		if index > 0 && len(step.StateChanges) == 0 && actionsEqual(step.Action, report.Steps[index-1].Action) {
			metrics.Deadlocks++
		}
	}
	return metrics
}

func actionsEqual(left, right Action) bool {
	return reflect.DeepEqual(left.Canonical(), right.Canonical())
}
