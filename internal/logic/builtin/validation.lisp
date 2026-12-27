// Cross-validation policy: the per-entity issue codes of
// storage.ValidateEntities. The classification primitives (existence,
// kinds, the parent pairing via parentClassRule) and the graph walks
// behind the cycle and duplicate counts (entityDependencyCycleCount,
// entityDuplicateRelationCount) are host primitives; these rules only walk
// the entity's own lists and fix the code order, so a personal or project
// layer can extend the validation without reimplementing the graph.
//
// Codes in the storage validator's per-entity order: "missing_parent",
// "invalid_parent", then the dependency codes in their stored order, then
// the relation codes, then "duplicate_relation" for every pair the entity
// stores more than once, then "dependency_cycle" for every distinct cycle
// starting at the entity.

(defn dependencyIssueCodes [id deps]
  (cond (empty? deps) (quote ())
        (not (entityExists (first deps)))
          (cons "missing_dependency" (dependencyIssueCodes id (rest deps)))
        (not (kindCanHaveDependencies (entityKind id)))
          (cons "invalid_dependency" (dependencyIssueCodes id (rest deps)))
        (not (kindCanHaveDependencies (entityKind (first deps))))
          (cons "invalid_dependency" (dependencyIssueCodes id (rest deps)))
        (dependencyIssueCodes id (rest deps))))

(defn relationIssueCodes [id relations]
  (cond (empty? relations) (quote ())
        (not (entityExists (first relations)))
          (cons "missing_relation" (relationIssueCodes id (rest relations)))
        (not (kindCanHaveRelations (entityKind id)))
          (cons "invalid_relation" (relationIssueCodes id (rest relations)))
        (not (kindCanHaveRelations (entityKind (first relations))))
          (cons "invalid_relation" (relationIssueCodes id (rest relations)))
        (relationIssueCodes id (rest relations))))

(defn parentIssueCodes [id]
  (cond (== (entityParent id) "") (quote ())
        (not (entityExists (entityParent id))) (quote ("missing_parent"))
        (not (== (parentClassRule id (entityParent id)) "ok")) (quote ("invalid_parent"))
        (quote ())))

(defn repeatedCodes [code n]
  (cond (== n 0) (quote ())
        (cons code (repeatedCodes code (- n 1)))))

(defn entityIssueCodesRule [id]
  (logicAppend (parentIssueCodes id)
               (logicAppend (dependencyIssueCodes id (entityDependsOn id))
                            (logicAppend (relationIssueCodes id (entityRelatedTo id))
                                         (logicAppend (repeatedCodes "duplicate_relation" (entityDuplicateRelationCount id))
                                                      (repeatedCodes "dependency_cycle" (entityDependencyCycleCount id)))))))
