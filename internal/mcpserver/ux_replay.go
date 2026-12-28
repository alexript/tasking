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
	ServerStale        bool                    `json:"server_stale"`
	Warning            string                  `json:"warning,omitempty"`
}

func (s *Server) registerUXReplayTool() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_replay", Description: "Replay a saved UX action log or versioned baseline in a new isolated session"}, s.uxReplayTool)
}

func (s *Server) uxReplayTool(ctx context.Context, _ *mcp.CallToolRequest, input UXReplayInput) (*mcp.CallToolResult, UXReplayOutput, error) {
	s.logger.Info("ux replay started", "report_id", input.ReportID)
	progress := func(completed, total int) {
		if completed == total || completed%10 == 0 {
			s.logger.Info("ux replay progress", "report_id", input.ReportID, "step", completed, "total", total)
		}
	}
	outcome, err := ux.ReplayReportWithProgress(ctx, s.UXSessions, s.Service.Root(), input.ReportID, progress)
	if err != nil {
		s.logger.Info("ux replay failed", "report_id", input.ReportID, "error", err)
		return nil, UXReplayOutput{}, err
	}
	s.logger.Info("ux replay finished", "report_id", input.ReportID, "steps", len(outcome.Current.Steps), "end_reason", outcome.Current.EndReason, "goal_achieved", outcome.Current.GoalAchieved)
	criteria := make([]UXCriterionComparison, 0, len(outcome.Criteria))
	for _, comparison := range outcome.Criteria {
		criteria = append(criteria, UXCriterionComparison(comparison))
	}
	info := s.serverInfo()
	return nil, UXReplayOutput{
		ReportID: outcome.Current.ID, ReplayOfReportID: outcome.Baseline.ID, Paths: outcome.Paths,
		GoalAchieved: outcome.Current.GoalAchieved, SourceGoalAchieved: outcome.Baseline.GoalAchieved,
		Criteria: criteria, Steps: len(outcome.Current.Steps), EndReason: outcome.Current.EndReason,
		ServerStale: info.ServerStale, Warning: staleServerWarning(info),
	}, nil
}

// staleServerWarning surfaces the staleness hint on UX tool results so an
// operator refreshing baselines sees that the running binary predates the
// project HEAD; an empty string means the server is fresh or undetermined.
func staleServerWarning(info ServerInfoOutput) string {
	if info.ServerStale {
		return info.Hint
	}
	return ""
}
