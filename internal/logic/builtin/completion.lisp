// Completion and reopen policy: decide whether an entity can be completed
// manually and which entities a reopen must touch. The graph values
// (hidden, computed done-ness, blocked dependencies, active children, the
// affected ancestor chain) are host primitives; these rules only fix the
// composition order, so a personal or project layer can override the
// policy without reimplementing the graph. The host applies the timestamp
// mutations from the decisions.
//
// Completion classes, mirroring the validation order of domain.Complete:
// "missing" (unknown entity), "hidden" (deleted or under a deleted
// ancestor), "container" (epic, story, or an entity with active children —
// containers complete automatically), "blocked" (unfinished visible
// dependencies), "result_required" (subtask or bug without a completion
// report), "already_done" (the completed marker is set), "ok".

(defn completionResultClass [id]
  (cond (not (entityResultEmpty id)) ""
        (== (entityKind id) "subtask") "result_required"
        (== (entityKind id) "bug") "result_required"
        ""))

(defn completionClassRule [id]
  (cond (not (entityExists id)) "missing"
        (entityHidden id) "hidden"
        (== (entityKind id) "epic") "container"
        (== (entityKind id) "story") "container"
        (> (entityActiveChildCount id) 0) "container"
        (> (entityBlockedCount id) 0) "blocked"
        (not (== (completionResultClass id) "")) "result_required"
        (entityCompleted id) "already_done"
        "ok"))

// reopenRule(id) returns the entities to reopen in chain order from the
// entity up, or an empty list when the reopen is a no-op (domain.Reopen's
// condition: the completed marker, or the computed done state on a visible
// entity — hidden entities read as deleted, not done).

(defn reopenRule [id]
  (cond (entityCompleted id) (entityReopenChain id)
        (entityHidden id) (quote ())
        (entityDone id) (entityReopenChain id)
        (quote ())))
