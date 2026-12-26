package query

import (
	"time"

	"github.com/alexript/tasking/internal/domain"
)

type DateRange struct {
	From *time.Time
	To   *time.Time
}

type Filter struct {
	Kinds           []domain.Kind
	ParentID        domain.ID
	AncestorID      domain.ID
	States          []domain.State
	MinPriority     *int64
	MaxPriority     *int64
	HasDependencies *bool
	HasChildren     *bool
	DependsOn       domain.ID
	Blocks          domain.ID
	Created         DateRange
	Updated         DateRange
	Completed       DateRange
	IncludeDeleted  bool

	// activeParents precomputes the set of entity IDs with at least one
	// active (not deleted) child. Index fills it from the ByParent index;
	// nil means FilterEntityIDs computes it from the entities map.
	activeParents map[domain.ID]bool
}

func FilterEntities(entities map[domain.ID]*domain.Entity, filter Filter) map[domain.ID]*domain.Entity {
	ids := make([]domain.ID, 0, len(entities))
	for id := range entities {
		ids = append(ids, id)
	}
	return FilterEntityIDs(entities, ids, filter)
}

func FilterEntityIDs(entities map[domain.ID]*domain.Entity, ids []domain.ID, filter Filter) map[domain.ID]*domain.Entity {
	includeDeleted := filter.IncludeDeleted || containsState(filter.States, domain.StateDeleted)
	activeParents := filter.activeParents
	if filter.HasChildren != nil && activeParents == nil {
		activeParents = parentsWithActiveChildren(entities)
	}
	result := map[domain.ID]*domain.Entity{}
	for _, id := range ids {
		entity := entities[id]
		if entity == nil {
			continue
		}
		if !includeDeleted && domain.IsHidden(id, entities) {
			continue
		}
		if len(filter.Kinds) > 0 && !containsKind(filter.Kinds, entity.Kind) {
			continue
		}
		if filter.ParentID != "" && entity.ParentID != filter.ParentID {
			continue
		}
		if filter.AncestorID != "" && !hasAncestor(entity, filter.AncestorID, entities) {
			continue
		}
		if len(filter.States) > 0 && !containsState(filter.States, domain.EntityState(entities, id)) {
			continue
		}
		if filter.MinPriority != nil && entity.Priority < *filter.MinPriority {
			continue
		}
		if filter.MaxPriority != nil && entity.Priority > *filter.MaxPriority {
			continue
		}
		if filter.HasDependencies != nil && (len(entity.DependsOn) > 0) != *filter.HasDependencies {
			continue
		}
		if filter.HasChildren != nil && activeParents[id] != *filter.HasChildren {
			continue
		}
		if filter.DependsOn != "" && !containsID(entity.DependsOn, filter.DependsOn) {
			continue
		}
		if filter.Blocks != "" {
			blocked := entities[filter.Blocks]
			if blocked == nil || !containsID(blocked.DependsOn, id) {
				continue
			}
		}
		if !inDateRange(entity.CreatedAt, filter.Created) || !inDateRange(entity.UpdatedAt, filter.Updated) {
			continue
		}
		if filter.Completed.From != nil || filter.Completed.To != nil {
			if entity.CompletedAt == nil || !inDateRange(*entity.CompletedAt, filter.Completed) {
				continue
			}
		}
		result[id] = entity
	}
	return result
}

func Search(entities map[domain.ID]*domain.Entity, filter Filter, pattern string) []Result {
	return Fuzzy(FilterEntities(entities, filter), pattern)
}

func parentsWithActiveChildren(entities map[domain.ID]*domain.Entity) map[domain.ID]bool {
	parents := map[domain.ID]bool{}
	for _, entity := range entities {
		if entity.ParentID != "" && entity.DeletedAt == nil {
			parents[entity.ParentID] = true
		}
	}
	return parents
}

func hasAncestor(entity *domain.Entity, ancestor domain.ID, entities map[domain.ID]*domain.Entity) bool {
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

func inDateRange(value time.Time, dateRange DateRange) bool {
	if dateRange.From != nil && value.Before(*dateRange.From) {
		return false
	}
	if dateRange.To != nil && value.After(*dateRange.To) {
		return false
	}
	return true
}

func containsKind(kinds []domain.Kind, wanted domain.Kind) bool {
	for _, kind := range kinds {
		if kind == wanted {
			return true
		}
	}
	return false
}

func containsState(states []domain.State, wanted domain.State) bool {
	for _, state := range states {
		if state == wanted {
			return true
		}
	}
	return false
}

func containsID(ids []domain.ID, wanted domain.ID) bool {
	for _, id := range ids {
		if id == wanted {
			return true
		}
	}
	return false
}
