package service

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
)

func (s *Service) PreviewPriorityChanges(input PriorityChangePlanInput) (query.PriorityChangePreview, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	plan, err := s.priorityChangePlanLocked(input)
	if err != nil {
		return query.PriorityChangePreview{}, err
	}
	priorities := make(map[domain.ID]int64, len(plan.Changes)+len(plan.NoOps))
	for _, change := range plan.Changes {
		priorities[change.ID] = change.Priority
	}
	for _, change := range plan.NoOps {
		priorities[change.ID] = change.Priority
	}
	return query.PreviewPriorityChanges(s.index, priorities)
}
