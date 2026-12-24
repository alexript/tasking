package mcpserver

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type DecomposeSubtaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Priority    *int64 `json:"priority,omitempty"`
	DependsOn   []int  `json:"depends_on,omitempty" jsonschema:"indexes of other subtasks in this batch"`
}

type DecomposeTaskInput struct {
	ID              domain.ID               `json:"id" jsonschema:"task or subtask ID to decompose"`
	ExpectedVersion *storage.Version        `json:"expected_version,omitempty" jsonschema:"expected version of the parent task, or of the source subtask when decomposing a subtask"`
	Refinement      string                  `json:"refinement,omitempty" jsonschema:"the same refinement text used for tasking_plan_decomposition, so the plan fingerprint can be reproduced"`
	Fingerprint     string                  `json:"fingerprint,omitempty" jsonschema:"plan fingerprint from tasking_plan_decomposition; an empty subtasks list applies the planned drafts"`
	Subtasks        []DecomposeSubtaskInput `json:"subtasks,omitempty"`
	SourceResult    *string                 `json:"source_result,omitempty" jsonschema:"result text recorded on the source subtask when a subtask is decomposed; defaults to Decomposed"`
	DryRun          *bool                   `json:"dry_run,omitempty" jsonschema:"defaults to true; false creates the whole batch atomically"`
}

type DecomposeSubtaskPreview struct {
	Index         int          `json:"index"`
	Title         string       `json:"title"`
	Description   string       `json:"description"`
	Priority      int64        `json:"priority"`
	DependsOn     []int        `json:"depends_on"`
	Action        string       `json:"action"`
	ExistingID    domain.ID    `json:"existing_id,omitempty"`
	ExistingState domain.State `json:"existing_state,omitempty"`
}

type DecomposeImpact struct {
	ParentLeavesPickWork bool         `json:"parent_leaves_pick_work"`
	ProjectedChildren    int          `json:"projected_children"`
	ProjectedParentState domain.State `json:"projected_parent_state"`
}

type DecomposeTaskOutput struct {
	DryRun        bool                      `json:"dry_run"`
	Source        EntityView                `json:"source"`
	Parent        EntityView                `json:"parent"`
	Fingerprint   string                    `json:"fingerprint"`
	Planned       []DecomposeSubtaskPreview `json:"planned"`
	Created       []EntityView              `json:"created"`
	ParentMetrics query.PriorityMetrics     `json:"parent_metrics"`
	Impact        DecomposeImpact           `json:"impact"`
}

func (s *Server) registerDecomposeTaskTool() {
	addTool(s.MCP, s.version, &mcp.Tool{
		Name:        "tasking_decompose_task",
		Description: "Preview or atomically create subtasks from a decomposition plan; accepts an active task or a childless subtask, decomposing a subtask creates sibling subtasks under its parent task and completes the source subtask with a decomposition result; dry_run defaults to true, a repeated apply of the same plan creates no duplicates, and dedup markers matching several existing subtasks are reported as conflicts",
	}, s.decomposeTaskTool)
}

func decomposeMarker(fingerprint string, index int) string {
	return fmt.Sprintf("<!-- tasking-decompose:fingerprint=%s:index=%d -->", fingerprint, index)
}

func (s *Server) decomposeTaskTool(ctx context.Context, _ *mcp.CallToolRequest, input DecomposeTaskInput) (*mcp.CallToolResult, DecomposeTaskOutput, error) {
	dryRun := input.DryRun == nil || *input.DryRun
	if err := s.Service.Reload(); err != nil {
		return nil, DecomposeTaskOutput{}, err
	}
	plan, _, err := s.Service.PlanDecomposition(input.ID, query.DecompositionOptions{Refinement: input.Refinement})
	if err != nil {
		return nil, DecomposeTaskOutput{}, err
	}
	if input.Fingerprint != "" && input.Fingerprint != plan.Fingerprint {
		return nil, DecomposeTaskOutput{}, fmt.Errorf(
			"plan fingerprint does not match the current entity %s; re-run tasking_plan_decomposition (current plan fingerprint %s, pass the same refinement used for planning)", input.ID, plan.Fingerprint)
	}
	usePlanDrafts := len(input.Subtasks) == 0
	if usePlanDrafts && input.Fingerprint == "" {
		return nil, DecomposeTaskOutput{}, fmt.Errorf("provide subtasks or a plan fingerprint from tasking_plan_decomposition")
	}
	source, err := s.Service.Get(input.ID)
	if err != nil {
		return nil, DecomposeTaskOutput{}, err
	}
	batchParentID := input.ID
	if source.Kind == domain.KindSubtask {
		batchParentID = source.ParentID
	}
	parent, err := s.Service.Get(batchParentID)
	if err != nil {
		return nil, DecomposeTaskOutput{}, err
	}
	metrics, err := s.Service.PriorityMetrics(batchParentID, query.PriorityMetricsOptions{})
	if err != nil {
		return nil, DecomposeTaskOutput{}, err
	}

	type draftSource struct {
		title       string
		description string
		priority    int64
		dependsOn   []int
	}
	drafts := make([]service.SubtaskBatchDraft, 0, len(input.Subtasks))
	sources := make([]draftSource, 0, len(input.Subtasks))
	appendDraft := func(index int, title, description string, priority int64, dependsOn []int) {
		draftPriority := priority
		drafts = append(drafts, service.SubtaskBatchDraft{
			Title: title, Description: description, Priority: &draftPriority, DependsOn: dependsOn,
			Marker: decomposeMarker(plan.Fingerprint, index),
		})
		sources = append(sources, draftSource{title: title, description: description, priority: priority, dependsOn: dependsOn})
	}
	if usePlanDrafts {
		for index, draft := range plan.Drafts {
			appendDraft(index, draft.Title, draft.Description, draft.Priority, nil)
		}
	} else {
		for index, subtask := range input.Subtasks {
			priority := source.Priority
			if subtask.Priority != nil {
				priority = *subtask.Priority
			}
			appendDraft(index, subtask.Title, subtask.Description, priority, subtask.DependsOn)
		}
	}

	entities := s.Service.Entities()
	children := domain.ActiveChildren(entities, batchParentID)
	sort.Slice(children, func(i, j int) bool { return children[i].ID < children[j].ID })
	matchExisting := func(marker string) []*domain.Entity {
		var matches []*domain.Entity
		for _, child := range children {
			if child != nil && strings.Contains(child.Description, marker) {
				matches = append(matches, child)
			}
		}
		return matches
	}
	output := DecomposeTaskOutput{
		DryRun:        dryRun,
		Fingerprint:   plan.Fingerprint,
		Planned:       []DecomposeSubtaskPreview{},
		Created:       []EntityView{},
		ParentMetrics: metrics,
	}
	output.Source = s.entityView(source, false)
	output.Parent = s.entityView(parent, false)

	pending := 0
	for index, draft := range drafts {
		preview := DecomposeSubtaskPreview{
			Index: index, Title: sources[index].title, Description: sources[index].description,
			Priority: sources[index].priority, DependsOn: append([]int(nil), sources[index].dependsOn...),
			Action: "create",
		}
		if existing := matchExisting(draft.Marker); len(existing) > 0 {
			preview.ExistingID = existing[0].ID
			preview.ExistingState = domain.EntityState(entities, existing[0].ID)
			if len(existing) > 1 {
				preview.Action = "conflict"
			} else {
				preview.Action = "no_op"
			}
		} else {
			pending++
		}
		output.Planned = append(output.Planned, preview)
	}
	output.Impact = DecomposeImpact{
		ParentLeavesPickWork: pending > 0 && len(children) == 0 && metrics.PickWork != nil,
		ProjectedChildren:    len(children) + pending,
		ProjectedParentState: domain.StateOpen,
	}
	if pending == 0 {
		output.Impact.ProjectedParentState = output.Parent.State
	}
	if dryRun {
		return nil, output, nil
	}
	var result service.SubtaskBatchResult
	if source.Kind == domain.KindSubtask {
		result, err = s.Service.DecomposeSubtaskBatch(ctx, input.ID, input.ExpectedVersion, drafts, input.SourceResult)
	} else {
		result, err = s.Service.CreateSubtaskBatch(ctx, input.ID, input.ExpectedVersion, drafts)
	}
	if err != nil {
		return nil, DecomposeTaskOutput{}, err
	}
	for _, entity := range result.Created {
		output.Created = append(output.Created, s.entityView(entity, false))
	}
	output.Planned = []DecomposeSubtaskPreview{}
	for index := range drafts {
		preview := DecomposeSubtaskPreview{
			Index: index, Title: sources[index].title, Description: sources[index].description,
			Priority: sources[index].priority, DependsOn: append([]int(nil), sources[index].dependsOn...),
			Action: "create",
		}
		output.Planned = append(output.Planned, preview)
	}
	for _, entity := range result.NoOps {
		for index := range output.Planned {
			if strings.Contains(entity.Description, decomposeMarker(plan.Fingerprint, index)) {
				output.Planned[index].Action = "no_op"
				output.Planned[index].ExistingID = entity.ID
				output.Planned[index].ExistingState = domain.EntityState(entities, entity.ID)
			}
		}
	}
	updatedSource, err := s.Service.Get(input.ID)
	if err != nil {
		return nil, DecomposeTaskOutput{}, err
	}
	updatedParent, err := s.Service.Get(batchParentID)
	if err != nil {
		return nil, DecomposeTaskOutput{}, err
	}
	output.Source = s.entityView(updatedSource, false)
	output.Parent = s.entityView(updatedParent, false)
	return nil, output, nil
}
