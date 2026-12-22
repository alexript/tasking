package mcpserver

import (
	"context"
	"fmt"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ListRegressionPlansInput struct {
	EntityID       domain.ID `json:"entity_id,omitempty" jsonschema:"restrict plans to this task, subtask, or bug"`
	IncludeDeleted bool      `json:"include_deleted,omitempty" jsonschema:"include deleted plans"`
}

type RegressionCaseView struct {
	ID            domain.RegressionCaseID `json:"id"`
	Title         string                  `json:"title"`
	Preconditions string                  `json:"preconditions,omitempty"`
	Steps         []string                `json:"steps"`
	Expected      string                  `json:"expected"`
	Priority      int64                   `json:"priority"`
	Enabled       bool                    `json:"enabled"`
}

type RegressionRunView struct {
	ID            domain.RegressionRunID        `json:"id"`
	PlanID        domain.RegressionPlanID       `json:"plan_id"`
	EntityID      domain.ID                     `json:"entity_id"`
	PlanDigest    string                        `json:"plan_digest"`
	Counts        service.RegressionRunCounts   `json:"counts"`
	OverallStatus domain.RegressionRunStatus    `json:"overall_status"`
	Summary       string                        `json:"summary,omitempty"`
	Results       []domain.RegressionCaseResult `json:"results"`
	StartedAt     time.Time                     `json:"started_at"`
	FinishedAt    time.Time                     `json:"finished_at"`
	CreatedAt     time.Time                     `json:"created_at"`
}

type RegressionPlanView struct {
	ID          domain.RegressionPlanID `json:"id"`
	EntityID    domain.ID               `json:"entity_id"`
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	Cases       []RegressionCaseView    `json:"cases"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
	DeletedAt   *time.Time              `json:"deleted_at"`
	Version     storage.Version         `json:"version"`
	LatestRun   *RegressionRunView      `json:"latest_run,omitempty"`
}

type ListRegressionPlansOutput struct {
	EntityID       domain.ID            `json:"entity_id"`
	IncludeDeleted bool                 `json:"include_deleted"`
	Plans          []RegressionPlanView `json:"plans"`
}

type GetRegressionPlanInput struct {
	ID          domain.RegressionPlanID `json:"id" jsonschema:"regression plan ID"`
	IncludeRuns bool                    `json:"include_runs,omitempty" jsonschema:"include the full run history"`
}

type GetRegressionPlanOutput struct {
	Plan      RegressionPlanView  `json:"plan"`
	Markdown  string              `json:"markdown"`
	Version   storage.Version     `json:"version"`
	LatestRun *RegressionRunView  `json:"latest_run,omitempty"`
	Runs      []RegressionRunView `json:"runs,omitempty"`
}

func (s *Server) registerRegressionReadTools() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_regression_plan_list", Description: "List regression plans with cases, latest run, and counts"}, s.listRegressionPlansTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_regression_plan_get", Description: "Get a regression plan with cases, runs, and canonical Markdown"}, s.getRegressionPlanTool)
}

type CreateRegressionCaseInput struct {
	Title         string   `json:"title"`
	Preconditions string   `json:"preconditions,omitempty"`
	Steps         []string `json:"steps,omitempty"`
	Expected      string   `json:"expected,omitempty"`
	Priority      *int64   `json:"priority,omitempty"`
	Enabled       *bool    `json:"enabled,omitempty"`
}

type CreateRegressionPlanInput struct {
	EntityID    domain.ID                   `json:"entity_id" jsonschema:"task, subtask, or bug the plan belongs to"`
	Title       string                      `json:"title"`
	Description string                      `json:"description,omitempty"`
	Cases       []CreateRegressionCaseInput `json:"cases,omitempty"`
}

type RegressionCaseSummary struct {
	Total    int `json:"total"`
	Enabled  int `json:"enabled"`
	Disabled int `json:"disabled"`
}

type CreateRegressionPlanOutput struct {
	Plan        RegressionPlanView    `json:"plan"`
	Markdown    string                `json:"markdown"`
	Version     storage.Version       `json:"version"`
	CaseSummary RegressionCaseSummary `json:"case_summary"`
}

func (s *Server) registerRegressionWriteTools() {
	addTool(s.MCP, s.version, &mcp.Tool{
		Name:        "tasking_regression_plan_create",
		Description: "Create a regression plan with initial cases for an active task, subtask, or bug; invalid cases or an unknown or deleted target create no file",
	}, s.createRegressionPlanTool)
}

func (s *Server) createRegressionPlanTool(ctx context.Context, _ *mcp.CallToolRequest, input CreateRegressionPlanInput) (*mcp.CallToolResult, CreateRegressionPlanOutput, error) {
	cases := make([]domain.RegressionCase, 0, len(input.Cases))
	for _, item := range input.Cases {
		priority := int64(0)
		if item.Priority != nil {
			priority = *item.Priority
		}
		enabled := true
		if item.Enabled != nil {
			enabled = *item.Enabled
		}
		cases = append(cases, domain.RegressionCase{
			Title: item.Title, Preconditions: item.Preconditions,
			Steps: append([]string(nil), item.Steps...), Expected: item.Expected,
			Priority: priority, Enabled: enabled,
		})
	}
	plan, err := s.Service.CreateRegressionPlan(ctx, service.CreateRegressionPlanInput{
		EntityID: input.EntityID, Title: input.Title, Description: input.Description, Cases: cases,
	})
	if err != nil {
		return nil, CreateRegressionPlanOutput{}, domain.WithEntityID(input.EntityID, err)
	}
	view, err := s.regressionPlanView(plan)
	if err != nil {
		return nil, CreateRegressionPlanOutput{}, err
	}
	markdown, err := storage.MarshalRegressionPlan(plan)
	if err != nil {
		return nil, CreateRegressionPlanOutput{}, fmt.Errorf("marshal regression plan: %w", err)
	}
	return nil, CreateRegressionPlanOutput{
		Plan:        view,
		Markdown:    string(markdown),
		Version:     view.Version,
		CaseSummary: regressionCaseSummary(plan.Cases),
	}, nil
}

func regressionCaseSummary(cases []domain.RegressionCase) RegressionCaseSummary {
	summary := RegressionCaseSummary{Total: len(cases)}
	for _, item := range cases {
		if item.Enabled {
			summary.Enabled++
		} else {
			summary.Disabled++
		}
	}
	return summary
}

func (s *Server) regressionCaseViews(plan *domain.RegressionPlan) []RegressionCaseView {
	cases := make([]RegressionCaseView, 0, len(plan.Cases))
	for _, item := range plan.Cases {
		cases = append(cases, RegressionCaseView{
			ID: item.ID, Title: item.Title, Preconditions: item.Preconditions,
			Steps: append([]string(nil), item.Steps...), Expected: item.Expected,
			Priority: item.Priority, Enabled: item.Enabled,
		})
	}
	return cases
}

func (s *Server) regressionRunView(run *domain.RegressionRun) RegressionRunView {
	counts, overall := service.SummarizeRegressionRun(run)
	return RegressionRunView{
		ID: run.ID, PlanID: run.PlanID, EntityID: run.EntityID, PlanDigest: run.PlanDigest,
		Counts: counts, OverallStatus: overall, Summary: run.Summary,
		Results:   append([]domain.RegressionCaseResult(nil), run.Results...),
		StartedAt: run.StartedAt, FinishedAt: run.FinishedAt, CreatedAt: run.CreatedAt,
	}
}

func (s *Server) regressionPlanView(plan *domain.RegressionPlan) (RegressionPlanView, error) {
	version, err := s.Service.RegressionPlanVersion(plan.ID)
	if err != nil {
		return RegressionPlanView{}, err
	}
	view := RegressionPlanView{
		ID: plan.ID, EntityID: plan.EntityID, Title: plan.Title, Description: plan.Description,
		Cases:     s.regressionCaseViews(plan),
		CreatedAt: plan.CreatedAt, UpdatedAt: plan.UpdatedAt, DeletedAt: plan.DeletedAt,
		Version: version,
	}
	if latest, ok := s.Service.LatestRegressionRun(plan.ID); ok {
		latestView := s.regressionRunView(latest)
		view.LatestRun = &latestView
	}
	return view, nil
}

func (s *Server) listRegressionPlansTool(_ context.Context, _ *mcp.CallToolRequest, input ListRegressionPlansInput) (*mcp.CallToolResult, ListRegressionPlansOutput, error) {
	if err := s.Service.Reload(); err != nil {
		return nil, ListRegressionPlansOutput{}, err
	}
	plans := s.Service.ListRegressionPlans(input.EntityID, input.IncludeDeleted)
	output := ListRegressionPlansOutput{
		EntityID: input.EntityID, IncludeDeleted: input.IncludeDeleted, Plans: []RegressionPlanView{},
	}
	for _, plan := range plans {
		view, err := s.regressionPlanView(plan)
		if err != nil {
			return nil, ListRegressionPlansOutput{}, err
		}
		output.Plans = append(output.Plans, view)
	}
	return nil, output, nil
}

func (s *Server) getRegressionPlanTool(_ context.Context, _ *mcp.CallToolRequest, input GetRegressionPlanInput) (*mcp.CallToolResult, GetRegressionPlanOutput, error) {
	if err := s.Service.Reload(); err != nil {
		return nil, GetRegressionPlanOutput{}, err
	}
	plan, err := s.Service.GetRegressionPlan(input.ID)
	if err != nil {
		return nil, GetRegressionPlanOutput{}, domain.WithEntityID(domain.ID(input.ID), err)
	}
	view, err := s.regressionPlanView(plan)
	if err != nil {
		return nil, GetRegressionPlanOutput{}, err
	}
	markdown, err := storage.MarshalRegressionPlan(plan)
	if err != nil {
		return nil, GetRegressionPlanOutput{}, fmt.Errorf("marshal regression plan: %w", err)
	}
	output := GetRegressionPlanOutput{Plan: view, Markdown: string(markdown), Version: view.Version, LatestRun: view.LatestRun}
	if input.IncludeRuns {
		output.Runs = []RegressionRunView{}
		for _, run := range s.Service.ListRegressionRuns(input.ID) {
			output.Runs = append(output.Runs, s.regressionRunView(run))
		}
	}
	return nil, output, nil
}
