package domain

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestLinkRelatedCreatesCanonicalPair(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")

	created, err := LinkRelated(entities, first.ID, second.ID, time.Now())
	if err != nil || !created {
		t.Fatalf("created = %v, error = %v", created, err)
	}
	holder, value := first, second.ID
	if second.ID < first.ID {
		holder, value = second, first.ID
	}
	other := second
	if second.ID < first.ID {
		other = first
	}
	if !reflect.DeepEqual(holder.RelatedTo, []ID{value}) {
		t.Fatalf("holder relations = %#v", holder.RelatedTo)
	}
	if len(other.RelatedTo) != 0 {
		t.Fatalf("reverse side stored relations: %#v", other.RelatedTo)
	}
	updated := holder.UpdatedAt
	created, err = LinkRelated(entities, first.ID, second.ID, time.Now())
	if err != nil || created {
		t.Fatalf("repeated link created = %v, error = %v", created, err)
	}
	created, err = LinkRelated(entities, second.ID, first.ID, time.Now())
	if err != nil || created {
		t.Fatalf("reversed link created = %v, error = %v", created, err)
	}
	if !holder.UpdatedAt.Equal(updated) {
		t.Fatal("idempotent link changed UpdatedAt")
	}
	forward, err := Related(entities, first.ID)
	if err != nil || !reflect.DeepEqual(forward, []ID{second.ID}) {
		t.Fatalf("related first = %#v, error = %v", forward, err)
	}
	reverse, err := Related(entities, second.ID)
	if err != nil || !reflect.DeepEqual(reverse, []ID{first.ID}) {
		t.Fatalf("related second = %#v, error = %v", reverse, err)
	}
}

func TestLinkRelatedMultiplePairs(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	bug := entityByTitle(entities, "Bug")
	if _, err := LinkRelated(entities, first.ID, second.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := LinkRelated(entities, first.ID, bug.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	relations, err := Related(entities, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	expected := []ID{second.ID, bug.ID}
	if bug.ID < second.ID {
		expected = []ID{bug.ID, second.ID}
	}
	if !reflect.DeepEqual(relations, expected) {
		t.Fatalf("relations = %#v, expected %#v", relations, expected)
	}
	bugRelations, err := Related(entities, bug.ID)
	if err != nil || !reflect.DeepEqual(bugRelations, []ID{first.ID}) {
		t.Fatalf("bug relations = %#v, error = %v", bugRelations, err)
	}
}

func TestLinkRelatedValidation(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	epic := entityByTitle(entities, "Epic")

	if _, err := LinkRelated(entities, first.ID, first.ID, time.Now()); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("self link error = %v", err)
	}
	if _, err := LinkRelated(entities, first.ID, "BUG-01JEXAMPLE0000000000000", time.Now()); !errors.Is(err, ErrEntityNotFound) {
		t.Fatalf("unknown related error = %v", err)
	}
	if _, err := LinkRelated(entities, "TSK-01JEXAMPLE00000000000000", first.ID, time.Now()); !errors.Is(err, ErrEntityNotFound) {
		t.Fatalf("unknown entity error = %v", err)
	}
	if _, err := LinkRelated(entities, epic.ID, first.ID, time.Now()); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("epic link error = %v", err)
	}
	if _, err := LinkRelated(entities, first.ID, epic.ID, time.Now()); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("link to epic error = %v", err)
	}
	story := entityByTitle(entities, "Story")
	if _, err := LinkRelated(entities, story.ID, first.ID, time.Now()); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("story link error = %v", err)
	}
}

func TestLinkRelatedDeletedUntilRestore(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")

	second.SoftDelete(time.Now())
	if _, err := LinkRelated(entities, first.ID, second.ID, time.Now()); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("link to deleted error = %v", err)
	}
	if _, err := LinkRelated(entities, second.ID, first.ID, time.Now()); !errors.Is(err, ErrInvalidRelation) {
		t.Fatalf("link from deleted error = %v", err)
	}
	if len(first.RelatedTo) != 0 || len(second.RelatedTo) != 0 {
		t.Fatal("rejected link mutated relations")
	}
	second.Restore(time.Now())
	created, err := LinkRelated(entities, first.ID, second.ID, time.Now())
	if err != nil || !created {
		t.Fatalf("link after restore created = %v, error = %v", created, err)
	}
}

func TestLinkRelatedAllowsDone(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	completed := time.Now()
	second.CompletedAt = &completed
	created, err := LinkRelated(entities, first.ID, second.ID, time.Now())
	if err != nil || !created {
		t.Fatalf("link done created = %v, error = %v", created, err)
	}
}

func TestUnlinkRelated(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	bug := entityByTitle(entities, "Bug")
	if _, err := LinkRelated(entities, first.ID, second.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	removed, err := UnlinkRelated(entities, second.ID, first.ID, time.Now())
	if err != nil || !removed {
		t.Fatalf("removed = %v, error = %v", removed, err)
	}
	if len(first.RelatedTo) != 0 || len(second.RelatedTo) != 0 {
		t.Fatalf("relations after unlink: %#v %#v", first.RelatedTo, second.RelatedTo)
	}
	removed, err = UnlinkRelated(entities, first.ID, second.ID, time.Now())
	if err != nil || removed {
		t.Fatalf("repeated unlink removed = %v, error = %v", removed, err)
	}
	removed, err = UnlinkRelated(entities, first.ID, bug.ID, time.Now())
	if err != nil || removed {
		t.Fatalf("absent pair unlink removed = %v, error = %v", removed, err)
	}
	if _, err := UnlinkRelated(entities, first.ID, "BUG-01JEXAMPLE0000000000000", time.Now()); !errors.Is(err, ErrEntityNotFound) {
		t.Fatalf("unknown unlink error = %v", err)
	}
	if _, err := UnlinkRelated(entities, first.ID, first.ID, time.Now()); err != nil {
		t.Fatalf("self unlink error = %v", err)
	}
	relations, err := Related(entities, first.ID)
	if err != nil || len(relations) != 0 {
		t.Fatalf("relations = %#v, error = %v", relations, err)
	}
	if first.DependsOn != nil || second.DependsOn != nil {
		t.Fatal("unlink changed dependencies")
	}
}

func TestRelatedUnknownEntity(t *testing.T) {
	entities, _ := dependencyEntities(t)
	if _, err := Related(entities, "TSK-01JEXAMPLE00000000000000"); !errors.Is(err, ErrEntityNotFound) {
		t.Fatalf("unknown related error = %v", err)
	}
}

func TestRelatedToValidation(t *testing.T) {
	entities, _ := dependencyEntities(t)
	epic := entityByTitle(entities, "Epic")
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")

	epic.RelatedTo = []ID{first.ID}
	if err := epic.Validate(); err == nil {
		t.Fatal("epic relations accepted")
	}
	epic.RelatedTo = nil

	first.RelatedTo = []ID{first.ID}
	if err := first.Validate(); err == nil {
		t.Fatal("self relation accepted")
	}
	first.RelatedTo = nil

	if _, err := LinkRelated(entities, first.ID, second.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := first.Validate(); err != nil {
		t.Fatalf("valid relations rejected: %v", err)
	}
	clone := first.Clone()
	if !reflect.DeepEqual(clone.RelatedTo, first.RelatedTo) {
		t.Fatalf("clone relations = %#v", clone.RelatedTo)
	}
}

func TestRelationsDoNotAffectDependenciesAndStatus(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	second.SoftDelete(time.Now())
	if _, err := SetDependencies(entities, first.ID, []ID{second.ID}, time.Now()); err != nil {
		t.Fatalf("dependencies unaffected by relations setup: %v", err)
	}
	second.Restore(time.Now())
	if _, err := LinkRelated(entities, first.ID, second.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if len(first.DependsOn) != 1 || first.DependsOn[0] != second.ID {
		t.Fatalf("dependencies = %#v", first.DependsOn)
	}
	if state := EntityState(entities, second.ID); state != StateReady {
		t.Fatalf("related blocked entity state = %s", state)
	}
	if blocks := Blocks(entities, second.ID); len(blocks) != 1 {
		t.Fatalf("blocks = %#v", blocks)
	}
	if _, err := UnlinkRelated(entities, first.ID, second.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if len(first.DependsOn) != 1 {
		t.Fatalf("unlink changed dependencies: %#v", first.DependsOn)
	}
	if state := EntityState(entities, second.ID); state != StateReady {
		t.Fatalf("state after unlink = %s", state)
	}
}
