package logic

import (
	"fmt"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
)

// ArgType names the type of one logic value in the host reference.
type ArgType string

const (
	TypeString     ArgType = "string"
	TypeInt        ArgType = "int"
	TypeBool       ArgType = "bool"
	TypeStringList ArgType = "list<string>"
)

// PrimitiveArg describes one argument of a host primitive or hook point.
type PrimitiveArg struct {
	Name string
	Type ArgType
}

// PrimitiveFunc is the Go implementation of a host primitive.
type PrimitiveFunc func(args []Value) (Value, error)

// Primitive describes one host primitive exposed to logic source: name,
// signature, argument and result types, description, and an example call.
// The host primitive registry below is the source of truth:
// RegisterEntityPrimitives registers every entry on the engine and the
// reference renders from the same data, so the documented signature cannot
// drift away from the registered behavior. Example and ExampleResult are
// exercised by the registry comparison test: the example is evaluated on a
// fixed snapshot and must produce exactly the documented result.
type Primitive struct {
	Name          string
	Args          []PrimitiveArg
	Result        ArgType
	Description   string
	Example       string
	ExampleResult string

	impl func(snapshot *hostSnapshot) PrimitiveFunc
}

// HookMode describes how the host applies a hook definition from a logic
// layer.
type HookMode string

const (
	// HookModeReplace: when any loaded layer defines the hook, the
	// definition replaces the built-in Go rule for the whole evaluation;
	// when no layer defines it, the built-in Go rule applies.
	HookModeReplace HookMode = "replace"
)

// HookPoint describes one rule hook the host recognizes: when it is called,
// its arguments, the expected result, and the error contract. The hook
// point manifest below is the source of truth for HookNames: the EntityView
// rule methods call exactly these names through Engine.HasFunction, and the
// reference renders from the same data.
//
// The contract of one call is fixed: the hook receives exactly the
// documented arguments, and it must return one of the permitted results (or
// a list of the permitted codes). Any other value, a wrong argument count,
// or an evaluation error rejects the operation with an error naming the
// hook; when no loaded layer defines the hook, the built-in Go rule
// applies, so the behavior never depends on the presence of an override.
//
// Hook points are the contract-bound extension surface of the logic
// sources. Every other definition of a layer — helper functions and
// compositions such as dependencyIssueCodes or logicAppend — is fully
// overridable by name and carries no call contract: a higher layer may
// redefine it for its own rules, and nothing outside the layer calls it.
type HookPoint struct {
	Name        string
	Args        []PrimitiveArg
	Result      ArgType
	Allowed     []string
	Mode        HookMode
	Description string
	Example     string
}

// hostPrimitives returns the host primitive registry in stable name order.
func hostPrimitives() []Primitive {
	return []Primitive{
		{
			Name:   "entityActiveChildCount",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeInt,
			Description: "Counts the non-deleted children of the entity, mirroring the " +
				"active-children check of the container rules. Unknown entities count 0.",
			Example:       `(entityActiveChildCount "TSK-1")`,
			ExampleResult: "1",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityActiveChildCount", args)
					if err != nil {
						return Value{}, err
					}
					return Int(int64(s.active[id])), nil
				}
			},
		},
		{
			Name:   "entityBlockedCount",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeInt,
			Description: "Counts the unfinished visible dependencies of the entity: missing " +
				"dependencies block, hidden (deleted) dependencies are skipped, unfinished " +
				"visible dependencies block. Unknown entities count 0.",
			Example:       `(entityBlockedCount "TSK-1")`,
			ExampleResult: "0",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityBlockedCount", args)
					if err != nil {
						return Value{}, err
					}
					return Int(int64(s.blocked[id])), nil
				}
			},
		},
		{
			Name:   "entityBlocks",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeStringList,
			Description: "Returns the sorted IDs of every entity that lists id in its " +
				"DependsOn, mirroring domain.Blocks.",
			Example:       `(entityBlocks "TSK-2")`,
			ExampleResult: `("TSK-1")`,
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityBlocks", args)
					if err != nil {
						return Value{}, err
					}
					return Strings(s.blocks[id]...), nil
				}
			},
		},
		{
			Name:   "entityChildren",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeStringList,
			Description: "Returns the stored child IDs of the entity in storage order, " +
				"including deleted children. Unknown entities return an empty list.",
			Example:       `(entityChildren "STO-1")`,
			ExampleResult: `("TSK-1")`,
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityChildren", args)
					if err != nil {
						return Value{}, err
					}
					return Strings(s.entities[id].Children...), nil
				}
			},
		},
		{
			Name:   "entityCompleted",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeBool,
			Description: "Reports the stored completion marker of the entity. Unlike " +
				"entityDone this is not computed: containers carry no marker of their own. " +
				"Unknown entities read as false.",
			Example:       `(entityCompleted "TSK-2")`,
			ExampleResult: "true",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityCompleted", args)
					if err != nil {
						return Value{}, err
					}
					return Bool(s.entities[id].Completed), nil
				}
			},
		},
		{
			Name:   "entityDeleted",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeBool,
			Description: "Reports the stored deletion marker of the entity, without " +
				"resolving ancestors; see entityHidden for the effective visibility. Unknown " +
				"entities read as false.",
			Example:       `(entityDeleted "BUG-9")`,
			ExampleResult: "true",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityDeleted", args)
					if err != nil {
						return Value{}, err
					}
					return Bool(s.entities[id].Deleted), nil
				}
			},
		},
		{
			Name:   "entityDependencyCycleCount",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeInt,
			Description: "Counts the distinct dependency cycles starting at the entity, " +
				"mirroring the storage validator's cycle walk. Entities outside a cycle count 0.",
			Example:       `(entityDependencyCycleCount "TSK-1")`,
			ExampleResult: "0",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityDependencyCycleCount", args)
					if err != nil {
						return Value{}, err
					}
					return Int(int64(s.cycleCounts[id])), nil
				}
			},
		},
		{
			Name:   "entityDependsOn",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeStringList,
			Description: "Returns the stored dependency IDs of the entity in storage order. " +
				"Unknown entities return an empty list.",
			Example:       `(entityDependsOn "TSK-1")`,
			ExampleResult: `("TSK-2")`,
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityDependsOn", args)
					if err != nil {
						return Value{}, err
					}
					return Strings(s.entities[id].DependsOn...), nil
				}
			},
		},
		{
			Name: "entityDependsPath",
			Args: []PrimitiveArg{
				{Name: "from", Type: TypeString},
				{Name: "to", Type: TypeString},
			},
			Result: TypeBool,
			Description: "Reports whether to is reachable from from through stored " +
				"dependency edges; the walk is cycle-safe. An entity reaches itself.",
			Example:       `(entityDependsPath "TSK-1" "TSK-2")`,
			ExampleResult: "true",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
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
					return Bool(dependsPath(s.entities, from, to, map[string]bool{})), nil
				}
			},
		},
		{
			Name:   "entityDone",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeBool,
			Description: "Reports the computed done-ness of the entity, mirroring " +
				"domain.IsDone: deleted entities are done, leaf non-containers are done by " +
				"completion, containers are done when every active child is done, with the " +
				"reopened marker rule re-opening a container whose children all completed " +
				"before the reopen. Unknown entities read as false.",
			Example:       `(entityDone "TSK-2")`,
			ExampleResult: "true",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityDone", args)
					if err != nil {
						return Value{}, err
					}
					return Bool(s.done[id]), nil
				}
			},
		},
		{
			Name:   "entityDuplicateRelationCount",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeInt,
			Description: "Counts the duplicate relation pairs the entity stores: a " +
				"canonical pair stored more than once — on both endpoints or repeated within " +
				"one holder — is reported on the later holder in sorted-ID order, mirroring " +
				"the storage validator.",
			Example:       `(entityDuplicateRelationCount "TSK-1")`,
			ExampleResult: "0",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityDuplicateRelationCount", args)
					if err != nil {
						return Value{}, err
					}
					return Int(int64(s.dupRelationCounts[id])), nil
				}
			},
		},
		{
			Name:          "entityExists",
			Args:          []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result:        TypeBool,
			Description:   "Reports whether id is present in the evaluation snapshot.",
			Example:       `(entityExists "TSK-1")`,
			ExampleResult: "true",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityExists", args)
					if err != nil {
						return Value{}, err
					}
					_, exists := s.entities[id]
					return Bool(exists), nil
				}
			},
		},
		{
			Name:   "entityHidden",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeBool,
			Description: "Reports the effective visibility of the entity: true when the " +
				"entity or any ancestor is deleted; parent cycles hide the entity. Unknown " +
				"entities read as false.",
			Example:       `(entityHidden "BUG-9")`,
			ExampleResult: "true",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityHidden", args)
					if err != nil {
						return Value{}, err
					}
					return Bool(s.hidden[id]), nil
				}
			},
		},
		{
			Name:   "entityKind",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeString,
			Description: "Returns the stored kind of the entity (\"epic\", \"story\", " +
				"\"task\", \"subtask\", or \"bug\"). Unknown entities return an empty string.",
			Example:       `(entityKind "TSK-1")`,
			ExampleResult: `"task"`,
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityKind", args)
					if err != nil {
						return Value{}, err
					}
					return Str(s.entities[id].Kind), nil
				}
			},
		},
		{
			Name:   "entityParent",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeString,
			Description: "Returns the stored parent ID of the entity, or an empty string " +
				"for a root entity. Unknown entities return an empty string.",
			Example:       `(entityParent "TSK-1")`,
			ExampleResult: `"STO-1"`,
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityParent", args)
					if err != nil {
						return Value{}, err
					}
					return Str(s.entities[id].ParentID), nil
				}
			},
		},
		{
			Name:   "entityRelated",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeStringList,
			Description: "Returns the relation targets of the entity from both directions — " +
				"stored RelatedTo targets plus reverse references from relation-capable " +
				"holders — deduplicated and sorted, mirroring domain.Related.",
			Example:       `(entityRelated "TSK-2")`,
			ExampleResult: `("TSK-1")`,
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityRelated", args)
					if err != nil {
						return Value{}, err
					}
					return Strings(s.related[id]...), nil
				}
			},
		},
		{
			Name:   "entityRelatedTo",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeStringList,
			Description: "Returns the relation targets stored on the entity itself in " +
				"storage order, without reverse references. Unknown entities return an " +
				"empty list.",
			Example:       `(entityRelatedTo "TSK-1")`,
			ExampleResult: `("TSK-2")`,
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityRelatedTo", args)
					if err != nil {
						return Value{}, err
					}
					return Strings(s.entities[id].RelatedTo...), nil
				}
			},
		},
		{
			Name: "entityRelationPresent",
			Args: []PrimitiveArg{
				{Name: "id", Type: TypeString},
				{Name: "relatedID", Type: TypeString},
			},
			Result: TypeBool,
			Description: "Reports whether the relation between the two entities is stored " +
				"on either endpoint, mirroring the idempotency check of domain.LinkRelated.",
			Example:       `(entityRelationPresent "TSK-1" "TSK-2")`,
			ExampleResult: "true",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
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
					return Bool(relationPresent(s.entities, id, relatedID)), nil
				}
			},
		},
		{
			Name:   "entityReopenChain",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeStringList,
			Description: "Returns the affected entities (carrying the completed marker or " +
				"computed done) on the parent path from the entity to the root, in chain " +
				"order, mirroring domain.Reopen. An empty list means the reopen is a no-op.",
			Example:       `(entityReopenChain "TSK-2")`,
			ExampleResult: `("TSK-2")`,
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityReopenChain", args)
					if err != nil {
						return Value{}, err
					}
					return Strings(s.reopenChain(id)...), nil
				}
			},
		},
		{
			Name:   "entityResultEmpty",
			Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
			Result: TypeBool,
			Description: "Reports whether the completion report of the entity is blank " +
				"(empty or whitespace). Unknown entities read as true.",
			Example:       `(entityResultEmpty "SUB-1")`,
			ExampleResult: "false",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					id, err := hostStringArg("entityResultEmpty", args)
					if err != nil {
						return Value{}, err
					}
					return Bool(strings.TrimSpace(s.entities[id].Result) == ""), nil
				}
			},
		},
		{
			Name:   "kindCanHaveDependencies",
			Args:   []PrimitiveArg{{Name: "kind", Type: TypeString}},
			Result: TypeBool,
			Description: "Reports whether entities of the given kind may carry dependencies, " +
				"mirroring domain.Kind.CanHaveDependencies (tasks, subtasks, and bugs may; " +
				"epics and stories may not).",
			Example:       `(kindCanHaveDependencies "task")`,
			ExampleResult: "true",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					kind, err := hostStringArg("kindCanHaveDependencies", args)
					if err != nil {
						return Value{}, err
					}
					return Bool(domain.Kind(kind).CanHaveDependencies()), nil
				}
			},
		},
		{
			Name:   "kindCanHaveRelations",
			Args:   []PrimitiveArg{{Name: "kind", Type: TypeString}},
			Result: TypeBool,
			Description: "Reports whether entities of the given kind may carry relations, " +
				"mirroring domain.Kind.CanHaveRelations (tasks, subtasks, and bugs may; " +
				"epics and stories may not).",
			Example:       `(kindCanHaveRelations "epic")`,
			ExampleResult: "false",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					kind, err := hostStringArg("kindCanHaveRelations", args)
					if err != nil {
						return Value{}, err
					}
					return Bool(domain.Kind(kind).CanHaveRelations()), nil
				}
			},
		},
		{
			Name:   "parentKindFor",
			Args:   []PrimitiveArg{{Name: "kind", Type: TypeString}},
			Result: TypeString,
			Description: "Returns the kind a child of the given kind must have as its " +
				"parent (\"story\" for a task, \"task\" for a subtask or bug). Epics and " +
				"unknown kinds return an empty string.",
			Example:       `(parentKindFor "task")`,
			ExampleResult: `"story"`,
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					kind, err := hostStringArg("parentKindFor", args)
					if err != nil {
						return Value{}, err
					}
					return Str(parentKindFor(kind)), nil
				}
			},
		},
		{
			Name:   "titleBlank",
			Args:   []PrimitiveArg{{Name: "title", Type: TypeString}},
			Result: TypeBool,
			Description: "Reports whether the title is empty or whitespace, mirroring the " +
				"title validation of the domain rename rule.",
			Example:       `(titleBlank "   ")`,
			ExampleResult: "true",
			impl: func(s *hostSnapshot) PrimitiveFunc {
				return func(args []Value) (Value, error) {
					title, err := hostStringArg("titleBlank", args)
					if err != nil {
						return Value{}, err
					}
					return Bool(strings.TrimSpace(title) == ""), nil
				}
			},
		},
	}
}

// hookPoints is the hook point manifest in stable name order: the source of
// truth for HookNames and for the hook section of the reference.
var hookPoints = []HookPoint{
	{
		Name:   "completionClassRule",
		Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
		Result: TypeString,
		Allowed: []string{
			"missing", "hidden", "container", "blocked", "result_required", "already_done", "ok",
		},
		Mode: HookModeReplace,
		Description: "Evaluates the manual-completion policy of the entity when the host " +
			"processes a completion request. The classification mirrors domain.Complete in " +
			"validation order; any other result is an error that rejects the completion.",
		Example: `(defn completionClassRule [id]
  (cond (entityHidden id) "hidden"
        (entityDone id) "already_done"
        "ok"))`,
	},
	{
		Name: "dependencyClassRule",
		Args: []PrimitiveArg{
			{Name: "id", Type: TypeString},
			{Name: "dependencyID", Type: TypeString},
		},
		Result: TypeString,
		Allowed: []string{
			"self", "missing", "invalid_type", "cycle", "hidden", "ok",
		},
		Mode: HookModeReplace,
		Description: "Classifies a candidate dependency of the entity when the host " +
			"validates a dependency change: \"self\" (dependency on itself), \"missing\" " +
			"(unknown target), \"invalid_type\" (epic or story on either side), \"cycle\" " +
			"(the target already reaches the entity), \"hidden\" (deleted target: allowed, " +
			"skipped for blocking), \"ok\". Any other result is an error.",
		Example: `(defn dependencyClassRule [id dependencyID]
  (cond (= id dependencyID) "self"
        (not (entityExists dependencyID)) "missing"
        "ok"))`,
	},
	{
		Name:   "entityIssueCodesRule",
		Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
		Result: TypeStringList,
		Mode:   HookModeReplace,
		Description: "Returns the per-entity cross-validation issue codes when the host " +
			"validates storage: \"missing_parent\", \"invalid_parent\", the dependency " +
			"codes in stored order, the relation codes, \"duplicate_relation\" for every " +
			"pair the entity stores more than once, and \"dependency_cycle\" for every " +
			"distinct cycle starting at the entity. Unknown codes are an error.",
		Example: `(defn entityIssueCodesRule [id] (list))`,
	},
	{
		Name: "moveClassRule",
		Args: []PrimitiveArg{
			{Name: "id", Type: TypeString},
			{Name: "parentID", Type: TypeString},
		},
		Result: TypeString,
		Allowed: []string{
			"missing", "ok", "epic_parent", "parent_required", "own_parent",
		},
		Mode: HookModeReplace,
		Description: "Evaluates the move policy of an entity to a new parent, mirroring " +
			"domain.Entity.Move, which checks the shape but not the target's existence or " +
			"kind. Any other result is an error.",
		Example: `(defn moveClassRule [id parentID] "ok")`,
	},
	{
		Name:   "parentAvailabilityRule",
		Args:   []PrimitiveArg{{Name: "parentID", Type: TypeString}},
		Result: TypeString,
		Allowed: []string{
			"ok", "deleted_parent", "done_parent",
		},
		Mode: HookModeReplace,
		Description: "Evaluates the availability of a move or reparent target, mirroring " +
			"domain.ValidateParentAvailability. An empty parentID and unknown parents are " +
			"available; the domain resolves them elsewhere. Any other result is an error.",
		Example: `(defn parentAvailabilityRule [parentID]
  (cond (entityHidden parentID) "deleted_parent"
        (entityDone parentID) "done_parent"
        "ok"))`,
	},
	{
		Name: "parentClassRule",
		Args: []PrimitiveArg{
			{Name: "childID", Type: TypeString},
			{Name: "parentID", Type: TypeString},
		},
		Result: TypeString,
		Allowed: []string{
			"missing", "ok", "epic_parent", "parent_required", "wrong_kind", "own_parent",
		},
		Mode: HookModeReplace,
		Description: "Evaluates the hierarchy pairing of a child with a candidate parent, " +
			"mirroring domain.ValidateParent. Any other result is an error.",
		Example: `(defn parentClassRule [childID parentID]
  (cond (= childID parentID) "own_parent"
        "ok"))`,
	},
	{
		Name: "parentForCreationRule",
		Args: []PrimitiveArg{
			{Name: "parentID", Type: TypeString},
			{Name: "childKind", Type: TypeString},
		},
		Result: TypeString,
		Allowed: []string{
			"ok", "reopen", "deleted_parent", "done_parent",
		},
		Mode: HookModeReplace,
		Description: "Evaluates the creation target for a new child, mirroring " +
			"domain.ValidateParentForCreation: \"reopen\" means creating a subtask or bug " +
			"under a completed parent auto-reopens it. Any other result is an error.",
		Example: `(defn parentForCreationRule [parentID childKind]
  (cond (entityHidden parentID) "deleted_parent"
        "ok"))`,
	},
	{
		Name:   "readinessRule",
		Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
		Result: TypeString,
		Allowed: []string{
			"open", "ready", "blocked", "done", "deleted",
		},
		Mode: HookModeReplace,
		Description: "Evaluates the readiness policy of the entity whenever the host " +
			"presents work selection or state: \"deleted\" (hidden), \"done\" (computed " +
			"done), \"blocked\" (unfinished visible dependencies), \"open\" (active " +
			"children), \"ready\". Any other result is an error.",
		Example: `(defn readinessRule [id]
  (cond (entityHidden id) "deleted"
        (entityDone id) "done"
        "ready"))`,
	},
	{
		Name: "relationClassRule",
		Args: []PrimitiveArg{
			{Name: "id", Type: TypeString},
			{Name: "relatedID", Type: TypeString},
		},
		Result: TypeString,
		Allowed: []string{
			"missing", "self", "invalid_type", "deleted", "already_linked", "ok",
		},
		Mode: HookModeReplace,
		Description: "Classifies a candidate relation of the entity, mirroring " +
			"domain.LinkRelated: \"deleted\" classifies an endpoint by the deletion marker, " +
			"not the hidden state. Any other result is an error.",
		Example: `(defn relationClassRule [id relatedID]
  (cond (= id relatedID) "self"
        (entityRelationPresent id relatedID) "already_linked"
        "ok"))`,
	},
	{
		Name:   "renameRule",
		Args:   []PrimitiveArg{{Name: "title", Type: TypeString}},
		Result: TypeString,
		Allowed: []string{
			"ok", "title_required",
		},
		Mode: HookModeReplace,
		Description: "Evaluates a rename title, mirroring domain.Entity.Rename. Any other " +
			"result is an error.",
		Example: `(defn renameRule [title]
  (cond (titleBlank title) "title_required" "ok"))`,
	},
	{
		Name:   "reopenRule",
		Args:   []PrimitiveArg{{Name: "id", Type: TypeString}},
		Result: TypeStringList,
		Mode:   HookModeReplace,
		Description: "Returns the entities the host must reopen (clear the completed " +
			"marker, set reopened_at) in chain order from the entity up; an empty list " +
			"means the reopen is a no-op. Listing an unknown entity is an error.",
		Example: `(defn reopenRule [id] (entityReopenChain id))`,
	},
}

// Reference is the generated host reference: the primitives and hook points
// rendered from the registry, in stable name order.
type Reference struct {
	Primitives []Primitive
	Hooks      []HookPoint
}

// HostPrimitives returns the host primitive registry, the source of truth for
// the registrations and the primitive section of the reference. The entries
// are sorted by name.
func HostPrimitives() []Primitive {
	primitives := hostPrimitives()
	sort.Slice(primitives, func(i, j int) bool { return primitives[i].Name < primitives[j].Name })
	result := make([]Primitive, len(primitives))
	copy(result, primitives)
	return result
}

// HostHookPoints returns the hook point manifest, the source of truth for
// HookNames and the hook section of the reference. The entries are sorted by
// name.
func HostHookPoints() []HookPoint {
	points := make([]HookPoint, len(hookPoints))
	copy(points, hookPoints)
	sort.Slice(points, func(i, j int) bool { return points[i].Name < points[j].Name })
	return points
}

// HookPointByName returns the manifest entry for one hook point, or false
// when the name is not a recognized hook.
func HookPointByName(name string) (HookPoint, bool) {
	for _, point := range hookPoints {
		if point.Name == name {
			return point, true
		}
	}
	return HookPoint{}, false
}

// HostReference generates the host reference from the primitive registry and
// the hook point manifest. Both sections are in stable name order.
func HostReference() Reference {
	return Reference{Primitives: HostPrimitives(), Hooks: HostHookPoints()}
}

// Markdown renders the reference as deterministic Markdown: one section per
// primitive and hook point, with signature, description, and example. The
// output depends only on the registry, so it is safe to snapshot in tests.
func (r Reference) Markdown() string {
	var b strings.Builder
	b.WriteString("# Host reference\n\n")
	b.WriteString("Generated from the host primitive registry and the hook point manifest.\n\n")
	b.WriteString("## Primitives\n\n")
	for _, primitive := range r.Primitives {
		fmt.Fprintf(&b, "### `%s`\n\n", primitive.Name)
		b.WriteString("```lisp\n")
		b.WriteString(primitive.Signature())
		b.WriteString("\n```\n\n")
		b.WriteString(primitive.Description)
		b.WriteString("\n\n")
		if primitive.Example != "" {
			fmt.Fprintf(&b, "Example: `%s` -> `%s`\n\n", primitive.Example, primitive.ExampleResult)
		}
	}
	b.WriteString("## Hook points\n\n")
	for _, hook := range r.Hooks {
		fmt.Fprintf(&b, "### `%s`\n\n", hook.Name)
		b.WriteString("```lisp\n")
		b.WriteString(hook.Signature())
		b.WriteString("\n```\n\n")
		fmt.Fprintf(&b, "Mode: `%s`. ", hook.Mode)
		b.WriteString(hook.Description)
		if len(hook.Allowed) > 0 {
			fmt.Fprintf(&b, " Permitted results: %s.", quoteList(hook.Allowed))
		}
		b.WriteString("\n\n")
		if hook.Example != "" {
			fmt.Fprintf(&b, "Example:\n\n```lisp\n%s\n```\n\n", hook.Example)
		}
	}
	return b.String()
}

// Signature renders the call signature of the primitive, for example
// "(entityKind id string) -> string".
func (p Primitive) Signature() string {
	return callSignature(p.Name, p.Args) + " -> " + string(p.Result)
}

// Signature renders the call signature and result type of the hook point.
func (h HookPoint) Signature() string {
	return callSignature(h.Name, h.Args) + " -> " + string(h.Result)
}

func callSignature(name string, args []PrimitiveArg) string {
	var b strings.Builder
	b.WriteString("(")
	b.WriteString(name)
	for _, arg := range args {
		fmt.Fprintf(&b, " %s %s", arg.Name, arg.Type)
	}
	b.WriteString(")")
	return b.String()
}

func quoteList(items []string) string {
	quoted := make([]string, len(items))
	for i, item := range items {
		quoted[i] = `"` + item + `"`
	}
	return strings.Join(quoted, ", ")
}
