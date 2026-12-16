package domain

import "time"

func (e *Entity) SoftDelete(now time.Time) bool {
	if e.DeletedAt != nil {
		return false
	}
	now = now.UTC()
	e.DeletedAt = &now
	e.UpdatedAt = now
	return true
}

func (e *Entity) Restore(now time.Time) bool {
	if e.DeletedAt == nil {
		return false
	}
	e.DeletedAt = nil
	e.UpdatedAt = now.UTC()
	return true
}

func IsHidden(id ID, entities map[ID]*Entity) bool {
	visited := map[ID]bool{}
	current := entities[id]
	for current != nil {
		if visited[current.ID] {
			return true
		}
		visited[current.ID] = true
		if current.DeletedAt != nil {
			return true
		}
		if current.ParentID == "" {
			return false
		}
		current = entities[current.ParentID]
	}
	return false
}

func VisibleEntities(entities map[ID]*Entity) []*Entity {
	result := make([]*Entity, 0, len(entities))
	for id, entity := range entities {
		if !IsHidden(id, entities) {
			result = append(result, entity)
		}
	}
	return result
}
