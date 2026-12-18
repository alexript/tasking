package service

import (
	"context"
	"fmt"
	"sort"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

type DocumentCreateInput struct {
	EntityID domain.ID
	Title    string
	Content  string
}

type DocumentUpdateInput struct {
	Title           *string
	Content         *string
	ExpectedVersion *storage.Version
}

func (s *Service) CreateDocument(ctx context.Context, input DocumentCreateInput) (*domain.Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := storage.LockProject(ctx, s.root)
	if err != nil {
		return nil, err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return nil, err
	}
	entity := s.project.Entities[input.EntityID]
	if entity == nil || domain.IsHidden(input.EntityID, s.project.Entities) {
		return nil, fmt.Errorf("%w: %s", domain.ErrInvalidDocument, input.EntityID)
	}
	document, err := domain.NewDocument(input.Title, input.EntityID, s.now())
	if err != nil {
		return nil, err
	}
	document.Content = input.Content
	if _, err := storage.WriteDocumentAtomic(s.root, document, &storage.Version{}); err != nil {
		return nil, err
	}
	stored, err := storage.ReadDocumentFile(storage.DocumentPath(s.root, document.ID))
	if err != nil {
		return nil, err
	}
	version, err := storage.FileVersion(storage.DocumentPath(s.root, document.ID))
	if err != nil {
		return nil, err
	}
	s.project.Documents[stored.ID] = stored
	s.project.DocumentVersions[stored.ID] = version
	return stored.Clone(), nil
}

func (s *Service) GetDocument(id domain.DocumentID) (*domain.Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	document := s.project.Documents[id]
	if document == nil {
		return nil, domain.ErrDocumentNotFound
	}
	return document.Clone(), nil
}

func (s *Service) ListDocuments(entityID domain.ID) []*domain.Document {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := []*domain.Document{}
	for _, document := range s.project.Documents {
		if document.EntityID == entityID && document.DeletedAt == nil {
			result = append(result, document.Clone())
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if !result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].CreatedAt.Before(result[j].CreatedAt)
		}
		return result[i].ID < result[j].ID
	})
	return result
}

func (s *Service) UpdateDocument(ctx context.Context, id domain.DocumentID, input DocumentUpdateInput) (*domain.Document, error) {
	return s.mutateDocument(ctx, id, input.ExpectedVersion, func(document *domain.Document) bool {
		changed := false
		if input.Title != nil && *input.Title != document.Title {
			document.Title = *input.Title
			changed = true
		}
		if input.Content != nil && *input.Content != document.Content {
			document.Content = *input.Content
			changed = true
		}
		return changed
	})
}

func (s *Service) DeleteDocument(ctx context.Context, id domain.DocumentID) error {
	_, err := s.mutateDocument(ctx, id, nil, func(document *domain.Document) bool {
		if document.DeletedAt != nil {
			return false
		}
		now := s.now().UTC()
		document.DeletedAt = &now
		return true
	})
	return err
}

func (s *Service) mutateDocument(ctx context.Context, id domain.DocumentID, expected *storage.Version, change func(*domain.Document) bool) (*domain.Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := storage.LockProject(ctx, s.root)
	if err != nil {
		return nil, err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return nil, err
	}
	document := s.project.Documents[id]
	if document == nil {
		return nil, domain.ErrDocumentNotFound
	}
	version := s.project.DocumentVersions[id]
	if expected != nil && version != *expected {
		return nil, fmt.Errorf("%w: %s", storage.ErrVersionConflict, id)
	}
	updated := document.Clone()
	if !change(updated) {
		return document.Clone(), nil
	}
	updated.UpdatedAt = s.now().UTC()
	if err := updated.Validate(); err != nil {
		return nil, err
	}
	if _, err := storage.WriteDocumentAtomic(s.root, updated, &version); err != nil {
		return nil, err
	}
	stored, err := storage.ReadDocumentFile(storage.DocumentPath(s.root, id))
	if err != nil {
		return nil, err
	}
	newVersion, err := storage.FileVersion(storage.DocumentPath(s.root, id))
	if err != nil {
		return nil, err
	}
	s.project.Documents[id] = stored
	s.project.DocumentVersions[id] = newVersion
	return stored.Clone(), nil
}
