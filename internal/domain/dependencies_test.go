package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDependenciesAndBlocks(t *testing.T) {
	entities, story := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	bug := entityByTitle(entities, "Bug")
	target, _ := NewEntity(KindTask, "Target", story, time.Now())
	entities[target.ID] = target

	changed, err := SetDependencies(entities, target.ID, []ID{second.ID, first.ID, bug.ID, first.ID}, time.Now())
	if err != nil || !changed {
		t.Fatalf("changed = %v, error = %v", changed, err)
	}
	if len(target.DependsOn) != 3 {
		t.Fatalf("dependencies = %#v", target.DependsOn)
	}
	if blocks := Blocks(entities, first.ID); !reflect.DeepEqual(blocks, []ID{target.ID}) {
		t.Fatalf("blocks = %#v", blocks)
	}
	changed, err = AddDependencies(entities, target.ID, []ID{first.ID}, time.Now())
	if err != nil || changed {
		t.Fatalf("duplicate changed = %v, error = %v", changed, err)
	}
	changed, err = RemoveDependencies(entities, target.ID, []ID{second.ID}, time.Now())
	if err != nil || !changed || len(target.DependsOn) != 2 {
		t.Fatalf("remove changed = %v, dependencies = %#v, error = %v", changed, target.DependsOn, err)
	}
}

func TestDependencyValidationDoesNotMutateGraph(t *testing.T) {
	entities, story := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	third, _ := NewEntity(KindTask, "Third", story, time.Now())
	entities[third.ID] = third
	if _, err := SetDependencies(entities, first.ID, []ID{second.ID}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := SetDependencies(entities, second.ID, []ID{third.ID}, time.Now()); err != nil {
		t.Fatal(err)
	}
	before := append([]ID(nil), third.DependsOn...)
	_, err := SetDependencies(entities, third.ID, []ID{first.ID}, time.Now())
	if !errors.Is(err, ErrDependencyCycle) {
		t.Fatalf("error = %v", err)
	}
	if !reflect.DeepEqual(before, third.DependsOn) {
		t.Fatal("rejected cycle mutated graph")
	}
	if _, err := SetDependencies(entities, third.ID, []ID{third.ID}, time.Now()); !errors.Is(err, ErrDependencyCycle) {
		t.Fatalf("self dependency error = %v", err)
	}
	if _, err := SetDependencies(entities, third.ID, []ID{"BUG-01JEXAMPLE0000000000000"}, time.Now()); !errors.Is(err, ErrEntityNotFound) {
		t.Fatalf("missing dependency error = %v", err)
	}
	epic := entityByTitle(entities, "Epic")
	if _, err := SetDependencies(entities, epic.ID, []ID{first.ID}, time.Now()); !errors.Is(err, ErrInvalidDependency) {
		t.Fatalf("epic dependency error = %v", err)
	}
	if changed, err := RemoveDependencies(entities, epic.ID, []ID{first.ID}, time.Now()); changed || !errors.Is(err, ErrInvalidDependency) {
		t.Fatalf("epic dependency removal: changed = %t, error = %v", changed, err)
	}
}

func TestDependencyValidationErrorsNameEntityTitles(t *testing.T) {
	entities, story := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	third, _ := NewEntity(KindTask, "Third", story, time.Now())
	entities[third.ID] = third
	if _, err := SetDependencies(entities, first.ID, []ID{second.ID}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := SetDependencies(entities, second.ID, []ID{third.ID}, time.Now()); err != nil {
		t.Fatal(err)
	}
	cycle, err := SetDependencies(entities, third.ID, []ID{first.ID}, time.Now())
	if err == nil || cycle {
		t.Fatalf("transitive cycle accepted: changed = %t, error = %v", cycle, err)
	}
	assertErrorMessage(t, err, "adding First -> Third", third.ID, first.ID)
	self, err := SetDependencies(entities, third.ID, []ID{third.ID}, time.Now())
	if err == nil || self {
		t.Fatalf("self dependency accepted: changed = %t, error = %v", self, err)
	}
	assertErrorMessage(t, err, "Third depends on itself", third.ID)
	epic := entityByTitle(entities, "Epic")
	typeErr, err := SetDependencies(entities, first.ID, []ID{epic.ID}, time.Now())
	if err == nil || typeErr {
		t.Fatalf("container dependency accepted: changed = %t, error = %v", typeErr, err)
	}
	assertErrorMessage(t, err, "Epic has type epic", epic.ID)
}

func assertErrorMessage(t *testing.T, err error, want string, absent ...ID) {
	t.Helper()
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %q, want it to contain %q", err.Error(), want)
	}
	for _, id := range absent {
		if strings.Contains(err.Error(), string(id)) {
			t.Fatalf("error = %q must not contain raw ID %q", err.Error(), id)
		}
	}
}

func TestDeletedDependencyRemainsValid(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	first.SoftDelete(time.Now())
	if _, err := SetDependencies(entities, second.ID, []ID{first.ID}, time.Now()); err != nil {
		t.Fatalf("deleted dependency rejected: %v", err)
	}
}

func dependencyEntities(t *testing.T) (map[ID]*Entity, ID) {
	t.Helper()
	now := time.Now()
	epic, _ := NewEntity(KindEpic, "Epic", "", now)
	story, _ := NewEntity(KindStory, "Story", epic.ID, now)
	first, _ := NewEntity(KindTask, "First", story.ID, now)
	second, _ := NewEntity(KindTask, "Second", story.ID, now)
	bug, _ := NewEntity(KindBug, "Bug", first.ID, now)
	return map[ID]*Entity{
		epic.ID: epic, story.ID: story, first.ID: first, second.ID: second, bug.ID: bug,
	}, story.ID
}

func entityByTitle(entities map[ID]*Entity, title string) *Entity {
	for _, entity := range entities {
		if entity.Title == title {
			return entity
		}
	}
	return nil
}
