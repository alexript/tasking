package service

import (
	"context"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func (s *Service) LinkRelated(ctx context.Context, id, relatedID domain.ID) (bool, error) {
	return s.LinkRelatedWithVersion(ctx, id, relatedID, nil)
}

func (s *Service) LinkRelatedWithVersion(ctx context.Context, id, relatedID domain.ID, expected *storage.Version) (bool, error) {
	created := false
	err := s.mutate(ctx, "link_related", id, expected, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		changed, err := domain.LinkRelated(entities, id, relatedID, s.now())
		created = changed
		return changed, err
	})
	if err != nil {
		return false, err
	}
	return created, nil
}

func (s *Service) UnlinkRelated(ctx context.Context, id, relatedID domain.ID) (bool, error) {
	return s.UnlinkRelatedWithVersion(ctx, id, relatedID, nil)
}

func (s *Service) UnlinkRelatedWithVersion(ctx context.Context, id, relatedID domain.ID, expected *storage.Version) (bool, error) {
	removed := false
	err := s.mutate(ctx, "unlink_related", id, expected, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		changed, err := domain.UnlinkRelated(entities, id, relatedID, s.now())
		removed = changed
		return changed, err
	})
	if err != nil {
		return false, err
	}
	return removed, nil
}

func (s *Service) Related(id domain.ID) ([]domain.ID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids, err := domain.Related(s.project.Entities, id)
	if err != nil {
		return nil, domain.WithEntityID(id, err)
	}
	return ids, nil
}
