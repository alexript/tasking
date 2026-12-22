package service

import (
	"context"
	"sort"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

type AppliedPriorityChange struct {
	ID               domain.ID       `json:"id"`
	PreviousPriority int64           `json:"previous_priority"`
	Priority         int64           `json:"priority"`
	Version          storage.Version `json:"version"`
	RecommendationID string          `json:"recommendation_id,omitempty"`
}

type ApplyPriorityChangesResult struct {
	Applied []AppliedPriorityChange `json:"applied"`
	NoOps   []AppliedPriorityChange `json:"no_ops"`
}

// ApplyPriorityChanges applies a validated batch of priority updates as one
// transaction: the plan is normalized and staged under the project lock, only
// entities whose priority actually changes are rewritten with their expected
// versions, and the whole batch lands in a single commit so the watcher
// receives one deterministic set of events. Repeating the same apply is an
// idempotent no-op; any stale version or invalid item rejects the entire
// operation before the first write.
func (s *Service) ApplyPriorityChanges(ctx context.Context, input PriorityChangePlanInput) (ApplyPriorityChangesResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return ApplyPriorityChangesResult{}, err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return ApplyPriorityChangesResult{}, err
	}
	plan, err := s.priorityChangePlanLocked(input)
	if err != nil {
		return ApplyPriorityChangesResult{}, err
	}
	result := ApplyPriorityChangesResult{Applied: []AppliedPriorityChange{}, NoOps: []AppliedPriorityChange{}}
	for _, noOp := range plan.NoOps {
		result.NoOps = append(result.NoOps, AppliedPriorityChange{
			ID: noOp.ID, PreviousPriority: noOp.CurrentPriority, Priority: noOp.CurrentPriority,
			Version: noOp.ExpectedVersion, RecommendationID: noOp.RecommendationID,
		})
	}
	if len(plan.Changes) == 0 {
		return result, nil
	}
	now := s.now().UTC()
	entities := cloneEntities(s.project.Entities)
	for _, change := range plan.Changes {
		entity := entities[change.ID]
		if entity == nil {
			return ApplyPriorityChangesResult{}, domain.WithEntityID(change.ID, domain.ErrEntityNotFound)
		}
		entity.Priority = change.Priority
		entity.UpdatedAt = now
	}
	changes := storage.ChangeSet{Operation: "apply_priority_changes"}
	changes, err = s.persistChangedEntities(s.project.Entities, entities, changes)
	if err != nil {
		return ApplyPriorityChangesResult{}, err
	}
	for _, change := range plan.Changes {
		result.Applied = append(result.Applied, AppliedPriorityChange{
			ID: change.ID, PreviousPriority: change.CurrentPriority, Priority: change.Priority,
			Version: s.project.Versions[change.ID], RecommendationID: change.RecommendationID,
		})
	}
	sort.Slice(result.Applied, func(left, right int) bool {
		return result.Applied[left].ID < result.Applied[right].ID
	})
	sort.Slice(result.NoOps, func(left, right int) bool {
		return result.NoOps[left].ID < result.NoOps[right].ID
	})
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return result, err
	}
	return result, nil
}
