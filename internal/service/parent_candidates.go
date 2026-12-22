package service

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
)

func (s *Service) FindParentCandidates(kind domain.Kind, title, description string, options query.ParentCandidateOptions) ([]query.ParentCandidate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return query.ParentCandidates(s.index, kind, title, description, options)
}
