package logic

import (
	"fmt"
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
	Children  []string
	Deleted   bool
	Completed bool
}

// RegisterEntityPrimitives registers the domain host primitives on the
// engine. The primitives read a snapshot of the given entities, so logic
// rules always evaluate a consistent view:
//
//	entityExists(id)          -> bool
//	entityKind(id)            -> string ("" for an unknown entity)
//	entityParent(id)          -> string
//	entityDeleted(id)         -> bool
//	entityCompleted(id)       -> bool
//	entityDependsOn(id)       -> list of strings
//	entityChildren(id)        -> list of strings
//
// Primitive names are camelCase: hyphens tokenize as the minus operator in
// the lisp dialect.
func RegisterEntityPrimitives(engine *Engine, entities map[string]HostEntity) {
	snapshot := snapshotHostEntities(entities)
	engine.Register("entityExists", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityExists", args)
		if err != nil {
			return Value{}, err
		}
		_, exists := snapshot[id]
		return Bool(exists), nil
	})
	engine.Register("entityKind", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityKind", args)
		if err != nil {
			return Value{}, err
		}
		return Str(snapshot[id].Kind), nil
	})
	engine.Register("entityParent", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityParent", args)
		if err != nil {
			return Value{}, err
		}
		return Str(snapshot[id].ParentID), nil
	})
	engine.Register("entityDeleted", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityDeleted", args)
		if err != nil {
			return Value{}, err
		}
		return Bool(snapshot[id].Deleted), nil
	})
	engine.Register("entityCompleted", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityCompleted", args)
		if err != nil {
			return Value{}, err
		}
		return Bool(snapshot[id].Completed), nil
	})
	engine.Register("entityDependsOn", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityDependsOn", args)
		if err != nil {
			return Value{}, err
		}
		return Strings(snapshot[id].DependsOn...), nil
	})
	engine.Register("entityChildren", func(args []Value) (Value, error) {
		id, err := hostStringArg("entityChildren", args)
		if err != nil {
			return Value{}, err
		}
		return Strings(snapshot[id].Children...), nil
	})
}

// snapshotHostEntities copies the view so later mutations of the caller's
// map do not affect registered primitives.
func snapshotHostEntities(entities map[string]HostEntity) map[string]HostEntity {
	snapshot := make(map[string]HostEntity, len(entities))
	for id, entity := range entities {
		snapshot[id] = HostEntity{
			ID:        entity.ID,
			Kind:      entity.Kind,
			ParentID:  entity.ParentID,
			DependsOn: append([]string(nil), entity.DependsOn...),
			Children:  append([]string(nil), entity.Children...),
			Deleted:   entity.Deleted,
			Completed: entity.Completed,
		}
	}
	return snapshot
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
