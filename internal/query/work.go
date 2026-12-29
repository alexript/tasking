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
	input, err := normalizePickWorkInput(input)
	if err != nil {
		return PickWorkResult{}, err
	}
	result := PickWorkResult{
		Alternatives:      []*domain.Entity{},
		BlockedCandidates: []BlockedCandidate{},
		Reason:            WorkReason{SelectionMode: input.SelectionMode, AppliedFilters: input},
	}
	ranked := collectWorkCandidates(entities, reverseDependencies(entities), input, &result)
	sortRankedWork(ranked, input.SelectionMode)
	sortBlockedCandidates(result.BlockedCandidates)
	if len(ranked) == 0 {
		return result, nil
	}
	selectRankedWork(&result, ranked, input)
	return result, nil
}

// normalizePickWorkInput validates the input, defaults the selection mode,
// and copies the filter slices so the applied filters snapshot stays
// independent of the caller's memory.
func normalizePickWorkInput(input PickWorkInput) (PickWorkInput, error) {
	if input.Limit < 0 {
		return PickWorkInput{}, fmt.Errorf("limit must not be negative")
	}
	if input.SelectionMode == "" {
		input.SelectionMode = domain.WorkSelectionDefault
	}
	if !input.SelectionMode.Valid() {
		return PickWorkInput{}, fmt.Errorf("unknown work selection mode %q", input.SelectionMode)
	}
	input.Kinds = append([]domain.Kind(nil), input.Kinds...)
	input.ExcludeIDs = append([]domain.ID(nil), input.ExcludeIDs...)
	for _, kind := range input.Kinds {
		if kind != domain.KindTask && kind != domain.KindSubtask && kind != domain.KindBug {
			return PickWorkInput{}, fmt.Errorf("kind %q is not workable", kind)
		}
	}
	return input, nil
}

// collectWorkCandidates walks the entities and splits them into ranked ready
// candidates and blocked candidates with their blocking dependencies. The
// reverse dependency graph is built once for the whole selection instead of
// rescanning every DependsOn list per candidate.
func collectWorkCandidates(entities map[domain.ID]*domain.Entity, reverse map[domain.ID][]domain.ID, input PickWorkInput, result *PickWorkResult) []rankedWork {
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
		transitive, direct := unblockedCountsInGraph(entities, reverse, id)
		ranked = append(ranked, rankedWork{entity: entity, transitive: transitive, direct: direct})
	}
	return ranked
}

// sortRankedWork orders the ready candidates: bugs first when the mode asks
// for it, then ascending priority, descending unblock impact, oldest first,
// and ID as the tie-breaker.
func sortRankedWork(ranked []rankedWork, mode domain.WorkSelectionMode) {
	sort.Slice(ranked, func(i, j int) bool {
		left, right := ranked[i], ranked[j]
		if mode == domain.WorkSelectionBugsFirst && left.entity.Kind == domain.KindBug != (right.entity.Kind == domain.KindBug) {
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
}

// sortBlockedCandidates orders the blocked candidates by fewest blocking
// dependencies, then ascending priority, then ID.
func sortBlockedCandidates(candidates []BlockedCandidate) {
	sort.Slice(candidates, func(i, j int) bool {
		left, right := candidates[i], candidates[j]
		if len(left.BlockingDependencies) != len(right.BlockingDependencies) {
			return len(left.BlockingDependencies) < len(right.BlockingDependencies)
		}
		if left.Entity.Priority != right.Entity.Priority {
			return left.Entity.Priority < right.Entity.Priority
		}
		return left.Entity.ID < right.Entity.ID
	})
}

// selectRankedWork fills the selection reason from the top-ranked candidate
// and appends the remaining ranked entities as alternatives up to the limit.
func selectRankedWork(result *PickWorkResult, ranked []rankedWork, input PickWorkInput) {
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
	return unblockedCountsInGraph(entities, reverseDependencies(entities), id)
}

func unblockedCountsInGraph(entities map[domain.ID]*domain.Entity, reverse map[domain.ID][]domain.ID, id domain.ID) (int, int) {
	unblocked, direct := unblockedEntitiesInGraph(entities, reverse, id)
	return len(unblocked), direct
}

func unblockedEntities(entities map[domain.ID]*domain.Entity, id domain.ID) ([]*domain.Entity, int) {
	return unblockedEntitiesInGraph(entities, reverseDependencies(entities), id)
}

// reverseDependencies builds the reverse dependency graph with the same
// sorted ordering domain.Blocks produces, so traversal order and results stay
// identical while each BFS step becomes O(dependents).
func reverseDependencies(entities map[domain.ID]*domain.Entity) map[domain.ID][]domain.ID {
	reverse := map[domain.ID][]domain.ID{}
	for candidateID, entity := range entities {
		for _, dependencyID := range entity.DependsOn {
			reverse[dependencyID] = append(reverse[dependencyID], candidateID)
		}
	}
	for dependencyID, dependents := range reverse {
		sort.Slice(dependents, func(left, right int) bool { return dependents[left] < dependents[right] })
		reverse[dependencyID] = dependents
	}
	return reverse
}

func unblockedEntitiesInGraph(entities map[domain.ID]*domain.Entity, reverse map[domain.ID][]domain.ID, id domain.ID) ([]*domain.Entity, int) {
	visited := map[domain.ID]bool{id: true}
	queue := []domain.ID{id}
	unblocked := []*domain.Entity{}
	direct := 0
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, blockedID := range reverse[current] {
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
