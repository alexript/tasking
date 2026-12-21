package service

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func (s *Service) ApplyExternal(event storage.WatchEvent) {
	if storage.IsResourceWatchEvent(event) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if storage.IsDocumentWatchEvent(event) {
		s.applyExternalDocument(event)
		return
	}
	s.applyExternalEntity(event)
}

// applyExternalEntity synchronizes the in-memory index with an entity file.
// The watcher event only names a changed file and carries the digest of its
// debounced snapshot, so the digest decides whether the snapshot differs from
// the tracked version and the disk is re-read when the snapshot is behind.
// The applied version therefore matches the stored file regardless of event
// order, duplicated notifications, or debounced snapshots of older content.
func (s *Service) applyExternalEntity(event storage.WatchEvent) {
	id := storage.WatchEventID(event)
	stored, tracked := s.project.Versions[id]
	if event.Removed {
		if !tracked {
			return
		}
		if event.Path != "" {
			version, err := storage.FileVersion(event.Path)
			if err == nil && version.Exists {
				if version == stored {
					return
				}
				if entity, readErr := storage.ReadEntityFile(event.Path); readErr == nil {
					s.storeExternalEntity(entity, version)
					return
				}
			}
		}
		delete(s.project.Entities, id)
		delete(s.project.Versions, id)
		s.index.Remove(id)
		s.project.Issues = storage.ValidateEntities(s.project.Entities)
		return
	}
	if event.Entity == nil {
		return
	}
	if event.Path != "" {
		fresh, err := storage.FileVersion(event.Path)
		if err == nil && fresh != event.Version {
			if fresh == stored {
				return
			}
			if entity, readErr := storage.ReadEntityFile(event.Path); readErr == nil {
				s.storeExternalEntity(entity, fresh)
				return
			}
		}
	}
	if tracked && event.Version == stored {
		return
	}
	s.storeExternalEntity(event.Entity, event.Version)
}

func (s *Service) storeExternalEntity(entity *domain.Entity, version storage.Version) {
	s.project.Entities[entity.ID] = entity.Clone()
	s.project.Versions[entity.ID] = version
	s.index.Apply(entity)
	s.project.Issues = storage.ValidateEntities(s.project.Entities)
}

// applyExternalDocument mirrors applyExternalEntity for linked documents.
func (s *Service) applyExternalDocument(event storage.WatchEvent) {
	id := storage.WatchEventDocumentID(event)
	stored, tracked := s.project.DocumentVersions[id]
	if event.Removed {
		if !tracked {
			return
		}
		if event.Path != "" {
			version, err := storage.FileVersion(event.Path)
			if err == nil && version.Exists {
				if version == stored {
					return
				}
				if document, readErr := storage.ReadDocumentFile(event.Path); readErr == nil {
					s.storeExternalDocument(document, version)
					return
				}
			}
		}
		delete(s.project.Documents, id)
		delete(s.project.DocumentVersions, id)
		return
	}
	if event.Document == nil {
		return
	}
	if event.Path != "" {
		fresh, err := storage.FileVersion(event.Path)
		if err == nil && fresh != event.Version {
			if fresh == stored {
				return
			}
			if document, readErr := storage.ReadDocumentFile(event.Path); readErr == nil {
				s.storeExternalDocument(document, fresh)
				return
			}
		}
	}
	if tracked && event.Version == stored {
		return
	}
	s.storeExternalDocument(event.Document, event.Version)
}

func (s *Service) storeExternalDocument(document *domain.Document, version storage.Version) {
	s.project.Documents[document.ID] = document.Clone()
	s.project.DocumentVersions[document.ID] = version
}
