package ux

import (
	"fmt"
)

// MetricsDelta carries the change of the report metrics between a baseline
// and the compared report.
type MetricsDelta struct {
	Steps        int  `json:"steps"`
	Returns      int  `json:"returns"`
	Deadlocks    int  `json:"deadlocks"`
	RuleFindings int  `json:"rule_findings"`
	GoalChanged  bool `json:"goal_changed"`
}

// ReportComparison compares two stored reports by stable finding fingerprints
// without producing an aggregate UX score.
type ReportComparison struct {
	Fixed             []FindingDelta `json:"fixed"`
	New               []FindingDelta `json:"new"`
	Regressed         []FindingDelta `json:"regressed"`
	Unchanged         []FindingDelta `json:"unchanged"`
	Baseline          Metrics        `json:"baseline"`
	Current           Metrics        `json:"current"`
	Delta             MetricsDelta   `json:"delta"`
	Incompatibilities []string       `json:"incompatibilities"`
}

// CompareReports diffs the baseline report against the current one. The
// history callback loads earlier replay reports so a finding that reappears
// after disappearing is reported as regressed; history errors are returned.
func CompareReports(baseline, current Report, history func(reportID string) (Report, error)) (ReportComparison, error) {
	comparison := ReportComparison{
		Fixed: []FindingDelta{}, New: []FindingDelta{}, Regressed: []FindingDelta{}, Unchanged: []FindingDelta{},
		Baseline: ReportMetrics(baseline), Current: ReportMetrics(current),
		Incompatibilities: reportIncompatibilities(baseline, current),
	}
	baselineFindings := findingIndex(baseline.Findings)
	currentFindings := findingIndex(current.Findings)
	for fingerprint, finding := range baselineFindings {
		if _, ok := currentFindings[fingerprint]; !ok {
			comparison.Fixed = append(comparison.Fixed, findingDelta(fingerprint, finding))
		}
	}
	for fingerprint, finding := range currentFindings {
		if _, ok := baselineFindings[fingerprint]; ok {
			comparison.Unchanged = append(comparison.Unchanged, findingDelta(fingerprint, finding))
			continue
		}
		regressed, err := findingInHistory(baseline, fingerprint, history)
		if err != nil {
			return ReportComparison{}, err
		}
		if regressed {
			comparison.Regressed = append(comparison.Regressed, findingDelta(fingerprint, finding))
		} else {
			comparison.New = append(comparison.New, findingDelta(fingerprint, finding))
		}
	}
	for _, deltas := range [][]FindingDelta{comparison.Fixed, comparison.New, comparison.Regressed, comparison.Unchanged} {
		sortFindingDeltas(deltas)
	}
	comparison.Delta = MetricsDelta{
		Steps:        comparison.Current.Steps - comparison.Baseline.Steps,
		Returns:      comparison.Current.Returns - comparison.Baseline.Returns,
		Deadlocks:    comparison.Current.Deadlocks - comparison.Baseline.Deadlocks,
		RuleFindings: comparison.Current.RuleFindings - comparison.Baseline.RuleFindings,
		GoalChanged:  comparison.Current.GoalAchieved != comparison.Baseline.GoalAchieved,
	}
	return comparison, nil
}

func findingInHistory(report Report, fingerprint string, history func(reportID string) (Report, error)) (bool, error) {
	visited := map[string]bool{}
	for report.ReplayOfReportID != "" && !visited[report.ReplayOfReportID] {
		id := report.ReplayOfReportID
		visited[id] = true
		if history == nil {
			return false, nil
		}
		previous, err := history(id)
		if err != nil {
			return false, err
		}
		if _, exists := findingIndex(previous.Findings)[fingerprint]; exists {
			return true, nil
		}
		report = previous
	}
	return false, nil
}

func reportIncompatibilities(baseline, current Report) []string {
	result := []string{}
	if baseline.ScenarioID != current.ScenarioID || baseline.ScenarioVersion != current.ScenarioVersion {
		result = append(result, fmt.Sprintf("scenario: %s@%d != %s@%d", baseline.ScenarioID, baseline.ScenarioVersion, current.ScenarioID, current.ScenarioVersion))
	}
	if baseline.RulesVersion != current.RulesVersion {
		result = append(result, fmt.Sprintf("rules: %d != %d", baseline.RulesVersion, current.RulesVersion))
	}
	return result
}
