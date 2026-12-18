package mcpserver

import (
	"context"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type BlockedWorkView struct {
	Entity               EntityView  `json:"entity"`
	BlockingDependencies []domain.ID `json:"blocking_dependencies"`
}

type PickWorkOutput struct {
	Selected          *EntityView        `json:"selected"`
	Alternatives      []EntityView       `json:"alternatives"`
	Reason            service.WorkReason `json:"reason"`
	BlockedCandidates []BlockedWorkView  `json:"blocked_candidates"`
}

func (s *Server) registerPickWorkTool() {
	addTool(s.MCP, s.version, &mcp.Tool{
		Name:        "tasking_pick_work",
		Description: "Select the next ready task, subtask, or bug using deterministic priority and unblock-impact ranking",
	}, s.pickWorkTool)
}

func (s *Server) pickWorkTool(_ context.Context, _ *mcp.CallToolRequest, input service.PickWorkInput) (*mcp.CallToolResult, PickWorkOutput, error) {
	if err := s.Service.Reload(); err != nil {
		return nil, PickWorkOutput{}, err
	}
	result, err := s.Service.PickWork(input)
	if err != nil {
		return nil, PickWorkOutput{}, err
	}
	output := PickWorkOutput{
		Alternatives: []EntityView{}, Reason: result.Reason, BlockedCandidates: []BlockedWorkView{},
	}
	if result.Selected != nil {
		selected := s.entityView(result.Selected, true)
		output.Selected = &selected
	}
	for _, entity := range result.Alternatives {
		output.Alternatives = append(output.Alternatives, s.entityView(entity, false))
	}
	for _, candidate := range result.BlockedCandidates {
		output.BlockedCandidates = append(output.BlockedCandidates, BlockedWorkView{
			Entity:               s.entityView(candidate.Entity, false),
			BlockingDependencies: append([]domain.ID(nil), candidate.BlockingDependencies...),
		})
	}
	return nil, output, nil
}
