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
	addTool(s.MCP, s.version, &mcp.Tool{
		Name:        "tasking_regression_plan_update",
		Description: "Update regression plan metadata and replace the full ordered case list, preserving passed case IDs; run history stays untouched",
	}, s.updateRegressionPlanTool)
	addTool(s.MCP, s.version, &mcp.Tool{
		Name:        "tasking_regression_plan_delete",
		Description: "Soft-delete a regression plan; repeated deletes return changed=false",
	}, s.deleteRegressionPlanTool)
	addTool(s.MCP, s.version, &mcp.Tool{
		Name:        "tasking_regression_plan_restore",
		Description: "Restore a soft-deleted regression plan; repeated restores return changed=false",
	}, s.restoreRegressionPlanTool)
	addTool(s.MCP, s.version, &mcp.Tool{
		Name:        "tasking_regression_run_record",
		Description: "Record an append-only regression run for a plan with per-case outcomes; unknown, duplicate, or missing cases and a stale plan version reject the whole run",
	}, s.recordRegressionRunTool)
}

type UpdateRegressionCaseInput struct {
	ID            domain.RegressionCaseID `json:"id,omitempty" jsonschema:"existing case ID to preserve across the update; empty generates a new case ID"`
	Title         string                  `json:"title"`
	Preconditions string                  `json:"preconditions,omitempty"`
	Steps         []string                `json:"steps,omitempty"`
	Expected      string                  `json:"expected,omitempty"`
	Priority      *int64                  `json:"priority,omitempty"`
	Enabled       *bool                   `json:"enabled,omitempty"`
}

type UpdateRegressionPlanInput struct {
	ID              domain.RegressionPlanID      `json:"id" jsonschema:"regression plan ID"`
	ExpectedVersion *storage.Version             `json:"expected_version,omitempty" jsonschema:"expected version of the plan file"`
	Title           *string                      `json:"title,omitempty"`
	Description     *string                      `json:"description,omitempty"`
	Cases           *[]UpdateRegressionCaseInput `json:"cases,omitempty" jsonschema:"full ordered case list replacing the current cases; omitted keeps the existing cases"`
}

type UpdateRegressionPlanOutput struct {
	Changed     bool                  `json:"changed"`
	Plan        RegressionPlanView    `json:"plan"`
	Markdown    string                `json:"markdown"`
	Version     storage.Version       `json:"version"`
	CaseSummary RegressionCaseSummary `json:"case_summary"`
}

type RegressionPlanMutationInput struct {
	ID              domain.RegressionPlanID `json:"id" jsonschema:"regression plan ID"`
	ExpectedVersion *storage.Version        `json:"expected_version,omitempty" jsonschema:"expected version of the plan file"`
}

type RegressionPlanChangedOutput struct {
	Changed bool               `json:"changed"`
	Plan    RegressionPlanView `json:"plan"`
	Version storage.Version    `json:"version"`
}

func (s *Server) updateRegressionCaseInputs(cases []UpdateRegressionCaseInput) []domain.RegressionCase {
	result := make([]domain.RegressionCase, 0, len(cases))
	for _, item := range cases {
		priority := int64(0)
		if item.Priority != nil {
			priority = *item.Priority
		}
		enabled := true
		if item.Enabled != nil {
			enabled = *item.Enabled
		}
		result = append(result, domain.RegressionCase{
			ID: item.ID, Title: item.Title, Preconditions: item.Preconditions,
			Steps: append([]string(nil), item.Steps...), Expected: item.Expected,
			Priority: priority, Enabled: enabled,
		})
	}
	return result
}

func (s *Server) updateRegressionPlanTool(ctx context.Context, _ *mcp.CallToolRequest, input UpdateRegressionPlanInput) (*mcp.CallToolResult, UpdateRegressionPlanOutput, error) {
	serviceInput := service.UpdateRegressionPlanInput{ExpectedVersion: input.ExpectedVersion}
	if input.Title != nil {
		title := *input.Title
		serviceInput.Title = &title
	}
	if input.Description != nil {
		description := *input.Description
		serviceInput.Description = &description
	}
	if input.Cases != nil {
		cases := s.updateRegressionCaseInputs(*input.Cases)
		serviceInput.Cases = &cases
	}
	changed, err := s.Service.UpdateRegressionPlan(ctx, input.ID, serviceInput)
	if err != nil {
		return nil, UpdateRegressionPlanOutput{}, domain.WithEntityID(domain.ID(input.ID), err)
	}
	plan, err := s.Service.GetRegressionPlan(input.ID)
	if err != nil {
		return nil, UpdateRegressionPlanOutput{}, domain.WithEntityID(domain.ID(input.ID), err)
	}
	view, err := s.regressionPlanView(plan)
	if err != nil {
		return nil, UpdateRegressionPlanOutput{}, err
	}
	markdown, err := storage.MarshalRegressionPlan(plan)
	if err != nil {
		return nil, UpdateRegressionPlanOutput{}, fmt.Errorf("marshal regression plan: %w", err)
	}
	return nil, UpdateRegressionPlanOutput{
		Changed:     changed,
		Plan:        view,
		Markdown:    string(markdown),
		Version:     view.Version,
		CaseSummary: regressionCaseSummary(plan.Cases),
	}, nil
}

func (s *Server) deleteRegressionPlanTool(ctx context.Context, _ *mcp.CallToolRequest, input RegressionPlanMutationInput) (*mcp.CallToolResult, RegressionPlanChangedOutput, error) {
	changed, err := s.Service.DeleteRegressionPlan(ctx, input.ID, input.ExpectedVersion)
	if err != nil {
		return nil, RegressionPlanChangedOutput{}, domain.WithEntityID(domain.ID(input.ID), err)
	}
	return nil, s.regressionPlanMutationOutput(input.ID, changed), nil
}

func (s *Server) restoreRegressionPlanTool(ctx context.Context, _ *mcp.CallToolRequest, input RegressionPlanMutationInput) (*mcp.CallToolResult, RegressionPlanChangedOutput, error) {
	changed, err := s.Service.RestoreRegressionPlan(ctx, input.ID, input.ExpectedVersion)
	if err != nil {
		return nil, RegressionPlanChangedOutput{}, domain.WithEntityID(domain.ID(input.ID), err)
	}
	return nil, s.regressionPlanMutationOutput(input.ID, changed), nil
}

func (s *Server) regressionPlanMutationOutput(id domain.RegressionPlanID, changed bool) RegressionPlanChangedOutput {
	output := RegressionPlanChangedOutput{Changed: changed}
	if plan, err := s.Service.GetRegressionPlan(id); err == nil {
		if view, viewErr := s.regressionPlanView(plan); viewErr == nil {
			output.Plan = view
			output.Version = view.Version
		}
	}
	return output
}

type RecordRegressionRunResultInput struct {
	CaseID domain.RegressionCaseID    `json:"case_id"`
	Status domain.RegressionRunStatus `json:"status" jsonschema:"pass, fail, blocked, skipped, or not_run"`
	Note   string                     `json:"note,omitempty"`
}

type RecordRegressionRunInput struct {
	PlanID          domain.RegressionPlanID          `json:"plan_id" jsonschema:"regression plan ID"`
	ExpectedVersion *storage.Version                 `json:"expected_version,omitempty" jsonschema:"expected version of the plan file"`
	StartedAt       *time.Time                       `json:"started_at,omitempty"`
	FinishedAt      *time.Time                       `json:"finished_at,omitempty"`
	Results         []RecordRegressionRunResultInput `json:"results"`
	Summary         string                           `json:"summary,omitempty"`
}

type RecordRegressionRunOutput struct {
	Run RegressionRunView `json:"run"`
}

func (s *Server) recordRegressionRunTool(ctx context.Context, _ *mcp.CallToolRequest, input RecordRegressionRunInput) (*mcp.CallToolResult, RecordRegressionRunOutput, error) {
	results := make([]domain.RegressionCaseResult, 0, len(input.Results))
	for _, item := range input.Results {
		results = append(results, domain.RegressionCaseResult{CaseID: item.CaseID, Status: item.Status, Note: item.Note})
	}
	recordInput := service.RecordRegressionRunInput{
		ExpectedVersion: input.ExpectedVersion,
		Results:         results,
		Summary:         input.Summary,
	}
	if input.StartedAt != nil {
		recordInput.StartedAt = *input.StartedAt
	}
	if input.FinishedAt != nil {
		recordInput.FinishedAt = *input.FinishedAt
	}
	recorded, err := s.Service.RecordRegressionRun(ctx, input.PlanID, recordInput)
	if err != nil {
		return nil, RecordRegressionRunOutput{}, domain.WithEntityID(domain.ID(input.PlanID), err)
	}
	return nil, RecordRegressionRunOutput{Run: s.regressionRunView(recorded.Run)}, nil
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
