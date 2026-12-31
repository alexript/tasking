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
	DependsOn   []int  `json:"depends_on,omitempty" jsonschema:"indexes of other subtasks in this batch; wired into real dependencies when the batch is created; an unknown index, self-dependency, or batch-internal cycle rejects the whole batch"`
}

type DecomposeTaskInput struct {
	ID              domain.ID               `json:"id" jsonschema:"task, subtask, or bug ID to decompose"`
	ExpectedVersion *storage.Version        `json:"expected_version,omitempty" jsonschema:"expected version of the parent task, or of the source subtask or bug when decomposing it"`
	Refinement      string                  `json:"refinement,omitempty" jsonschema:"the same refinement text used for tasking_plan_decomposition, so the plan fingerprint can be reproduced"`
	Fingerprint     string                  `json:"fingerprint,omitempty" jsonschema:"plan fingerprint from tasking_plan_decomposition; an empty subtasks list applies the planned drafts"`
	Subtasks        []DecomposeSubtaskInput `json:"subtasks,omitempty"`
	SourceResult    *string                 `json:"source_result,omitempty" jsonschema:"result text recorded on the source subtask or bug when it is decomposed; defaults to Decomposed for a subtask and to a resolution listing the fix bug IDs for a bug"`
	DryRun          *bool                   `json:"dry_run,omitempty" jsonschema:"defaults to true; false creates the whole batch atomically"`
}

type DecomposeSubtaskPreview struct {
	Index         int          `json:"index"`
	Kind          domain.Kind  `json:"kind"`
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
		Description: "Preview or atomically create decomposition items: child subtasks for an active task, sibling subtasks for a childless subtask, or sibling fix bugs for a childless bug under its parent task; decomposing a subtask or bug completes the source (with a Decomposed result or a bug result listing the fix bug IDs); depends_on indexes are wired into real dependencies on creation, and an unknown index, self-dependency, or batch-internal cycle rejects the whole batch; dry_run defaults to true, a repeated apply of the same plan creates no duplicates, and dedup markers matching several existing children are reported as conflicts",
	}, s.decomposeTaskTool)
}

func decomposeMarker(fingerprint string, index int) string {
	return fmt.Sprintf("<!-- tasking-decompose:fingerprint=%s:index=%d -->", fingerprint, index)
}

// decomposeDraftSource keeps the caller-provided values shown in the preview
// next to the service draft that carries the dedup marker.
type decomposeDraftSource struct {
	title       string
	description string
	priority    int64
	dependsOn   []int
}

func (s *Server) decomposeTaskTool(ctx context.Context, _ *mcp.CallToolRequest, input DecomposeTaskInput) (*mcp.CallToolResult, DecomposeTaskOutput, error) {
	dryRun := input.DryRun == nil || *input.DryRun
	plan, usePlanDrafts, err := s.reloadDecomposePlan(input)
	if err != nil {
		return nil, DecomposeTaskOutput{}, err
	}
	source, parent, metrics, err := s.decomposeBatchContext(input.ID)
	if err != nil {
		return nil, DecomposeTaskOutput{}, err
	}
	drafts, sources := buildDecomposeDrafts(plan, source, input, usePlanDrafts)

	entities := s.Service.Entities()
	children := decomposeChildren(entities, parent.ID)
	output := DecomposeTaskOutput{
		DryRun:        dryRun,
		Source:        s.entityView(source, false),
		Parent:        s.entityView(parent, false),
		Fingerprint:   plan.Fingerprint,
		Planned:       []DecomposeSubtaskPreview{},
		Created:       []EntityView{},
		ParentMetrics: metrics,
	}
	output.Planned, output.Impact = previewDecomposeDrafts(drafts, sources, children, entities, metrics, domain.EntityState(entities, parent.ID), batchItemKind(source.Kind))
	if dryRun {
		return nil, output, nil
	}
	if err := s.applyDecomposeBatch(ctx, input, plan.Fingerprint, source, parent.ID, drafts, sources, entities, &output); err != nil {
		return nil, DecomposeTaskOutput{}, err
	}
	return nil, output, nil
}

// reloadDecomposePlan reloads storage, recomputes the decomposition plan for
// the requested entity, and validates the fingerprint and draft-source
// constraints before any entity is touched.
func (s *Server) reloadDecomposePlan(input DecomposeTaskInput) (query.DecompositionPlan, bool, error) {
	if err := s.Service.Reload(); err != nil {
		return query.DecompositionPlan{}, false, err
	}
	plan, _, err := s.Service.PlanDecomposition(input.ID, query.DecompositionOptions{Refinement: input.Refinement})
	if err != nil {
		return query.DecompositionPlan{}, false, err
	}
	if input.Fingerprint != "" && input.Fingerprint != plan.Fingerprint {
		return query.DecompositionPlan{}, false, fmt.Errorf(
			"plan fingerprint does not match the current entity %s; re-run tasking_plan_decomposition (current plan fingerprint %s, pass the same refinement used for planning)", input.ID, plan.Fingerprint)
	}
	usePlanDrafts := len(input.Subtasks) == 0
	if usePlanDrafts && input.Fingerprint == "" {
		return query.DecompositionPlan{}, false, fmt.Errorf("provide subtasks or a plan fingerprint from tasking_plan_decomposition")
	}
	return plan, usePlanDrafts, nil
}

// decomposeBatchContext loads the source entity, the task that will own the new
// subtasks (the source itself, or its parent when a subtask or bug is
// decomposed), and the priority metrics of that task.
func (s *Server) decomposeBatchContext(id domain.ID) (*domain.Entity, *domain.Entity, query.PriorityMetrics, error) {
	source, err := s.Service.Get(id)
	if err != nil {
		return nil, nil, query.PriorityMetrics{}, err
	}
	batchParentID := id
	if source.Kind == domain.KindSubtask || source.Kind == domain.KindBug {
		batchParentID = source.ParentID
	}
	parent, err := s.Service.Get(batchParentID)
	if err != nil {
		return nil, nil, query.PriorityMetrics{}, err
	}
	metrics, err := s.Service.PriorityMetrics(batchParentID, query.PriorityMetricsOptions{})
	if err != nil {
		return nil, nil, query.PriorityMetrics{}, err
	}
	return source, parent, metrics, nil
}

// buildDecomposeDrafts converts the requested subtasks (or the plan drafts when
// no subtasks are given) into service drafts tagged with the dedup marker;
// priorities default to the source priority.
func buildDecomposeDrafts(plan query.DecompositionPlan, source *domain.Entity, input DecomposeTaskInput, usePlanDrafts bool) ([]service.SubtaskBatchDraft, []decomposeDraftSource) {
	drafts := make([]service.SubtaskBatchDraft, 0, len(input.Subtasks))
	sources := make([]decomposeDraftSource, 0, len(input.Subtasks))
	appendDraft := func(index int, title, description string, priority int64, dependsOn []int) {
		draftPriority := priority
		drafts = append(drafts, service.SubtaskBatchDraft{
			Title: title, Description: description, Priority: &draftPriority, DependsOn: dependsOn,
			Marker: decomposeMarker(plan.Fingerprint, index),
		})
		sources = append(sources, decomposeDraftSource{title: title, description: description, priority: priority, dependsOn: dependsOn})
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
	return drafts, sources
}

// decomposeChildren returns the active children of the batch parent sorted by
// id so marker matching is deterministic.
func decomposeChildren(entities map[domain.ID]*domain.Entity, batchParentID domain.ID) []*domain.Entity {
	children := domain.ActiveChildren(entities, batchParentID)
	sort.Slice(children, func(i, j int) bool { return children[i].ID < children[j].ID })
	return children
}

// matchDecomposeMarker returns the active children whose description carries
// the decomposition marker.
func matchDecomposeMarker(children []*domain.Entity, marker string) []*domain.Entity {
	var matches []*domain.Entity
	for _, child := range children {
		if child != nil && strings.Contains(child.Description, marker) {
			matches = append(matches, child)
		}
	}
	return matches
}

// previewDecomposeDrafts builds the planned previews and the impact projection
// shared by the dry-run and applied outputs: drafts whose marker matches an
// existing child become no_op, several matches become a conflict, and the
// projected parent state stays open while any draft is pending.
func batchItemKind(sourceKind domain.Kind) domain.Kind {
	if sourceKind == domain.KindBug {
		return domain.KindBug
	}
	return domain.KindSubtask
}

func previewDecomposeDrafts(drafts []service.SubtaskBatchDraft, sources []decomposeDraftSource, children []*domain.Entity, entities map[domain.ID]*domain.Entity, metrics query.PriorityMetrics, parentState domain.State, itemKind domain.Kind) ([]DecomposeSubtaskPreview, DecomposeImpact) {
	planned := make([]DecomposeSubtaskPreview, 0, len(drafts))
	pending := 0
	for index, draft := range drafts {
		preview := DecomposeSubtaskPreview{
			Index: index, Kind: itemKind, Title: sources[index].title, Description: sources[index].description,
			Priority: sources[index].priority, DependsOn: append([]int(nil), sources[index].dependsOn...),
			Action: "create",
		}
		if existing := matchDecomposeMarker(children, draft.Marker); len(existing) > 0 {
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
		planned = append(planned, preview)
	}
	impact := DecomposeImpact{
		ParentLeavesPickWork: pending > 0 && len(children) == 0 && metrics.PickWork != nil,
		ProjectedChildren:    len(children) + pending,
		ProjectedParentState: domain.StateOpen,
	}
	if pending == 0 {
		impact.ProjectedParentState = parentState
	}
	return planned, impact
}

// applyDecomposeBatch creates the batch through the service for a non-dry-run
// call, then reconciles the output: created entity views, no-op previews, and
// refreshed source and parent views.
func (s *Server) applyDecomposeBatch(ctx context.Context, input DecomposeTaskInput, fingerprint string, source *domain.Entity, batchParentID domain.ID, drafts []service.SubtaskBatchDraft, sources []decomposeDraftSource, entities map[domain.ID]*domain.Entity, output *DecomposeTaskOutput) error {
	var result service.SubtaskBatchResult
	var err error
	if source.Kind == domain.KindSubtask || source.Kind == domain.KindBug {
		result, err = s.Service.DecomposeSubtaskBatch(ctx, input.ID, input.ExpectedVersion, drafts, input.SourceResult)
	} else {
		result, err = s.Service.CreateSubtaskBatch(ctx, input.ID, input.ExpectedVersion, drafts)
	}
	if err != nil {
		return err
	}
	for _, entity := range result.Created {
		output.Created = append(output.Created, s.entityView(entity, false))
	}
	output.Planned = make([]DecomposeSubtaskPreview, 0, len(drafts))
	itemKind := batchItemKind(source.Kind)
	for index := range drafts {
		output.Planned = append(output.Planned, DecomposeSubtaskPreview{
			Index: index, Kind: itemKind, Title: sources[index].title, Description: sources[index].description,
			Priority: sources[index].priority, DependsOn: append([]int(nil), sources[index].dependsOn...),
			Action: "create",
		})
	}
	for _, entity := range result.NoOps {
		for index := range output.Planned {
			if strings.Contains(entity.Description, decomposeMarker(fingerprint, index)) {
				output.Planned[index].Action = "no_op"
				output.Planned[index].ExistingID = entity.ID
				output.Planned[index].ExistingState = domain.EntityState(entities, entity.ID)
			}
		}
	}
	updatedSource, err := s.Service.Get(input.ID)
	if err != nil {
		return err
	}
	updatedParent, err := s.Service.Get(batchParentID)
	if err != nil {
		return err
	}
	output.Source = s.entityView(updatedSource, false)
	output.Parent = s.entityView(updatedParent, false)
	return nil
}
