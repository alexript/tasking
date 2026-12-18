package mcpserver

import (
	"context"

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

func (s *Server) registerUXTools() {
	addTool(s.MCP, &mcp.Tool{Name: "tasking_ux_start", Description: "Start an isolated interactive UX research session"}, s.uxStartTool)
	addTool(s.MCP, &mcp.Tool{Name: "tasking_ux_action", Description: "Perform exactly one key, text, click, or resize action"}, s.uxActionTool)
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
