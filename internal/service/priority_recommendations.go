package service

import "github.com/alexript/tasking/internal/query"

func (s *Service) PriorityRecommendations(options query.PriorityRecommendationOptions) ([]query.PriorityRecommendation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return query.PriorityRecommendations(s.index, options)
}
