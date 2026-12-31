package mcpserver

import (
	"context"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type PlanDecompositionInput struct {
	ID         domain.ID `json:"id" jsonschema:"active task, childless subtask, or bug ID"`
	Refinement string    `json:"refinement,omitempty" jsonschema:"agent clarification: newline-separated independent outcomes (each line is one draft; internal semicolons stay in the item), or single-line semicolon-separated outcomes where non-outcome continuations are merged into the preceding item"`
}

type SubtaskDraftView struct {
	Index            int    `json:"index"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	Priority         int64  `json:"priority"`
	DependsOnIndexes []int  `json:"depends_on_indexes"`
}

type DecompositionPlanOutput struct {
	AlgorithmVersion   string              `json:"algorithm_version"`
	Source             EntityView          `json:"source"`
	DraftKind          domain.Kind         `json:"draft_kind"`
	Fingerprint        string              `json:"fingerprint"`
	Drafts             []SubtaskDraftView  `json:"drafts"`
	Signals            []ComplexSignalView `json:"signals"`
	ExistingChildren   []ComplexChildView  `json:"existing_children"`
	Warnings           []string            `json:"warnings"`
	NeedsClarification bool                `json:"needs_clarification"`
	Questions          []string            `json:"questions"`
}

func (s *Server) planDecompositionTool(_ context.Context, _ *mcp.CallToolRequest, input PlanDecompositionInput) (*mcp.CallToolResult, DecompositionPlanOutput, error) {
	if err := s.Service.Reload(); err != nil {
		return nil, DecompositionPlanOutput{}, err
	}
	plan, version, err := s.Service.PlanDecomposition(input.ID, query.DecompositionOptions{Refinement: input.Refinement})
	if err != nil {
		return nil, DecompositionPlanOutput{}, err
	}
	source, err := s.Service.Get(input.ID)
	if err != nil {
		return nil, DecompositionPlanOutput{}, err
	}
	draftKind := domain.KindSubtask
	if source.Kind == domain.KindBug {
		draftKind = domain.KindBug
	}
	output := DecompositionPlanOutput{
		AlgorithmVersion:   plan.AlgorithmVersion,
		Fingerprint:        plan.Fingerprint,
		DraftKind:          draftKind,
		Drafts:             []SubtaskDraftView{},
		Signals:            []ComplexSignalView{},
		ExistingChildren:   []ComplexChildView{},
		Warnings:           append([]string(nil), plan.Warnings...),
		NeedsClarification: plan.NeedsClarification,
		Questions:          append([]string(nil), plan.Questions...),
	}
	output.Source = s.entityView(source, false)
	output.Source.Version = version
	for _, signal := range plan.Signals {
		output.Signals = append(output.Signals, ComplexSignalView{
			Name: signal.Name, Value: signal.Value, Weight: signal.Weight,
			Contribution: signal.Contribution, Evidence: append([]query.ComplexityEvidence(nil), signal.Evidence...),
		})
	}
	entities := s.Service.Entities()
	for _, childID := range plan.ExistingChildren {
		child := entities[childID]
		if child == nil {
			continue
		}
		output.ExistingChildren = append(output.ExistingChildren, ComplexChildView{
			ID: child.ID, Kind: child.Kind, Title: child.Title,
			State: domain.EntityState(entities, childID),
		})
	}
	for _, draft := range plan.Drafts {
		output.Drafts = append(output.Drafts, SubtaskDraftView{
			Index: draft.Index, Title: draft.Title, Description: draft.Description,
			Priority: draft.Priority, DependsOnIndexes: append([]int(nil), draft.DependsOnIndexes...),
		})
	}
	return nil, output, nil
}
