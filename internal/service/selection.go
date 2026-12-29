package service

import (
	"github.com/alexript/tasking/internal/domain"
)

// SelectionRef describes one counterpart of a selected entity: a dependency
// or an entity the selection blocks. Missing flags a DependsOn entry whose
// entity no longer exists in the project.
type SelectionRef struct {
	ID      domain.ID
	Title   string
	Kind    domain.Kind
	State   domain.State
	Missing bool
}

// Selection bundles everything the TUI details panels render for one selected
// entity, so a navigation step never clones the whole entity map.
type Selection struct {
	Entity       *domain.Entity
	State        domain.State
	Dependencies []SelectionRef
	Blocks       []SelectionRef
}

// Selection returns the selected entity together with its derived state,
// dependency references and blocking references, served from the service
// index caches under a single read lock.
func (s *Service) Selection(id domain.ID) (Selection, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entity := s.project.Entities[id]
	if entity == nil {
		return Selection{}, domain.WithEntityID(id, domain.ErrEntityNotFound)
	}
	selection := Selection{Entity: entity.Clone(), State: s.index.State(id)}
	for _, dependencyID := range entity.DependsOn {
		selection.Dependencies = append(selection.Dependencies, s.selectionRef(dependencyID))
	}
	for _, blockedID := range s.index.BlockedBy(id) {
		selection.Blocks = append(selection.Blocks, s.selectionRef(blockedID))
	}
	return selection, nil
}

// Refs returns summary references for the given IDs, keeping unknown and
// hidden entities as deleted-state references so callers render them the way
// domain.EntityState would.
func (s *Service) Refs(ids []domain.ID) []SelectionRef {
	s.mu.RLock()
	defer s.mu.RUnlock()
	refs := make([]SelectionRef, 0, len(ids))
	for _, id := range ids {
		refs = append(refs, s.selectionRef(id))
	}
	return refs
}

func (s *Service) selectionRef(id domain.ID) SelectionRef {
	ref := SelectionRef{ID: id, State: s.index.State(id)}
	if entity := s.project.Entities[id]; entity != nil {
		ref.Title = entity.Title
		ref.Kind = entity.Kind
	} else {
		ref.Missing = true
	}
	return ref
}
