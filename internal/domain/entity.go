package domain

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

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

var ErrInvalidParent = errors.New("invalid parent")

type EntityError struct {
	ID  ID
	Err error
}

func (e *EntityError) Error() string {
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

type Entity struct {
	ID          ID
	Kind        Kind
	Title       string
	Description string
	Priority    int64
	ParentID    ID
	DependsOn   []ID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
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

func NewID(kind Kind, now time.Time) (ID, error) {
	if !kind.Valid() {
		return "", fmt.Errorf("invalid entity kind %q", kind)
	}
	value, err := ulid.New(ulid.Timestamp(now), rand.Reader)
	if err != nil {
		return "", fmt.Errorf("generate entity ID: %w", err)
	}
	return ID(kind.Prefix() + "-" + value.String()), nil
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
		return errors.New("entity is nil")
	}
	if !e.Kind.Valid() {
		return fmt.Errorf("invalid entity kind %q", e.Kind)
	}
	prefix := e.Kind.Prefix() + "-"
	if !strings.HasPrefix(string(e.ID), prefix) {
		return fmt.Errorf("entity ID %q does not match kind %q", e.ID, e.Kind)
	}
	if _, err := ulid.Parse(strings.TrimPrefix(string(e.ID), prefix)); err != nil {
		return fmt.Errorf("invalid entity ID %q: %w", e.ID, err)
	}
	if strings.TrimSpace(e.Title) == "" {
		return errors.New("entity title is required")
	}
	if e.Priority < 0 {
		return errors.New("priority must not be negative")
	}
	if e.Kind == KindEpic && e.ParentID != "" {
		return errors.New("epic must not have a parent")
	}
	if e.Kind != KindEpic && e.ParentID == "" {
		return fmt.Errorf("%s must have a parent", e.Kind)
	}
	if len(e.DependsOn) > 0 && !e.Kind.CanHaveDependencies() {
		return fmt.Errorf("%s cannot have dependencies", e.Kind)
	}
	return nil
}

func ValidateParent(child, parent *Entity) error {
	if child == nil {
		return fmt.Errorf("%w: child entity is nil", ErrInvalidParent)
	}
	expected := validParent[child.Kind]
	if expected == "" {
		if parent != nil {
			return fmt.Errorf("%w: epic must not have a parent", ErrInvalidParent)
		}
		return nil
	}
	if parent == nil {
		return fmt.Errorf("%w: %s requires parent %s", ErrInvalidParent, child.Kind, expected)
	}
	if parent.Kind != expected {
		return fmt.Errorf("%w: %s requires parent %s, got %s", ErrInvalidParent, child.Kind, expected, parent.Kind)
	}
	if child.ID == parent.ID {
		return fmt.Errorf("%w: entity cannot be its own parent", ErrInvalidParent)
	}
	return nil
}

func ValidateParentAvailability(entities map[ID]*Entity, parentID ID) error {
	if parentID == "" {
		return nil
	}
	if IsHidden(parentID, entities) {
		return fmt.Errorf("%w: %s is deleted", ErrInvalidParent, parentID)
	}
	if IsDone(entities, parentID) {
		return fmt.Errorf("%w: %s is complete", ErrInvalidParent, parentID)
	}
	return nil
}

func (e *Entity) Rename(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("entity title is required")
	}
	e.Title = title
	return nil
}

func (e *Entity) Move(parentID ID) error {
	if e.Kind == KindEpic && parentID != "" {
		return errors.New("epic must not have a parent")
	}
	if e.Kind != KindEpic && parentID == "" {
		return fmt.Errorf("%s must have a parent", e.Kind)
	}
	if parentID == e.ID {
		return errors.New("entity cannot be its own parent")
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
	if e.CompletedAt != nil {
		value := *e.CompletedAt
		clone.CompletedAt = &value
	}
	if e.DeletedAt != nil {
		value := *e.DeletedAt
		clone.DeletedAt = &value
	}
	return &clone
}
