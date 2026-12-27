// Readiness composition policy: decide the visible state of an entity from
// the host primitives. The graph algorithms (hidden, computed done-ness,
// blocked dependencies, active children) are host primitives; this rule only
// fixes the composition order, so a personal or project layer can override
// the policy without reimplementing the graph.
//
// States: "deleted" (hidden), "done" (computed done), "blocked" (unfinished
// visible dependencies), "open" (active children), "ready".

(defn readinessRule [id]
  (cond (entityHidden id) "deleted"
        (entityDone id) "done"
        (> (entityBlockedCount id) 0) "blocked"
        (> (entityActiveChildCount id) 0) "open"
        "ready"))
