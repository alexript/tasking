package mcpserver

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UXStartInput struct {
	PersonaID  string `json:"persona_id" jsonschema:"persona ID from .tasking/ux/personas"`
	ScenarioID string `json:"scenario_id" jsonschema:"scenario ID from .tasking/ux/scenarios"`
	Width      int    `json:"width,omitempty" jsonschema:"initial terminal width"`
	Height     int    `json:"height,omitempty" jsonschema:"initial terminal height"`
	MaxSteps   int    `json:"max_steps,omitempty" jsonschema:"maximum actions; zero uses the scenario value"`
}

type UXStartOutput struct {
	SessionID       string               `json:"session_id"`
	Goal            string               `json:"goal"`
	SuccessCriteria []ux.SuccessCriteria `json:"success_criteria"`
	MaxSteps        int                  `json:"max_steps"`
	Snapshot        ux.UXSnapshot        `json:"snapshot"`
}

type UXActionInput struct {
	SessionID   string           `json:"session_id"`
	Expectation string           `json:"expectation"`
	Key         *ux.KeyAction    `json:"key,omitempty"`
	Text        *ux.TextAction   `json:"text,omitempty"`
	Click       *ux.ClickAction  `json:"click,omitempty"`
	Resize      *ux.ResizeAction `json:"resize,omitempty"`
}

type UXActionOutput struct {
	Number       int              `json:"number"`
	Snapshot     ux.UXSnapshot    `json:"snapshot"`
	StateChanges []ux.StateChange `json:"state_changes"`
	LimitReached bool             `json:"limit_reached"`
}

type UXObserveInput struct {
	SessionID  string `json:"session_id"`
	Category   string `json:"category"`
	Severity   string `json:"severity"`
	Expected   string `json:"expected"`
	Actual     string `json:"actual"`
	Impact     string `json:"impact"`
	ControlID  string `json:"control_id,omitempty"`
	Suggestion string `json:"suggestion,omitempty"`
}

type UXFinishInput struct {
	SessionID        string `json:"session_id"`
	Summary          string `json:"summary"`
	GoalAchieved     bool   `json:"goal_achieved"`
	ReplayOfReportID string `json:"replay_of_report_id,omitempty"`
}

type UXFinishCounters struct {
	Steps          int `json:"steps"`
	Findings       int `json:"findings"`
	Criteria       int `json:"criteria"`
	FailedCriteria int `json:"failed_criteria"`
}

type UXFinishOutput struct {
	ReportID     string           `json:"report_id"`
	Paths        ux.ReportPaths   `json:"paths"`
	Findings     []ux.Finding     `json:"findings"`
	Counters     UXFinishCounters `json:"counters"`
	GoalAchieved bool             `json:"goal_achieved"`
	EndReason    string           `json:"end_reason"`
}

func (s *Server) registerUXTools() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_start", Description: "Start an isolated interactive UX research session"}, s.uxStartTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_action", Description: "Perform exactly one key, text, click, or resize action"}, s.uxActionTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_observe", Description: "Record an evidence-backed UX finding"}, s.uxObserveTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_finish", Description: "Finish the UX session and save its report"}, s.uxFinishTool)
}

func (s *Server) uxStartTool(_ context.Context, _ *mcp.CallToolRequest, input UXStartInput) (*mcp.CallToolResult, UXStartOutput, error) {
	persona, err := ux.LoadPersona(s.Service.Root(), input.PersonaID)
	if err != nil {
		return nil, UXStartOutput{}, err
	}
	scenario, err := ux.LoadScenario(s.Service.Root(), input.ScenarioID)
	if err != nil {
		return nil, UXStartOutput{}, err
	}
	ctx := s.uxContext
	if ctx == nil {
		ctx = context.Background()
	}
	session, err := s.UXSessions.Start(ctx, scenario, persona, ux.SessionOptions{
		Width: input.Width, Height: input.Height, MaxSteps: input.MaxSteps,
	})
	if err != nil {
		return nil, UXStartOutput{}, err
	}
	return nil, UXStartOutput{
		SessionID: session.ID, Goal: scenario.Goal, SuccessCriteria: scenario.SuccessCriteria,
		MaxSteps: session.Scenario.MaxSteps, Snapshot: session.Initial,
	}, nil
}

func (s *Server) uxActionTool(ctx context.Context, _ *mcp.CallToolRequest, input UXActionInput) (*mcp.CallToolResult, UXActionOutput, error) {
	step, err := s.UXSessions.Action(ctx, input.SessionID, input.Expectation, ux.Action{
		Key: input.Key, Text: input.Text, Click: input.Click, Resize: input.Resize,
	})
	if err != nil {
		return nil, UXActionOutput{}, err
	}
	return nil, UXActionOutput{
		Number: step.Number, Snapshot: *step.After, StateChanges: step.StateChanges, LimitReached: step.LimitReached,
	}, nil
}

func (s *Server) uxObserveTool(ctx context.Context, _ *mcp.CallToolRequest, input UXObserveInput) (*mcp.CallToolResult, ux.Finding, error) {
	finding, err := s.UXSessions.Observe(ctx, input.SessionID, ux.Observation{
		Category: input.Category, Severity: input.Severity, Expected: input.Expected, Actual: input.Actual,
		Impact: input.Impact, ControlID: input.ControlID, Suggestion: input.Suggestion,
	})
	if err != nil {
		return nil, ux.Finding{}, err
	}
	return nil, finding, nil
}

func (s *Server) uxFinishTool(ctx context.Context, _ *mcp.CallToolRequest, input UXFinishInput) (*mcp.CallToolResult, UXFinishOutput, error) {
	session, err := s.UXSessions.Finish(ctx, input.SessionID)
	if err != nil {
		return nil, UXFinishOutput{}, err
	}
	report := buildUXReport(session, input.Summary, input.GoalAchieved)
	report.ReplayOfReportID = input.ReplayOfReportID
	paths, err := ux.NewStore(s.Service.Root()).Save(report)
	if err != nil {
		return nil, UXFinishOutput{}, err
	}
	failed := 0
	for _, criterion := range report.Criteria {
		if !criterion.Achieved {
			failed++
		}
	}
	return nil, UXFinishOutput{
		ReportID: report.ID, Paths: paths, Findings: report.Findings,
		Counters:     UXFinishCounters{Steps: len(report.Steps), Findings: len(report.Findings), Criteria: len(report.Criteria), FailedCriteria: failed},
		GoalAchieved: report.GoalAchieved, EndReason: report.EndReason,
	}, nil
}

func buildUXReport(session ux.Session, summary string, goalAchieved bool) ux.Report {
	report := ux.Report{
		ID: "RPT-" + strings.TrimPrefix(session.ID, "UXS-"), ReportVersion: ux.CurrentReportVersion,
		PersonaID: session.PersonaID, ScenarioID: session.Scenario.ID, ScenarioVersion: session.Scenario.Version,
		FixtureVersion: session.Scenario.Fixture.Version, RulesVersion: ux.CurrentRulesVersion,
		StartedAt: session.StartedAt, FinishedAt: session.FinishedAt, Summary: summary,
		GoalAchieved: goalAchieved, EndReason: session.EndReason, InitialSnapshot: &session.Initial,
		FinalSnapshot: session.Final, Steps: session.Steps, Findings: append([]ux.Finding{}, session.Findings...),
		Events: []ux.ServiceEvent{},
	}
	report.Evidence = uxReportEvidence(report)
	report.Criteria = evaluateSuccessCriteria(session.Scenario.SuccessCriteria, session.Final, session.Steps)
	report.Findings = append(report.Findings, ux.NewRuleEngine().Evaluate(report)...)
	return report
}

func uxReportEvidence(report ux.Report) []ux.Evidence {
	evidence := []ux.Evidence{{ID: "screen-initial", Kind: "snapshot"}, {ID: "action-log", Kind: "steps"}}
	if report.FinalSnapshot != nil {
		evidence = append(evidence, ux.Evidence{ID: "screen-final", Kind: "snapshot"})
	}
	for _, step := range report.Steps {
		evidence = append(evidence,
			ux.Evidence{ID: fmt.Sprintf("screen-step-%06d-before", step.Number), Kind: "snapshot", StepNumber: step.Number},
			ux.Evidence{ID: fmt.Sprintf("screen-step-%06d-after", step.Number), Kind: "snapshot", StepNumber: step.Number},
		)
	}
	return evidence
}

func compactUXText(text string) string {
	return strings.Map(func(char rune) rune {
		if unicode.IsSpace(char) {
			return -1
		}
		return char
	}, text)
}

func evaluateSuccessCriteria(criteria []ux.SuccessCriteria, final *ux.UXSnapshot, steps []ux.Step) []ux.CriterionResult {
	results := make([]ux.CriterionResult, 0, len(criteria))
	for _, criterion := range criteria {
		result := ux.CriterionResult{CriterionID: criterion.ID}
		if final != nil {
			result.Achieved, result.Actual = evaluateCriterionAt(criterion, *final)
			result.EvidenceIDs = []string{"screen-final"}
		}
		if !result.Achieved {
			for _, step := range steps {
				for _, item := range []struct {
					snapshot *ux.UXSnapshot
					suffix   string
				}{{step.Before, "before"}, {step.After, "after"}} {
					if item.snapshot == nil {
						continue
					}
					achieved, actual := evaluateCriterionAt(criterion, *item.snapshot)
					if achieved {
						result.Achieved = true
						result.Actual = actual
						result.EvidenceIDs = []string{fmt.Sprintf("screen-step-%06d-%s", step.Number, item.suffix)}
						break
					}
				}
				if result.Achieved {
					break
				}
			}
		}
		results = append(results, result)
	}
	return results
}

func evaluateCriterionAt(criterion ux.SuccessCriteria, snapshot ux.UXSnapshot) (bool, string) {
	if criterion.ControlID == "" {
		actual := snapshot.Page
		achieved := criterion.Expected != "" && strings.Contains(compactUXText(snapshot.Text), compactUXText(criterion.Expected))
		return achieved, actual
	}
	for _, control := range snapshot.Controls {
		if control.ControlID != criterion.ControlID {
			continue
		}
		actual := control.Value
		if actual == "" {
			actual = control.Label
		}
		return control.Visible && (criterion.Expected == "" || strings.Contains(compactUXText(actual), compactUXText(criterion.Expected))), actual
	}
	return false, ""
}
