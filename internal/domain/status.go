package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/l10n"
)

type State string

const (
	StateOpen    State = "open"
	StateReady   State = "ready"
	StateBlocked State = "blocked"
	StateDone    State = "done"
	StateDeleted State = "deleted"
)

var ErrNotManuallyCompletable error = l10n.Message("domain.not_manually_completable")
var ErrEntityBlocked error = l10n.Message("domain.entity_blocked")
var ErrResultRequired error = l10n.Message("domain.result_required")

func ValidateCompletionResult(entity *Entity) error {
	if entity != nil && (entity.Kind == KindSubtask || entity.Kind == KindBug) && strings.TrimSpace(entity.Result) == "" {
		return WithEntityLabel(entity.ID, entity.Title, ErrResultRequired)
	}
	return nil
}

func EntityState(entities map[ID]*Entity, id ID) State {
	entity := entities[id]
	if entity == nil {
		return StateDeleted
	}
	if IsHidden(id, entities) {
		return StateDeleted
	}
	if IsDone(entities, id) {
		return StateDone
	}
	if len(BlockedDependencies(entities, id)) > 0 {
		return StateBlocked
	}
	if len(ActiveChildren(entities, id)) > 0 {
		return StateOpen
	}
	return StateReady
}

func IsDone(entities map[ID]*Entity, id ID) bool {
	return isDone(entities, id, map[ID]bool{}, map[ID]bool{}, false)
}

func IsDoneForSynchronization(entities map[ID]*Entity, id ID) bool {
	return isDone(entities, id, map[ID]bool{}, map[ID]bool{}, true)
}

func isDone(entities map[ID]*Entity, id ID, visiting, memo map[ID]bool, synchronize bool) bool {
	if value, ok := memo[id]; ok {
		return value
	}
	entity := entities[id]
	if entity == nil {
		return false
	}
	if entity.DeletedAt != nil {
		return true
	}
	if visiting[id] {
		return false
	}
	visiting[id] = true
	children := ActiveChildren(entities, id)
	var done bool
	if len(children) == 0 {
		done = entity.Kind != KindEpic && entity.Kind != KindStory && entity.CompletedAt != nil
	} else {
		done = true
		for _, child := range children {
			if !isDone(entities, child.ID, visiting, memo, synchronize) {
				done = false
				break
			}
		}
		if done && !synchronize && entity.CompletedAt == nil && entity.ReopenedAt != nil {
			done = false
			for _, child := range children {
				if child.CompletedAt != nil && child.CompletedAt.After(*entity.ReopenedAt) {
					done = true
					break
				}
			}
		}
	}
	visiting[id] = false
	memo[id] = done
	return done
}

func ActiveChildren(entities map[ID]*Entity, id ID) []*Entity {
	var children []*Entity
	for _, candidate := range entities {
		if candidate.ParentID == id && candidate.DeletedAt == nil {
			children = append(children, candidate)
		}
	}
	return children
}

// manualCompletionRefusal explains why a container entity cannot be completed
// manually: it names the unfinished children, or reports the automatic
// completion rule when no child blocks completion.
func manualCompletionRefusal(entities map[ID]*Entity, entity *Entity) string {
	var unfinished []string
	for _, child := range ActiveChildren(entities, entity.ID) {
		if !IsDone(entities, child.ID) {
			unfinished = append(unfinished, fmt.Sprintf("%s %s", child.ID, l10n.Tr("kind."+string(child.Kind))))
		}
	}
	if len(unfinished) == 0 {
		return fmt.Sprintf(l10n.Tr("domain.auto_completable_kind"), l10n.Tr("kind."+string(entity.Kind)))
	}
	sort.Strings(unfinished)
	return fmt.Sprintf(l10n.Tr("domain.complete_children_first"), strings.Join(unfinished, ", "))
}

func BlockedDependencies(entities map[ID]*Entity, id ID) []ID {
	entity := entities[id]
	if entity == nil {
		return nil
	}
	var blocked []ID
	for _, dependencyID := range entity.DependsOn {
		dependency := entities[dependencyID]
		if dependency == nil {
			blocked = append(blocked, dependencyID)
			continue
		}
		if IsHidden(dependencyID, entities) {
			continue
		}
		if !IsDone(entities, dependencyID) {
			blocked = append(blocked, dependencyID)
		}
	}
	return blocked
}

func Complete(entities map[ID]*Entity, id ID, now time.Time) error {
	entity := entities[id]
	if entity == nil {
		return fmt.Errorf("%w: %s", ErrEntityNotFound, id)
	}
	if IsHidden(id, entities) {
		return fmt.Errorf("%w: %s", ErrNotManuallyCompletable, l10n.Tr("domain.parent_deleted", id))
	}
	if entity.Kind == KindEpic || entity.Kind == KindStory || len(ActiveChildren(entities, id)) > 0 {
		return fmt.Errorf("%w: %s", ErrNotManuallyCompletable, manualCompletionRefusal(entities, entity))
	}
	if blocked := BlockedDependencies(entities, id); len(blocked) > 0 {
		return fmt.Errorf("%w: %v", ErrEntityBlocked, blocked)
	}
	if err := ValidateCompletionResult(entity); err != nil {
		return err
	}
	if entity.CompletedAt != nil {
		return nil
	}
	now = now.UTC()
	entity.CompletedAt = &now
	entity.UpdatedAt = now
	return nil
}

func Reopen(entities map[ID]*Entity, id ID, now time.Time) ([]ID, error) {
	entity := entities[id]
	if entity == nil {
		return nil, fmt.Errorf("%w: %s", ErrEntityNotFound, id)
	}
	if entity.CompletedAt == nil && EntityState(entities, id) != StateDone {
		return nil, nil
	}
	now = now.UTC()
	visited := map[ID]bool{}
	affected := map[ID]bool{}
	var reopened []ID
	for current := entity; current != nil && !visited[current.ID]; current = entities[current.ParentID] {
		visited[current.ID] = true
		affected[current.ID] = current.CompletedAt != nil || IsDone(entities, current.ID)
		if current.ParentID == "" {
			break
		}
	}
	visited = map[ID]bool{}
	for current := entity; current != nil && !visited[current.ID]; current = entities[current.ParentID] {
		visited[current.ID] = true
		if affected[current.ID] {
			current.CompletedAt = nil
			reopenedAt := now
			current.ReopenedAt = &reopenedAt
			current.UpdatedAt = now
			reopened = append(reopened, current.ID)
		}
		if current.ParentID == "" {
			break
		}
	}
	return reopened, nil
}
