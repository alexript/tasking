package tui

import (
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

// rebindStorageWrite maps stale entity and document IDs from a previous UX
// session (path filename and front matter references) onto entities of the
// current session so replayed storage_write actions modify the fixture entity
// instead of creating orphan files. Actions whose IDs already belong to the
// current session, fail to parse, or cannot be matched unambiguously are
// passed through byte-for-byte unchanged.
func (d *UXDriver) rebindStorageWrite(action ux.StorageWriteAction) ux.StorageWriteAction {
	switch {
	case strings.HasPrefix(action.Path, ".tasking/entities/"):
		return d.rebindEntityStorageWrite(action)
	case strings.HasPrefix(action.Path, ".tasking/documents/"):
		return d.rebindDocumentStorageWrite(action)
	default:
		return action
	}
}

func (d *UXDriver) rebindEntityStorageWrite(action ux.StorageWriteAction) ux.StorageWriteAction {
	parsed, err := storage.ParseEntity([]byte(action.Content))
	if err != nil {
		return action
	}
	entities := d.App.Service.Entities()
	localMatch := false
	target, found := func() (*domain.Entity, bool) {
		if existing, ok := entities[parsed.ID]; ok && existing != nil {
			return existing, true
		}
		return nil, false
	}()
	if found {
		localMatch = true
	} else {
		target, found = d.matchStaleStorageEntity(parsed, entities)
	}
	if !found || target == nil {
		return action
	}

	updated := *parsed
	updated.DependsOn = append([]domain.ID(nil), parsed.DependsOn...)
	updated.RelatedTo = append([]domain.ID(nil), parsed.RelatedTo...)
	changed := false

	wantPath := ".tasking/entities/" + string(target.ID) + ".md"
	if wantPath != action.Path {
		changed = true
	}
	if updated.ID != target.ID {
		updated.ID = target.ID
		changed = true
	}
	if target.Kind == domain.KindEpic {
		if updated.ParentID != "" {
			updated.ParentID = ""
			changed = true
		}
	} else if !localMatch || updated.ParentID == "" || entities[updated.ParentID] == nil {
		if updated.ParentID != target.ParentID {
			updated.ParentID = target.ParentID
			changed = true
		}
	}
	if deps, ok := remapStorageIDList(updated.DependsOn, target.DependsOn, entities, target.ID); ok {
		updated.DependsOn = deps
		changed = true
	}
	if rels, ok := remapStorageIDList(updated.RelatedTo, target.RelatedTo, entities, target.ID); ok {
		updated.RelatedTo = rels
		changed = true
	}
	if !changed {
		return action
	}
	data, err := storage.MarshalEntity(&updated)
	if err != nil {
		return action
	}
	return ux.StorageWriteAction{Path: wantPath, Content: string(data)}
}

func (d *UXDriver) matchStaleStorageEntity(parsed *domain.Entity, entities map[domain.ID]*domain.Entity) (*domain.Entity, bool) {
	var matches []*domain.Entity
	for _, candidate := range entities {
		if candidate != nil && candidate.Kind == parsed.Kind && candidate.Title == parsed.Title {
			matches = append(matches, candidate)
		}
	}
	if len(matches) > 1 {
		fixtureIDs := make(map[domain.ID]bool, len(d.App.uxEntityIDs))
		for _, id := range d.App.uxEntityIDs {
			fixtureIDs[id] = true
		}
		filtered := matches[:0]
		for _, candidate := range matches {
			if fixtureIDs[candidate.ID] {
				filtered = append(filtered, candidate)
			}
		}
		matches = filtered
	}
	if len(matches) != 1 {
		return nil, false
	}
	return matches[0], true
}

// remapStorageIDList keeps IDs that exist in the current session and maps
// stale IDs from a recorded session onto remaining expected dependency or
// relation targets of the matched current entity. Stale IDs beyond the known
// expected targets are dropped so they cannot block work as phantom IDs.
func remapStorageIDList(ids, expected []domain.ID, entities map[domain.ID]*domain.Entity, selfID domain.ID) ([]domain.ID, bool) {
	stale := 0
	for _, id := range ids {
		if entities[id] == nil {
			stale++
		}
	}
	if stale == 0 {
		return ids, false
	}

	inKept := make(map[domain.ID]bool, len(ids))
	for _, id := range ids {
		if entities[id] != nil && id != selfID {
			inKept[id] = true
		}
	}
	inCandidates := make(map[domain.ID]bool, len(expected))
	candidates := make([]domain.ID, 0, len(expected))
	for _, id := range expected {
		if entities[id] != nil && id != selfID && !inKept[id] && !inCandidates[id] {
			inCandidates[id] = true
			candidates = append(candidates, id)
		}
	}

	out := make([]domain.ID, 0, len(ids))
	inOut := make(map[domain.ID]bool, len(ids))
	for _, id := range ids {
		mapped := id
		if entities[id] == nil {
			if len(candidates) == 0 {
				continue
			}
			mapped = candidates[0]
			candidates = candidates[1:]
		}
		if mapped != selfID && !inOut[mapped] {
			inOut[mapped] = true
			out = append(out, mapped)
		}
	}
	if len(out) == 0 {
		out = nil
	}
	return out, true
}

func (d *UXDriver) rebindDocumentStorageWrite(action ux.StorageWriteAction) ux.StorageWriteAction {
	parsed, err := storage.ParseDocument([]byte(action.Content))
	if err != nil {
		return action
	}
	entities := d.App.Service.Entities()
	var target *domain.Document
	localMatch := false
	if existing, err := d.App.Service.GetDocument(parsed.ID); err == nil && existing != nil {
		target = existing
		localMatch = true
	} else {
		seen := map[domain.DocumentID]bool{}
		var matches []*domain.Document
		for _, fixtureDoc := range d.App.uxFixtureDocuments {
			if fixtureDoc.Title != parsed.Title {
				continue
			}
			currentEntityID, ok := d.App.uxEntityIDs[fixtureDoc.EntityID]
			if !ok {
				continue
			}
			for _, doc := range d.App.Service.ListDocuments(currentEntityID) {
				if doc != nil && doc.Title == parsed.Title && !seen[doc.ID] {
					seen[doc.ID] = true
					matches = append(matches, doc)
				}
			}
		}
		if len(matches) != 1 {
			return action
		}
		target = matches[0]
	}

	updated := *parsed
	changed := false
	wantPath := ".tasking/documents/" + string(target.ID) + ".md"
	if wantPath != action.Path {
		changed = true
	}
	if updated.ID != target.ID {
		updated.ID = target.ID
		changed = true
	}
	if !localMatch || entities[updated.EntityID] == nil {
		if updated.EntityID != target.EntityID {
			updated.EntityID = target.EntityID
			changed = true
		}
	}
	if !changed {
		return action
	}
	data, err := storage.MarshalDocument(&updated)
	if err != nil {
		return action
	}
	return ux.StorageWriteAction{Path: wantPath, Content: string(data)}
}
