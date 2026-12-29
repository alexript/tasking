package query

import (
	"fmt"
	"math"
	"sort"

	"github.com/alexript/tasking/internal/domain"
)

const PriorityRecommendationAlgorithmVersion = "priority-recommendations-v1"

const (
	PriorityRuleParentChildMismatch = "parent_child_mismatch"
	PriorityRuleSiblingMismatch     = "sibling_mismatch"
	PriorityRuleUnblockImpact       = "unblock_impact"
	PriorityRuleReadyOrder          = "ready_order"
)

type PriorityRecommendationOptions struct {
	AncestorID     domain.ID     `json:"ancestor_id,omitempty"`
	Kinds          []domain.Kind `json:"kinds,omitempty"`
	IncludeDone    bool          `json:"include_done,omitempty"`
	IncludeDeleted bool          `json:"include_deleted,omitempty"`
}

type PriorityFactor struct {
	Name         string  `json:"name"`
	Value        float64 `json:"value"`
	Weight       float64 `json:"weight"`
	Contribution float64 `json:"contribution"`
}

type PriorityRecommendation struct {
	ID                string           `json:"id"`
	AlgorithmVersion  string           `json:"algorithm_version"`
	Rule              string           `json:"rule"`
	Entity            *domain.Entity   `json:"entity"`
	CurrentPriority   int64            `json:"current_priority"`
	SuggestedPriority int64            `json:"suggested_priority"`
	Score             float64          `json:"score"`
	Reasons           []string         `json:"reasons"`
	Factors           []PriorityFactor `json:"factors"`
}

func PriorityRecommendations(index *Index, options PriorityRecommendationOptions) ([]PriorityRecommendation, error) {
	if index == nil {
		return nil, fmt.Errorf("entity index is required")
	}
	for _, kind := range options.Kinds {
		if !kind.Valid() {
			return nil, fmt.Errorf("invalid entity kind %q", kind)
		}
	}
	entities := index.Snapshot()
	active := priorityCandidates(entities, PriorityMetricsOptions{IncludeDone: options.IncludeDone, IncludeDeleted: options.IncludeDeleted})
	targets := map[domain.ID]bool{}
	for _, entity := range active {
		if len(options.Kinds) > 0 && !containsKind(options.Kinds, entity.Kind) {
			continue
		}
		if options.AncestorID != "" && !workHasAncestor(entity, options.AncestorID, entities) {
			continue
		}
		targets[entity.ID] = true
	}

	recommendations := []PriorityRecommendation{}
	recommendations = append(recommendations, parentChildRecommendations(active, targets)...)
	recommendations = append(recommendations, siblingRecommendations(active, targets, entities)...)
	recommendations = append(recommendations, unblockImpactRecommendations(active, targets, entities)...)
	readyRecommendations, err := readyOrderRecommendations(entities, targets)
	if err != nil {
		return nil, err
	}
	recommendations = append(recommendations, readyRecommendations...)
	sort.Slice(recommendations, func(i, j int) bool {
		left, right := recommendations[i], recommendations[j]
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
	return recommendations, nil
}

func parentChildRecommendations(active []*domain.Entity, targets map[domain.ID]bool) []PriorityRecommendation {
	children := map[domain.ID][]*domain.Entity{}
	for _, entity := range active {
		children[entity.ParentID] = append(children[entity.ParentID], entity)
	}
	result := []PriorityRecommendation{}
	for _, parent := range active {
		if !targets[parent.ID] || len(children[parent.ID]) == 0 {
			continue
		}
		childPriority := children[parent.ID][0].Priority
		for _, child := range children[parent.ID][1:] {
			if child.Priority < childPriority {
				childPriority = child.Priority
			}
		}
		if parent.Priority <= childPriority {
			continue
		}
		gap := parent.Priority - childPriority
		result = append(result, newPriorityRecommendation(parent, PriorityRuleParentChildMismatch, childPriority,
			[]string{fmt.Sprintf("The parent %q priority %d is lower urgency than its most urgent active child priority %d.", parent.Title, parent.Priority, childPriority)},
			[]PriorityFactor{
				newPriorityFactor("priority_gap", priorityGapScore(gap), 0.7),
				newPriorityFactor("active_children", cappedScore(int64(len(children[parent.ID])), 3), 0.3),
			}))
	}
	return result
}

func siblingRecommendations(active []*domain.Entity, targets map[domain.ID]bool, entities map[domain.ID]*domain.Entity) []PriorityRecommendation {
	siblings := map[domain.ID][]*domain.Entity{}
	for _, entity := range active {
		siblings[entity.ParentID] = append(siblings[entity.ParentID], entity)
	}
	result := []PriorityRecommendation{}
	for _, group := range siblings {
		if len(group) < 2 {
			continue
		}
		impacts := make(map[domain.ID]int, len(group))
		for _, entity := range group {
			impacts[entity.ID] = entityTransitiveImpact(entities, entity.ID)
		}
		for position, entity := range group {
			if !targets[entity.ID] || position == 0 {
				continue
			}
			reference := group[0]
			if entity.Priority <= reference.Priority || impacts[entity.ID] <= impacts[reference.ID] {
				continue
			}
			gap := entity.Priority - reference.Priority
			result = append(result, newPriorityRecommendation(entity, PriorityRuleSiblingMismatch, reference.Priority,
				[]string{fmt.Sprintf("The entity unblocks %d entities transitively, compared with %d for higher-priority sibling %s.", impacts[entity.ID], impacts[reference.ID], reference.ID)},
				[]PriorityFactor{
					newPriorityFactor("relative_impact", cappedScore(int64(impacts[entity.ID]-impacts[reference.ID]), 3), 0.5),
					newPriorityFactor("priority_gap", priorityGapScore(gap), 0.3),
					newPriorityFactor("sibling_position", relativePositionScore(position+1, len(group)), 0.2),
				}))
		}
	}
	return result
}

func unblockImpactRecommendations(active []*domain.Entity, targets map[domain.ID]bool, entities map[domain.ID]*domain.Entity) []PriorityRecommendation {
	result := []PriorityRecommendation{}
	reverse := reverseDependencies(entities)
	for _, entity := range active {
		if !targets[entity.ID] || !entity.Kind.CanHaveDependencies() {
			continue
		}
		unblocked, direct := unblockedEntitiesInGraph(entities, reverse, entity.ID)
		if len(unblocked) < 2 && direct < 2 {
			continue
		}
		suggested := entity.Priority
		for _, blocked := range unblocked {
			if blocked.Priority < suggested {
				suggested = blocked.Priority
			}
		}
		if suggested == entity.Priority {
			continue
		}
		gap := entity.Priority - suggested
		result = append(result, newPriorityRecommendation(entity, PriorityRuleUnblockImpact, suggested,
			[]string{fmt.Sprintf("Completing this work directly unblocks %d and transitively unblocks %d active entities; the most urgent affected priority is %d.", direct, len(unblocked), suggested)},
			[]PriorityFactor{
				newPriorityFactor("unblock_impact", cappedScore(int64(len(unblocked)), 3), 0.6),
				newPriorityFactor("direct_impact", cappedScore(int64(direct), 2), 0.15),
				newPriorityFactor("priority_gap", priorityGapScore(gap), 0.25),
			}))
	}
	return result
}

func readyOrderRecommendations(entities map[domain.ID]*domain.Entity, targets map[domain.ID]bool) ([]PriorityRecommendation, error) {
	work, err := PickWork(entities, PickWorkInput{Limit: math.MaxInt})
	if err != nil {
		return nil, err
	}
	ordered := make([]*domain.Entity, 0, len(work.Alternatives)+1)
	if work.Selected != nil {
		ordered = append(ordered, work.Selected)
	}
	ordered = append(ordered, work.Alternatives...)
	reverse := reverseDependencies(entities)
	impacts := make(map[domain.ID]int, len(ordered))
	for _, entity := range ordered {
		impact, _ := unblockedCountsInGraph(entities, reverse, entity.ID)
		impacts[entity.ID] = impact
	}
	result := []PriorityRecommendation{}
	for position, entity := range ordered {
		if position == 0 || !targets[entity.ID] {
			continue
		}
		var reference *domain.Entity
		for _, earlier := range ordered[:position] {
			if earlier.Priority < entity.Priority && impacts[earlier.ID] < impacts[entity.ID] {
				reference = earlier
				break
			}
		}
		if reference == nil {
			continue
		}
		gap := entity.Priority - reference.Priority
		result = append(result, newPriorityRecommendation(entity, PriorityRuleReadyOrder, reference.Priority,
			[]string{fmt.Sprintf("Ready candidate %s ranks ahead with lower unblock impact %d versus %d; raising this candidate to priority %d would remove the priority inversion.", reference.ID, impacts[reference.ID], impacts[entity.ID], reference.Priority)},
			[]PriorityFactor{
				newPriorityFactor("relative_impact", cappedScore(int64(impacts[entity.ID]-impacts[reference.ID]), 3), 0.55),
				newPriorityFactor("priority_gap", priorityGapScore(gap), 0.25),
				newPriorityFactor("ready_position", relativePositionScore(position+1, len(ordered)), 0.2),
			}))
	}
	return result, nil
}

func newPriorityRecommendation(entity *domain.Entity, rule string, suggested int64, reasons []string, factors []PriorityFactor) PriorityRecommendation {
	score := 0.0
	for _, factor := range factors {
		score += factor.Contribution
	}
	return PriorityRecommendation{
		ID:                fmt.Sprintf("PR1:%s:%s", rule, entity.ID),
		AlgorithmVersion:  PriorityRecommendationAlgorithmVersion,
		Rule:              rule,
		Entity:            entity.Clone(),
		CurrentPriority:   entity.Priority,
		SuggestedPriority: suggested,
		Score:             roundedScore(score),
		Reasons:           append([]string{}, reasons...),
		Factors:           append([]PriorityFactor{}, factors...),
	}
}

func newPriorityFactor(name string, value, weight float64) PriorityFactor {
	return PriorityFactor{Name: name, Value: roundedScore(value), Weight: weight, Contribution: roundedScore(value * weight)}
}

func priorityGapScore(gap int64) float64 {
	return cappedScore(gap, 100)
}

func cappedScore(value int64, maximum int64) float64 {
	if value <= 0 {
		return 0
	}
	if value >= maximum {
		return 1
	}
	return float64(value) / float64(maximum)
}

func relativePositionScore(position, total int) float64 {
	if position <= 1 || total <= 1 {
		return 0
	}
	return float64(position-1) / float64(total-1)
}

func roundedScore(score float64) float64 {
	return math.Round(score*1_000_000) / 1_000_000
}

func entityTransitiveImpact(entities map[domain.ID]*domain.Entity, id domain.ID) int {
	impact, _ := unblockedCounts(entities, id)
	return impact
}
