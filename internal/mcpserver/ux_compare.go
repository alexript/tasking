package mcpserver

import (
	"context"

	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UXCompareInput struct {
	BaselineReportID string `json:"baseline_report_id"`
	CurrentReportID  string `json:"current_report_id"`
}

type UXFindingComparison ux.FindingDelta

type UXMetrics ux.Metrics

type UXMetricsDelta ux.MetricsDelta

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
	comparison, err := ux.CompareReports(baseline, current, store.Load)
	if err != nil {
		return nil, UXCompareOutput{}, err
	}
	return nil, UXCompareOutput{
		Fixed:             findingComparisons(comparison.Fixed),
		New:               findingComparisons(comparison.New),
		Regressed:         findingComparisons(comparison.Regressed),
		Unchanged:         findingComparisons(comparison.Unchanged),
		Baseline:          UXMetrics(comparison.Baseline),
		Current:           UXMetrics(comparison.Current),
		Delta:             UXMetricsDelta(comparison.Delta),
		Incompatibilities: comparison.Incompatibilities,
	}, nil
}

func findingComparisons(deltas []ux.FindingDelta) []UXFindingComparison {
	result := make([]UXFindingComparison, 0, len(deltas))
	for _, delta := range deltas {
		result = append(result, UXFindingComparison(delta))
	}
	return result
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
