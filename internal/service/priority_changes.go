package service

import (
	"errors"
	"fmt"
	"sort"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

var ErrInvalidPriorityChange = errors.New("invalid priority change")
var ErrUnknownPriorityRecommendation = errors.New("unknown priority recommendation")

type PriorityChange struct {
	ID              domain.ID        `json:"id"`
	Priority        *int64           `json:"priority"`
	ExpectedVersion *storage.Version `json:"expected_version,omitempty"`
}

type PriorityChangePlanInput struct {
	Changes           []PriorityChange `json:"changes,omitempty"`
	RecommendationIDs []string         `json:"recommendation_ids,omitempty"`
}

type PlannedPriorityChange struct {
	ID               domain.ID       `json:"id"`
	CurrentPriority  int64           `json:"current_priority"`
	Priority         int64           `json:"priority"`
	ExpectedVersion  storage.Version `json:"expected_version"`
	RecommendationID string          `json:"recommendation_id,omitempty"`
}

type PriorityChangePlan struct {
	DryRun  bool                    `json:"dry_run"`
	Changes []PlannedPriorityChange `json:"changes"`
	NoOps   []PlannedPriorityChange `json:"no_ops"`
}

func (s *Service) PlanPriorityChanges(input PriorityChangePlanInput) (PriorityChangePlan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.priorityChangePlanLocked(input)
}

func (s *Service) priorityChangePlanLocked(input PriorityChangePlanInput) (PriorityChangePlan, error) {
	if len(input.Changes) > 0 && len(input.RecommendationIDs) > 0 {
		return PriorityChangePlan{}, fmt.Errorf("%w: explicit changes and recommendation IDs are mutually exclusive", ErrInvalidPriorityChange)
	}
	if len(input.RecommendationIDs) > 0 {
		recommendations, err := query.PriorityRecommendations(s.index, query.PriorityRecommendationOptions{})
		if err != nil {
			return PriorityChangePlan{}, err
		}
		return normalizePriorityChangePlan(s.index.Snapshot(), s.project.Versions, input, recommendations)
	}
	return normalizePriorityChangePlan(s.index.Snapshot(), s.project.Versions, input, nil)
}

func normalizePriorityChangePlan(entities map[domain.ID]*domain.Entity, versions map[domain.ID]storage.Version, input PriorityChangePlanInput, recommendations []query.PriorityRecommendation) (PriorityChangePlan, error) {
	plan := PriorityChangePlan{DryRun: true, Changes: []PlannedPriorityChange{}, NoOps: []PlannedPriorityChange{}}
	seen := map[domain.ID]bool{}
	add := func(change PlannedPriorityChange) error {
		if seen[change.ID] {
			return fmt.Errorf("%w: duplicate entity ID %s", ErrInvalidPriorityChange, change.ID)
		}
		seen[change.ID] = true
		entity := entities[change.ID]
		if entity == nil {
			return domain.WithEntityID(change.ID, domain.ErrEntityNotFound)
		}
		if domain.IsHidden(change.ID, entities) {
			return fmt.Errorf("%w: entity %s is deleted", ErrInvalidPriorityChange, change.ID)
		}
		if change.Priority < 0 {
			return fmt.Errorf("%w: priority must not be negative for %s", ErrInvalidPriorityChange, change.ID)
		}
		version, ok := versions[change.ID]
		if !ok {
			return domain.WithEntityID(change.ID, domain.ErrEntityNotFound)
		}
		change.ExpectedVersion = version
		change.CurrentPriority = entity.Priority
		if change.Priority == entity.Priority {
			plan.NoOps = append(plan.NoOps, change)
		} else {
			plan.Changes = append(plan.Changes, change)
		}
		return nil
	}

	if len(input.Changes) > 0 && len(input.RecommendationIDs) > 0 {
		return PriorityChangePlan{}, fmt.Errorf("%w: explicit changes and recommendation IDs are mutually exclusive", ErrInvalidPriorityChange)
	}
	for _, change := range input.Changes {
		if change.ID == "" || change.Priority == nil {
			return PriorityChangePlan{}, fmt.Errorf("%w: id and integer priority are required", ErrInvalidPriorityChange)
		}
		entity := entities[change.ID]
		if entity == nil {
			return PriorityChangePlan{}, domain.WithEntityID(change.ID, domain.ErrEntityNotFound)
		}
		version, ok := versions[change.ID]
		if !ok {
			return PriorityChangePlan{}, domain.WithEntityID(change.ID, domain.ErrEntityNotFound)
		}
		if change.ExpectedVersion != nil && *change.ExpectedVersion != version {
			return PriorityChangePlan{}, domain.WithEntityID(change.ID, storage.ErrVersionConflict)
		}
		if err := add(PlannedPriorityChange{ID: change.ID, Priority: *change.Priority, ExpectedVersion: version}); err != nil {
			return PriorityChangePlan{}, err
		}
	}
	if len(input.RecommendationIDs) > 0 {
		byID := make(map[string]query.PriorityRecommendation, len(recommendations))
		for _, recommendation := range recommendations {
			byID[recommendation.ID] = recommendation
		}
		seenRecommendations := map[string]bool{}
		for _, id := range input.RecommendationIDs {
			if seenRecommendations[id] {
				return PriorityChangePlan{}, fmt.Errorf("%w: duplicate recommendation ID %s", ErrInvalidPriorityChange, id)
			}
			seenRecommendations[id] = true
			recommendation, ok := byID[id]
			if !ok {
				return PriorityChangePlan{}, fmt.Errorf("%w: %s", ErrUnknownPriorityRecommendation, id)
			}
			entity := entities[recommendation.Entity.ID]
			if entity == nil {
				return PriorityChangePlan{}, domain.WithEntityID(recommendation.Entity.ID, domain.ErrEntityNotFound)
			}
			if recommendation.CurrentPriority != entity.Priority {
				return PriorityChangePlan{}, fmt.Errorf("%w: recommendation %s current priority %d does not match entity priority %d", ErrInvalidPriorityChange, id, recommendation.CurrentPriority, entity.Priority)
			}
			if err := add(PlannedPriorityChange{ID: entity.ID, Priority: recommendation.SuggestedPriority, RecommendationID: id}); err != nil {
				return PriorityChangePlan{}, err
			}
		}
	}
	sortPlannedPriorityChanges(plan.Changes)
	sortPlannedPriorityChanges(plan.NoOps)
	return plan, nil
}

func sortPlannedPriorityChanges(changes []PlannedPriorityChange) {
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].ID != changes[j].ID {
			return changes[i].ID < changes[j].ID
		}
		return changes[i].RecommendationID < changes[j].RecommendationID
	})
}
