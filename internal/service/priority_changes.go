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

// priorityChangePlanBuilder accumulates planned priority changes, validating
// each against the entity index and versions.
type priorityChangePlanBuilder struct {
	entities map[domain.ID]*domain.Entity
	versions map[domain.ID]storage.Version
	plan     PriorityChangePlan
	seen     map[domain.ID]bool
}

func newPriorityChangePlanBuilder(entities map[domain.ID]*domain.Entity, versions map[domain.ID]storage.Version) *priorityChangePlanBuilder {
	return &priorityChangePlanBuilder{
		entities: entities,
		versions: versions,
		plan:     PriorityChangePlan{DryRun: true, Changes: []PlannedPriorityChange{}, NoOps: []PlannedPriorityChange{}},
		seen:     map[domain.ID]bool{},
	}
}

// add validates one planned change and appends it to the changes or the
// no-ops.
func (b *priorityChangePlanBuilder) add(change PlannedPriorityChange) error {
	if b.seen[change.ID] {
		return fmt.Errorf("%w: duplicate entity ID %s", ErrInvalidPriorityChange, change.ID)
	}
	b.seen[change.ID] = true
	entity := b.entities[change.ID]
	if entity == nil {
		return domain.WithEntityID(change.ID, domain.ErrEntityNotFound)
	}
	if domain.IsHidden(change.ID, b.entities) {
		return fmt.Errorf("%w: entity %s is deleted", ErrInvalidPriorityChange, change.ID)
	}
	if change.Priority < 0 {
		return fmt.Errorf("%w: priority must not be negative for %s", ErrInvalidPriorityChange, change.ID)
	}
	version, ok := b.versions[change.ID]
	if !ok {
		return domain.WithEntityID(change.ID, domain.ErrEntityNotFound)
	}
	change.ExpectedVersion = version
	change.CurrentPriority = entity.Priority
	if change.Priority == entity.Priority {
		b.plan.NoOps = append(b.plan.NoOps, change)
	} else {
		b.plan.Changes = append(b.plan.Changes, change)
	}
	return nil
}

// addExplicitChange validates one explicit change and plans it.
func (b *priorityChangePlanBuilder) addExplicitChange(change PriorityChange) error {
	if change.ID == "" || change.Priority == nil {
		return fmt.Errorf("%w: id and integer priority are required", ErrInvalidPriorityChange)
	}
	entity := b.entities[change.ID]
	if entity == nil {
		return domain.WithEntityID(change.ID, domain.ErrEntityNotFound)
	}
	version, ok := b.versions[change.ID]
	if !ok {
		return domain.WithEntityID(change.ID, domain.ErrEntityNotFound)
	}
	if change.ExpectedVersion != nil && *change.ExpectedVersion != version {
		return domain.WithEntityID(change.ID, storage.ErrVersionConflict)
	}
	return b.add(PlannedPriorityChange{ID: change.ID, Priority: *change.Priority, ExpectedVersion: version})
}

// addRecommendations resolves the recommendation IDs and plans each
// suggestion, rejecting unknown IDs, duplicates, and stale priorities.
func (b *priorityChangePlanBuilder) addRecommendations(ids []string, recommendations []query.PriorityRecommendation) error {
	byID := make(map[string]query.PriorityRecommendation, len(recommendations))
	for _, recommendation := range recommendations {
		byID[recommendation.ID] = recommendation
	}
	seenRecommendations := map[string]bool{}
	for _, id := range ids {
		if seenRecommendations[id] {
			return fmt.Errorf("%w: duplicate recommendation ID %s", ErrInvalidPriorityChange, id)
		}
		seenRecommendations[id] = true
		recommendation, ok := byID[id]
		if !ok {
			return fmt.Errorf("%w: %s", ErrUnknownPriorityRecommendation, id)
		}
		entity := b.entities[recommendation.Entity.ID]
		if entity == nil {
			return domain.WithEntityID(recommendation.Entity.ID, domain.ErrEntityNotFound)
		}
		if recommendation.CurrentPriority != entity.Priority {
			return fmt.Errorf("%w: recommendation %s current priority %d does not match entity priority %d", ErrInvalidPriorityChange, id, recommendation.CurrentPriority, entity.Priority)
		}
		if err := b.add(PlannedPriorityChange{ID: entity.ID, Priority: recommendation.SuggestedPriority, RecommendationID: id}); err != nil {
			return err
		}
	}
	return nil
}

func normalizePriorityChangePlan(entities map[domain.ID]*domain.Entity, versions map[domain.ID]storage.Version, input PriorityChangePlanInput, recommendations []query.PriorityRecommendation) (PriorityChangePlan, error) {
	builder := newPriorityChangePlanBuilder(entities, versions)
	if len(input.Changes) > 0 && len(input.RecommendationIDs) > 0 {
		return PriorityChangePlan{}, fmt.Errorf("%w: explicit changes and recommendation IDs are mutually exclusive", ErrInvalidPriorityChange)
	}
	for _, change := range input.Changes {
		if err := builder.addExplicitChange(change); err != nil {
			return PriorityChangePlan{}, err
		}
	}
	if len(input.RecommendationIDs) > 0 {
		if err := builder.addRecommendations(input.RecommendationIDs, recommendations); err != nil {
			return PriorityChangePlan{}, err
		}
	}
	sortPlannedPriorityChanges(builder.plan.Changes)
	sortPlannedPriorityChanges(builder.plan.NoOps)
	return builder.plan, nil
}

func sortPlannedPriorityChanges(changes []PlannedPriorityChange) {
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].ID != changes[j].ID {
			return changes[i].ID < changes[j].ID
		}
		return changes[i].RecommendationID < changes[j].RecommendationID
	})
}
