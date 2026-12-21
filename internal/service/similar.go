package service

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
)

func (s *Service) SimilarCandidates(id domain.ID, options query.SimilarOptions) ([]query.SimilarCandidate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	source, ok := s.index.Entity(id)
	if !ok {
		return nil, domain.WithEntityID(id, domain.ErrEntityNotFound)
	}
	return query.SimilarCandidates(s.index, source, options), nil
}
