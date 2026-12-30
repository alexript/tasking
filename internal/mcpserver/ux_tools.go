package mcpserver

import (
	"context"
	"fmt"
	"time"

	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UXStartInput struct {
	PersonaID          string `json:"persona_id" jsonschema:"persona ID from .tasking/ux/personas"`
	ScenarioID         string `json:"scenario_id" jsonschema:"scenario ID from .tasking/ux/scenarios"`
	Width              int    `json:"width,omitempty" jsonschema:"initial terminal width"`
	Height             int    `json:"height,omitempty" jsonschema:"initial terminal height"`
	MaxSteps           int    `json:"max_steps,omitempty" jsonschema:"maximum actions; zero uses the scenario value"`
	IdleTimeoutSeconds int    `json:"idle_timeout_seconds,omitempty" jsonschema:"inactivity limit in seconds; zero uses the 300-second default"`
	Locale             string `json:"locale,omitempty" jsonschema:"interface locale for the session; overrides the scenario locale, defaults to en-US"`
}

type UXStartOutput struct {
	SessionID          string               `json:"session_id"`
	Goal               string               `json:"goal"`
	SuccessCriteria    []ux.SuccessCriteria `json:"success_criteria"`
	MaxSteps           int                  `json:"max_steps"`
	IdleTimeoutSeconds int                  `json:"idle_timeout_seconds"`
	Snapshot           ux.UXSnapshot        `json:"snapshot"`
}

type UXActionInput struct {
	SessionID    string                 `json:"session_id"`
	Expectation  string                 `json:"expectation"`
	Key          *ux.KeyAction          `json:"key,omitempty"`
	Text         *ux.TextAction         `json:"text,omitempty"`
	Click        *ux.ClickAction        `json:"click,omitempty"`
	Resize       *ux.ResizeAction       `json:"resize,omitempty"`
	StorageWrite *ux.StorageWriteAction `json:"storage_write,omitempty"`
	Restart      *ux.RestartAction      `json:"restart,omitempty"`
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
	GoalAchieved     bool   `json:"goal_achieved" jsonschema:"agent claim of goal completion; the saved report and output compute goal_achieved from evaluated success criteria (non-empty and all achieved), with warning when the claim differs"`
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
	Warning      string           `json:"warning,omitempty"`
}

func (s *Server) registerUXTools() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_start", Description: "Start an isolated interactive UX research session. The response reports idle_timeout_seconds (default 300); every action and observation resets the timer. After an idle timeout, action and observe errors include end_reason and report_id; call tasking_ux_finish to save the report."}, s.uxStartTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_action", Description: "Perform exactly one key, text, click, resize, storage_write, or restart action"}, s.uxActionTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_observe", Description: "Record an evidence-backed UX finding"}, s.uxObserveTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_finish", Description: "Finish the UX session and save its report; goal_achieved is computed from success criteria (non-empty and all achieved), matching ux_replay, and warning reports any mismatch with the goal_achieved input claim"}, s.uxFinishTool)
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
		IdleTimeout: time.Duration(input.IdleTimeoutSeconds) * time.Second, Locale: input.Locale,
	})
	if err != nil {
		return nil, UXStartOutput{}, err
	}
	return nil, UXStartOutput{
		SessionID: session.ID, Goal: scenario.Goal, SuccessCriteria: scenario.SuccessCriteria,
		MaxSteps: session.Scenario.MaxSteps, IdleTimeoutSeconds: int(session.IdleTimeout / time.Second), Snapshot: session.Initial,
	}, nil
}

func (s *Server) uxActionTool(ctx context.Context, _ *mcp.CallToolRequest, input UXActionInput) (*mcp.CallToolResult, UXActionOutput, error) {
	step, err := s.UXSessions.Action(ctx, input.SessionID, input.Expectation, ux.Action{
		Key: input.Key, Text: input.Text, Click: input.Click, Resize: input.Resize, StorageWrite: input.StorageWrite, Restart: input.Restart,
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
	report := ux.BuildReport(session, input.Summary)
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
	warning := ""
	if input.GoalAchieved != report.GoalAchieved {
		warning = fmt.Sprintf("goal_achieved input claim (%t) differs from evaluated criteria result (%t; failed criteria: %d); report and output use the evaluated result",
			input.GoalAchieved, report.GoalAchieved, failed)
	}
	return nil, UXFinishOutput{
		ReportID: report.ID, Paths: paths, Findings: report.Findings,
		Counters:     UXFinishCounters{Steps: len(report.Steps), Findings: len(report.Findings), Criteria: len(report.Criteria), FailedCriteria: failed},
		GoalAchieved: report.GoalAchieved, EndReason: report.EndReason, Warning: warning,
	}, nil
}
