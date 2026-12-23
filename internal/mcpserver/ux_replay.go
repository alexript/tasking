package mcpserver

import (
	"context"

	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UXReplayInput struct {
	ReportID string `json:"report_id"`
}

type UXCriterionComparison ux.CriterionComparison

type UXReplayOutput struct {
	ReportID           string                  `json:"report_id"`
	ReplayOfReportID   string                  `json:"replay_of_report_id"`
	Paths              ux.ReportPaths          `json:"paths"`
	GoalAchieved       bool                    `json:"goal_achieved"`
	SourceGoalAchieved bool                    `json:"source_goal_achieved"`
	Criteria           []UXCriterionComparison `json:"criteria"`
	Steps              int                     `json:"steps"`
	EndReason          string                  `json:"end_reason"`
}

func (s *Server) registerUXReplayTool() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_replay", Description: "Replay a saved UX action log in a new isolated session"}, s.uxReplayTool)
}

func (s *Server) uxReplayTool(ctx context.Context, _ *mcp.CallToolRequest, input UXReplayInput) (*mcp.CallToolResult, UXReplayOutput, error) {
	outcome, err := ux.ReplayReport(ctx, s.UXSessions, s.Service.Root(), input.ReportID)
	if err != nil {
		return nil, UXReplayOutput{}, err
	}
	criteria := make([]UXCriterionComparison, 0, len(outcome.Criteria))
	for _, comparison := range outcome.Criteria {
		criteria = append(criteria, UXCriterionComparison(comparison))
	}
	return nil, UXReplayOutput{
		ReportID: outcome.Current.ID, ReplayOfReportID: outcome.Baseline.ID, Paths: outcome.Paths,
		GoalAchieved: outcome.Current.GoalAchieved, SourceGoalAchieved: outcome.Baseline.GoalAchieved,
		Criteria: criteria, Steps: len(outcome.Current.Steps), EndReason: outcome.Current.EndReason,
	}, nil
}
