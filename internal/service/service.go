package service

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/gitcommit"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
)

var ErrInvalidProject error = l10n.Message("service.invalid_project")

type ProjectValidationError struct {
	Issues []storage.Issue
}

func (e *ProjectValidationError) Error() string {
	return fmt.Sprintf("%s: %v", ErrInvalidProject, e.Issues)
}

func (e *ProjectValidationError) Unwrap() error { return ErrInvalidProject }

type Service struct {
	root         string
	now          func() time.Time
	mu           sync.RWMutex
	project      *storage.Project
	index        *query.Index
	writes       *WriteDecorator
	committer    domain.Committer
	journal      *gitcommit.Journal
	config       *config.Config
	capabilities []string
	groupStore   *state.GroupStore

	logicMu      sync.Mutex
	reloader     *logic.Reloader
	runtimeDiags []LogicDiagnostic
	activeHooks  []string
}

type CreateInput struct {
	Kind        domain.Kind
	Title       string
	Description string
	Result      *string
	Priority    *int64
	ParentID    domain.ID
}

type CreateOutcome struct {
	Entity   *domain.Entity
	Reopened []domain.ID
}

type UpdateInput struct {
	Title           *string
	Description     *string
	Result          *string
	Priority        *int64
	ExpectedVersion *storage.Version
}

type Node struct {
	Entity   *domain.Entity
	State    domain.State
	Children []*Node
}

func Open(root string) (*Service, error) {
	return OpenWithCommitter(root, nil, nil)
}

func OpenWithCommitter(root string, committer domain.Committer, cfg *config.Config) (*Service, error) {
	return openWithCapabilities(root, committer, cfg, storage.CurrentStorageCapabilities())
}

func OpenWithStorageCapabilities(root string, capabilities []string) (*Service, error) {
	return openWithCapabilities(root, nil, nil, capabilities)
}

func openWithCapabilities(root string, committer domain.Committer, cfg *config.Config, capabilities []string) (*Service, error) {
	project, err := storage.LoadProjectWithCapabilities(root, capabilities)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		cfg = config.Default()
	}
	if _, err := cfg.GitAutoCommit(); err != nil {
		return nil, err
	}
	if _, err := cfg.ProjectLockWait(); err != nil {
		return nil, err
	}
	if _, err := cfg.WorkSelectionMode(); err != nil {
		return nil, err
	}
	if _, err := cfg.LogicLimits(); err != nil {
		return nil, err
	}
	service := &Service{root: root, now: time.Now, project: project, index: query.NewIndex(project.Entities), committer: committer, config: cfg, journal: gitcommit.NewJournal(root), capabilities: append([]string(nil), capabilities...)}
	service.writes = NewWriteDecorator(configuredCommitter{service: service}, func(changes storage.ChangeSet) (domain.CommitRequest, error) {
		settings, err := service.config.GitAutoCommit()
		if err != nil {
			return domain.CommitRequest{}, err
		}
		message, err := RenderMessage(MessageContextFromChangeSet(changes), settings.Templates)
		if err != nil {
			return domain.CommitRequest{}, err
		}
		return domain.CommitRequest{
			Message:   message,
			Author:    domain.CommitSignature{Name: settings.Author.Name, Email: settings.Author.Email},
			Committer: domain.CommitSignature{Name: settings.Committer.Name, Email: settings.Committer.Email},
		}, nil
	}, service.journal)
	return service, nil
}

func (s *Service) Root() string { return s.root }

func (s *Service) lockProject(ctx context.Context) (*storage.ProjectLock, error) {
	wait, err := s.config.ProjectLockWait()
	if err != nil {
		return nil, err
	}
	return storage.LockProjectWait(ctx, s.root, wait)
}

type configuredCommitter struct {
	service *Service
}

func (c configuredCommitter) Commit(ctx context.Context, request domain.CommitRequest) (domain.CommitResult, error) {
	if c.service == nil || c.service.committer == nil || !c.service.config.Bool(config.GitAutoCommitEnabledKey) {
		return domain.CommitResult{}, nil
	}
	// Retry commits that failed after their resource write landed; a retry
	// failure stays pending in the journal and does not block the new write.
	_, _ = c.service.journal.RetryPending(ctx, c.service.committer)
	return c.service.committer.Commit(ctx, request)
}

func (s *Service) ApplyConfig(cfg *config.Config) error {
	if cfg == nil {
		return errors.New("configuration is required")
	}
	if _, err := cfg.GitAutoCommit(); err != nil {
		return err
	}
	if _, err := cfg.ProjectLockWait(); err != nil {
		return err
	}
	if _, err := cfg.WorkSelectionMode(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config = cfg
	return nil
}

func (s *Service) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.reloadLocked()
}

func (s *Service) reloadLocked() error {
	project, err := storage.LoadProjectWithCapabilities(s.root, s.capabilities)
	if err != nil {
		return err
	}
	s.project = project
	s.index.Rebuild(project.Entities)
	return nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*domain.Entity, error) {
	outcome, err := s.CreateWithReopen(ctx, input)
	if err != nil {
		if outcome == nil {
			return nil, err
		}
		return outcome.Entity, err
	}
	return outcome.Entity, nil
}

func (s *Service) CreateWithReopen(ctx context.Context, input CreateInput) (*CreateOutcome, error) {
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
	entity, err := domain.NewEntity(input.Kind, input.Title, input.ParentID, s.now())
	if err != nil {
		return nil, err
	}
	entity.Description = storage.NormalizeBodyText(input.Description)
	if input.Result != nil {
		entity.Result = *input.Result
	}
	if input.Priority != nil {
		entity.Priority = *input.Priority
	} else {
		configured, err := s.config.Int("default_priority." + string(input.Kind))
		if err != nil {
			return nil, err
		}
		entity.Priority = int64(configured)
	}
	if err := entity.Validate(); err != nil {
		return nil, err
	}
	if err := domain.ValidateParent(entity, s.project.Entities[input.ParentID]); err != nil {
		return nil, domain.WithEntityID(input.ParentID, err)
	}
	reopenRoots, err := domain.ValidateParentForCreation(s.project.Entities, input.ParentID, input.Kind)
	if err != nil {
		return nil, domain.WithEntityID(input.ParentID, err)
	}
	changes := storage.ChangeSet{
		Operation: "create", Subject: &storage.ChangeSubject{Kind: entity.Kind, ID: string(entity.ID), Title: entity.Title},
		Entities: []domain.ID{entity.ID},
	}
	resource, _, err := storage.WriteEntityResourceAtomic(s.root, entity, &storage.Version{})
	if err != nil {
		return nil, err
	}
	if err := changes.Add(resource); err != nil {
		return nil, err
	}
	stored, err := storage.ReadEntityFile(storage.EntityPath(s.root, entity.ID))
	if err != nil {
		return nil, err
	}
	version, err := storage.FileVersion(storage.EntityPath(s.root, entity.ID))
	if err != nil {
		return nil, err
	}
	s.project.Entities[entity.ID] = stored
	s.project.Versions[entity.ID] = version
	s.index.Apply(stored)
	entities := cloneEntities(s.project.Entities)
	var reopened []domain.ID
	for _, root := range reopenRoots {
		ids, err := domain.Reopen(entities, root, s.now())
		if err != nil {
			return nil, domain.WithEntityID(root, err)
		}
		reopened = append(reopened, ids...)
	}
	synchronizeCompletion(entities, s.now(), completionSyncScope(entities, entity.ParentID))
	changes, err = s.persistChangedEntities(s.project.Entities, entities, changes)
	if err != nil {
		return nil, err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return &CreateOutcome{Entity: stored.Clone(), Reopened: reopened}, err
	}
	return &CreateOutcome{Entity: stored.Clone(), Reopened: reopened}, nil
}

func (s *Service) Get(id domain.ID) (*domain.Entity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entity, ok := s.index.Entity(id)
	if !ok {
		return nil, domain.WithEntityID(id, domain.ErrEntityNotFound)
	}
	return entity, nil
}

func (s *Service) Version(id domain.ID) (storage.Version, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	version, ok := s.project.Versions[id]
	if !ok {
		return storage.Version{}, domain.WithEntityID(id, domain.ErrEntityNotFound)
	}
	return version, nil
}

func (s *Service) Entities() map[domain.ID]*domain.Entity {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.index.Snapshot()
}

// EntityState returns the derived state of an entity from the query index
// cache without cloning or re-walking the entity graph.
func (s *Service) EntityState(id domain.ID) domain.State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.index.State(id)
}

// IsDone reports the cached domain.IsDone verdict for an entity.
func (s *Service) IsDone(id domain.ID) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.index.IsDone(id)
}

// IsHidden reports the cached domain.IsHidden verdict for an entity.
func (s *Service) IsHidden(id domain.ID) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.index.IsHidden(id)
}

// BlockedBy returns the entities whose DependsOn list contains the given ID,
// served from the reverse dependency graph maintained by the query index.
func (s *Service) BlockedBy(id domain.ID) []domain.ID {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.index.BlockedBy(id)
}

func (s *Service) Update(ctx context.Context, id domain.ID, input UpdateInput) error {
	return s.mutate(ctx, "update", id, input.ExpectedVersion, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		changed := false
		if input.Title != nil && *input.Title != entity.Title {
			if err := entity.Rename(*input.Title); err != nil {
				return false, err
			}
			changed = true
		}
		if input.Description != nil {
			if description := storage.NormalizeBodyText(*input.Description); description != entity.Description {
				entity.Description = description
				changed = true
			}
		}
		if input.Result != nil && *input.Result != entity.Result {
			entity.Result = *input.Result
			changed = true
		}
		if input.Priority != nil {
			entity.Priority = *input.Priority
			if err := entity.Validate(); err != nil {
				return false, err
			}
			changed = true
		}
		if changed {
			entity.UpdatedAt = s.now().UTC()
		}
		return changed, nil
	})
}

func (s *Service) Move(ctx context.Context, id, parentID domain.ID) error {
	return s.MoveWithVersion(ctx, id, parentID, nil)
}

func (s *Service) MoveWithVersion(ctx context.Context, id, parentID domain.ID, expected *storage.Version) error {
	return s.mutate(ctx, "move", id, expected, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		if entity.ParentID == parentID {
			return false, nil
		}
		candidate := entity.Clone()
		if err := candidate.Move(parentID); err != nil {
			return false, err
		}
		if err := domain.ValidateParent(candidate, entities[parentID]); err != nil {
			return false, domain.WithEntityID(parentID, err)
		}
		if err := domain.ValidateParentAvailability(entities, parentID); err != nil {
			return false, domain.WithEntityID(parentID, err)
		}
		entity.ParentID = parentID
		entity.UpdatedAt = s.now().UTC()
		return true, nil
	})
}

func (s *Service) SetDependencies(ctx context.Context, id domain.ID, dependencies []domain.ID) error {
	return s.SetDependenciesWithVersion(ctx, id, dependencies, nil)
}

func (s *Service) SetDependenciesWithVersion(ctx context.Context, id domain.ID, dependencies []domain.ID, expected *storage.Version) error {
	return s.mutate(ctx, "dependencies", id, expected, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		return domain.SetDependencies(entities, id, dependencies, s.now())
	})
}

func (s *Service) AddDependencies(ctx context.Context, id domain.ID, dependencies []domain.ID) error {
	return s.AddDependenciesWithVersion(ctx, id, dependencies, nil)
}

func (s *Service) AddDependenciesWithVersion(ctx context.Context, id domain.ID, dependencies []domain.ID, expected *storage.Version) error {
	return s.mutate(ctx, "dependencies", id, expected, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		return domain.AddDependencies(entities, id, dependencies, s.now())
	})
}

func (s *Service) RemoveDependencies(ctx context.Context, id domain.ID, dependencies []domain.ID) error {
	return s.RemoveDependenciesWithVersion(ctx, id, dependencies, nil)
}

func (s *Service) RemoveDependenciesWithVersion(ctx context.Context, id domain.ID, dependencies []domain.ID, expected *storage.Version) error {
	return s.mutate(ctx, "dependencies", id, expected, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		return domain.RemoveDependencies(entities, id, dependencies, s.now())
	})
}

func (s *Service) Complete(ctx context.Context, id domain.ID) error {
	return s.CompleteWithVersion(ctx, id, nil)
}

func (s *Service) CompleteWithVersion(ctx context.Context, id domain.ID, expected *storage.Version) error {
	return s.mutate(ctx, "complete", id, expected, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		if entity.CompletedAt != nil {
			return false, nil
		}
		return true, domain.Complete(entities, id, s.now())
	})
}

func (s *Service) CompleteWithResult(ctx context.Context, id domain.ID, result *string) error {
	return s.mutate(ctx, "complete", id, nil, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		changed := false
		if result != nil && strings.TrimSpace(entity.Result) == "" && *result != entity.Result {
			entity.Result = *result
			entity.UpdatedAt = s.now().UTC()
			changed = true
		}
		if err := domain.ValidateCompletionResult(entity); err != nil {
			return false, err
		}
		if entity.CompletedAt != nil {
			return changed, nil
		}
		if err := domain.Complete(entities, id, s.now()); err != nil {
			return false, err
		}
		return true, nil
	})
}

func (s *Service) Reopen(ctx context.Context, id domain.ID) error {
	return s.ReopenWithVersion(ctx, id, nil)
}

func (s *Service) ReopenWithVersion(ctx context.Context, id domain.ID, expected *storage.Version) error {
	return s.mutate(ctx, "reopen", id, expected, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		if entity.CompletedAt == nil && domain.EntityState(entities, id) != domain.StateDone {
			return false, nil
		}
		_, err := domain.Reopen(entities, id, s.now())
		return true, err
	})
}

func (s *Service) Delete(ctx context.Context, id domain.ID) error {
	return s.DeleteWithVersion(ctx, id, nil)
}

func (s *Service) DeleteWithVersion(ctx context.Context, id domain.ID, expected *storage.Version) error {
	return s.mutate(ctx, "delete", id, expected, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		return entity.SoftDelete(s.now()), nil
	})
}

func (s *Service) Restore(ctx context.Context, id domain.ID) error {
	return s.RestoreWithVersion(ctx, id, nil)
}

func (s *Service) RestoreWithVersion(ctx context.Context, id domain.ID, expected *storage.Version) error {
	return s.mutate(ctx, "restore", id, expected, func(entities map[domain.ID]*domain.Entity, entity *domain.Entity) (bool, error) {
		return entity.Restore(s.now()), nil
	})
}

func (s *Service) Tree(rootID domain.ID) []*Node {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entities := s.project.Entities
	var build func(*domain.Entity) *Node
	build = func(entity *domain.Entity) *Node {
		node := &Node{Entity: entity.Clone(), State: domain.EntityState(entities, entity.ID)}
		children := domain.ActiveChildren(entities, entity.ID)
		sort.Slice(children, func(i, j int) bool {
			if children[i].Priority != children[j].Priority {
				return children[i].Priority < children[j].Priority
			}
			return children[i].ID < children[j].ID
		})
		for _, child := range children {
			if !domain.IsHidden(child.ID, entities) {
				node.Children = append(node.Children, build(child))
			}
		}
		return node
	}
	if rootID != "" {
		if entity := entities[rootID]; entity != nil && !domain.IsHidden(rootID, entities) {
			return []*Node{build(entity)}
		}
		return nil
	}
	var roots []*domain.Entity
	for _, entity := range entities {
		if entity.ParentID == "" && !domain.IsHidden(entity.ID, entities) {
			roots = append(roots, entity)
		}
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].ID < roots[j].ID })
	nodes := make([]*Node, 0, len(roots))
	for _, root := range roots {
		nodes = append(nodes, build(root))
	}
	return nodes
}

func (s *Service) Ready() []*domain.Entity {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var ready []*domain.Entity
	for _, id := range s.index.StateIDs(domain.StateReady) {
		entity, _ := s.index.Entity(id)
		if entity.Kind != domain.KindTask && entity.Kind != domain.KindSubtask && entity.Kind != domain.KindBug {
			continue
		}
		ready = append(ready, entity)
	}
	sort.Slice(ready, func(i, j int) bool {
		if ready[i].Priority != ready[j].Priority {
			return ready[i].Priority < ready[j].Priority
		}
		return ready[i].ID < ready[j].ID
	})
	return ready
}

func (s *Service) StorageCompatibility() *storage.CompatibilityError {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.project.Compatibility == nil {
		return nil
	}
	clone := *s.project.Compatibility
	clone.RequiredCapabilities = append([]string(nil), clone.RequiredCapabilities...)
	clone.SupportedCapabilities = append([]string(nil), clone.SupportedCapabilities...)
	return &clone
}

func (s *Service) Validate() ([]storage.Issue, error) {
	if err := s.Reload(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]storage.Issue(nil), s.project.Issues...), nil
}

func (s *Service) mutate(ctx context.Context, operation string, id domain.ID, expected *storage.Version, change func(map[domain.ID]*domain.Entity, *domain.Entity) (bool, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return err
	}
	current := s.project.Entities[id]
	if current == nil {
		return domain.WithEntityID(id, domain.ErrEntityNotFound)
	}
	version := s.project.Versions[id]
	if expected != nil && version != *expected {
		return domain.WithEntityID(id, storage.ErrVersionConflict)
	}
	entities := cloneEntities(s.project.Entities)
	entity := entities[id]
	changed, err := change(entities, entity)
	if err != nil {
		return domain.WithEntityLabel(id, current.Title, err)
	}
	if !changed {
		return nil
	}
	var synchronizationRoots []domain.ID
	switch operation {
	case "complete":
		if current.CompletedAt == nil && entity.CompletedAt != nil {
			synchronizationRoots = []domain.ID{entity.ParentID}
		}
	case "move":
		synchronizationRoots = []domain.ID{current.ParentID, entity.ParentID}
	case "delete", "restore":
		synchronizationRoots = []domain.ID{id, entity.ParentID}
	}
	synchronizeCompletion(entities, s.now(), completionSyncScope(entities, synchronizationRoots...))
	changes := storage.ChangeSet{
		Operation: operation,
		Subject:   &storage.ChangeSubject{Kind: entity.Kind, ID: string(entity.ID), Title: entity.Title},
	}
	changes, err = s.persistChangedEntities(s.project.Entities, entities, changes)
	if err != nil {
		return err
	}
	_, err = s.writes.Commit(ctx, changes)
	return err
}

func completionSyncScope(entities map[domain.ID]*domain.Entity, roots ...domain.ID) map[domain.ID]bool {
	scope := map[domain.ID]bool{}
	for _, root := range roots {
		for current := entities[root]; current != nil && !scope[current.ID]; current = entities[current.ParentID] {
			scope[current.ID] = true
			if current.ParentID == "" {
				break
			}
		}
	}
	return scope
}

func synchronizeCompletion(entities map[domain.ID]*domain.Entity, now time.Time, synchronizeReopened map[domain.ID]bool) {
	for id, entity := range entities {
		if entity.DeletedAt != nil || len(domain.ActiveChildren(entities, id)) == 0 {
			continue
		}
		done := domain.IsDone(entities, id)
		if synchronizeReopened[id] {
			done = domain.IsDoneForSynchronization(entities, id)
		}
		if done == (entity.CompletedAt != nil) {
			continue
		}
		if done {
			completedAt := now.UTC()
			entity.CompletedAt = &completedAt
		} else {
			entity.CompletedAt = nil
		}
		entity.UpdatedAt = now.UTC()
	}
}

func (s *Service) persistChangedEntities(original, entities map[domain.ID]*domain.Entity, changes storage.ChangeSet) (storage.ChangeSet, error) {
	ids := make([]domain.ID, 0)
	for id, entity := range entities {
		if !reflect.DeepEqual(entity, original[id]) {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		version := s.project.Versions[id]
		resource, _, err := storage.WriteEntityResourceAtomic(s.root, entities[id], &version)
		if err != nil {
			_ = s.reloadLocked()
			return changes, domain.WithEntityID(id, err)
		}
		if err := changes.Add(resource); err != nil {
			return changes, err
		}
		changes.Entities = append(changes.Entities, id)
		stored, err := storage.ReadEntityFile(storage.EntityPath(s.root, id))
		if err != nil {
			_ = s.reloadLocked()
			return changes, err
		}
		newVersion, err := storage.FileVersion(storage.EntityPath(s.root, id))
		if err != nil {
			_ = s.reloadLocked()
			return changes, err
		}
		entities[id] = stored
		s.project.Versions[id] = newVersion
	}
	s.project.Entities = entities
	for _, id := range ids {
		s.index.Apply(entities[id])
	}
	return changes, nil
}

func (s *Service) reloadForWrite() error {
	if err := s.reloadLocked(); err != nil {
		return err
	}
	if s.project.Compatibility != nil {
		return s.project.Compatibility
	}
	if !s.project.Valid() {
		return &ProjectValidationError{Issues: append([]storage.Issue(nil), s.project.Issues...)}
	}
	return nil
}

func cloneEntities(source map[domain.ID]*domain.Entity) map[domain.ID]*domain.Entity {
	result := make(map[domain.ID]*domain.Entity, len(source))
	for id, entity := range source {
		result[id] = entity.Clone()
	}
	return result
}
