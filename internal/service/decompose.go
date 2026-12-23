package service

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

type SubtaskBatchDraft struct {
	Title       string
	Description string
	Priority    *int64
	DependsOn   []int
	Marker      string
}

type SubtaskBatchResult struct {
	Created []*domain.Entity
	NoOps   []*domain.Entity
}

// CreateSubtaskBatch creates every subtask of a decomposition plan as one
// transaction under the project lock: drafts are validated and staged first
// (non-empty unique titles, explicit or configured default priorities, and
// batch-internal dependency cycles), existing children carrying the same dedup
// marker become no-ops instead of duplicates while an ambiguous marker match
// rejects the whole batch, all new entity files are written in entity-ID order
// with a single commit, and the parent task keeps its title, description,
// priority, and computed state. Any invalid draft or stale parent version
// rejects the whole batch before the first write.
func (s *Service) CreateSubtaskBatch(ctx context.Context, parentID domain.ID, expected *storage.Version, drafts []SubtaskBatchDraft) (SubtaskBatchResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return SubtaskBatchResult{}, err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return SubtaskBatchResult{}, err
	}
	parent := s.project.Entities[parentID]
	if parent == nil {
		return SubtaskBatchResult{}, domain.WithEntityID(parentID, domain.ErrEntityNotFound)
	}
	if expected != nil && s.project.Versions[parentID] != *expected {
		return SubtaskBatchResult{}, domain.WithEntityID(parentID, storage.ErrVersionConflict)
	}
	if err := domain.ValidateParentAvailability(s.project.Entities, parentID); err != nil {
		return SubtaskBatchResult{}, domain.WithEntityID(parentID, err)
	}
	result := SubtaskBatchResult{Created: []*domain.Entity{}, NoOps: []*domain.Entity{}}
	if len(drafts) == 0 {
		return result, nil
	}
	children := domain.ActiveChildren(s.project.Entities, parentID)
	sort.Slice(children, func(i, j int) bool { return children[i].ID < children[j].ID })
	skip := make([]bool, len(drafts))
	for index, draft := range drafts {
		if draft.Marker == "" {
			continue
		}
		var matches []*domain.Entity
		for _, child := range children {
			if child != nil && strings.Contains(child.Description, draft.Marker) {
				matches = append(matches, child)
			}
		}
		if len(matches) > 1 {
			ids := make([]string, 0, len(matches))
			for _, match := range matches {
				ids = append(ids, string(match.ID))
			}
			return SubtaskBatchResult{}, domain.WithEntityID(parentID, fmt.Errorf(
				"%w: dedup marker of subtask %d matches multiple existing subtasks %s",
				domain.ErrInvalidDependency, index, strings.Join(ids, ", ")))
		}
		if len(matches) == 1 {
			result.NoOps = append(result.NoOps, matches[0].Clone())
			skip[index] = true
		}
	}
	if err := validateSubtaskBatch(drafts, skip); err != nil {
		return SubtaskBatchResult{}, err
	}
	now := s.now().UTC()
	created := make([]*domain.Entity, 0, len(drafts))
	byIndex := make([]*domain.Entity, len(drafts))
	for index, draft := range drafts {
		if skip[index] {
			continue
		}
		entity, err := domain.NewEntity(domain.KindSubtask, draft.Title, parentID, now)
		if err != nil {
			return SubtaskBatchResult{}, domain.WithEntityID(parentID, err)
		}
		entity.Description = storage.NormalizeBodyText(draft.Description)
		if draft.Marker != "" {
			entity.Description = strings.TrimRight(entity.Description, "\n") + "\n\n" + draft.Marker
		}
		if draft.Priority != nil {
			entity.Priority = *draft.Priority
		} else {
			configured, err := s.config.Int("default_priority.subtask")
			if err != nil {
				return SubtaskBatchResult{}, err
			}
			entity.Priority = int64(configured)
		}
		byIndex[index] = entity
		created = append(created, entity)
	}
	for index, draft := range drafts {
		entity := byIndex[index]
		if entity == nil || len(draft.DependsOn) == 0 {
			continue
		}
		for _, dependency := range draft.DependsOn {
			if dependency < 0 || dependency >= len(byIndex) || skip[dependency] {
				continue
			}
			target := byIndex[dependency]
			if target == nil {
				continue
			}
			entity.DependsOn = append(entity.DependsOn, target.ID)
		}
		if err := entity.Validate(); err != nil {
			return SubtaskBatchResult{}, domain.WithEntityID(entity.ID, err)
		}
	}
	changes := storage.ChangeSet{Operation: "decompose_task"}
	for _, entity := range created {
		resource, _, err := storage.WriteEntityResourceAtomic(s.root, entity, &storage.Version{})
		if err != nil {
			_ = s.reloadLocked()
			return SubtaskBatchResult{}, domain.WithEntityID(entity.ID, err)
		}
		if err := changes.Add(resource); err != nil {
			return SubtaskBatchResult{}, err
		}
		changes.Entities = append(changes.Entities, entity.ID)
		stored, err := storage.ReadEntityFile(storage.EntityPath(s.root, entity.ID))
		if err != nil {
			_ = s.reloadLocked()
			return SubtaskBatchResult{}, err
		}
		version, err := storage.FileVersion(storage.EntityPath(s.root, entity.ID))
		if err != nil {
			_ = s.reloadLocked()
			return SubtaskBatchResult{}, err
		}
		s.project.Entities[entity.ID] = stored
		s.project.Versions[entity.ID] = version
		s.index.Apply(stored)
		result.Created = append(result.Created, stored.Clone())
	}
	entities := cloneEntities(s.project.Entities)
	synchronizeCompletion(entities, s.now(), completionSyncScope(entities, parentID))
	changes, err = s.persistChangedEntities(s.project.Entities, entities, changes)
	if err != nil {
		return SubtaskBatchResult{}, err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return result, err
	}
	return result, nil
}

func validateSubtaskBatch(drafts []SubtaskBatchDraft, skip []bool) error {
	titles := make(map[string]int, len(drafts))
	for index, draft := range drafts {
		title := strings.TrimSpace(draft.Title)
		if title == "" {
			return fmt.Errorf("%w: subtask %d title must not be empty", domain.ErrInvalidDependency, index)
		}
		if previous, exists := titles[title]; exists {
			return fmt.Errorf("%w: subtask %d title duplicates subtask %d", domain.ErrInvalidDependency, index, previous)
		}
		titles[title] = index
	}
	for index, draft := range drafts {
		if skip[index] {
			continue
		}
		if draft.Priority != nil && *draft.Priority < 0 {
			return fmt.Errorf("%w: subtask %d priority must not be negative", domain.ErrInvalidDependency, index)
		}
		for _, dependency := range draft.DependsOn {
			if dependency < 0 || dependency >= len(drafts) {
				return fmt.Errorf("%w: subtask %d depends on unknown index %d", domain.ErrInvalidDependency, index, dependency)
			}
			if dependency == index {
				return fmt.Errorf("%w: subtask %d depends on itself", domain.ErrDependencyCycle, index)
			}
		}
	}
	if err := subtaskBatchCycle(drafts, skip); err != nil {
		return err
	}
	return nil
}

func subtaskBatchCycle(drafts []SubtaskBatchDraft, skip []bool) error {
	state := make([]int, len(drafts))
	var visit func(index int) error
	visit = func(index int) error {
		switch state[index] {
		case 2:
			return nil
		case 1:
			return fmt.Errorf("%w: subtask dependency cycle at index %d", domain.ErrDependencyCycle, index)
		}
		state[index] = 1
		for _, dependency := range drafts[index].DependsOn {
			if dependency < 0 || dependency >= len(drafts) || skip[dependency] {
				continue
			}
			if err := visit(dependency); err != nil {
				return err
			}
		}
		state[index] = 2
		return nil
	}
	for index := range drafts {
		if skip[index] {
			continue
		}
		if err := visit(index); err != nil {
			return err
		}
	}
	return nil
}
