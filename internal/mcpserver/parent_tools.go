package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type FindParentCandidatesInput struct {
	Kind        domain.Kind `json:"kind" jsonschema:"draft kind; task or bug"`
	Title       string      `json:"title" jsonschema:"draft title"`
	Description string      `json:"description,omitempty" jsonschema:"draft description"`
	AncestorID  domain.ID   `json:"ancestor_id,omitempty" jsonschema:"restrict candidates to descendants of this ancestor"`
	MinScore    *float64    `json:"min_score,omitempty" jsonschema:"minimum similarity score in [0,1]"`
	Limit       *int        `json:"limit,omitempty" jsonschema:"maximum number of candidates"`
}

type ParentAncestorView struct {
	ID    domain.ID    `json:"id"`
	Kind  domain.Kind  `json:"kind"`
	Title string       `json:"title"`
	State domain.State `json:"state"`
}

type ParentCandidateView struct {
	ParentID  domain.ID            `json:"parent_id"`
	Entity    EntityView           `json:"entity"`
	Ancestors []ParentAncestorView `json:"ancestors"`
	Score     float64              `json:"score"`
	Reasons   []SimilarReason      `json:"reasons"`
}

type ParentCandidateDefaults struct {
	Limit      int         `json:"limit"`
	MinScore   float64     `json:"min_score"`
	ParentKind domain.Kind `json:"parent_kind"`
}

type FindParentCandidatesOutput struct {
	Kind       domain.Kind             `json:"kind"`
	Title      string                  `json:"title"`
	Candidates []ParentCandidateView   `json:"candidates"`
	Defaults   ParentCandidateDefaults `json:"defaults"`
}

func (s *Server) findParentCandidatesTool(_ context.Context, _ *mcp.CallToolRequest, input FindParentCandidatesInput) (*mcp.CallToolResult, FindParentCandidatesOutput, error) {
	if input.Limit != nil && *input.Limit < 0 {
		return nil, FindParentCandidatesOutput{}, fmt.Errorf("limit must not be negative")
	}
	if input.MinScore != nil && (*input.MinScore < 0 || *input.MinScore > 1) {
		return nil, FindParentCandidatesOutput{}, fmt.Errorf("min_score must be within [0,1]")
	}
	if strings.TrimSpace(input.Title) == "" {
		return nil, FindParentCandidatesOutput{}, fmt.Errorf("draft title is required")
	}
	parentKind, err := query.ExpectedParentKind(input.Kind)
	if err != nil {
		return nil, FindParentCandidatesOutput{}, err
	}
	options := query.ParentCandidateOptions{AncestorID: input.AncestorID}
	if input.MinScore != nil {
		options.MinScore = *input.MinScore
	}
	if input.Limit != nil {
		options.Limit = *input.Limit
	}
	if err := s.Service.Reload(); err != nil {
		return nil, FindParentCandidatesOutput{}, err
	}
	candidates, err := s.Service.FindParentCandidates(input.Kind, input.Title, input.Description, options)
	if err != nil {
		return nil, FindParentCandidatesOutput{}, err
	}
	effective := query.EffectiveParentCandidateOptions(options)
	output := FindParentCandidatesOutput{
		Kind:       input.Kind,
		Title:      input.Title,
		Candidates: []ParentCandidateView{},
		Defaults: ParentCandidateDefaults{
			Limit: effective.Limit, MinScore: effective.MinScore, ParentKind: parentKind,
		},
	}
	entities := s.Service.Entities()
	for _, candidate := range candidates {
		reasons := make([]SimilarReason, 0, len(candidate.Factors))
		for _, factor := range candidate.Factors {
			reasons = append(reasons, SimilarReason{
				Name: factor.Name, Weight: factor.Weight, Score: factor.Score,
				Terms: factor.Terms, DistinctiveTerms: factor.DistinctiveTerms,
			})
		}
		ancestors := make([]ParentAncestorView, 0, len(candidate.Ancestors))
		for _, ancestor := range candidate.Ancestors {
			ancestors = append(ancestors, ParentAncestorView{
				ID: ancestor.ID, Kind: ancestor.Kind, Title: ancestor.Title,
				State: domain.EntityState(entities, ancestor.ID),
			})
		}
		output.Candidates = append(output.Candidates, ParentCandidateView{
			ParentID:  candidate.Entity.ID,
			Entity:    s.entityView(candidate.Entity, false),
			Ancestors: ancestors,
			Score:     candidate.Score,
			Reasons:   reasons,
		})
	}
	return nil, output, nil
}
