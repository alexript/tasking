// Hierarchy policy: validate parent assignments and the move/rename
// shapes. The kind table (parentKindFor) and the graph values (hidden,
// computed done-ness) are host primitives; these rules only fix the
// composition order, so a personal or project layer can override the
// policy without reimplementing the graph.
//
// parentClassRule(childID, parentID) mirrors domain.ValidateParent:
// "missing" (unknown child or parent), "ok" (epic without a parent or a
// kind-correct pair), "epic_parent", "parent_required" (a non-epic without
// a parent), "wrong_kind", "own_parent".
//
// parentAvailabilityRule(parentID) mirrors domain.ValidateParentAvailability:
// "ok", "deleted_parent", "done_parent"; an empty parentID and unknown
// parents are available (the domain resolves them elsewhere).
//
// parentForCreationRule(parentID, childKind) mirrors
// domain.ValidateParentForCreation: "ok" (create directly), "reopen"
// (creating a subtask or bug under a completed parent auto-reopens it),
// "deleted_parent", "done_parent".
//
// moveClassRule(id, parentID) mirrors domain.Entity.Move, which checks the
// shape of the assignment only (not the target's existence or kind):
// "missing", "ok", "epic_parent", "parent_required", "own_parent".
//
// renameRule(title) mirrors domain.Entity.Rename: "ok" or "title_required".

(defn parentClassRule [childID parentID]
  (cond (not (entityExists childID)) "missing"
        (== parentID "") (cond (== (entityKind childID) "epic") "ok" "parent_required")
        (not (entityExists parentID)) "missing"
        (== (entityKind childID) "epic") "epic_parent"
        (not (== (entityKind parentID) (parentKindFor (entityKind childID)))) "wrong_kind"
        (== childID parentID) "own_parent"
        "ok"))

(defn parentAvailabilityRule [parentID]
  (cond (== parentID "") "ok"
        (entityHidden parentID) "deleted_parent"
        (entityDone parentID) "done_parent"
        "ok"))

(defn parentForCreationRule [parentID childKind]
  (cond (== parentID "") "ok"
        (entityHidden parentID) "deleted_parent"
        (not (entityDone parentID)) "ok"
        (== childKind "subtask") "reopen"
        (== childKind "bug") "reopen"
        "done_parent"))

(defn moveClassRule [id parentID]
  (cond (not (entityExists id)) "missing"
        (== (entityKind id) "epic") (cond (== parentID "") "ok" "epic_parent")
        (== parentID "") "parent_required"
        (== id parentID) "own_parent"
        "ok"))

(defn renameRule [title]
  (cond (titleBlank title) "title_required" "ok"))
