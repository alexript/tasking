// Related-to relation policy: classify a candidate relation between two
// entities. The stored and reverse relation views (entityRelatedTo,
// entityRelated, entityRelationPresent) are host primitives over the
// snapshot; this rule only fixes the classification order, so a personal or
// project layer can override the policy without reimplementing the graph.
// The order mirrors the validation order of domain.LinkRelated.
//
// Classes: "missing" (unknown endpoint), "self" (relation to itself),
// "invalid_type" (epic or story on either side), "deleted" (a deleted
// endpoint — the domain checks the deletion marker, not the hidden state),
// "already_linked" (the pair is stored in either direction), "ok".
//
// relationHolderRule fixes the canonical holder of a new pair: the entity
// with the lexicographically smaller ID stores the relation, mirroring
// domain.LinkRelated.

(defn relationClassRule [id relatedID]
  (cond (not (entityExists id)) "missing"
        (not (entityExists relatedID)) "missing"
        (== id relatedID) "self"
        (not (kindCanHaveRelations (entityKind id))) "invalid_type"
        (not (kindCanHaveRelations (entityKind relatedID))) "invalid_type"
        (entityDeleted id) "deleted"
        (entityDeleted relatedID) "deleted"
        (entityRelationPresent id relatedID) "already_linked"
        "ok"))

(defn relationHolderRule [id relatedID]
  (cond (< id relatedID) id relatedID))
