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
	lock, err := s.lockProject(ctx)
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
	document.Content = storage.NormalizeBodyText(input.Content)
	changes := storage.ChangeSet{
		Operation: "document.create",
		Subject:   &storage.ChangeSubject{Kind: "document", ID: string(document.ID), Title: document.Title, EntityID: document.EntityID},
		Documents: []domain.DocumentID{document.ID},
	}
	resource, _, err := storage.WriteDocumentResourceAtomic(s.root, document, &storage.Version{})
	if err != nil {
		return nil, err
	}
	if err := changes.Add(resource); err != nil {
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
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return stored.Clone(), err
	}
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

// CountDocuments returns the number of active documents linked to the entity
// without cloning them, so cheap callers such as the TUI Details panel can
// query it on every selection. The per-project document set is small, so a
// scan under the read lock needs no index.
func (s *Service) CountDocuments(entityID domain.ID) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, document := range s.project.Documents {
		if document.EntityID == entityID && document.DeletedAt == nil {
			count++
		}
	}
	return count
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
	return s.mutateDocument(ctx, "document.update", id, input.ExpectedVersion, func(document *domain.Document) bool {
		changed := false
		if input.Title != nil && *input.Title != document.Title {
			document.Title = *input.Title
			changed = true
		}
		if input.Content != nil {
			if content := storage.NormalizeBodyText(*input.Content); content != document.Content {
				document.Content = content
				changed = true
			}
		}
		return changed
	})
}

func (s *Service) DeleteDocument(ctx context.Context, id domain.DocumentID) error {
	_, err := s.mutateDocument(ctx, "document.delete", id, nil, func(document *domain.Document) bool {
		if document.DeletedAt != nil {
			return false
		}
		now := s.now().UTC()
		document.DeletedAt = &now
		return true
	})
	return err
}

func (s *Service) mutateDocument(ctx context.Context, operation string, id domain.DocumentID, expected *storage.Version, change func(*domain.Document) bool) (*domain.Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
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
	changes := storage.ChangeSet{
		Operation: operation,
		Subject:   &storage.ChangeSubject{Kind: "document", ID: string(updated.ID), Title: updated.Title, EntityID: updated.EntityID},
		Documents: []domain.DocumentID{updated.ID},
	}
	resource, _, err := storage.WriteDocumentResourceAtomic(s.root, updated, &version)
	if err != nil {
		return nil, err
	}
	if err := changes.Add(resource); err != nil {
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
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return stored.Clone(), err
	}
	return stored.Clone(), nil
}
