package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

const decomposedSourceResult = "Decomposed"

type batchSourceCompletion struct {
	id             domain.ID
	result         string
	kind           domain.Kind
	explicitResult bool
}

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
	result, changes, err := s.stageSubtaskBatch(parentID, nil, expected, drafts, domain.KindSubtask)
	if err != nil {
		return SubtaskBatchResult{}, err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return result, err
	}
	return result, nil
}

// DecomposeSubtaskBatch splits an active childless subtask into sibling
// subtasks or an active childless bug into sibling fix bugs of its parent
// task and completes the source with a decomposition result inside the same
// transaction. For a bug without explicit result the default resolution lists
// the resulting fix bug IDs; for a subtask it defaults to Decomposed. The
// source must be active, childless, and free of unfinished dependencies, its
// version is anchored by expected, and drafts carry fingerprint markers
// matched against the parent task's children. Completing the source may
// automatically complete the parent task when every remaining child is done.
// Any invalid draft or stale source version rejects the whole operation
// before the first write.
func (s *Service) DecomposeSubtaskBatch(ctx context.Context, subtaskID domain.ID, expected *storage.Version, drafts []SubtaskBatchDraft, result *string) (SubtaskBatchResult, error) {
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
	source := s.project.Entities[subtaskID]
	if source == nil {
		return SubtaskBatchResult{}, domain.WithEntityID(subtaskID, domain.ErrEntityNotFound)
	}
	if source.Kind != domain.KindSubtask && source.Kind != domain.KindBug {
		return SubtaskBatchResult{}, domain.WithEntityID(subtaskID, fmt.Errorf("decomposition applies only to subtasks and bugs, got kind %q", source.Kind))
	}
	if expected != nil && s.project.Versions[subtaskID] != *expected {
		return SubtaskBatchResult{}, domain.WithEntityID(subtaskID, storage.ErrVersionConflict)
	}
	entities := s.project.Entities
	state := domain.EntityState(entities, subtaskID)
	if state == domain.StateDone || state == domain.StateDeleted {
		return SubtaskBatchResult{}, domain.WithEntityID(subtaskID, fmt.Errorf("%s state is %s; decomposition applies to active subtasks and bugs", source.Kind, state))
	}
	if children := domain.ActiveChildren(entities, subtaskID); len(children) > 0 {
		return SubtaskBatchResult{}, domain.WithEntityID(subtaskID, fmt.Errorf("%s %s has active children; decomposition applies to childless subtasks and bugs", source.Kind, subtaskID))
	}
	if blocked := domain.BlockedDependencies(entities, subtaskID); len(blocked) > 0 {
		ids := make([]string, 0, len(blocked))
		for _, id := range blocked {
			ids = append(ids, string(id))
		}
		return SubtaskBatchResult{}, domain.WithEntityID(subtaskID, fmt.Errorf("%w: subtask has unfinished dependencies %s; complete or remove them before decomposition", domain.ErrEntityBlocked, strings.Join(ids, ", ")))
	}
	if source.ParentID == "" {
		return SubtaskBatchResult{}, domain.WithEntityID(subtaskID, fmt.Errorf("%w: subtask has no parent task", domain.ErrInvalidParent))
	}
	resolution := decomposedSourceResult
	if result != nil {
		resolution = *result
	}
	if strings.TrimSpace(resolution) == "" {
		return SubtaskBatchResult{}, domain.WithEntityID(subtaskID, domain.ErrResultRequired)
	}
	if len(drafts) == 0 {
		return SubtaskBatchResult{}, domain.WithEntityID(subtaskID, fmt.Errorf("%w: decomposition plan produced no subtask drafts", domain.ErrInvalidDependency))
	}
	draftKind := domain.KindSubtask
	if source.Kind == domain.KindBug {
		draftKind = domain.KindBug
	}
	batchResult, changes, err := s.stageSubtaskBatch(source.ParentID, &batchSourceCompletion{
		id: subtaskID, result: resolution, kind: source.Kind, explicitResult: result != nil,
	}, nil, drafts, draftKind)
	if err != nil {
		return SubtaskBatchResult{}, err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return batchResult, err
	}
	return batchResult, nil
}

func (s *Service) stageSubtaskBatch(batchParentID domain.ID, source *batchSourceCompletion, expected *storage.Version, drafts []SubtaskBatchDraft, draftKind domain.Kind) (SubtaskBatchResult, storage.ChangeSet, error) {
	parent := s.project.Entities[batchParentID]
	if parent == nil {
		return SubtaskBatchResult{}, storage.ChangeSet{}, domain.WithEntityID(batchParentID, domain.ErrEntityNotFound)
	}
	if expected != nil && s.project.Versions[batchParentID] != *expected {
		return SubtaskBatchResult{}, storage.ChangeSet{}, domain.WithEntityID(batchParentID, storage.ErrVersionConflict)
	}
	if err := domain.ValidateParentAvailability(s.project.Entities, batchParentID); err != nil {
		return SubtaskBatchResult{}, storage.ChangeSet{}, domain.WithEntityID(batchParentID, err)
	}
	out := SubtaskBatchResult{Created: []*domain.Entity{}, NoOps: []*domain.Entity{}}
	if len(drafts) == 0 {
		return out, storage.ChangeSet{}, nil
	}
	children := domain.ActiveChildren(s.project.Entities, batchParentID)
	sort.Slice(children, func(i, j int) bool { return children[i].ID < children[j].ID })
	skip, err := matchBatchDedupMarkers(batchParentID, drafts, children, &out)
	if err != nil {
		return SubtaskBatchResult{}, storage.ChangeSet{}, err
	}
	if err := validateSubtaskBatch(drafts, skip); err != nil {
		return SubtaskBatchResult{}, storage.ChangeSet{}, err
	}
	byIndex, created, err := s.buildBatchEntities(batchParentID, drafts, skip, s.now().UTC(), draftKind)
	if err != nil {
		return SubtaskBatchResult{}, storage.ChangeSet{}, err
	}
	if err := wireBatchDependencies(drafts, skip, byIndex); err != nil {
		return SubtaskBatchResult{}, storage.ChangeSet{}, err
	}
	operation := "decompose_task"
	if source != nil {
		operation = "decompose_subtask"
	}
	changes := storage.ChangeSet{Operation: operation}
	if err := s.persistBatchEntities(created, &changes, &out); err != nil {
		return SubtaskBatchResult{}, storage.ChangeSet{}, err
	}
	entities := cloneEntities(s.project.Entities)
	if source != nil {
		entity := entities[source.id]
		if entity == nil {
			return SubtaskBatchResult{}, storage.ChangeSet{}, domain.WithEntityID(source.id, domain.ErrEntityNotFound)
		}
		resolution := source.result
		if source.kind == domain.KindBug && !source.explicitResult {
			ids := make([]string, 0, len(out.Created)+len(out.NoOps))
			for _, createdEntity := range out.Created {
				ids = append(ids, string(createdEntity.ID))
			}
			for _, existingEntity := range out.NoOps {
				ids = append(ids, string(existingEntity.ID))
			}
			sort.Strings(ids)
			resolution = fmt.Sprintf("Decomposed into fix bugs: %s", strings.Join(ids, ", "))
		}
		entity.Result = resolution
		if err := domain.Complete(entities, source.id, s.now()); err != nil {
			_ = s.reloadLocked()
			return SubtaskBatchResult{}, storage.ChangeSet{}, domain.WithEntityID(source.id, err)
		}
	}
	synchronizeCompletion(entities, s.now(), completionSyncScope(entities, batchParentID))
	changes, err = s.persistChangedEntities(s.project.Entities, entities, changes)
	if err != nil {
		return SubtaskBatchResult{}, storage.ChangeSet{}, err
	}
	return out, changes, nil
}

// matchBatchDedupMarkers marks drafts whose marker already appears in an
// existing child description as no-ops; a marker matching several children is
// an ambiguity error.
func matchBatchDedupMarkers(batchParentID domain.ID, drafts []SubtaskBatchDraft, children []*domain.Entity, out *SubtaskBatchResult) ([]bool, error) {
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
			return nil, domain.WithEntityID(batchParentID, fmt.Errorf(
				"%w: dedup marker of subtask %d matches multiple existing subtasks %s",
				domain.ErrInvalidDependency, index, strings.Join(ids, ", ")))
		}
		if len(matches) == 1 {
			out.NoOps = append(out.NoOps, matches[0].Clone())
			skip[index] = true
		}
	}
	return skip, nil
}

// buildBatchEntities materializes the new subtask entities for the drafts that
// are not no-ops: normalized description with the appended marker, explicit or
// configured default priority.
func (s *Service) buildBatchEntities(batchParentID domain.ID, drafts []SubtaskBatchDraft, skip []bool, now time.Time, draftKind domain.Kind) ([]*domain.Entity, []*domain.Entity, error) {
	if draftKind == "" {
		draftKind = domain.KindSubtask
	}
	priorityKey := "default_priority." + string(draftKind)
	byIndex := make([]*domain.Entity, len(drafts))
	created := make([]*domain.Entity, 0, len(drafts))
	for index, draft := range drafts {
		if skip[index] {
			continue
		}
		entity, err := domain.NewEntity(draftKind, draft.Title, batchParentID, now)
		if err != nil {
			return nil, nil, domain.WithEntityID(batchParentID, err)
		}
		entity.Description = storage.NormalizeBodyText(draft.Description)
		if draft.Marker != "" {
			entity.Description = strings.TrimRight(entity.Description, "\n") + "\n\n" + draft.Marker
		}
		if draft.Priority != nil {
			entity.Priority = *draft.Priority
		} else {
			configured, err := s.config.Int(priorityKey)
			if err != nil {
				return nil, nil, err
			}
			entity.Priority = int64(configured)
		}
		byIndex[index] = entity
		created = append(created, entity)
	}
	return byIndex, created, nil
}

// wireBatchDependencies links each new subtask to the drafts it depends on,
// skipping no-op targets, and validates the wired entities.
func wireBatchDependencies(drafts []SubtaskBatchDraft, skip []bool, byIndex []*domain.Entity) error {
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
			return domain.WithEntityID(entity.ID, err)
		}
	}
	return nil
}

// persistBatchEntities writes the created subtasks to storage, folds them into
// the in-memory project and index, and accumulates them into the change set.
func (s *Service) persistBatchEntities(created []*domain.Entity, changes *storage.ChangeSet, out *SubtaskBatchResult) error {
	for _, entity := range created {
		resource, _, err := storage.WriteEntityResourceAtomic(s.root, entity, &storage.Version{})
		if err != nil {
			_ = s.reloadLocked()
			return domain.WithEntityID(entity.ID, err)
		}
		if err := changes.Add(resource); err != nil {
			return err
		}
		changes.Entities = append(changes.Entities, entity.ID)
		stored, err := storage.ReadEntityFile(storage.EntityPath(s.root, entity.ID))
		if err != nil {
			_ = s.reloadLocked()
			return err
		}
		version, err := storage.FileVersion(storage.EntityPath(s.root, entity.ID))
		if err != nil {
			_ = s.reloadLocked()
			return err
		}
		s.project.Entities[entity.ID] = stored
		s.project.Versions[entity.ID] = version
		s.index.Apply(stored)
		out.Created = append(out.Created, stored.Clone())
	}
	return nil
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
