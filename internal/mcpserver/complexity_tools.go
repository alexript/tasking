package mcpserver

import (
	"context"
	"fmt"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type FindComplexTasksInput struct {
	AncestorID  domain.ID `json:"ancestor_id,omitempty" jsonschema:"restrict candidates to descendants of this ancestor"`
	MinScore    *float64  `json:"min_score,omitempty" jsonschema:"minimum complexity score in [0,1]"`
	Limit       *int      `json:"limit,omitempty" jsonschema:"maximum number of candidates"`
	IncludeDone bool      `json:"include_done,omitempty" jsonschema:"include done tasks"`
}

type ComplexSignalView struct {
	Name         string                     `json:"name"`
	Value        float64                    `json:"value"`
	Weight       float64                    `json:"weight"`
	Contribution float64                    `json:"contribution"`
	Evidence     []query.ComplexityEvidence `json:"evidence"`
}

type ComplexChildView struct {
	ID    domain.ID    `json:"id"`
	Kind  domain.Kind  `json:"kind"`
	Title string       `json:"title"`
	State domain.State `json:"state"`
}

type ComplexTaskCandidateView struct {
	Entity             EntityView              `json:"entity"`
	Score              float64                 `json:"score"`
	Suitable           bool                    `json:"suitable"`
	SuitabilityReasons []string                `json:"suitability_reasons"`
	Signals            []ComplexSignalView     `json:"signals"`
	Context            query.ComplexityContext `json:"context"`
	Children           []ComplexChildView      `json:"children"`
	BlockedBy          []domain.ID             `json:"blocked_by"`
}

type FindComplexTasksDefaults struct {
	Limit       int     `json:"limit"`
	MinScore    float64 `json:"min_score"`
	IncludeDone bool    `json:"include_done"`
}

type FindComplexTasksOutput struct {
	AlgorithmVersion string                     `json:"algorithm_version"`
	Candidates       []ComplexTaskCandidateView `json:"candidates"`
	Defaults         FindComplexTasksDefaults   `json:"defaults"`
}

func (s *Server) findComplexTasksTool(_ context.Context, _ *mcp.CallToolRequest, input FindComplexTasksInput) (*mcp.CallToolResult, FindComplexTasksOutput, error) {
	if input.Limit != nil && *input.Limit < 0 {
		return nil, FindComplexTasksOutput{}, fmt.Errorf("limit must not be negative")
	}
	if input.MinScore != nil && (*input.MinScore < 0 || *input.MinScore > 1) {
		return nil, FindComplexTasksOutput{}, fmt.Errorf("min_score must be within [0,1]")
	}
	options := query.ComplexTasksOptions{AncestorID: input.AncestorID, IncludeDone: input.IncludeDone}
	if input.MinScore != nil {
		options.MinScore = *input.MinScore
	}
	if input.Limit != nil {
		options.Limit = *input.Limit
	}
	if err := s.Service.Reload(); err != nil {
		return nil, FindComplexTasksOutput{}, err
	}
	candidates, err := s.Service.FindComplexTasks(options)
	if err != nil {
		return nil, FindComplexTasksOutput{}, err
	}
	effective := query.EffectiveComplexTasksOptions(options)
	output := FindComplexTasksOutput{
		AlgorithmVersion: query.ComplexityAlgorithmVersion,
		Candidates:       []ComplexTaskCandidateView{},
		Defaults: FindComplexTasksDefaults{
			Limit: effective.Limit, MinScore: effective.MinScore, IncludeDone: effective.IncludeDone,
		},
	}
	entities := s.Service.Entities()
	for _, candidate := range candidates {
		signals := make([]ComplexSignalView, 0, len(candidate.Assessment.Signals))
		for _, signal := range candidate.Assessment.Signals {
			signals = append(signals, ComplexSignalView{
				Name: signal.Name, Value: signal.Value, Weight: signal.Weight,
				Contribution: signal.Contribution, Evidence: append([]query.ComplexityEvidence(nil), signal.Evidence...),
			})
		}
		children := make([]ComplexChildView, 0, len(candidate.Children))
		for _, childID := range candidate.Children {
			child := entities[childID]
			if child == nil {
				continue
			}
			children = append(children, ComplexChildView{
				ID: child.ID, Kind: child.Kind, Title: child.Title,
				State: domain.EntityState(entities, childID),
			})
		}
		suitable, reasons := complexTaskSuitability(candidate)
		output.Candidates = append(output.Candidates, ComplexTaskCandidateView{
			Entity:             s.entityView(candidate.Entity, false),
			Score:              candidate.Assessment.Score,
			Suitable:           suitable,
			SuitabilityReasons: reasons,
			Signals:            signals,
			Context:            candidate.Assessment.Context,
			Children:           children,
			BlockedBy:          append([]domain.ID(nil), candidate.BlockedBy...),
		})
	}
	return nil, output, nil
}

func complexTaskSuitability(candidate query.ComplexTaskCandidate) (bool, []string) {
	reasons := []string{}
	if !candidate.Assessment.Applicable {
		reasons = append(reasons, "done")
	}
	if candidate.Assessment.Applicable && candidate.Assessment.Score <= 0 {
		reasons = append(reasons, "no_complexity_signals")
	}
	if len(candidate.Children) > 0 {
		reasons = append(reasons, "already_decomposed")
	}
	if len(candidate.BlockedBy) > 0 {
		reasons = append(reasons, "blocked")
	}
	return len(reasons) == 0, reasons
}
