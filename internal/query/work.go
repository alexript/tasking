package query

import (
	"fmt"
	"math"
	"sort"

	"github.com/alexript/tasking/internal/domain"
)

type PickWorkInput struct {
	AncestorID    domain.ID                `json:"ancestor_id,omitempty"`
	Kinds         []domain.Kind            `json:"kinds,omitempty"`
	Limit         int                      `json:"limit,omitempty"`
	ExcludeIDs    []domain.ID              `json:"exclude_ids,omitempty"`
	SelectionMode domain.WorkSelectionMode `json:"selection_mode,omitempty"`
}

type WorkReason struct {
	Priority                   int64                    `json:"priority"`
	TransitivelyUnblockedCount int                      `json:"transitively_unblocked_count"`
	DirectlyUnblockedCount     int                      `json:"directly_unblocked_count"`
	SelectionMode              domain.WorkSelectionMode `json:"selection_mode"`
	SelectionGroup             string                   `json:"selection_group"`
	AppliedFilters             PickWorkInput            `json:"applied_filters"`
}

type BlockedCandidate struct {
	Entity               *domain.Entity `json:"entity"`
	BlockingDependencies []domain.ID    `json:"blocking_dependencies"`
}

type PickWorkResult struct {
	Selected          *domain.Entity     `json:"selected"`
	Alternatives      []*domain.Entity   `json:"alternatives"`
	Reason            WorkReason         `json:"reason"`
	BlockedCandidates []BlockedCandidate `json:"blocked_candidates"`
}

type rankedWork struct {
	entity     *domain.Entity
	transitive int
	direct     int
}

func ReadyWork(entities map[domain.ID]*domain.Entity) ([]*domain.Entity, error) {
	return ReadyWorkWithMode(entities, domain.WorkSelectionDefault)
}

func ReadyWorkWithMode(entities map[domain.ID]*domain.Entity, mode domain.WorkSelectionMode) ([]*domain.Entity, error) {
	result, err := PickWork(entities, PickWorkInput{Kinds: []domain.Kind{domain.KindTask, domain.KindSubtask, domain.KindBug}, Limit: math.MaxInt, SelectionMode: mode})
	if err != nil {
		return nil, err
	}
	ready := []*domain.Entity{}
	if result.Selected != nil {
		ready = append(ready, result.Selected)
	}
	ready = append(ready, result.Alternatives...)
	return ready, nil
}

func PickWork(entities map[domain.ID]*domain.Entity, input PickWorkInput) (PickWorkResult, error) {
	if input.Limit < 0 {
		return PickWorkResult{}, fmt.Errorf("limit must not be negative")
	}
	if input.SelectionMode == "" {
		input.SelectionMode = domain.WorkSelectionDefault
	}
	if !input.SelectionMode.Valid() {
		return PickWorkResult{}, fmt.Errorf("unknown work selection mode %q", input.SelectionMode)
	}
	input.Kinds = append([]domain.Kind(nil), input.Kinds...)
	input.ExcludeIDs = append([]domain.ID(nil), input.ExcludeIDs...)
	result := PickWorkResult{
		Alternatives:      []*domain.Entity{},
		BlockedCandidates: []BlockedCandidate{},
		Reason:            WorkReason{SelectionMode: input.SelectionMode, AppliedFilters: input},
	}
	for _, kind := range input.Kinds {
		if kind != domain.KindTask && kind != domain.KindSubtask && kind != domain.KindBug {
			return PickWorkResult{}, fmt.Errorf("kind %q is not workable", kind)
		}
	}
	var ranked []rankedWork
	for id, entity := range entities {
		if !workableKind(entity.Kind, input.Kinds) || excludedWork(id, input.ExcludeIDs) {
			continue
		}
		if domain.IsHidden(id, entities) || domain.IsDone(entities, id) || len(domain.ActiveChildren(entities, id)) > 0 {
			continue
		}
		if input.AncestorID != "" && !workHasAncestor(entity, input.AncestorID, entities) {
			continue
		}
		if !availableAncestors(entity, entities) {
			continue
		}
		blocked := domain.BlockedDependencies(entities, id)
		if len(blocked) > 0 {
			result.BlockedCandidates = append(result.BlockedCandidates, BlockedCandidate{
				Entity: entity.Clone(), BlockingDependencies: append([]domain.ID(nil), blocked...),
			})
			continue
		}
		transitive, direct := unblockedCounts(entities, id)
		ranked = append(ranked, rankedWork{entity: entity, transitive: transitive, direct: direct})
	}
	sort.Slice(ranked, func(i, j int) bool {
		left, right := ranked[i], ranked[j]
		if input.SelectionMode == domain.WorkSelectionBugsFirst && left.entity.Kind == domain.KindBug != (right.entity.Kind == domain.KindBug) {
			return left.entity.Kind == domain.KindBug
		}
		if left.entity.Priority != right.entity.Priority {
			return left.entity.Priority < right.entity.Priority
		}
		if left.transitive != right.transitive {
			return left.transitive > right.transitive
		}
		if left.direct != right.direct {
			return left.direct > right.direct
		}
		if !left.entity.CreatedAt.Equal(right.entity.CreatedAt) {
			return left.entity.CreatedAt.Before(right.entity.CreatedAt)
		}
		return left.entity.ID < right.entity.ID
	})
	sort.Slice(result.BlockedCandidates, func(i, j int) bool {
		left, right := result.BlockedCandidates[i], result.BlockedCandidates[j]
		if len(left.BlockingDependencies) != len(right.BlockingDependencies) {
			return len(left.BlockingDependencies) < len(right.BlockingDependencies)
		}
		if left.Entity.Priority != right.Entity.Priority {
			return left.Entity.Priority < right.Entity.Priority
		}
		return left.Entity.ID < right.Entity.ID
	})
	if len(ranked) == 0 {
		return result, nil
	}
	result.Selected = ranked[0].entity.Clone()
	result.Reason.Priority = ranked[0].entity.Priority
	result.Reason.TransitivelyUnblockedCount = ranked[0].transitive
	result.Reason.DirectlyUnblockedCount = ranked[0].direct
	result.Reason.SelectionGroup = "all"
	if input.SelectionMode == domain.WorkSelectionBugsFirst {
		result.Reason.SelectionGroup = "task_subtask"
		if ranked[0].entity.Kind == domain.KindBug {
			result.Reason.SelectionGroup = "bug"
		}
	}
	limit := input.Limit
	if limit == 0 {
		limit = 5
	}
	for index := 1; index < len(ranked) && len(result.Alternatives) < limit; index++ {
		result.Alternatives = append(result.Alternatives, ranked[index].entity.Clone())
	}
	return result, nil
}

func workableKind(kind domain.Kind, allowed []domain.Kind) bool {
	if kind != domain.KindTask && kind != domain.KindSubtask && kind != domain.KindBug {
		return false
	}
	if len(allowed) == 0 {
		return true
	}
	for _, candidate := range allowed {
		if candidate == kind {
			return true
		}
	}
	return false
}

func excludedWork(id domain.ID, excluded []domain.ID) bool {
	for _, candidate := range excluded {
		if candidate == id {
			return true
		}
	}
	return false
}

func workHasAncestor(entity *domain.Entity, ancestor domain.ID, entities map[domain.ID]*domain.Entity) bool {
	visited := map[domain.ID]bool{}
	for entity != nil && entity.ParentID != "" && !visited[entity.ID] {
		if entity.ParentID == ancestor {
			return true
		}
		visited[entity.ID] = true
		entity = entities[entity.ParentID]
	}
	return false
}

func availableAncestors(entity *domain.Entity, entities map[domain.ID]*domain.Entity) bool {
	visited := map[domain.ID]bool{}
	for entity != nil && entity.ParentID != "" && !visited[entity.ID] {
		visited[entity.ID] = true
		parentID := entity.ParentID
		parent := entities[parentID]
		if parent == nil || domain.IsHidden(parentID, entities) || domain.IsDone(entities, parentID) {
			return false
		}
		entity = parent
	}
	return true
}

func unblockedCounts(entities map[domain.ID]*domain.Entity, id domain.ID) (int, int) {
	unblocked, direct := unblockedEntities(entities, id)
	return len(unblocked), direct
}

func unblockedEntities(entities map[domain.ID]*domain.Entity, id domain.ID) ([]*domain.Entity, int) {
	visited := map[domain.ID]bool{id: true}
	queue := []domain.ID{id}
	unblocked := []*domain.Entity{}
	direct := 0
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, blockedID := range domain.Blocks(entities, current) {
			if visited[blockedID] || domain.IsHidden(blockedID, entities) || domain.IsDone(entities, blockedID) {
				continue
			}
			visited[blockedID] = true
			blocked := entities[blockedID]
			unblocked = append(unblocked, blocked)
			if current == id {
				direct++
			}
			queue = append(queue, blockedID)
		}
	}
	return unblocked, direct
}
