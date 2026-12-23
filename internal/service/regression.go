package service

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

type CreateRegressionPlanInput struct {
	EntityID    domain.ID
	Title       string
	Description string
	Cases       []domain.RegressionCase
}

type UpdateRegressionPlanInput struct {
	Title           *string
	Description     *string
	Cases           *[]domain.RegressionCase
	ExpectedVersion *storage.Version
}

func (s *Service) CreateRegressionPlan(ctx context.Context, input CreateRegressionPlanInput) (*domain.RegressionPlan, error) {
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
	if err := s.validateRegressionTarget(input.EntityID); err != nil {
		return nil, err
	}
	plan, err := domain.NewRegressionPlan(input.EntityID, input.Title, storage.NormalizeBodyText(input.Description), s.now())
	if err != nil {
		return nil, err
	}
	cases, err := s.regressionCasesWithIDs(input.Cases)
	if err != nil {
		return nil, err
	}
	if err := plan.SetCases(cases); err != nil {
		return nil, err
	}
	resource, _, err := storage.WriteRegressionPlanResourceAtomic(s.root, plan, &storage.Version{})
	if err != nil {
		return nil, err
	}
	changes := storage.ChangeSet{
		Operation:       "regression_plan_create",
		Subject:         regressionChangeSubject(s.project.Entities, plan),
		RegressionPlans: []domain.RegressionPlanID{plan.ID},
	}
	if err := changes.Add(resource); err != nil {
		return nil, err
	}
	stored, err := s.storeRegressionPlan(plan.ID)
	if err != nil {
		return nil, err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return stored.Clone(), err
	}
	return stored.Clone(), nil
}

func (s *Service) ListRegressionPlans(entityID domain.ID, includeDeleted bool) []*domain.RegressionPlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	plans := []*domain.RegressionPlan{}
	for _, plan := range s.project.Plans {
		if entityID != "" && plan.EntityID != entityID || plan.DeletedAt != nil && !includeDeleted {
			continue
		}
		plans = append(plans, plan.Clone())
	}
	sort.Slice(plans, func(i, j int) bool {
		if !plans[i].CreatedAt.Equal(plans[j].CreatedAt) {
			return plans[i].CreatedAt.Before(plans[j].CreatedAt)
		}
		return plans[i].ID < plans[j].ID
	})
	return plans
}

func (s *Service) GetRegressionPlan(id domain.RegressionPlanID) (*domain.RegressionPlan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	plan := s.project.Plans[id]
	if plan == nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrEntityNotFound, id)
	}
	return plan.Clone(), nil
}

func (s *Service) RegressionPlanVersion(id domain.RegressionPlanID) (storage.Version, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	version, ok := s.project.PlanVersions[id]
	if !ok {
		return storage.Version{}, fmt.Errorf("%w: %s", domain.ErrEntityNotFound, id)
	}
	return version, nil
}

func (s *Service) UpdateRegressionPlan(ctx context.Context, id domain.RegressionPlanID, input UpdateRegressionPlanInput) (bool, error) {
	return s.mutateRegressionPlan(ctx, "regression_plan_update", id, input.ExpectedVersion, func(plan *domain.RegressionPlan, entities map[domain.ID]*domain.Entity) (bool, error) {
		if plan.DeletedAt != nil {
			return false, fmt.Errorf("%w: regression plan %s is deleted", domain.ErrInvalidRegressionPlan, id)
		}
		candidate := plan.Clone()
		if input.Title != nil {
			candidate.Title = strings.TrimSpace(*input.Title)
		}
		if input.Description != nil {
			candidate.Description = storage.NormalizeBodyText(*input.Description)
		}
		if input.Cases != nil {
			cases, err := s.regressionCasesWithIDs(*input.Cases)
			if err != nil {
				return false, err
			}
			if err := candidate.SetCases(cases); err != nil {
				return false, err
			}
		}
		if err := candidate.Validate(); err != nil {
			return false, err
		}
		if reflect.DeepEqual(candidate, plan) {
			return false, nil
		}
		candidate.Touch(s.now())
		*plan = *candidate
		return true, nil
	})
}

func (s *Service) DeleteRegressionPlan(ctx context.Context, id domain.RegressionPlanID, expected *storage.Version) (bool, error) {
	return s.mutateRegressionPlan(ctx, "regression_plan_delete", id, expected, func(plan *domain.RegressionPlan, _ map[domain.ID]*domain.Entity) (bool, error) {
		return plan.SoftDelete(s.now()), nil
	})
}

func (s *Service) RestoreRegressionPlan(ctx context.Context, id domain.RegressionPlanID, expected *storage.Version) (bool, error) {
	return s.mutateRegressionPlan(ctx, "regression_plan_restore", id, expected, func(plan *domain.RegressionPlan, entities map[domain.ID]*domain.Entity) (bool, error) {
		if plan.DeletedAt == nil {
			return false, nil
		}
		if err := validateRegressionTarget(entities, plan.EntityID); err != nil {
			return false, err
		}
		return plan.Restore(s.now()), nil
	})
}

func (s *Service) mutateRegressionPlan(ctx context.Context, operation string, id domain.RegressionPlanID, expected *storage.Version, change func(*domain.RegressionPlan, map[domain.ID]*domain.Entity) (bool, error)) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return false, err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return false, err
	}
	current := s.project.Plans[id]
	if current == nil {
		return false, fmt.Errorf("%w: %s", domain.ErrEntityNotFound, id)
	}
	version := s.project.PlanVersions[id]
	if expected != nil && *expected != version {
		return false, storage.ErrVersionConflict
	}
	candidate := current.Clone()
	changed, err := change(candidate, s.project.Entities)
	if err != nil || !changed {
		return false, err
	}
	resource, written, err := storage.WriteRegressionPlanResourceAtomic(s.root, candidate, &version)
	if err != nil {
		return false, err
	}
	if !written {
		return false, nil
	}
	changes := storage.ChangeSet{
		Operation:       operation,
		Subject:         regressionChangeSubject(s.project.Entities, candidate),
		RegressionPlans: []domain.RegressionPlanID{id},
	}
	if err := changes.Add(resource); err != nil {
		return false, err
	}
	if _, err := s.storeRegressionPlan(id); err != nil {
		return false, err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return true, err
	}
	return true, nil
}

func (s *Service) storeRegressionPlan(id domain.RegressionPlanID) (*domain.RegressionPlan, error) {
	path := storage.RegressionPlanPath(s.root, id)
	plan, err := storage.ReadRegressionPlanFile(path)
	if err != nil {
		return nil, err
	}
	version, err := storage.FileVersion(path)
	if err != nil {
		return nil, err
	}
	s.project.Plans[id] = plan
	s.project.PlanVersions[id] = version
	s.project.RebuildRegressionIndexes()
	return plan, nil
}

func (s *Service) regressionCasesWithIDs(cases []domain.RegressionCase) ([]domain.RegressionCase, error) {
	result := make([]domain.RegressionCase, len(cases))
	for index, item := range cases {
		result[index] = *item.Clone()
		if result[index].ID == "" {
			id, err := domain.NewRegressionCaseID(s.now())
			if err != nil {
				return nil, err
			}
			result[index].ID = id
		}
	}
	return result, nil
}

func (s *Service) validateRegressionTarget(id domain.ID) error {
	return validateRegressionTarget(s.project.Entities, id)
}

func regressionChangeSubject(entities map[domain.ID]*domain.Entity, plan *domain.RegressionPlan) *storage.ChangeSubject {
	var kind domain.Kind
	if entity := entities[plan.EntityID]; entity != nil {
		kind = entity.Kind
	}
	return &storage.ChangeSubject{Kind: kind, ID: string(plan.ID), Title: plan.Title, EntityID: plan.EntityID}
}

func validateRegressionTarget(entities map[domain.ID]*domain.Entity, id domain.ID) error {
	if err := domain.ValidateRegressionPlanTarget(entities, id); err != nil {
		return err
	}
	if domain.IsHidden(id, entities) {
		return fmt.Errorf("%w: regression target %s is deleted", domain.ErrInvalidRegressionTarget, id)
	}
	return nil
}
