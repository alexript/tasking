package mcpserver

import (
	"context"
	"fmt"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type FindSimilarInput struct {
	ID             domain.ID     `json:"id" jsonschema:"source entity ID"`
	Kinds          []domain.Kind `json:"kinds,omitempty" jsonschema:"candidate kinds; defaults to task, subtask and bug"`
	AncestorID     domain.ID     `json:"ancestor_id,omitempty" jsonschema:"restrict candidates to descendants of this ancestor"`
	MinScore       *float64      `json:"min_score,omitempty" jsonschema:"minimum similarity score in [0,1]"`
	Limit          *int          `json:"limit,omitempty" jsonschema:"maximum number of candidates"`
	IncludeDone    bool          `json:"include_done,omitempty" jsonschema:"include done candidates"`
	IncludeDeleted bool          `json:"include_deleted,omitempty" jsonschema:"include deleted candidates"`
}

type SimilarReason struct {
	Name             string   `json:"name"`
	Weight           float64  `json:"weight"`
	Score            float64  `json:"score"`
	Terms            []string `json:"terms,omitempty"`
	DistinctiveTerms []string `json:"distinctive_terms,omitempty"`
}

type SimilarCandidateView struct {
	Entity         EntityView      `json:"entity"`
	Score          float64         `json:"score"`
	Reasons        []SimilarReason `json:"reasons"`
	AlreadyRelated bool            `json:"already_related"`
}

type FindSimilarDefaults struct {
	Limit          int           `json:"limit"`
	MinScore       float64       `json:"min_score"`
	Kinds          []domain.Kind `json:"kinds"`
	IncludeDone    bool          `json:"include_done"`
	IncludeDeleted bool          `json:"include_deleted"`
}

type FindSimilarOutput struct {
	Source     EntityView             `json:"source"`
	Candidates []SimilarCandidateView `json:"candidates"`
	Defaults   FindSimilarDefaults    `json:"defaults"`
}

func (s *Server) findSimilarTool(_ context.Context, _ *mcp.CallToolRequest, input FindSimilarInput) (*mcp.CallToolResult, FindSimilarOutput, error) {
	for _, kind := range input.Kinds {
		if !validEntityKind(kind) {
			return nil, FindSimilarOutput{}, fmt.Errorf("invalid kind %q; allowed: epic, story, task, subtask, bug", kind)
		}
	}
	if input.Limit != nil && *input.Limit < 0 {
		return nil, FindSimilarOutput{}, fmt.Errorf("limit must not be negative")
	}
	if input.MinScore != nil && (*input.MinScore < 0 || *input.MinScore > 1) {
		return nil, FindSimilarOutput{}, fmt.Errorf("min_score must be within [0,1]")
	}
	if err := s.Service.Reload(); err != nil {
		return nil, FindSimilarOutput{}, err
	}
	source, err := s.Service.Get(input.ID)
	if err != nil {
		return nil, FindSimilarOutput{}, err
	}
	if source.Kind == domain.KindEpic || source.Kind == domain.KindStory {
		return nil, FindSimilarOutput{}, domain.WithEntityID(source.ID, fmt.Errorf("kind %q cannot have related entities; source must be task, subtask or bug", source.Kind))
	}
	options := query.SimilarOptions{
		Kinds: input.Kinds, AncestorID: input.AncestorID,
		IncludeDone: input.IncludeDone, IncludeDeleted: input.IncludeDeleted,
	}
	if input.MinScore != nil {
		options.MinScore = *input.MinScore
	}
	if input.Limit != nil {
		options.Limit = *input.Limit
	}
	candidates, err := s.Service.SimilarCandidates(input.ID, options)
	if err != nil {
		return nil, FindSimilarOutput{}, err
	}
	output := FindSimilarOutput{
		Source:     s.entityView(source, false),
		Candidates: []SimilarCandidateView{},
		Defaults:   similarDefaults(options),
	}
	for _, candidate := range candidates {
		reasons := make([]SimilarReason, 0, len(candidate.Factors))
		for _, factor := range candidate.Factors {
			reasons = append(reasons, SimilarReason{
				Name: factor.Name, Weight: factor.Weight, Score: factor.Score,
				Terms: factor.Terms, DistinctiveTerms: factor.DistinctiveTerms,
			})
		}
		output.Candidates = append(output.Candidates, SimilarCandidateView{
			Entity:         s.entityView(candidate.Entity, false),
			Score:          candidate.Score,
			Reasons:        reasons,
			AlreadyRelated: candidate.AlreadyRelated,
		})
	}
	return nil, output, nil
}

func similarDefaults(options query.SimilarOptions) FindSimilarDefaults {
	effective := query.EffectiveSimilarOptions(options)
	return FindSimilarDefaults{
		Limit: effective.Limit, MinScore: effective.MinScore, Kinds: effective.Kinds,
		IncludeDone: effective.IncludeDone, IncludeDeleted: effective.IncludeDeleted,
	}
}
