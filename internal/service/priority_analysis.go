package service

import "github.com/alexript/tasking/internal/query"

func (s *Service) AnalyzePriorities(options query.PriorityAnalysisOptions) (query.PriorityAnalysis, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return query.AnalyzePriorities(s.index, options)
}
