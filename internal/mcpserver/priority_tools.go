package mcpserver

import (
	"context"
	"fmt"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type AnalyzePrioritiesInput struct {
	ID             domain.ID     `json:"id,omitempty" jsonschema:"analyze a single entity"`
	AncestorID     domain.ID     `json:"ancestor_id,omitempty" jsonschema:"restrict the analysis to descendants of this ancestor"`
	Kinds          []domain.Kind `json:"kinds,omitempty" jsonschema:"analyzed entity kinds; defaults to all kinds"`
	IncludeDone    bool          `json:"include_done,omitempty" jsonschema:"include done entities"`
	IncludeDeleted bool          `json:"include_deleted,omitempty" jsonschema:"include deleted entities"`
	MinScore       *float64      `json:"min_score,omitempty" jsonschema:"minimum recommendation score in [0,1]"`
	Limit          *int          `json:"limit,omitempty" jsonschema:"maximum number of recommendations"`
}

type AnalysisScope struct {
	EntityID   domain.ID `json:"entity_id,omitempty"`
	AncestorID domain.ID `json:"ancestor_id,omitempty"`
	Entities   int       `json:"entities"`
}

type PriorityRecommendationView struct {
	ID                string                 `json:"id"`
	AlgorithmVersion  string                 `json:"algorithm_version"`
	Rule              string                 `json:"rule"`
	Entity            EntityView             `json:"entity"`
	CurrentPriority   int64                  `json:"current_priority"`
	SuggestedPriority int64                  `json:"suggested_priority"`
	Score             float64                `json:"score"`
	Reasons           []string               `json:"reasons"`
	Factors           []query.PriorityFactor `json:"factors"`
}

type AnalyzePrioritiesDefaults struct {
	Limit          int           `json:"limit"`
	MinScore       float64       `json:"min_score"`
	Kinds          []domain.Kind `json:"kinds"`
	IncludeDone    bool          `json:"include_done"`
	IncludeDeleted bool          `json:"include_deleted"`
}

type AnalyzePrioritiesOutput struct {
	Scope            AnalysisScope                       `json:"scope"`
	AlgorithmVersion string                              `json:"algorithm_version"`
	Observations     []query.PriorityAnalysisObservation `json:"observations"`
	Recommendations  []PriorityRecommendationView        `json:"recommendations"`
	Defaults         AnalyzePrioritiesDefaults           `json:"defaults"`
}

func (s *Server) analyzePrioritiesTool(_ context.Context, _ *mcp.CallToolRequest, input AnalyzePrioritiesInput) (*mcp.CallToolResult, AnalyzePrioritiesOutput, error) {
	for _, kind := range input.Kinds {
		if !validEntityKind(kind) {
			return nil, AnalyzePrioritiesOutput{}, fmt.Errorf("invalid kind %q; allowed: epic, story, task, subtask, bug", kind)
		}
	}
	if input.Limit != nil && *input.Limit < 0 {
		return nil, AnalyzePrioritiesOutput{}, fmt.Errorf("limit must not be negative")
	}
	if input.MinScore != nil && (*input.MinScore < 0 || *input.MinScore > 1) {
		return nil, AnalyzePrioritiesOutput{}, fmt.Errorf("min_score must be within [0,1]")
	}
	options := query.PriorityAnalysisOptions{
		ID: input.ID, AncestorID: input.AncestorID, Kinds: input.Kinds,
		IncludeDone: input.IncludeDone, IncludeDeleted: input.IncludeDeleted,
	}
	if input.MinScore != nil {
		options.MinScore = *input.MinScore
	}
	if input.Limit != nil {
		options.Limit = *input.Limit
	}
	if err := s.Service.Reload(); err != nil {
		return nil, AnalyzePrioritiesOutput{}, err
	}
	analysis, err := s.Service.AnalyzePriorities(options)
	if err != nil {
		return nil, AnalyzePrioritiesOutput{}, err
	}
	output := AnalyzePrioritiesOutput{
		Scope:            AnalysisScope{EntityID: analysis.ID, AncestorID: analysis.AncestorID, Entities: analysis.Entities},
		AlgorithmVersion: analysis.AlgorithmVersion,
		Observations:     analysis.Observations,
		Recommendations:  []PriorityRecommendationView{},
		Defaults:         analysisDefaults(options),
	}
	for _, recommendation := range analysis.Recommendations {
		output.Recommendations = append(output.Recommendations, PriorityRecommendationView{
			ID: recommendation.ID, AlgorithmVersion: recommendation.AlgorithmVersion, Rule: recommendation.Rule,
			Entity:          s.entityView(recommendation.Entity, false),
			CurrentPriority: recommendation.CurrentPriority, SuggestedPriority: recommendation.SuggestedPriority,
			Score: recommendation.Score, Reasons: recommendation.Reasons, Factors: recommendation.Factors,
		})
	}
	return nil, output, nil
}

func analysisDefaults(options query.PriorityAnalysisOptions) AnalyzePrioritiesDefaults {
	effective := query.EffectivePriorityAnalysisOptions(options)
	return AnalyzePrioritiesDefaults{
		Limit: effective.Limit, MinScore: effective.MinScore, Kinds: effective.Kinds,
		IncludeDone: effective.IncludeDone, IncludeDeleted: effective.IncludeDeleted,
	}
}
