package service

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
)

func (s *Service) TaskComplexity(id domain.ID) (query.ComplexityAssessment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return query.TaskComplexity(s.index, id)
}

func (s *Service) FindComplexTasks(options query.ComplexTasksOptions) ([]query.ComplexTaskCandidate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return query.FindComplexTasks(s.index, options)
}
