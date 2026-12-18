package service

import (
	"context"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/storage"
)

func (s *Service) SaveConfiguration(ctx context.Context, scope config.Scope, patch map[string]any) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if scope == config.ScopeProject {
		lock, err := storage.LockProject(ctx, s.root)
		if err != nil {
			return "", err
		}
		defer lock.Unlock()
		if err := s.reloadForWrite(); err != nil {
			return "", err
		}
	}
	path, changes, err := config.SaveResource(scope, s.root, patch)
	if err != nil {
		return "", err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return path, err
	}
	return path, nil
}

func (s *Service) ResetConfiguration(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := storage.LockProject(ctx, s.root)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return err
	}
	changes, err := config.ResetProjectOverrideResource(s.root, key)
	if err != nil {
		return err
	}
	_, err = s.writes.Commit(ctx, changes)
	return err
}
