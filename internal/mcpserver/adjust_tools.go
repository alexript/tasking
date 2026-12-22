package mcpserver

import (
	"context"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type AdjustPriorityChange struct {
	ID              domain.ID        `json:"id"`
	Priority        *int64           `json:"priority"`
	ExpectedVersion *storage.Version `json:"expected_version,omitempty" jsonschema:"expected version of the entity"`
}

type AdjustPrioritiesInput struct {
	Changes           []AdjustPriorityChange `json:"changes,omitempty"`
	RecommendationIDs []string               `json:"recommendation_ids,omitempty" jsonschema:"apply recommendations from tasking_analyze_priorities instead of explicit changes"`
	DryRun            *bool                  `json:"dry_run,omitempty" jsonschema:"defaults to true; false applies the batch atomically"`
}

type AdjustPriorityEntityChange struct {
	Entity           EntityView            `json:"entity"`
	PreviousPriority int64                 `json:"previous_priority"`
	Priority         int64                 `json:"priority"`
	Before           query.PriorityMetrics `json:"before"`
	After            query.PriorityMetrics `json:"after"`
	NoOp             bool                  `json:"no_op"`
	RecommendationID string                `json:"recommendation_id,omitempty"`
}

type AdjustPrioritiesOutput struct {
	DryRun  bool                         `json:"dry_run"`
	Preview []AdjustPriorityEntityChange `json:"preview"`
	NoOps   []AdjustPriorityEntityChange `json:"no_ops"`
	Applied []AdjustPriorityEntityChange `json:"applied"`
	Ranking query.PriorityChangePreview  `json:"ranking"`
}

func (s *Server) registerAdjustPrioritiesTool() {
	addTool(s.MCP, s.version, &mcp.Tool{
		Name:        "tasking_adjust_priorities",
		Description: "Preview or atomically apply a batch of priority changes; dry_run defaults to true and any stale version or invalid item rejects the whole batch",
	}, s.adjustPrioritiesTool)
}

func (s *Server) adjustPrioritiesTool(ctx context.Context, _ *mcp.CallToolRequest, input AdjustPrioritiesInput) (*mcp.CallToolResult, AdjustPrioritiesOutput, error) {
	dryRun := input.DryRun == nil || *input.DryRun
	serviceInput := service.PriorityChangePlanInput{RecommendationIDs: input.RecommendationIDs}
	for _, change := range input.Changes {
		serviceInput.Changes = append(serviceInput.Changes, service.PriorityChange{
			ID: change.ID, Priority: change.Priority, ExpectedVersion: change.ExpectedVersion,
		})
	}
	if err := s.Service.Reload(); err != nil {
		return nil, AdjustPrioritiesOutput{}, err
	}
	plan, err := s.Service.PlanPriorityChanges(serviceInput)
	if err != nil {
		return nil, AdjustPrioritiesOutput{}, err
	}
	preview, err := s.Service.PreviewPriorityChanges(serviceInput)
	if err != nil {
		return nil, AdjustPrioritiesOutput{}, err
	}
	previewByID := map[domain.ID]query.EntityPriorityChangePreview{}
	for _, entry := range preview.Changes {
		previewByID[entry.ID] = entry
	}
	recommendations := map[domain.ID]string{}
	for _, change := range plan.Changes {
		recommendations[change.ID] = change.RecommendationID
	}
	for _, change := range plan.NoOps {
		recommendations[change.ID] = change.RecommendationID
	}
	output := AdjustPrioritiesOutput{
		DryRun:  dryRun,
		Preview: []AdjustPriorityEntityChange{},
		NoOps:   []AdjustPriorityEntityChange{},
		Applied: []AdjustPriorityEntityChange{},
		Ranking: preview,
	}
	build := func(id domain.ID, noOp bool) AdjustPriorityEntityChange {
		entry := AdjustPriorityEntityChange{NoOp: noOp, RecommendationID: recommendations[id]}
		if entity, err := s.Service.Get(id); err == nil {
			entry.Entity = s.entityView(entity, false)
		}
		if metrics, ok := previewByID[id]; ok {
			entry.Before = metrics.Before
			entry.After = metrics.After
			entry.PreviousPriority = metrics.Before.Priority
			entry.Priority = metrics.After.Priority
		}
		return entry
	}
	if dryRun {
		for _, change := range plan.Changes {
			output.Preview = append(output.Preview, build(change.ID, false))
		}
		for _, change := range plan.NoOps {
			output.NoOps = append(output.NoOps, build(change.ID, true))
		}
		return nil, output, nil
	}
	result, err := s.Service.ApplyPriorityChanges(ctx, serviceInput)
	if err != nil {
		return nil, AdjustPrioritiesOutput{}, err
	}
	for _, applied := range result.Applied {
		entry := build(applied.ID, false)
		entry.Entity.Version = applied.Version
		output.Applied = append(output.Applied, entry)
	}
	for _, noOp := range result.NoOps {
		output.NoOps = append(output.NoOps, build(noOp.ID, true))
	}
	return nil, output, nil
}
