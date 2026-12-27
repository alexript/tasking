// Dependency graph policy: classify a candidate dependency of an entity.
// The graph algorithms (reachability through DependsOn, reverse references
// via entityBlocks) are host primitives; this rule only fixes the
// classification order, so a personal or project layer can override the
// policy without reimplementing the graph. The order mirrors the validation
// order of domain.SetDependencies: the source kind is checked first, then
// the candidate (self, missing, kind), then cycles; the "hidden" class is
// added for deleted targets that the domain permits and skips for blocking.
//
// Classes: "invalid_type" (epic or story on either side), "self"
// (dependency on itself), "missing" (unknown target), "cycle" (the target
// already reaches the entity through dependencies), "hidden" (deleted
// target), "ok".

(defn dependencyClassRule [id dependencyID]
  (cond (not (kindCanHaveDependencies (entityKind id))) "invalid_type"
        (== id dependencyID) "self"
        (not (entityExists dependencyID)) "missing"
        (not (kindCanHaveDependencies (entityKind dependencyID))) "invalid_type"
        (entityDependsPath dependencyID id) "cycle"
        (entityHidden dependencyID) "hidden"
        "ok"))
