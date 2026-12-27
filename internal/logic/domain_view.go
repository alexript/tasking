package logic

import (
	"github.com/alexript/tasking/internal/domain"
)

// DomainView converts domain entities into the host view for logic
// evaluation. The view is a snapshot: later mutations of the domain map do
// not affect registered primitives.
func DomainView(entities map[domain.ID]*domain.Entity) map[string]HostEntity {
	view := make(map[string]HostEntity, len(entities))
	for id, entity := range entities {
		view[string(id)] = HostEntity{
			ID:          string(entity.ID),
			Kind:        string(entity.Kind),
			ParentID:    string(entity.ParentID),
			DependsOn:   domainIDStrings(entity.DependsOn),
			RelatedTo:   domainIDStrings(entity.RelatedTo),
			Deleted:     entity.DeletedAt != nil,
			Completed:   entity.CompletedAt != nil,
			Result:      entity.Result,
			CompletedAt: formatHostTime(entity.CompletedAt),
			ReopenedAt:  formatHostTime(entity.ReopenedAt),
		}
	}
	for id, entity := range entities {
		if entity.ParentID == "" {
			continue
		}
		hostID := string(entity.ParentID)
		if _, exists := view[hostID]; !exists {
			continue
		}
		parent := view[hostID]
		parent.Children = append(parent.Children, string(id))
		view[hostID] = parent
	}
	return view
}

func domainIDStrings(ids []domain.ID) []string {
	result := make([]string, len(ids))
	for i, id := range ids {
		result[i] = string(id)
	}
	return result
}
