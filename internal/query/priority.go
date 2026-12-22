package query

import (
	"fmt"
	"math"
	"sort"

	"github.com/alexript/tasking/internal/domain"
)

type PriorityMetricsOptions struct {
	IncludeDone    bool `json:"include_done,omitempty"`
	IncludeDeleted bool `json:"include_deleted,omitempty"`
}

type PriorityPosition struct {
	Position int `json:"position"`
	Total    int `json:"total"`
}

type PriorityMetrics struct {
	Entity                  *domain.Entity    `json:"entity"`
	Priority                int64             `json:"priority"`
	State                   domain.State      `json:"state"`
	Depth                   int               `json:"depth"`
	DepthKnown              bool              `json:"depth_known"`
	Sibling                 *PriorityPosition `json:"sibling,omitempty"`
	Branch                  *PriorityPosition `json:"branch,omitempty"`
	Project                 *PriorityPosition `json:"project,omitempty"`
	DirectUnblockImpact     int               `json:"direct_unblock_impact"`
	TransitiveUnblockImpact int               `json:"transitive_unblock_impact"`
	PickWork                *PriorityPosition `json:"pick_work,omitempty"`
	Issues                  []string          `json:"issues"`
}

func EntityPriorityMetrics(index *Index, id domain.ID, options PriorityMetricsOptions) (PriorityMetrics, error) {
	if index == nil {
		return PriorityMetrics{}, fmt.Errorf("entity index is required")
	}
	entity, ok := index.Entity(id)
	if !ok {
		return PriorityMetrics{}, domain.WithEntityID(id, domain.ErrEntityNotFound)
	}
	entities := index.Snapshot()
	state := domain.EntityState(entities, id)
	depth, root, issues := entityAncestry(entities, entity)
	metrics := PriorityMetrics{
		Entity:     entity,
		Priority:   entity.Priority,
		State:      state,
		Depth:      depth,
		DepthKnown: depth >= 0,
		Issues:     issues,
	}
	for _, dependencyID := range entity.DependsOn {
		if entities[dependencyID] == nil {
			metrics.Issues = append(metrics.Issues, fmt.Sprintf("dependency %s is missing", dependencyID))
		}
	}
	sort.Strings(metrics.Issues)

	candidates := priorityCandidates(entities, options)
	metrics.Sibling = priorityPosition(candidates, func(candidate *domain.Entity) bool {
		return candidate.ParentID == entity.ParentID
	}, id)
	metrics.Project = priorityPosition(candidates, func(*domain.Entity) bool { return true }, id)
	if root != "" {
		metrics.Branch = priorityPosition(candidates, func(candidate *domain.Entity) bool {
			_, candidateRoot, _ := entityAncestry(entities, candidate)
			return candidateRoot == root
		}, id)
	}

	if state != domain.StateDone && state != domain.StateDeleted {
		metrics.TransitiveUnblockImpact, metrics.DirectUnblockImpact = unblockedCounts(entities, id)
	}
	work, err := PickWork(entities, PickWorkInput{Limit: math.MaxInt})
	if err != nil {
		return PriorityMetrics{}, err
	}
	ordered := make([]*domain.Entity, 0, len(work.Alternatives)+1)
	if work.Selected != nil {
		ordered = append(ordered, work.Selected)
	}
	ordered = append(ordered, work.Alternatives...)
	for position, candidate := range ordered {
		if candidate.ID == id {
			metrics.PickWork = &PriorityPosition{Position: position + 1, Total: len(ordered)}
			break
		}
	}
	return metrics, nil
}

func priorityCandidates(entities map[domain.ID]*domain.Entity, options PriorityMetricsOptions) []*domain.Entity {
	candidates := make([]*domain.Entity, 0, len(entities))
	for id, entity := range entities {
		state := domain.EntityState(entities, id)
		if state == domain.StateDeleted && !options.IncludeDeleted {
			continue
		}
		if state == domain.StateDone && !options.IncludeDone {
			continue
		}
		candidates = append(candidates, entity)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Priority != candidates[j].Priority {
			return candidates[i].Priority < candidates[j].Priority
		}
		return candidates[i].ID < candidates[j].ID
	})
	return candidates
}

func priorityPosition(candidates []*domain.Entity, include func(*domain.Entity) bool, id domain.ID) *PriorityPosition {
	position := 0
	total := 0
	for _, candidate := range candidates {
		if !include(candidate) {
			continue
		}
		total++
		if candidate.ID == id {
			position = total
		}
	}
	if position == 0 {
		return nil
	}
	return &PriorityPosition{Position: position, Total: total}
}

func entityAncestry(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (int, domain.ID, []string) {
	depth := 0
	visited := map[domain.ID]bool{entity.ID: true}
	current := entity
	for current.ParentID != "" {
		parentID := current.ParentID
		if visited[parentID] {
			return -1, "", []string{fmt.Sprintf("parent cycle at %s", parentID)}
		}
		visited[parentID] = true
		parent := entities[parentID]
		if parent == nil {
			return -1, "", []string{fmt.Sprintf("parent %s is missing", parentID)}
		}
		depth++
		current = parent
	}
	if current.Kind != domain.KindEpic {
		return -1, "", []string{fmt.Sprintf("ancestor %s is not an epic", current.ID)}
	}
	return depth, current.ID, []string{}
}
