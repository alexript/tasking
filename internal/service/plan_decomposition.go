package service

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

// PlanDecomposition derives read-only subtask drafts for a task and returns
// the plan together with the source entity version the plan was based on.
func (s *Service) PlanDecomposition(id domain.ID, options query.DecompositionOptions) (query.DecompositionPlan, storage.Version, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	plan, err := query.PlanDecomposition(s.index, id, options)
	if err != nil {
		return query.DecompositionPlan{}, storage.Version{}, err
	}
	version, ok := s.project.Versions[id]
	if !ok {
		return query.DecompositionPlan{}, storage.Version{}, domain.WithEntityID(id, domain.ErrEntityNotFound)
	}
	return plan, version, nil
}
