package query

import (
	"fmt"
	"sort"

	"github.com/alexript/tasking/internal/domain"
)

const (
	PriorityAnalysisAlgorithmVersion = "priority-analysis-v1"
	DefaultAnalysisLimit             = 10
)

type PrioritySeverity string

const (
	PrioritySeverityInfo     PrioritySeverity = "info"
	PrioritySeverityWarning  PrioritySeverity = "warning"
	PrioritySeverityCritical PrioritySeverity = "critical"
)

const (
	PriorityObservationParentCycle       = "parent_cycle"
	PriorityObservationMissingParent     = "missing_parent"
	PriorityObservationAncestorNotEpic   = "ancestor_not_epic"
	PriorityObservationMissingDependency = "missing_dependency"
	PriorityObservationInvalidDependency = "invalid_dependency"
)

type PriorityAnalysisOptions struct {
	ID             domain.ID
	AncestorID     domain.ID
	Kinds          []domain.Kind
	IncludeDone    bool
	IncludeDeleted bool
	MinScore       float64
	Limit          int
}

type PriorityAnalysisObservation struct {
	ID       string           `json:"id"`
	Rule     string           `json:"rule"`
	EntityID domain.ID        `json:"entity_id"`
	Severity PrioritySeverity `json:"severity"`
	Detail   string           `json:"detail"`
}

type PriorityAnalysis struct {
	AlgorithmVersion string                        `json:"algorithm_version"`
	ID               domain.ID                     `json:"id,omitempty"`
	AncestorID       domain.ID                     `json:"ancestor_id,omitempty"`
	Entities         int                           `json:"entities"`
	Observations     []PriorityAnalysisObservation `json:"observations"`
	Recommendations  []PriorityRecommendation      `json:"recommendations"`
}

// EffectivePriorityAnalysisOptions returns the options AnalyzePriorities
// applies after filling unset fields and clamping values, so callers can
// report the applied defaults.
func EffectivePriorityAnalysisOptions(options PriorityAnalysisOptions) PriorityAnalysisOptions {
	limit := options.Limit
	if limit <= 0 {
		limit = DefaultAnalysisLimit
	}
	minScore := options.MinScore
	if minScore < 0 {
		minScore = 0
	}
	if minScore > 1 {
		minScore = 1
	}
	kinds := make([]domain.Kind, 0, len(options.Kinds))
	if len(options.Kinds) == 0 {
		kinds = append(kinds, domain.KindEpic, domain.KindStory, domain.KindTask, domain.KindSubtask, domain.KindBug)
	} else {
		for _, kind := range options.Kinds {
			if kind.Valid() {
				kinds = append(kinds, kind)
			}
		}
	}
	return PriorityAnalysisOptions{
		ID: options.ID, AncestorID: options.AncestorID, Kinds: kinds,
		IncludeDone: options.IncludeDone, IncludeDeleted: options.IncludeDeleted,
		MinScore: minScore, Limit: limit,
	}
}

// AnalyzePriorities performs a read-only priority analysis of a single entity,
// a branch, or the whole project. Observations report hierarchy and dependency
// anomalies with stable IDs and severities; recommendations reuse the shared
// priority heuristics and are filtered by MinScore and truncated to Limit in
// deterministic order.
func AnalyzePriorities(index *Index, options PriorityAnalysisOptions) (PriorityAnalysis, error) {
	if index == nil {
		return PriorityAnalysis{}, fmt.Errorf("entity index is required")
	}
	if err := validatePriorityAnalysisOptions(options); err != nil {
		return PriorityAnalysis{}, err
	}
	effective := EffectivePriorityAnalysisOptions(options)
	entities := index.Snapshot()
	targets, err := priorityAnalysisTargets(index, entities, effective)
	if err != nil {
		return PriorityAnalysis{}, err
	}
	recommendations, err := priorityAnalysisRecommendations(entities, targets, effective)
	if err != nil {
		return PriorityAnalysis{}, err
	}
	return PriorityAnalysis{
		AlgorithmVersion: PriorityAnalysisAlgorithmVersion,
		ID:               effective.ID,
		AncestorID:       effective.AncestorID,
		Entities:         len(targets),
		Observations:     priorityAnalysisObservations(entities, targets),
		Recommendations:  recommendations,
	}, nil
}

func validatePriorityAnalysisOptions(options PriorityAnalysisOptions) error {
	for _, kind := range options.Kinds {
		if !kind.Valid() {
			return fmt.Errorf("invalid entity kind %q", kind)
		}
	}
	if options.MinScore < 0 || options.MinScore > 1 {
		return fmt.Errorf("min_score must be within [0,1]")
	}
	if options.Limit < 0 {
		return fmt.Errorf("limit must not be negative")
	}
	if options.ID != "" && options.AncestorID != "" {
		return fmt.Errorf("id and ancestor_id are mutually exclusive")
	}
	for _, kind := range options.Kinds {
		if !kind.Valid() {
			return fmt.Errorf("invalid entity kind %q", kind)
		}
	}
	return nil
}

func priorityAnalysisTargets(index *Index, entities map[domain.ID]*domain.Entity, effective PriorityAnalysisOptions) (map[domain.ID]bool, error) {
	kindAllowed := map[domain.Kind]bool{}
	for _, kind := range effective.Kinds {
		kindAllowed[kind] = true
	}
	matches := func(entity *domain.Entity) bool {
		if !kindAllowed[entity.Kind] {
			return false
		}
		switch domain.EntityState(entities, entity.ID) {
		case domain.StateDone:
			return effective.IncludeDone
		case domain.StateDeleted:
			return effective.IncludeDeleted
		default:
			return true
		}
	}

	targets := map[domain.ID]bool{}
	switch {
	case effective.ID != "":
		entity, ok := entities[effective.ID]
		if !ok {
			return nil, domain.WithEntityID(effective.ID, domain.ErrEntityNotFound)
		}
		if matches(entity) {
			targets[entity.ID] = true
		}
	case effective.AncestorID != "":
		if _, ok := entities[effective.AncestorID]; !ok {
			return nil, domain.WithEntityID(effective.AncestorID, domain.ErrEntityNotFound)
		}
		for id, entity := range entities {
			if entity.ID != effective.AncestorID && indexIsDescendantOf(index, entity, effective.AncestorID) && matches(entity) {
				targets[id] = true
			}
		}
	default:
		for id, entity := range entities {
			if matches(entity) {
				targets[id] = true
			}
		}
	}
	return targets, nil
}

func priorityAnalysisObservations(entities map[domain.ID]*domain.Entity, targets map[domain.ID]bool) []PriorityAnalysisObservation {
	observations := []PriorityAnalysisObservation{}
	for _, id := range sortedTargetIDs(targets) {
		observations = append(observations, priorityObservations(entities, entities[id])...)
	}
	sort.Slice(observations, func(i, j int) bool {
		left, right := observations[i], observations[j]
		if left.Severity != right.Severity {
			return prioritySeverityRank(left.Severity) < prioritySeverityRank(right.Severity)
		}
		if left.Rule != right.Rule {
			return left.Rule < right.Rule
		}
		if left.EntityID != right.EntityID {
			return left.EntityID < right.EntityID
		}
		return left.Detail < right.Detail
	})
	return observations
}

func priorityAnalysisRecommendations(entities map[domain.ID]*domain.Entity, targets map[domain.ID]bool, effective PriorityAnalysisOptions) ([]PriorityRecommendation, error) {
	active := priorityCandidates(entities, PriorityMetricsOptions{IncludeDone: effective.IncludeDone, IncludeDeleted: effective.IncludeDeleted})
	recommendations := []PriorityRecommendation{}
	recommendations = append(recommendations, parentChildRecommendations(active, targets)...)
	recommendations = append(recommendations, siblingRecommendations(active, targets, entities)...)
	recommendations = append(recommendations, unblockImpactRecommendations(active, targets, entities)...)
	readyRecommendations, err := readyOrderRecommendations(entities, targets)
	if err != nil {
		return nil, err
	}
	recommendations = append(recommendations, readyRecommendations...)
	return filterAndRankRecommendations(recommendations, effective.MinScore, effective.Limit), nil
}

func filterAndRankRecommendations(recommendations []PriorityRecommendation, minScore float64, limit int) []PriorityRecommendation {
	filtered := make([]PriorityRecommendation, 0, len(recommendations))
	for _, recommendation := range recommendations {
		if recommendation.Score >= minScore {
			filtered = append(filtered, recommendation)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		left, right := filtered[i], filtered[j]
		if left.Score != right.Score {
			return left.Score > right.Score
		}
		if left.CurrentPriority != right.CurrentPriority {
			return left.CurrentPriority < right.CurrentPriority
		}
		if left.Entity.ID != right.Entity.ID {
			return left.Entity.ID < right.Entity.ID
		}
		return left.Rule < right.Rule
	})
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return filtered
}

func sortedTargetIDs(targets map[domain.ID]bool) []domain.ID {
	ids := make([]domain.ID, 0, len(targets))
	for id := range targets {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func priorityObservations(entities map[domain.ID]*domain.Entity, entity *domain.Entity) []PriorityAnalysisObservation {
	observations := []PriorityAnalysisObservation{}
	visited := map[domain.ID]bool{entity.ID: true}
	current := entity
	for current.ParentID != "" {
		parentID := current.ParentID
		if visited[parentID] {
			observations = append(observations, newPriorityObservation(PriorityObservationParentCycle, entity.ID,
				PrioritySeverityCritical, fmt.Sprintf("parent cycle at %s", parentID)))
			break
		}
		visited[parentID] = true
		parent := entities[parentID]
		if parent == nil {
			observations = append(observations, newPriorityObservation(PriorityObservationMissingParent, entity.ID,
				PrioritySeverityCritical, fmt.Sprintf("parent %s is missing", parentID)))
			break
		}
		current = parent
	}
	if len(observations) == 0 && current.Kind != domain.KindEpic {
		observations = append(observations, newPriorityObservation(PriorityObservationAncestorNotEpic, entity.ID,
			PrioritySeverityWarning, fmt.Sprintf("ancestor %s is not an epic", current.ID)))
	}
	for _, dependencyID := range entity.DependsOn {
		dependency := entities[dependencyID]
		switch {
		case dependency == nil:
			observations = append(observations, newPriorityObservation(PriorityObservationMissingDependency, entity.ID,
				PrioritySeverityWarning, fmt.Sprintf("dependency %s is missing", dependencyID), dependencyID))
		case !entity.Kind.CanHaveDependencies() || !dependency.Kind.CanHaveDependencies():
			observations = append(observations, newPriorityObservation(PriorityObservationInvalidDependency, entity.ID,
				PrioritySeverityWarning, fmt.Sprintf("dependency %s has an invalid type", dependencyID), dependencyID))
		}
	}
	return observations
}

func newPriorityObservation(rule string, entityID domain.ID, severity PrioritySeverity, detail string, qualifiers ...domain.ID) PriorityAnalysisObservation {
	id := fmt.Sprintf("PA1:%s:%s", rule, entityID)
	for _, qualifier := range qualifiers {
		id += ":" + string(qualifier)
	}
	return PriorityAnalysisObservation{ID: id, Rule: rule, EntityID: entityID, Severity: severity, Detail: detail}
}

func prioritySeverityRank(severity PrioritySeverity) int {
	switch severity {
	case PrioritySeverityCritical:
		return 0
	case PrioritySeverityWarning:
		return 1
	default:
		return 2
	}
}
