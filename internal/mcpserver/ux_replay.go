package mcpserver

import (
	"context"
	"fmt"

	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UXReplayInput struct {
	ReportID string `json:"report_id"`
}

type UXCriterionComparison struct {
	CriterionID      string `json:"criterion_id"`
	BaselineAchieved bool   `json:"baseline_achieved"`
	CurrentAchieved  bool   `json:"current_achieved"`
	BaselineActual   string `json:"baseline_actual,omitempty"`
	CurrentActual    string `json:"current_actual,omitempty"`
	Same             bool   `json:"same"`
}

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
	store := ux.NewStore(s.Service.Root())
	baseline, err := store.Load(input.ReportID)
	if err != nil {
		return nil, UXReplayOutput{}, err
	}
	scenario, err := ux.LoadScenario(s.Service.Root(), baseline.ScenarioID)
	if err != nil {
		return nil, UXReplayOutput{}, err
	}
	if scenario.Version != baseline.ScenarioVersion {
		return nil, UXReplayOutput{}, fmt.Errorf("incompatible scenario version %d, report uses %d", scenario.Version, baseline.ScenarioVersion)
	}
	if scenario.Fixture.Version != baseline.FixtureVersion {
		return nil, UXReplayOutput{}, fmt.Errorf("incompatible fixture version %d, report uses %d", scenario.Fixture.Version, baseline.FixtureVersion)
	}
	if baseline.RulesVersion != ux.CurrentRulesVersion {
		return nil, UXReplayOutput{}, fmt.Errorf("incompatible rules version %d, current %d", baseline.RulesVersion, ux.CurrentRulesVersion)
	}
	persona, err := ux.LoadPersona(s.Service.Root(), baseline.PersonaID)
	if err != nil {
		return nil, UXReplayOutput{}, err
	}
	options := ux.SessionOptions{}
	if baseline.InitialSnapshot != nil {
		options.Width = baseline.InitialSnapshot.Width
		options.Height = baseline.InitialSnapshot.Height
	}
	if len(baseline.Steps) > scenario.MaxSteps {
		options.MaxSteps = len(baseline.Steps)
	}
	session, err := s.UXSessions.Start(ctx, scenario, persona, options)
	if err != nil {
		return nil, UXReplayOutput{}, err
	}
	for _, recorded := range baseline.Steps {
		if _, err := s.UXSessions.Action(ctx, session.ID, recorded.Expectation, recorded.Action); err != nil {
			_ = s.UXSessions.Shutdown(context.Background())
			return nil, UXReplayOutput{}, fmt.Errorf("replay step %d: %w", recorded.Number, err)
		}
	}
	active, _ := s.UXSessions.Active()
	final := &active.Initial
	if len(active.Steps) > 0 {
		final = active.Steps[len(active.Steps)-1].After
	}
	criteria := evaluateSuccessCriteria(scenario.SuccessCriteria, final, active.Steps)
	goalAchieved := len(criteria) > 0
	for _, criterion := range criteria {
		goalAchieved = goalAchieved && criterion.Achieved
	}
	_, finished, err := s.uxFinishTool(ctx, nil, UXFinishInput{
		SessionID: session.ID, Summary: "Replay of " + baseline.ID,
		GoalAchieved: goalAchieved, ReplayOfReportID: baseline.ID,
	})
	if err != nil {
		return nil, UXReplayOutput{}, err
	}
	current, err := store.Load(finished.ReportID)
	if err != nil {
		return nil, UXReplayOutput{}, err
	}
	return nil, UXReplayOutput{
		ReportID: current.ID, ReplayOfReportID: baseline.ID, Paths: finished.Paths,
		GoalAchieved: current.GoalAchieved, SourceGoalAchieved: baseline.GoalAchieved,
		Criteria: compareReplayCriteria(baseline.Criteria, current.Criteria), Steps: len(current.Steps), EndReason: current.EndReason,
	}, nil
}

func compareReplayCriteria(baseline, current []ux.CriterionResult) []UXCriterionComparison {
	currentByID := map[string]ux.CriterionResult{}
	for _, criterion := range current {
		currentByID[criterion.CriterionID] = criterion
	}
	result := make([]UXCriterionComparison, 0, len(baseline))
	for _, criterion := range baseline {
		actual := currentByID[criterion.CriterionID]
		result = append(result, UXCriterionComparison{
			CriterionID: criterion.CriterionID, BaselineAchieved: criterion.Achieved, CurrentAchieved: actual.Achieved,
			BaselineActual: criterion.Actual, CurrentActual: actual.Actual, Same: criterion.Achieved == actual.Achieved,
		})
	}
	return result
}
