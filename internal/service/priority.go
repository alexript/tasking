package service

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
)

func (s *Service) PriorityMetrics(id domain.ID, options query.PriorityMetricsOptions) (query.PriorityMetrics, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return query.EntityPriorityMetrics(s.index, id, options)
}
