package domain

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/oklog/ulid/v2"
)

type RegressionPlanID string
type RegressionCaseID string

const (
	RegressionPlanPrefix = "RPL-"
	RegressionCasePrefix = "RLC-"
)

var (
	ErrInvalidRegressionPlan   error = l10n.Message("domain.invalid_regression_plan")
	ErrInvalidRegressionTarget error = l10n.Message("domain.invalid_regression_target")
	ErrRegressionCaseUnknown   error = l10n.Message("domain.regression_case_unknown")
)

type RegressionCase struct {
	ID            RegressionCaseID
	Title         string
	Preconditions string
	Steps         []string
	Expected      string
	Priority      int64
	Enabled       bool
}

type RegressionPlan struct {
	ID          RegressionPlanID
	EntityID    ID
	Title       string
	Description string
	Cases       []RegressionCase
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

func NewRegressionPlanID(now time.Time) (RegressionPlanID, error) {
	value, err := ulid.New(ulid.Timestamp(now), rand.Reader)
	if err != nil {
		return "", fmt.Errorf("%s: %w", l10n.Tr("domain.generate_id"), err)
	}
	return RegressionPlanID(RegressionPlanPrefix + value.String()), nil
}

func NewRegressionCaseID(now time.Time) (RegressionCaseID, error) {
	value, err := ulid.New(ulid.Timestamp(now), rand.Reader)
	if err != nil {
		return "", fmt.Errorf("%s: %w", l10n.Tr("domain.generate_id"), err)
	}
	return RegressionCaseID(RegressionCasePrefix + value.String()), nil
}

func NewRegressionPlan(entityID ID, title, description string, now time.Time) (*RegressionPlan, error) {
	id, err := NewRegressionPlanID(now)
	if err != nil {
		return nil, err
	}
	now = now.UTC()
	plan := &RegressionPlan{
		ID:          id,
		EntityID:    entityID,
		Title:       strings.TrimSpace(title),
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	return plan, nil
}

func (p *RegressionPlan) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Message("domain.nil_entity"))
	}
	if !strings.HasPrefix(string(p.ID), RegressionPlanPrefix) {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Tr("domain.regression_plan_id", p.ID))
	}
	if _, err := ulid.Parse(strings.TrimPrefix(string(p.ID), RegressionPlanPrefix)); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Tr("domain.regression_plan_id", p.ID))
	}
	kind, ok := IDKind(p.EntityID)
	if !ok || !kind.CanHaveRelations() {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionTarget, l10n.Tr("domain.regression_target_kind", p.EntityID))
	}
	if strings.TrimSpace(p.Title) == "" {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Message("domain.regression_plan_title"))
	}
	seen := map[RegressionCaseID]struct{}{}
	for _, item := range p.Cases {
		if err := item.Validate(); err != nil {
			return err
		}
		if _, duplicate := seen[item.ID]; duplicate {
			return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Tr("domain.regression_case_duplicate", item.ID))
		}
		seen[item.ID] = struct{}{}
	}
	return nil
}

func (c *RegressionCase) Validate() error {
	if !strings.HasPrefix(string(c.ID), RegressionCasePrefix) {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Tr("domain.regression_case_id", c.ID))
	}
	if _, err := ulid.Parse(strings.TrimPrefix(string(c.ID), RegressionCasePrefix)); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Tr("domain.regression_case_id", c.ID))
	}
	if c.Priority < 0 {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Message("domain.priority_negative"))
	}
	if !c.Enabled {
		return nil
	}
	if strings.TrimSpace(c.Title) == "" {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Tr("domain.regression_case_title", c.ID))
	}
	if strings.TrimSpace(c.Expected) == "" {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Tr("domain.regression_case_expected", c.ID))
	}
	hasStep := false
	for _, step := range c.Steps {
		if strings.TrimSpace(step) != "" {
			hasStep = true
			break
		}
	}
	if !hasStep {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Tr("domain.regression_case_steps", c.ID))
	}
	return nil
}

func (p *RegressionPlan) Clone() *RegressionPlan {
	if p == nil {
		return nil
	}
	clone := *p
	clone.Cases = make([]RegressionCase, len(p.Cases))
	for index, item := range p.Cases {
		clone.Cases[index] = *item.Clone()
	}
	if p.DeletedAt != nil {
		value := *p.DeletedAt
		clone.DeletedAt = &value
	}
	return &clone
}

func (c *RegressionCase) Clone() *RegressionCase {
	if c == nil {
		return nil
	}
	clone := *c
	clone.Steps = append([]string(nil), c.Steps...)
	return &clone
}

func (p *RegressionPlan) Case(id RegressionCaseID) (RegressionCase, bool) {
	for _, item := range p.Cases {
		if item.ID == id {
			return *item.Clone(), true
		}
	}
	return RegressionCase{}, false
}

func (p *RegressionPlan) SetCases(cases []RegressionCase) error {
	candidate := p.Clone()
	candidate.Cases = make([]RegressionCase, len(cases))
	for index, item := range cases {
		candidate.Cases[index] = *item.Clone()
	}
	if err := candidate.Validate(); err != nil {
		return err
	}
	p.Cases = candidate.Cases
	return nil
}

func (p *RegressionPlan) ReorderCases(ids []RegressionCaseID) error {
	if len(ids) != len(p.Cases) {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Message("domain.regression_case_count"))
	}
	ordered := make([]RegressionCase, 0, len(ids))
	seen := map[RegressionCaseID]struct{}{}
	for _, id := range ids {
		item, found := p.Case(id)
		if !found {
			return fmt.Errorf("%w: %s", ErrRegressionCaseUnknown, l10n.Tr("domain.regression_case_unknown", id))
		}
		if _, duplicate := seen[id]; duplicate {
			return fmt.Errorf("%w: %s", ErrInvalidRegressionPlan, l10n.Tr("domain.regression_case_duplicate", id))
		}
		seen[id] = struct{}{}
		ordered = append(ordered, item)
	}
	p.Cases = ordered
	return nil
}

func (p *RegressionPlan) Touch(now time.Time) {
	p.UpdatedAt = now.UTC()
}

func (p *RegressionPlan) SoftDelete(now time.Time) bool {
	if p.DeletedAt != nil {
		return false
	}
	now = now.UTC()
	p.DeletedAt = &now
	p.UpdatedAt = now
	return true
}

func (p *RegressionPlan) Restore(now time.Time) bool {
	if p.DeletedAt == nil {
		return false
	}
	p.DeletedAt = nil
	p.UpdatedAt = now.UTC()
	return true
}

func ValidateRegressionPlanTarget(entities map[ID]*Entity, entityID ID) error {
	entity := entities[entityID]
	if entity == nil {
		return fmt.Errorf("%w: %s", ErrEntityNotFound, entityID)
	}
	if !entity.Kind.CanHaveRelations() {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionTarget, l10n.Tr("domain.regression_target_kind", entityID))
	}
	if entity.DeletedAt != nil {
		return fmt.Errorf("%w: %s", ErrInvalidRegressionTarget, l10n.Tr("domain.regression_target_deleted", entityID))
	}
	return nil
}
