package mcpserver

import (
	"context"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type CreateEntityInput struct {
	Kind        domain.Kind `json:"kind"`
	Title       string      `json:"title"`
	Description string      `json:"description,omitempty"`
	Result      *string     `json:"result,omitempty"`
	Priority    *int64      `json:"priority,omitempty"`
	ParentID    domain.ID   `json:"parent_id,omitempty"`
}

type UpdateEntityInput struct {
	ID              domain.ID        `json:"id"`
	Title           *string          `json:"title,omitempty"`
	Description     *string          `json:"description,omitempty"`
	Result          *string          `json:"result,omitempty"`
	Priority        *int64           `json:"priority,omitempty"`
	ExpectedVersion *storage.Version `json:"expected_version,omitempty"`
}

type MoveEntityInput struct {
	ID       domain.ID `json:"id"`
	ParentID domain.ID `json:"parent_id"`
}

type SetDependenciesInput struct {
	ID              domain.ID        `json:"id"`
	Dependencies    []domain.ID      `json:"dependencies"`
	ExpectedVersion *storage.Version `json:"expected_version,omitempty" jsonschema:"expected version of the entity"`
}

type EntityIDInput struct {
	ID domain.ID `json:"id"`
}
type CompleteEntityInput struct {
	ID     domain.ID `json:"id"`
	Result *string   `json:"result,omitempty"`
}
type MutationOutput struct {
	Entity EntityView `json:"entity"`
}

type CreateOutput struct {
	Entity   EntityView   `json:"entity"`
	Reopened []EntityView `json:"reopened,omitempty"`
}

const hierarchyRule = " Hierarchy: epic has no parent, story requires an epic parent, task requires a story parent, subtask and bug require a task parent; a wrong parent kind is rejected with invalid_parent."
const createReopenRule = " Creating a subtask or bug in a completed task succeeds and automatically reopens that task together with its completed story and epic; hidden parents and every other creation under a completed parent are rejected with invalid_parent."
const createHierarchyGuide = " Allowed kind-to-parent combinations: epic - none; story - epic; task - story; subtask - task; bug - task. Adding a task under an epic requires an intermediate story: create the story under the epic first and pass the story id as parent_id, because a direct task with an epic parent is rejected with invalid_parent. Typical sequence: 1) tasking_create {kind: \"epic\", title: \"Theme\"}; 2) tasking_create {kind: \"story\", title: \"Feature\", parent_id: \"<epic id>\"}; 3) tasking_create {kind: \"task\", title: \"Implement\", parent_id: \"<story id>\"}."
const moveAvailabilityRule = " The target parent must be active: moving under a completed or hidden parent is rejected with invalid_parent."

func (s *Server) registerWriteTools() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_create", Description: "Create an entity." + hierarchyRule + createReopenRule + createHierarchyGuide}, s.createTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_update", Description: "Update entity fields. This is the explicit way to replace a non-empty result; tasking_complete preserves it."}, s.updateTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_move", Description: "Move an entity to another parent." + hierarchyRule + moveAvailabilityRule}, s.moveTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_set_dependencies", Description: "Replace entity dependencies. Optional expected_version enables optimistic concurrency: the call fails with version_conflict when the entity changed since it was read."}, s.setDependenciesTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_complete", Description: "Complete a subtask, bug, or task without active children. Completing a subtask or bug requires a non-empty result. A supplied result fills an empty stored result; an existing non-empty result is preserved (use tasking_update to replace it). A task with active children cannot be completed."}, s.completeTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_reopen", Description: "Reopen an entity; completed ancestors are reopened together with it"}, s.reopenTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_delete", Description: "Soft-delete an entity"}, s.deleteTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_restore", Description: "Restore a soft-deleted entity"}, s.restoreTool)
	s.registerLinkRelatedTool()
	s.registerAdjustPrioritiesTool()
	s.registerDecomposeTaskTool()
}

func (s *Server) createTool(ctx context.Context, _ *mcp.CallToolRequest, input CreateEntityInput) (*mcp.CallToolResult, CreateOutput, error) {
	outcome, err := s.Service.CreateWithReopen(ctx, service.CreateInput{
		Kind: input.Kind, Title: input.Title, Description: input.Description, Result: input.Result, Priority: input.Priority, ParentID: input.ParentID,
	})
	if err != nil {
		return nil, CreateOutput{}, err
	}
	s.registerEntityResource(outcome.Entity.ID)
	output := CreateOutput{Entity: s.entityView(outcome.Entity, true)}
	for _, id := range outcome.Reopened {
		entity, err := s.Service.Get(id)
		if err != nil {
			return nil, CreateOutput{}, err
		}
		output.Reopened = append(output.Reopened, s.entityView(entity, true))
	}
	return nil, output, nil
}

func (s *Server) updateTool(ctx context.Context, _ *mcp.CallToolRequest, input UpdateEntityInput) (*mcp.CallToolResult, MutationOutput, error) {
	if err := s.Service.Update(ctx, input.ID, service.UpdateInput{
		Title: input.Title, Description: input.Description, Result: input.Result, Priority: input.Priority, ExpectedVersion: input.ExpectedVersion,
	}); err != nil {
		return nil, MutationOutput{}, err
	}
	return s.mutationOutput(input.ID)
}

func (s *Server) moveTool(ctx context.Context, _ *mcp.CallToolRequest, input MoveEntityInput) (*mcp.CallToolResult, MutationOutput, error) {
	if err := s.Service.Move(ctx, input.ID, input.ParentID); err != nil {
		return nil, MutationOutput{}, err
	}
	return s.mutationOutput(input.ID)
}

func (s *Server) setDependenciesTool(ctx context.Context, _ *mcp.CallToolRequest, input SetDependenciesInput) (*mcp.CallToolResult, MutationOutput, error) {
	if err := s.Service.SetDependenciesWithVersion(ctx, input.ID, input.Dependencies, input.ExpectedVersion); err != nil {
		return nil, MutationOutput{}, err
	}
	return s.mutationOutput(input.ID)
}

func (s *Server) completeTool(ctx context.Context, _ *mcp.CallToolRequest, input CompleteEntityInput) (*mcp.CallToolResult, MutationOutput, error) {
	if err := s.Service.CompleteWithResult(ctx, input.ID, input.Result); err != nil {
		return nil, MutationOutput{}, err
	}
	return s.mutationOutput(input.ID)
}

func (s *Server) reopenTool(ctx context.Context, _ *mcp.CallToolRequest, input EntityIDInput) (*mcp.CallToolResult, MutationOutput, error) {
	if err := s.Service.Reopen(ctx, input.ID); err != nil {
		return nil, MutationOutput{}, err
	}
	return s.mutationOutput(input.ID)
}

func (s *Server) deleteTool(ctx context.Context, _ *mcp.CallToolRequest, input EntityIDInput) (*mcp.CallToolResult, MutationOutput, error) {
	if err := s.Service.Delete(ctx, input.ID); err != nil {
		return nil, MutationOutput{}, err
	}
	return s.mutationOutput(input.ID)
}

func (s *Server) restoreTool(ctx context.Context, _ *mcp.CallToolRequest, input EntityIDInput) (*mcp.CallToolResult, MutationOutput, error) {
	if err := s.Service.Restore(ctx, input.ID); err != nil {
		return nil, MutationOutput{}, err
	}
	return s.mutationOutput(input.ID)
}

func (s *Server) mutationOutput(id domain.ID) (*mcp.CallToolResult, MutationOutput, error) {
	entity, err := s.Service.Get(id)
	if err != nil {
		return nil, MutationOutput{}, err
	}
	return nil, MutationOutput{Entity: s.entityView(entity, true)}, nil
}
