package service

import (
	"context"
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

var managedUXResourceRoots = []string{
	".tasking/ux/personas",
	".tasking/ux/scenarios",
	".tasking/ux/baselines",
	".agents/skills/ux-researcher",
}

type UXResourceInput struct {
	Path            string
	Content         []byte
	ExpectedVersion *storage.Version
}

func (s *Service) WriteUXResources(ctx context.Context, resources []UXResourceInput) error {
	if len(resources) == 0 {
		return nil
	}
	paths := make([]string, len(resources))
	seen := make(map[string]struct{}, len(resources))
	for index, resource := range resources {
		resolved, err := managedUXResourcePath(s.root, resource.Path)
		if err != nil {
			return err
		}
		if _, exists := seen[resource.Path]; exists {
			return fmt.Errorf("duplicate UX resource path %q", resource.Path)
		}
		seen[resource.Path] = struct{}{}
		paths[index] = resolved
	}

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
	writes := make([]storage.ManagedResourceWrite, len(resources))
	for index, input := range resources {
		writes[index] = storage.ManagedResourceWrite{Path: paths[index], Content: input.Content, ExpectedVersion: input.ExpectedVersion}
	}
	written, err := storage.WriteManagedResourceBatch(s.root, writes)
	if err != nil {
		return err
	}
	changes := storage.ChangeSet{Operation: "ux.update"}
	for _, resource := range written {
		if err := changes.Add(resource); err != nil {
			return err
		}
	}
	_, err = s.writes.Commit(ctx, changes)
	return err
}

func (s *Service) SaveUXBaseline(ctx context.Context, name, reportID string, copySnapshots bool) (ux.BaselinePaths, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := storage.LockProject(ctx, s.root)
	if err != nil {
		return ux.BaselinePaths{}, err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return ux.BaselinePaths{}, err
	}
	paths, changes, err := ux.NewBaselineStore(s.root).SaveResource(name, reportID, copySnapshots)
	if err != nil {
		return ux.BaselinePaths{}, err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return paths, err
	}
	return paths, nil
}

func managedUXResourcePath(projectRoot, name string) (string, error) {
	if name == "" || strings.ContainsRune(name, '\x00') || strings.Contains(name, "\\") || path.IsAbs(name) || path.Clean(name) != name {
		return "", fmt.Errorf("invalid managed UX resource path %q", name)
	}
	managed := false
	for _, root := range managedUXResourceRoots {
		if strings.HasPrefix(name, root+"/") {
			managed = true
			break
		}
	}
	if !managed {
		return "", fmt.Errorf("UX resource path %q is outside managed project roots", name)
	}
	return filepath.Join(projectRoot, filepath.FromSlash(name)), nil
}
