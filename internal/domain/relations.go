package domain

import (
	"fmt"
	"slices"
	"time"

	"github.com/alexript/tasking/internal/l10n"
)

var ErrInvalidRelation error = l10n.Message("domain.invalid_relation")

// LinkRelated creates a symmetric non-blocking relation between two active
// task, subtask, or bug entities. The pair is stored once on the entity with
// the canonical (lexicographically smaller) ID. Repeated links in either
// direction are idempotent and report created=false.
func LinkRelated(entities map[ID]*Entity, id, relatedID ID, now time.Time) (bool, error) {
	entity := entities[id]
	if entity == nil {
		return false, fmt.Errorf("%w: %s", ErrEntityNotFound, id)
	}
	related := entities[relatedID]
	if related == nil {
		return false, fmt.Errorf("%w: %s", ErrEntityNotFound, relatedID)
	}
	if id == relatedID {
		return false, fmt.Errorf("%w: %s", ErrInvalidRelation, l10n.Tr("domain.related_self", id))
	}
	if !entity.Kind.CanHaveRelations() {
		return false, fmt.Errorf("%w: %s", ErrInvalidRelation, l10n.Tr("domain.relations_forbidden", entity.Kind))
	}
	if !related.Kind.CanHaveRelations() {
		return false, fmt.Errorf("%w: %s", ErrInvalidRelation, l10n.Tr("domain.relation_type", relatedID, related.Kind))
	}
	if entity.DeletedAt != nil {
		return false, fmt.Errorf("%w: %s", ErrInvalidRelation, l10n.Tr("domain.relation_deleted", id))
	}
	if related.DeletedAt != nil {
		return false, fmt.Errorf("%w: %s", ErrInvalidRelation, l10n.Tr("domain.relation_deleted", relatedID))
	}
	if slices.Contains(entity.RelatedTo, relatedID) || slices.Contains(related.RelatedTo, id) {
		return false, nil
	}
	holder, value := entity, relatedID
	if related.ID < entity.ID {
		holder, value = related, id
	}
	holder.RelatedTo = insertSortedID(holder.RelatedTo, value)
	holder.UpdatedAt = now.UTC()
	return true, nil
}

// UnlinkRelated removes the symmetric relation between two entities in either
// direction. Unlinking an absent pair reports removed=false and changes
// nothing; entities and dependencies are left untouched.
func UnlinkRelated(entities map[ID]*Entity, id, relatedID ID, now time.Time) (bool, error) {
	entity := entities[id]
	if entity == nil {
		return false, fmt.Errorf("%w: %s", ErrEntityNotFound, id)
	}
	related := entities[relatedID]
	if related == nil {
		return false, fmt.Errorf("%w: %s", ErrEntityNotFound, relatedID)
	}
	removed := false
	if slices.Contains(entity.RelatedTo, relatedID) {
		entity.RelatedTo = removeSortedID(entity.RelatedTo, relatedID)
		entity.UpdatedAt = now.UTC()
		removed = true
	}
	if slices.Contains(related.RelatedTo, id) {
		related.RelatedTo = removeSortedID(related.RelatedTo, id)
		related.UpdatedAt = now.UTC()
		removed = true
	}
	return removed, nil
}

// Related returns the IDs of all entities related to the given one, combining
// the stored canonical direction with computed reverse links in sorted order.
func Related(entities map[ID]*Entity, id ID) ([]ID, error) {
	entity := entities[id]
	if entity == nil {
		return nil, fmt.Errorf("%w: %s", ErrEntityNotFound, id)
	}
	result := append([]ID(nil), entity.RelatedTo...)
	for otherID, other := range entities {
		if otherID == id || len(other.RelatedTo) == 0 || !other.Kind.CanHaveRelations() {
			continue
		}
		if slices.Contains(other.RelatedTo, id) && !slices.Contains(result, otherID) {
			result = append(result, otherID)
		}
	}
	slices.Sort(result)
	return result, nil
}

func insertSortedID(ids []ID, value ID) []ID {
	index, found := slices.BinarySearch(ids, value)
	if found {
		return ids
	}
	return slices.Insert(ids, index, value)
}

func removeSortedID(ids []ID, value ID) []ID {
	index, found := slices.BinarySearch(ids, value)
	if !found {
		return ids
	}
	return slices.Delete(ids, index, index+1)
}
