package mcpserver

import (
	"context"
	"fmt"
	"reflect"
	"sort"

	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UXCompareInput struct {
	BaselineReportID string `json:"baseline_report_id"`
	CurrentReportID  string `json:"current_report_id"`
}

type UXFindingComparison struct {
	Fingerprint string `json:"fingerprint"`
	FindingID   string `json:"finding_id"`
	ScenarioID  string `json:"scenario_id"`
}

type UXMetrics struct {
	GoalAchieved bool `json:"goal_achieved"`
	Steps        int  `json:"steps"`
	Returns      int  `json:"returns"`
	Deadlocks    int  `json:"deadlocks"`
	RuleFindings int  `json:"rule_findings"`
}

type UXMetricsDelta struct {
	Steps        int  `json:"steps"`
	Returns      int  `json:"returns"`
	Deadlocks    int  `json:"deadlocks"`
	RuleFindings int  `json:"rule_findings"`
	GoalChanged  bool `json:"goal_changed"`
}

type UXCompareOutput struct {
	Fixed             []UXFindingComparison `json:"fixed"`
	New               []UXFindingComparison `json:"new"`
	Regressed         []UXFindingComparison `json:"regressed"`
	Unchanged         []UXFindingComparison `json:"unchanged"`
	Baseline          UXMetrics             `json:"baseline"`
	Current           UXMetrics             `json:"current"`
	Delta             UXMetricsDelta        `json:"delta"`
	Incompatibilities []string              `json:"incompatibilities"`
}

func (s *Server) registerUXCompareTool() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_compare", Description: "Compare findings and metrics of two UX reports"}, s.uxCompareTool)
}

func (s *Server) uxCompareTool(_ context.Context, _ *mcp.CallToolRequest, input UXCompareInput) (*mcp.CallToolResult, UXCompareOutput, error) {
	store := ux.NewStore(s.Service.Root())
	baseline, err := loadComparisonReport(store, s.Service.Root(), input.BaselineReportID)
	if err != nil {
		return nil, UXCompareOutput{}, err
	}
	current, err := loadComparisonReport(store, s.Service.Root(), input.CurrentReportID)
	if err != nil {
		return nil, UXCompareOutput{}, err
	}
	baselineFindings := findingMap(baseline.Findings)
	currentFindings := findingMap(current.Findings)
	output := UXCompareOutput{
		Fixed: []UXFindingComparison{}, New: []UXFindingComparison{}, Regressed: []UXFindingComparison{}, Unchanged: []UXFindingComparison{},
		Baseline: reportMetrics(baseline), Current: reportMetrics(current), Incompatibilities: reportIncompatibilities(baseline, current),
	}
	for fingerprint, finding := range baselineFindings {
		if _, exists := currentFindings[fingerprint]; !exists {
			output.Fixed = append(output.Fixed, comparisonFor(fingerprint, finding))
		}
	}
	for fingerprint, finding := range currentFindings {
		if baselineFinding, exists := baselineFindings[fingerprint]; exists {
			output.Unchanged = append(output.Unchanged, comparisonFor(fingerprint, baselineFinding))
			continue
		}
		regressed, err := findingInHistory(store, baseline, fingerprint)
		if err != nil {
			return nil, UXCompareOutput{}, err
		}
		if regressed {
			output.Regressed = append(output.Regressed, comparisonFor(fingerprint, finding))
		} else {
			output.New = append(output.New, comparisonFor(fingerprint, finding))
		}
	}
	for _, findings := range [][]UXFindingComparison{output.Fixed, output.New, output.Regressed, output.Unchanged} {
		sort.Slice(findings, func(i, j int) bool { return findings[i].Fingerprint < findings[j].Fingerprint })
	}
	output.Delta = UXMetricsDelta{
		Steps:        output.Current.Steps - output.Baseline.Steps,
		Returns:      output.Current.Returns - output.Baseline.Returns,
		Deadlocks:    output.Current.Deadlocks - output.Baseline.Deadlocks,
		RuleFindings: output.Current.RuleFindings - output.Baseline.RuleFindings,
		GoalChanged:  output.Current.GoalAchieved != output.Baseline.GoalAchieved,
	}
	return nil, output, nil
}

func loadComparisonReport(store *ux.Store, projectRoot, id string) (ux.Report, error) {
	report, err := store.Load(id)
	if err == nil {
		return report, nil
	}
	baseline, baselineErr := ux.NewBaselineStore(projectRoot).Load(id)
	if baselineErr != nil {
		return ux.Report{}, err
	}
	return baseline.Report, nil
}

func findingMap(findings []ux.Finding) map[string]ux.Finding {
	result := map[string]ux.Finding{}
	for _, finding := range findings {
		fingerprint := finding.Fingerprint
		if fingerprint == "" {
			fingerprint = ux.FingerprintFinding(finding)
		}
		result[fingerprint] = finding
	}
	return result
}

func comparisonFor(fingerprint string, finding ux.Finding) UXFindingComparison {
	return UXFindingComparison{Fingerprint: fingerprint, FindingID: finding.ID, ScenarioID: finding.ScenarioID}
}

func findingInHistory(store *ux.Store, report ux.Report, fingerprint string) (bool, error) {
	visited := map[string]bool{}
	for report.ReplayOfReportID != "" && !visited[report.ReplayOfReportID] {
		id := report.ReplayOfReportID
		visited[id] = true
		previous, err := store.Load(id)
		if err != nil {
			return false, err
		}
		if _, exists := findingMap(previous.Findings)[fingerprint]; exists {
			return true, nil
		}
		report = previous
	}
	return false, nil
}

func reportMetrics(report ux.Report) UXMetrics {
	metrics := UXMetrics{GoalAchieved: report.GoalAchieved, Steps: len(report.Steps)}
	for _, finding := range report.Findings {
		if finding.Origin == ux.FindingOriginRule {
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

func actionsEqual(left, right ux.Action) bool {
	return reflect.DeepEqual(left.Canonical(), right.Canonical())
}

func reportIncompatibilities(baseline, current ux.Report) []string {
	result := []string{}
	if baseline.ScenarioID != current.ScenarioID || baseline.ScenarioVersion != current.ScenarioVersion {
		result = append(result, fmt.Sprintf("scenario: %s@%d != %s@%d", baseline.ScenarioID, baseline.ScenarioVersion, current.ScenarioID, current.ScenarioVersion))
	}
	if baseline.RulesVersion != current.RulesVersion {
		result = append(result, fmt.Sprintf("rules: %d != %d", baseline.RulesVersion, current.RulesVersion))
	}
	return result
}
