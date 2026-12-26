package domain

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/oklog/ulid/v2"
)

type Kind string

const (
	KindEpic    Kind = "epic"
	KindStory   Kind = "story"
	KindTask    Kind = "task"
	KindSubtask Kind = "subtask"
	KindBug     Kind = "bug"

	DefaultPriority int64 = math.MaxInt64
)

type ID string

var ErrInvalidParent error = l10n.Message("domain.invalid_parent")

type EntityError struct {
	ID ID
	// Label is an optional human-readable entity name used in place of the
	// raw ID when the error is rendered for users.
	Label string
	Err   error
}

func (e *EntityError) Error() string {
	if e.Label != "" {
		return fmt.Sprintf("%s: %v", e.Label, e.Err)
	}
	return fmt.Sprintf("%s: %v", e.ID, e.Err)
}

func (e *EntityError) Unwrap() error { return e.Err }

func WithEntityID(id ID, err error) error {
	if err == nil {
		return nil
	}
	var existing *EntityError
	if errors.As(err, &existing) {
		return err
	}
	return &EntityError{ID: id, Err: err}
}

// WithEntityLabel wraps err with the entity ID for machine consumers and a
// human-readable title for rendered messages.
func WithEntityLabel(id ID, label string, err error) error {
	if err == nil {
		return nil
	}
	var existing *EntityError
	if errors.As(err, &existing) {
		return err
	}
	return &EntityError{ID: id, Label: label, Err: err}
}

type Entity struct {
	ID          ID
	Kind        Kind
	Title       string
	Description string
	Result      string
	Priority    int64
	ParentID    ID
	DependsOn   []ID
	RelatedTo   []ID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	ReopenedAt  *time.Time
	DeletedAt   *time.Time
}

var validParent = map[Kind]Kind{
	KindEpic:    "",
	KindStory:   KindEpic,
	KindTask:    KindStory,
	KindSubtask: KindTask,
	KindBug:     KindTask,
}

func (k Kind) Valid() bool {
	_, ok := validParent[k]
	return ok
}

func (k Kind) Prefix() string {
	switch k {
	case KindEpic:
		return "EPI"
	case KindStory:
		return "STO"
	case KindTask:
		return "TSK"
	case KindSubtask:
		return "SUB"
	case KindBug:
		return "BUG"
	default:
		return ""
	}
}

func (k Kind) CanHaveDependencies() bool {
	return k == KindTask || k == KindSubtask || k == KindBug
}

func (k Kind) CanHaveRelations() bool {
	return k == KindTask || k == KindSubtask || k == KindBug
}

// entityIDEntropy keeps ULIDs strictly increasing when several entities are
// created within the same millisecond, so ID-ordered views (tree, trash,
// dependencies) follow creation order instead of random entropy. Without it,
// same-millisecond siblings order unpredictably, which makes UX replay
// sessions of one fixture produce different trees on every run.
var entityIDEntropy = &ulid.LockedMonotonicReader{
	MonotonicReader: ulid.Monotonic(rand.Reader, 0),
}

func NewID(kind Kind, now time.Time) (ID, error) {
	if !kind.Valid() {
		return "", fmt.Errorf("%s", l10n.Tr("domain.invalid_kind", kind))
	}
	value, err := ulid.New(ulid.Timestamp(now), entityIDEntropy)
	if err != nil {
		return "", fmt.Errorf("%s: %w", l10n.Tr("domain.generate_id"), err)
	}
	return ID(kind.Prefix() + "-" + value.String()), nil
}

func IDKind(id ID) (Kind, bool) {
	for kind := range validParent {
		if value, found := strings.CutPrefix(string(id), kind.Prefix()+"-"); found {
			if _, err := ulid.Parse(value); err == nil {
				return kind, true
			}
		}
	}
	return "", false
}

func parsePrefixedULID(value, prefix string) (string, error) {
	trimmed, ok := strings.CutPrefix(value, prefix)
	if !ok {
		return "", fmt.Errorf("missing prefix %s", prefix)
	}
	if _, err := ulid.Parse(trimmed); err != nil {
		return "", err
	}
	return trimmed, nil
}

func NewEntity(kind Kind, title string, parentID ID, now time.Time) (*Entity, error) {
	id, err := NewID(kind, now)
	if err != nil {
		return nil, err
	}
	now = now.UTC()
	entity := &Entity{
		ID:        id,
		Kind:      kind,
		Title:     strings.TrimSpace(title),
		Priority:  DefaultPriority,
		ParentID:  parentID,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := entity.Validate(); err != nil {
		return nil, err
	}
	return entity, nil
}

func (e *Entity) Validate() error {
	if e == nil {
		return l10n.Message("domain.nil_entity")
	}
	if !e.Kind.Valid() {
		return fmt.Errorf("%s", l10n.Tr("domain.invalid_kind", e.Kind))
	}
	prefix := e.Kind.Prefix() + "-"
	if !strings.HasPrefix(string(e.ID), prefix) {
		return fmt.Errorf("%s", l10n.Tr("domain.id_kind", e.ID, e.Kind))
	}
	if _, err := ulid.Parse(strings.TrimPrefix(string(e.ID), prefix)); err != nil {
		return fmt.Errorf("%s: %w", l10n.Tr("domain.invalid_id", e.ID), err)
	}
	if strings.TrimSpace(e.Title) == "" {
		return l10n.Message("domain.title_required")
	}
	if e.Priority < 0 {
		return l10n.Message("domain.priority_negative")
	}
	if e.Kind == KindEpic && e.ParentID != "" {
		return l10n.Message("domain.epic_parent")
	}
	if e.Kind != KindEpic && e.ParentID == "" {
		return fmt.Errorf("%s", l10n.Tr("domain.parent_required", e.Kind))
	}
	if len(e.DependsOn) > 0 && !e.Kind.CanHaveDependencies() {
		return fmt.Errorf("%s", l10n.Tr("domain.dependencies_forbidden", e.Kind))
	}
	if len(e.RelatedTo) > 0 && !e.Kind.CanHaveRelations() {
		return fmt.Errorf("%s", l10n.Tr("domain.relations_forbidden", e.Kind))
	}
	if slices.Contains(e.RelatedTo, e.ID) {
		return fmt.Errorf("%s", l10n.Tr("domain.related_self", e.ID))
	}
	return nil
}

func ValidateParent(child, parent *Entity) error {
	if child == nil {
		return fmt.Errorf("%w: %s", ErrInvalidParent, l10n.Tr("domain.child_nil"))
	}
	expected := validParent[child.Kind]
	if expected == "" {
		if parent != nil {
			return fmt.Errorf("%w: %s", ErrInvalidParent, l10n.Tr("domain.epic_parent"))
		}
		return nil
	}
	if parent == nil {
		return fmt.Errorf("%w: %s", ErrInvalidParent, l10n.Tr("domain.parent_kind_required", child.Kind, expected))
	}
	if parent.Kind != expected {
		return fmt.Errorf("%w: %s", ErrInvalidParent, l10n.Tr("domain.parent_kind_got", child.Kind, expected, parent.Kind))
	}
	if child.ID == parent.ID {
		return fmt.Errorf("%w: %s", ErrInvalidParent, l10n.Tr("domain.own_parent"))
	}
	return nil
}

func ValidateParentAvailability(entities map[ID]*Entity, parentID ID) error {
	if parentID == "" {
		return nil
	}
	if IsHidden(parentID, entities) {
		return fmt.Errorf("%w: %s", ErrInvalidParent, l10n.Tr("domain.parent_deleted", parentID))
	}
	if IsDone(entities, parentID) {
		return fmt.Errorf("%w: %s", ErrInvalidParent, l10n.Tr("domain.parent_complete", parentID))
	}
	return nil
}

func ValidateParentForCreation(entities map[ID]*Entity, parentID ID, child Kind) ([]ID, error) {
	if parentID == "" {
		return nil, nil
	}
	if IsHidden(parentID, entities) {
		return nil, fmt.Errorf("%w: %s", ErrInvalidParent, l10n.Tr("domain.parent_deleted", parentID))
	}
	if !IsDone(entities, parentID) {
		return nil, nil
	}
	if child != KindSubtask && child != KindBug {
		return nil, fmt.Errorf("%w: %s", ErrInvalidParent, l10n.Tr("domain.parent_complete", parentID))
	}
	return []ID{parentID}, nil
}

func (e *Entity) Rename(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return l10n.Message("domain.title_required")
	}
	e.Title = title
	return nil
}

func (e *Entity) Move(parentID ID) error {
	if e.Kind == KindEpic && parentID != "" {
		return l10n.Message("domain.epic_parent")
	}
	if e.Kind != KindEpic && parentID == "" {
		return fmt.Errorf("%s", l10n.Tr("domain.parent_required", e.Kind))
	}
	if parentID == e.ID {
		return l10n.Message("domain.own_parent")
	}
	e.ParentID = parentID
	return nil
}

func (e *Entity) Clone() *Entity {
	if e == nil {
		return nil
	}
	clone := *e
	clone.DependsOn = append([]ID(nil), e.DependsOn...)
	clone.RelatedTo = append([]ID(nil), e.RelatedTo...)
	if e.CompletedAt != nil {
		value := *e.CompletedAt
		clone.CompletedAt = &value
	}
	if e.ReopenedAt != nil {
		value := *e.ReopenedAt
		clone.ReopenedAt = &value
	}
	if e.DeletedAt != nil {
		value := *e.DeletedAt
		clone.DeletedAt = &value
	}
	return &clone
}
