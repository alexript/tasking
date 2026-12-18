package service

import "github.com/alexript/tasking/internal/storage"

func (s *Service) ApplyExternal(event storage.WatchEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if storage.IsDocumentWatchEvent(event) {
		id := storage.WatchEventDocumentID(event)
		if event.Removed {
			delete(s.project.Documents, id)
			delete(s.project.DocumentVersions, id)
		} else if event.Document != nil {
			s.project.Documents[id] = event.Document.Clone()
			s.project.DocumentVersions[id] = event.Version
		}
		return
	}
	id := storage.WatchEventID(event)
	if event.Removed {
		delete(s.project.Entities, id)
		delete(s.project.Versions, id)
		s.index.Remove(id)
	} else if event.Entity != nil {
		s.project.Entities[event.Entity.ID] = event.Entity.Clone()
		s.project.Versions[event.Entity.ID] = event.Version
		s.index.Apply(event.Entity)
	}
	s.project.Issues = storage.ValidateEntities(s.project.Entities)
}
