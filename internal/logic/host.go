package logic

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

// HostEntity is the read-only entity view exposed to logic source through
// the host primitives. Fields mirror the domain entity; the host takes a
// snapshot at registration time, so logic rules observe a stable view of
// one evaluation.
type HostEntity struct {
	ID        string
	Kind      string
	ParentID  string
	DependsOn []string
	RelatedTo []string
	Children  []string
	Deleted   bool
	Completed bool
	// Result is the completion report; only subtasks and bugs require it.
	Result string
	// CompletedAt and ReopenedAt are RFC3339 UTC timestamps or empty.
	CompletedAt string
	ReopenedAt  string
}

// hostSnapshot carries the caller's view together with the computed graph
// values (hidden, done, blocked dependency count, active child count,
// reverse dependency references) that the readiness and dependency
// primitives and the built-in Go compositions read.
type hostSnapshot struct {
	entities          map[string]HostEntity
	hidden            map[string]bool
	done              map[string]bool
	blocked           map[string]int
	active            map[string]int
	blocks            map[string][]string
	related           map[string][]string
	cycleCounts       map[string]int
	dupRelationCounts map[string]int
}

// EntityView is the registered entity snapshot together with the engine it
// serves. It evaluates rule hooks such as readinessRule, falling back to the
// built-in Go composition when no layer defines the hook.
type EntityView struct {
	engine   *Engine
	snapshot *hostSnapshot
}

// RegisterEntityPrimitives registers the domain host primitives on the
// engine and returns the view handle. The primitives read a snapshot of the
// given entities, so logic rules always evaluate a consistent view:
//
//	entityExists(id)             -> bool
//	entityKind(id)               -> string ("" for an unknown entity)
//	entityParent(id)             -> string
//	entityDeleted(id)            -> bool
//	entityCompleted(id)          -> bool (marker)
//	entityDependsOn(id)          -> list of strings
//	entityChildren(id)           -> list of strings
//	entityHidden(id)             -> bool (deleted or under a deleted ancestor)
//	entityDone(id)               -> bool (computed done, mirroring domain.IsDone)
//	entityBlockedCount(id)       -> int (unfinished visible dependencies)
//	entityActiveChildCount(id)   -> int (non-deleted children)
//	entityBlocks(id)             -> list of strings (sorted reverse references)
//	entityDependsPath(from, to)  -> bool (dependency reachability, cycle-safe)
//	kindCanHaveDependencies(kind) -> bool (mirrors domain.Kind.CanHaveDependencies)
//	entityRelatedTo(id)          -> list of strings (stored relation targets)
//	entityRelated(id)            -> list of strings (direct+reverse, sorted)
//	entityRelationPresent(id, relatedID) -> bool (relation stored either way)
//	kindCanHaveRelations(kind)   -> bool (mirrors domain.Kind.CanHaveRelations)
//	entityResultEmpty(id)        -> bool (completion report is blank)
//	entityReopenChain(id)        -> list of strings (affected ancestors in chain order)
//	parentKindFor(kind)          -> string (required parent kind, "" for epic or unknown)
//	titleBlank(title)            -> bool (title is empty or whitespace)
//
// Primitive names are camelCase: hyphens tokenize as the minus operator in
// the lisp dialect.
func RegisterEntityPrimitives(engine *Engine, entities map[string]HostEntity) *EntityView {
	view := &EntityView{engine: engine, snapshot: newHostSnapshot(entities)}
	snapshot := view.snapshot
	engine.Register("entityExists", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityExists", args)
		if err != nil {
			return Value{}, err
		}
		_, exists := snapshot.entities[id]
		return Bool(exists), nil
	})
	engine.Register("entityKind", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityKind", args)
		if err != nil {
			return Value{}, err
		}
		return Str(snapshot.entities[id].Kind), nil
	})
	engine.Register("entityParent", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityParent", args)
		if err != nil {
			return Value{}, err
		}
		return Str(snapshot.entities[id].ParentID), nil
	})
	engine.Register("entityDeleted", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityDeleted", args)
		if err != nil {
			return Value{}, err
		}
		return Bool(snapshot.entities[id].Deleted), nil
	})
	engine.Register("entityCompleted", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityCompleted", args)
		if err != nil {
			return Value{}, err
		}
		return Bool(snapshot.entities[id].Completed), nil
	})
	engine.Register("entityDependsOn", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityDependsOn", args)
		if err != nil {
			return Value{}, err
		}
		return Strings(snapshot.entities[id].DependsOn...), nil
	})
	engine.Register("entityChildren", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityChildren", args)
		if err != nil {
			return Value{}, err
		}
		return Strings(snapshot.entities[id].Children...), nil
	})
	engine.Register("entityHidden", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityHidden", args)
		if err != nil {
			return Value{}, err
		}
		return Bool(snapshot.hidden[id]), nil
	})
	engine.Register("entityDone", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityDone", args)
		if err != nil {
			return Value{}, err
		}
		return Bool(snapshot.done[id]), nil
	})
	engine.Register("entityBlockedCount", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityBlockedCount", args)
		if err != nil {
			return Value{}, err
		}
		return Int(int64(snapshot.blocked[id])), nil
	})
	engine.Register("entityActiveChildCount", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityActiveChildCount", args)
		if err != nil {
			return Value{}, err
		}
		return Int(int64(snapshot.active[id])), nil
	})
	engine.Register("entityBlocks", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityBlocks", args)
		if err != nil {
			return Value{}, err
		}
		return Strings(snapshot.blocks[id]...), nil
	})
	engine.Register("entityDependsPath", func(args []Value) (Value, error) {
		if len(args) != 2 {
			return Value{}, fmt.Errorf("entityDependsPath: expected 2 arguments, got %d", len(args))
		}
		from, ok := args[0].String()
		if !ok {
			return Value{}, fmt.Errorf("entityDependsPath: argument must be a string")
		}
		to, ok := args[1].String()
		if !ok {
			return Value{}, fmt.Errorf("entityDependsPath: argument must be a string")
		}
		return Bool(dependsPath(snapshot.entities, from, to, map[string]bool{})), nil
	})
	engine.Register("kindCanHaveDependencies", func(args []Value) (Value, error) {
		kind, err := hostStringArg("kindCanHaveDependencies", args)
		if err != nil {
			return Value{}, err
		}
		return Bool(domain.Kind(kind).CanHaveDependencies()), nil
	})
	engine.Register("entityRelatedTo", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityRelatedTo", args)
		if err != nil {
			return Value{}, err
		}
		return Strings(snapshot.entities[id].RelatedTo...), nil
	})
	engine.Register("entityRelated", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityRelated", args)
		if err != nil {
			return Value{}, err
		}
		return Strings(snapshot.related[id]...), nil
	})
	engine.Register("entityRelationPresent", func(args []Value) (Value, error) {
		if len(args) != 2 {
			return Value{}, fmt.Errorf("entityRelationPresent: expected 2 arguments, got %d", len(args))
		}
		id, ok := args[0].String()
		if !ok {
			return Value{}, fmt.Errorf("entityRelationPresent: argument must be a string")
		}
		relatedID, ok := args[1].String()
		if !ok {
			return Value{}, fmt.Errorf("entityRelationPresent: argument must be a string")
		}
		return Bool(relationPresent(snapshot.entities, id, relatedID)), nil
	})
	engine.Register("kindCanHaveRelations", func(args []Value) (Value, error) {
		kind, err := hostStringArg("kindCanHaveRelations", args)
		if err != nil {
			return Value{}, err
		}
		return Bool(domain.Kind(kind).CanHaveRelations()), nil
	})
	engine.Register("entityResultEmpty", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityResultEmpty", args)
		if err != nil {
			return Value{}, err
		}
		return Bool(strings.TrimSpace(snapshot.entities[id].Result) == ""), nil
	})
	engine.Register("entityReopenChain", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityReopenChain", args)
		if err != nil {
			return Value{}, err
		}
		return Strings(snapshot.reopenChain(id)...), nil
	})
	engine.Register("parentKindFor", func(args []Value) (Value, error) {
		kind, err := hostStringArg("parentKindFor", args)
		if err != nil {
			return Value{}, err
		}
		return Str(parentKindFor(kind)), nil
	})
	engine.Register("titleBlank", func(args []Value) (Value, error) {
		title, err := hostStringArg("titleBlank", args)
		if err != nil {
			return Value{}, err
		}
		return Bool(strings.TrimSpace(title) == ""), nil
	})
	engine.Register("entityDependencyCycleCount", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityDependencyCycleCount", args)
		if err != nil {
			return Value{}, err
		}
		return Int(int64(snapshot.cycleCounts[id])), nil
	})
	engine.Register("entityDuplicateRelationCount", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityDuplicateRelationCount", args)
		if err != nil {
			return Value{}, err
		}
		return Int(int64(snapshot.dupRelationCounts[id])), nil
	})
	return view
}

// Readiness evaluates the readiness policy for the entity: the lisp hook
// readinessRule(id) when a layer defines it, otherwise the same composition
// in Go over the snapshot. The result is one of "open", "ready", "blocked",
// "done", "deleted".
func (v *EntityView) Readiness(id string) (string, error) {
	if v.engine != nil && v.engine.HasFunction("readinessRule") {
		value, err := v.engine.Call("readinessRule", Str(id))
		if err != nil {
			return "", err
		}
		state, ok := value.String()
		if !ok {
			return "", fmt.Errorf("readinessRule %q: expected a string state, got %s", id, value.StringForm())
		}
		switch state {
		case "open", "ready", "blocked", "done", "deleted":
			return state, nil
		}
		return "", fmt.Errorf("readinessRule %q: unknown state %q", id, state)
	}
	return v.goReadiness(id), nil
}

// goReadiness is the built-in composition, mirroring domain.EntityState.
func (v *EntityView) goReadiness(id string) string {
	if _, exists := v.snapshot.entities[id]; !exists {
		return "deleted"
	}
	if v.snapshot.hidden[id] {
		return "deleted"
	}
	if v.snapshot.done[id] {
		return "done"
	}
	if v.snapshot.blocked[id] > 0 {
		return "blocked"
	}
	if v.snapshot.active[id] > 0 {
		return "open"
	}
	return "ready"
}

// DependencyClass evaluates the dependency policy for a candidate
// dependency of the entity: the lisp hook dependencyClassRule(id,
// dependencyID) when a layer defines it, otherwise the same classification
// in Go over the snapshot. The result is one of "self" (dependency on
// itself), "missing" (unknown target), "invalid_type" (epic or story on
// either side), "cycle" (the target already reaches the entity through
// dependencies), "hidden" (deleted target: allowed, skipped for blocking),
// "ok".
func (v *EntityView) DependencyClass(id, dependencyID string) (string, error) {
	if v.engine != nil && v.engine.HasFunction("dependencyClassRule") {
		value, err := v.engine.Call("dependencyClassRule", Str(id), Str(dependencyID))
		if err != nil {
			return "", err
		}
		class, ok := value.String()
		if !ok {
			return "", fmt.Errorf("dependencyClassRule %q %q: expected a string class, got %s", id, dependencyID, value.StringForm())
		}
		switch class {
		case "self", "missing", "invalid_type", "cycle", "hidden", "ok":
			return class, nil
		}
		return "", fmt.Errorf("dependencyClassRule %q %q: unknown class %q", id, dependencyID, class)
	}
	return v.goDependencyClass(id, dependencyID), nil
}

// goDependencyClass is the built-in classification, mirroring the
// validation order of domain.SetDependencies: the source kind is checked
// first, then the candidate (self, missing, kind), then cycles; the hidden
// verdict classifies deleted targets that the domain permits and skips for
// blocking.
func (v *EntityView) goDependencyClass(id, dependencyID string) string {
	entity, exists := v.snapshot.entities[id]
	if !exists || !domain.Kind(entity.Kind).CanHaveDependencies() {
		return "invalid_type"
	}
	if id == dependencyID {
		return "self"
	}
	dependency, exists := v.snapshot.entities[dependencyID]
	if !exists {
		return "missing"
	}
	if !domain.Kind(dependency.Kind).CanHaveDependencies() {
		return "invalid_type"
	}
	if dependsPath(v.snapshot.entities, dependencyID, id, map[string]bool{}) {
		return "cycle"
	}
	if v.snapshot.hidden[dependencyID] {
		return "hidden"
	}
	return "ok"
}

// RelationClass evaluates the relation policy for a candidate related
// entity: the lisp hook relationClassRule(id, relatedID) when a layer
// defines it, otherwise the same classification in Go over the snapshot.
// The result is one of "missing" (unknown endpoint), "self" (relation to
// itself), "invalid_type" (epic or story on either side), "deleted" (a
// deleted endpoint; the domain checks the deletion marker, not the hidden
// state), "already_linked", "ok".
func (v *EntityView) RelationClass(id, relatedID string) (string, error) {
	if v.engine != nil && v.engine.HasFunction("relationClassRule") {
		value, err := v.engine.Call("relationClassRule", Str(id), Str(relatedID))
		if err != nil {
			return "", err
		}
		class, ok := value.String()
		if !ok {
			return "", fmt.Errorf("relationClassRule %q %q: expected a string class, got %s", id, relatedID, value.StringForm())
		}
		switch class {
		case "missing", "self", "invalid_type", "deleted", "already_linked", "ok":
			return class, nil
		}
		return "", fmt.Errorf("relationClassRule %q %q: unknown class %q", id, relatedID, class)
	}
	return v.goRelationClass(id, relatedID), nil
}

// goRelationClass is the built-in classification, mirroring the validation
// order of domain.LinkRelated (existence, self, kinds, deletion markers,
// existing link).
func (v *EntityView) goRelationClass(id, relatedID string) string {
	entity, exists := v.snapshot.entities[id]
	if !exists {
		return "missing"
	}
	related, exists := v.snapshot.entities[relatedID]
	if !exists {
		return "missing"
	}
	if id == relatedID {
		return "self"
	}
	if !domain.Kind(entity.Kind).CanHaveRelations() || !domain.Kind(related.Kind).CanHaveRelations() {
		return "invalid_type"
	}
	if entity.Deleted || related.Deleted {
		return "deleted"
	}
	if relationPresent(v.snapshot.entities, id, relatedID) {
		return "already_linked"
	}
	return "ok"
}

// CompletionClass evaluates the manual-completion policy for the entity:
// the lisp hook completionClassRule(id) when a layer defines it, otherwise
// the same classification in Go over the snapshot. The result is one of
// "missing" (unknown entity), "hidden" (deleted or under a deleted
// ancestor), "container" (epic, story, or an entity with active children —
// containers complete automatically), "blocked" (unfinished visible
// dependencies), "result_required" (subtask or bug without a completion
// report), "already_done" (the completed marker is set), "ok".
func (v *EntityView) CompletionClass(id string) (string, error) {
	if v.engine != nil && v.engine.HasFunction("completionClassRule") {
		value, err := v.engine.Call("completionClassRule", Str(id))
		if err != nil {
			return "", err
		}
		class, ok := value.String()
		if !ok {
			return "", fmt.Errorf("completionClassRule %q: expected a string class, got %s", id, value.StringForm())
		}
		switch class {
		case "missing", "hidden", "container", "blocked", "result_required", "already_done", "ok":
			return class, nil
		}
		return "", fmt.Errorf("completionClassRule %q: unknown class %q", id, class)
	}
	return v.goCompletionClass(id), nil
}

// goCompletionClass is the built-in classification, mirroring the
// validation order of domain.Complete.
func (v *EntityView) goCompletionClass(id string) string {
	entity, exists := v.snapshot.entities[id]
	if !exists {
		return "missing"
	}
	if v.snapshot.hidden[id] {
		return "hidden"
	}
	if entity.Kind == "epic" || entity.Kind == "story" || v.snapshot.active[id] > 0 {
		return "container"
	}
	if v.snapshot.blocked[id] > 0 {
		return "blocked"
	}
	if (entity.Kind == "subtask" || entity.Kind == "bug") && strings.TrimSpace(entity.Result) == "" {
		return "result_required"
	}
	if entity.Completed {
		return "already_done"
	}
	return "ok"
}

// ReopenChain evaluates the reopen policy for the entity: the lisp hook
// reopenRule(id) when a layer defines it, otherwise the built-in Go rule.
// It returns the entities the host must reopen (clear the completed marker,
// set reopened_at) in chain order from the entity up; an empty list means
// the reopen is a no-op. The host applies the timestamp mutations.
func (v *EntityView) ReopenChain(id string) ([]string, error) {
	if v.engine != nil && v.engine.HasFunction("reopenRule") {
		value, err := v.engine.Call("reopenRule", Str(id))
		if err != nil {
			return nil, err
		}
		chain, ok := value.Strings()
		if !ok {
			return nil, fmt.Errorf("reopenRule %q: expected a list of strings, got %s", id, value.StringForm())
		}
		for _, target := range chain {
			if _, exists := v.snapshot.entities[target]; !exists {
				return nil, fmt.Errorf("reopenRule %q: unknown entity %q in the reopen chain", id, target)
			}
		}
		if len(chain) == 0 {
			return nil, nil
		}
		return chain, nil
	}
	return v.goReopenChain(id), nil
}

// goReopenChain is the built-in rule, mirroring the no-op condition and the
// affected-chain of domain.Reopen: the entity itself must carry the
// completed marker, or be computed done while remaining visible (hidden
// entities read as deleted, not done); the chain holds every affected
// entity on the parent path to the root.
func (v *EntityView) goReopenChain(id string) []string {
	entity, exists := v.snapshot.entities[id]
	if !exists {
		return nil
	}
	visibleDone := v.snapshot.done[id] && !v.snapshot.hidden[id]
	if !entity.Completed && !visibleDone {
		return nil
	}
	return v.snapshot.reopenChain(id)
}

// ParentClass evaluates the hierarchy pairing policy: the lisp hook
// parentClassRule(childID, parentID) when a layer defines it, otherwise
// the built-in Go rule. The result is one of "missing" (unknown child or
// parent), "ok", "epic_parent" (an epic with a parent), "parent_required"
// (a non-epic without a parent), "wrong_kind", "own_parent" — mirroring
// domain.ValidateParent.
func (v *EntityView) ParentClass(childID, parentID string) (string, error) {
	if v.engine != nil && v.engine.HasFunction("parentClassRule") {
		value, err := v.engine.Call("parentClassRule", Str(childID), Str(parentID))
		if err != nil {
			return "", err
		}
		class, ok := value.String()
		if !ok {
			return "", fmt.Errorf("parentClassRule %q %q: expected a string class, got %s", childID, parentID, value.StringForm())
		}
		switch class {
		case "missing", "ok", "epic_parent", "parent_required", "wrong_kind", "own_parent":
			return class, nil
		}
		return "", fmt.Errorf("parentClassRule %q %q: unknown class %q", childID, parentID, class)
	}
	return v.goParentClass(childID, parentID), nil
}

func (v *EntityView) goParentClass(childID, parentID string) string {
	child, exists := v.snapshot.entities[childID]
	if !exists {
		return "missing"
	}
	if parentID == "" {
		if child.Kind == "epic" {
			return "ok"
		}
		return "parent_required"
	}
	parent, exists := v.snapshot.entities[parentID]
	if !exists {
		return "missing"
	}
	if child.Kind == "epic" {
		return "epic_parent"
	}
	if parent.Kind != parentKindFor(child.Kind) {
		return "wrong_kind"
	}
	if childID == parentID {
		return "own_parent"
	}
	return "ok"
}

// ParentAvailability evaluates the move-target policy: the lisp hook
// parentAvailabilityRule(parentID) when a layer defines it, otherwise the
// built-in Go rule, mirroring domain.ValidateParentAvailability. The
// result is "ok", "deleted_parent", or "done_parent". An empty parentID
// and unknown parents are available (the domain resolves them elsewhere).
func (v *EntityView) ParentAvailability(parentID string) (string, error) {
	if v.engine != nil && v.engine.HasFunction("parentAvailabilityRule") {
		value, err := v.engine.Call("parentAvailabilityRule", Str(parentID))
		if err != nil {
			return "", err
		}
		class, ok := value.String()
		if !ok {
			return "", fmt.Errorf("parentAvailabilityRule %q: expected a string class, got %s", parentID, value.StringForm())
		}
		switch class {
		case "ok", "deleted_parent", "done_parent":
			return class, nil
		}
		return "", fmt.Errorf("parentAvailabilityRule %q: unknown class %q", parentID, class)
	}
	return v.goParentAvailability(parentID), nil
}

func (v *EntityView) goParentAvailability(parentID string) string {
	if parentID != "" && v.snapshot.hidden[parentID] {
		return "deleted_parent"
	}
	if parentID != "" && v.snapshot.done[parentID] {
		return "done_parent"
	}
	return "ok"
}

// ParentForCreation evaluates the creation-target policy: the lisp hook
// parentForCreationRule(parentID, childKind) when a layer defines it,
// otherwise the built-in Go rule, mirroring domain.ValidateParentForCreation.
// The result is "ok" (create directly), "reopen" (creating a subtask or
// bug under a completed parent auto-reopens it), "deleted_parent", or
// "done_parent".
func (v *EntityView) ParentForCreation(parentID, childKind string) (string, error) {
	if v.engine != nil && v.engine.HasFunction("parentForCreationRule") {
		value, err := v.engine.Call("parentForCreationRule", Str(parentID), Str(childKind))
		if err != nil {
			return "", err
		}
		class, ok := value.String()
		if !ok {
			return "", fmt.Errorf("parentForCreationRule %q %q: expected a string class, got %s", parentID, childKind, value.StringForm())
		}
		switch class {
		case "ok", "reopen", "deleted_parent", "done_parent":
			return class, nil
		}
		return "", fmt.Errorf("parentForCreationRule %q %q: unknown class %q", parentID, childKind, class)
	}
	return v.goParentForCreation(parentID, childKind), nil
}

func (v *EntityView) goParentForCreation(parentID, childKind string) string {
	if parentID != "" && v.snapshot.hidden[parentID] {
		return "deleted_parent"
	}
	if parentID == "" || !v.snapshot.done[parentID] {
		return "ok"
	}
	if childKind == "subtask" || childKind == "bug" {
		return "reopen"
	}
	return "done_parent"
}

// MoveClass evaluates the move policy of an entity to a new parent: the
// lisp hook moveClassRule(id, parentID) when a layer defines it, otherwise
// the built-in Go rule, mirroring domain.Entity.Move (which checks the
// shape, not the target's existence or kind). The result is "missing",
// "ok", "epic_parent", "parent_required", or "own_parent".
func (v *EntityView) MoveClass(id, parentID string) (string, error) {
	if v.engine != nil && v.engine.HasFunction("moveClassRule") {
		value, err := v.engine.Call("moveClassRule", Str(id), Str(parentID))
		if err != nil {
			return "", err
		}
		class, ok := value.String()
		if !ok {
			return "", fmt.Errorf("moveClassRule %q %q: expected a string class, got %s", id, parentID, value.StringForm())
		}
		switch class {
		case "missing", "ok", "epic_parent", "parent_required", "own_parent":
			return class, nil
		}
		return "", fmt.Errorf("moveClassRule %q %q: unknown class %q", id, parentID, class)
	}
	return v.goMoveClass(id, parentID), nil
}

func (v *EntityView) goMoveClass(id, parentID string) string {
	entity, exists := v.snapshot.entities[id]
	if !exists {
		return "missing"
	}
	if entity.Kind == "epic" {
		if parentID == "" {
			return "ok"
		}
		return "epic_parent"
	}
	if parentID == "" {
		return "parent_required"
	}
	if id == parentID {
		return "own_parent"
	}
	return "ok"
}

// RenameClass evaluates the rename policy: the lisp hook renameRule(title)
// when a layer defines it, otherwise the built-in Go rule, mirroring
// domain.Entity.Rename. The result is "ok" or "title_required".
func (v *EntityView) RenameClass(title string) (string, error) {
	if v.engine != nil && v.engine.HasFunction("renameRule") {
		value, err := v.engine.Call("renameRule", Str(title))
		if err != nil {
			return "", err
		}
		class, ok := value.String()
		if !ok {
			return "", fmt.Errorf("renameRule %q: expected a string class, got %s", title, value.StringForm())
		}
		switch class {
		case "ok", "title_required":
			return class, nil
		}
		return "", fmt.Errorf("renameRule %q: unknown class %q", title, class)
	}
	if strings.TrimSpace(title) == "" {
		return "title_required", nil
	}
	return "ok", nil
}

// IssueCodes evaluates the per-entity cross-validation policy: the lisp
// hook entityIssueCodesRule(id) when a layer defines it, otherwise the
// built-in Go rule. It returns the storage.ValidateEntities issue codes
// for the entity in the validator's per-entity order: "missing_parent",
// "invalid_parent", then the dependency codes in their stored order, then
// the relation codes, then "duplicate_relation" for every pair the entity
// stores more than once, then "dependency_cycle" for every distinct cycle
// starting at the entity. The graph walks behind the cycle and duplicate
// counts are host snapshot primitives mirroring storage.dependencyCycles
// and storage.duplicateRelations.
func (v *EntityView) IssueCodes(id string) ([]string, error) {
	if v.engine != nil && v.engine.HasFunction("entityIssueCodesRule") {
		value, err := v.engine.Call("entityIssueCodesRule", Str(id))
		if err != nil {
			return nil, err
		}
		codes, ok := value.Strings()
		if !ok {
			return nil, fmt.Errorf("entityIssueCodesRule %q: expected a list of strings, got %s", id, value.StringForm())
		}
		for _, code := range codes {
			switch code {
			case "missing_parent", "invalid_parent", "missing_dependency", "invalid_dependency",
				"missing_relation", "invalid_relation", "duplicate_relation", "dependency_cycle":
			default:
				return nil, fmt.Errorf("entityIssueCodesRule %q: unknown issue code %q", id, code)
			}
		}
		if len(codes) == 0 {
			return nil, nil
		}
		return codes, nil
	}
	return v.goIssueCodes(id), nil
}

func (v *EntityView) goIssueCodes(id string) []string {
	entity, exists := v.snapshot.entities[id]
	if !exists {
		return nil
	}
	var codes []string
	if entity.ParentID != "" {
		if _, exists := v.snapshot.entities[entity.ParentID]; !exists {
			codes = append(codes, "missing_parent")
		} else if v.goParentClass(id, entity.ParentID) != "ok" {
			codes = append(codes, "invalid_parent")
		}
	}
	childKind := domain.Kind(entity.Kind)
	for _, dependencyID := range entity.DependsOn {
		dependency, exists := v.snapshot.entities[dependencyID]
		if !exists {
			codes = append(codes, "missing_dependency")
			continue
		}
		if !childKind.CanHaveDependencies() || !domain.Kind(dependency.Kind).CanHaveDependencies() {
			codes = append(codes, "invalid_dependency")
		}
	}
	for _, relatedID := range entity.RelatedTo {
		related, exists := v.snapshot.entities[relatedID]
		if !exists {
			codes = append(codes, "missing_relation")
			continue
		}
		if !childKind.CanHaveRelations() || !domain.Kind(related.Kind).CanHaveRelations() {
			codes = append(codes, "invalid_relation")
		}
	}
	for i := 0; i < v.snapshot.dupRelationCounts[id]; i++ {
		codes = append(codes, "duplicate_relation")
	}
	for i := 0; i < v.snapshot.cycleCounts[id]; i++ {
		codes = append(codes, "dependency_cycle")
	}
	return codes
}

// newHostSnapshot copies the caller's view and computes the derived graph
// values once, mirroring the domain algorithms: hidden (deleted or under a
// deleted ancestor, cycle-safe), done (computed completion with memoization
// and the reopened marker rule), blocked dependency count, and active child
// count.
func newHostSnapshot(entities map[string]HostEntity) *hostSnapshot {
	copied := make(map[string]HostEntity, len(entities))
	for id, entity := range entities {
		copied[id] = HostEntity{
			ID:          entity.ID,
			Kind:        entity.Kind,
			ParentID:    entity.ParentID,
			DependsOn:   append([]string(nil), entity.DependsOn...),
			RelatedTo:   append([]string(nil), entity.RelatedTo...),
			Children:    append([]string(nil), entity.Children...),
			Deleted:     entity.Deleted,
			Completed:   entity.Completed,
			Result:      entity.Result,
			CompletedAt: entity.CompletedAt,
			ReopenedAt:  entity.ReopenedAt,
		}
	}
	snapshot := &hostSnapshot{
		entities:          copied,
		hidden:            make(map[string]bool, len(copied)),
		done:              make(map[string]bool, len(copied)),
		blocked:           make(map[string]int, len(copied)),
		active:            make(map[string]int, len(copied)),
		blocks:            computeBlocks(copied),
		related:           computeRelated(copied),
		cycleCounts:       computeCycleCounts(copied),
		dupRelationCounts: computeDuplicateRelationCounts(copied),
	}
	for id := range copied {
		snapshot.hidden[id] = computeHidden(copied, id)
	}
	memo := make(map[string]bool, len(copied))
	visiting := make(map[string]bool, len(copied))
	for id := range copied {
		snapshot.done[id] = snapshot.computeDone(id, visiting, memo)
	}
	for id := range copied {
		snapshot.blocked[id] = snapshot.countBlocked(id)
		snapshot.active[id] = countActiveChildren(copied, id)
	}
	return snapshot
}

// computeHidden mirrors domain.IsHidden: an entity is hidden when it or any
// ancestor is deleted; parent cycles hide the entity.
func computeHidden(entities map[string]HostEntity, id string) bool {
	visited := map[string]bool{}
	current, exists := entities[id]
	for exists {
		if visited[current.ID] {
			return true
		}
		visited[current.ID] = true
		if current.Deleted {
			return true
		}
		if current.ParentID == "" {
			return false
		}
		current, exists = entities[current.ParentID]
	}
	return false
}

// computeDone mirrors domain.isDone (non-synchronization variant) over the
// snapshot: deleted entities are done; leaf non-container entities are done
// by the completed marker; containers are done when all active children are
// done, with the reopened marker rule re-opening a container whose children
// all completed before the reopen.
func (s *hostSnapshot) computeDone(id string, visiting, memo map[string]bool) bool {
	if value, ok := memo[id]; ok {
		return value
	}
	entity, exists := s.entities[id]
	if !exists {
		return false
	}
	if entity.Deleted {
		return true
	}
	if visiting[id] {
		return false
	}
	visiting[id] = true
	children := activeChildren(s.entities, id)
	done := false
	if len(children) == 0 {
		done = entity.Kind != "epic" && entity.Kind != "story" && entity.CompletedAt != ""
	} else {
		done = true
		for _, child := range children {
			if !s.computeDone(child, visiting, memo) {
				done = false
				break
			}
		}
		if done && !entity.Completed && entity.ReopenedAt != "" {
			done = false
			for _, child := range children {
				childEntity := s.entities[child]
				if childEntity.CompletedAt != "" && childEntity.CompletedAt > entity.ReopenedAt {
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

// countBlocked mirrors domain.BlockedDependencies: missing dependencies
// block; hidden dependencies are skipped; unfinished visible dependencies
// block.
func (s *hostSnapshot) countBlocked(id string) int {
	entity, exists := s.entities[id]
	if !exists {
		return 0
	}
	count := 0
	for _, dependencyID := range entity.DependsOn {
		if _, found := s.entities[dependencyID]; !found {
			count++
			continue
		}
		if s.hidden[dependencyID] {
			continue
		}
		if !s.done[dependencyID] {
			count++
		}
	}
	return count
}

func activeChildren(entities map[string]HostEntity, id string) []string {
	entity := entities[id]
	var children []string
	for _, childID := range entity.Children {
		if child, exists := entities[childID]; exists && !child.Deleted {
			children = append(children, childID)
		}
	}
	return children
}

func countActiveChildren(entities map[string]HostEntity, id string) int {
	return len(activeChildren(entities, id))
}

// computeBlocks mirrors domain.Blocks: the sorted IDs of every entity that
// lists id in its DependsOn.
func computeBlocks(entities map[string]HostEntity) map[string][]string {
	blockedBy := make(map[string][]string, len(entities))
	for id, entity := range entities {
		for _, dependencyID := range entity.DependsOn {
			blockedBy[dependencyID] = append(blockedBy[dependencyID], id)
		}
	}
	blocks := make(map[string][]string, len(entities))
	for id := range entities {
		references := append([]string(nil), blockedBy[id]...)
		sort.Strings(references)
		blocks[id] = references
	}
	return blocks
}

// dependsPath mirrors domain.dependencyPath: true when target is reachable
// from id through DependsOn edges; the visited set guards against cycles.
func dependsPath(entities map[string]HostEntity, from, target string, visited map[string]bool) bool {
	if from == target {
		return true
	}
	if visited[from] {
		return false
	}
	visited[from] = true
	entity, exists := entities[from]
	if !exists {
		return false
	}
	for _, dependencyID := range entity.DependsOn {
		if dependsPath(entities, dependencyID, target, visited) {
			return true
		}
	}
	return false
}

// computeRelated mirrors domain.Related: for every entity, its stored
// RelatedTo targets plus the reverse references from relation-capable
// holders, deduplicated and sorted.
func computeRelated(entities map[string]HostEntity) map[string][]string {
	reverse := make(map[string][]string, len(entities))
	for id, entity := range entities {
		if !domain.Kind(entity.Kind).CanHaveRelations() {
			continue
		}
		for _, relatedID := range entity.RelatedTo {
			reverse[relatedID] = append(reverse[relatedID], id)
		}
	}
	related := make(map[string][]string, len(entities))
	for id, entity := range entities {
		set := make(map[string]bool, len(entity.RelatedTo)+len(reverse[id]))
		for _, relatedID := range entity.RelatedTo {
			set[relatedID] = true
		}
		for _, holderID := range reverse[id] {
			set[holderID] = true
		}
		combined := make([]string, 0, len(set))
		for relatedID := range set {
			combined = append(combined, relatedID)
		}
		sort.Strings(combined)
		related[id] = combined
	}
	return related
}

// relationPresent mirrors the idempotency check of domain.LinkRelated: the
// relation is stored on either endpoint.
func relationPresent(entities map[string]HostEntity, id, relatedID string) bool {
	entity, exists := entities[id]
	if !exists {
		return false
	}
	related, exists := entities[relatedID]
	if !exists {
		return false
	}
	return slicesContains(entity.RelatedTo, relatedID) || slicesContains(related.RelatedTo, id)
}

func slicesContains(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}

// reopenChain mirrors the affected-chain computation of domain.Reopen: the
// affected entities (completed marker or computed done) on the parent path
// from id to the root, in chain order; the visited set guards against
// parent cycles.
func (s *hostSnapshot) reopenChain(id string) []string {
	var chain []string
	visited := make(map[string]bool)
	current, exists := s.entities[id]
	for exists && !visited[current.ID] {
		visited[current.ID] = true
		if current.Completed || s.done[current.ID] {
			chain = append(chain, current.ID)
		}
		if current.ParentID == "" {
			break
		}
		current, exists = s.entities[current.ParentID]
	}
	return chain
}

// parentKindFor mirrors the domain parent table: the kind a child of the
// given kind must have as its parent ("" for epics and unknown kinds).
func parentKindFor(kind string) string {
	switch domain.Kind(kind) {
	case domain.KindStory:
		return string(domain.KindEpic)
	case domain.KindTask:
		return string(domain.KindStory)
	case domain.KindSubtask, domain.KindBug:
		return string(domain.KindTask)
	default:
		return ""
	}
}

func sortedHostKeys(entities map[string]HostEntity) []string {
	ids := make([]string, 0, len(entities))
	for id := range entities {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// computeCycleCounts mirrors storage.dependencyCycles: a depth-first walk
// over the dependency edges in sorted-ID and stored-order, reporting every
// distinct cycle once at its start entity. The result counts, per entity,
// how many distinct cycles start there.
func computeCycleCounts(entities map[string]HostEntity) map[string]int {
	ids := sortedHostKeys(entities)
	state := make(map[string]uint8, len(entities))
	seen := make(map[string]bool)
	counts := make(map[string]int)
	var stack []string
	var visit func(id string)
	visit = func(id string) {
		switch state[id] {
		case 2:
			return
		case 1:
			start := 0
			for start < len(stack) && stack[start] != id {
				start++
			}
			parts := append([]string(nil), stack[start:]...)
			parts = append(parts, id)
			key := strings.Join(parts, " -> ")
			if !seen[key] {
				seen[key] = true
				counts[id]++
			}
			return
		}
		state[id] = 1
		stack = append(stack, id)
		for _, dependencyID := range entities[id].DependsOn {
			if _, exists := entities[dependencyID]; exists {
				visit(dependencyID)
			}
		}
		stack = stack[:len(stack)-1]
		state[id] = 2
	}
	for _, id := range ids {
		visit(id)
	}
	return counts
}

// computeDuplicateRelationCounts mirrors storage.duplicateRelations: a
// canonical pair stored more than once — on both endpoints, or repeated
// within one holder — is reported on the later holder in sorted-ID order.
// The result counts, per entity, how many duplicate pairs it stores.
func computeDuplicateRelationCounts(entities map[string]HostEntity) map[string]int {
	ids := sortedHostKeys(entities)
	seen := make(map[string]bool)
	reported := make(map[string]bool)
	counts := make(map[string]int)
	for _, id := range ids {
		for _, relatedID := range entities[id].RelatedTo {
			left, right := id, relatedID
			if right < left {
				left, right = right, left
			}
			key := left + "->" + right
			if seen[key] && !reported[key] {
				reported[key] = true
				counts[id]++
			}
			seen[key] = true
		}
	}
	return counts
}

func hostStringArg(name string, args []Value) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("%s: expected 1 argument, got %d", name, len(args))
	}
	value, ok := args[0].String()
	if !ok {
		return "", fmt.Errorf("%s: argument must be a string", name)
	}
	return value, nil
}

// formatHostTime renders a timestamp as RFC3339 UTC or empty.
func formatHostTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}
