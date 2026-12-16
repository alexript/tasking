package domain

import (
	"errors"
	"testing"
	"time"
)

func TestDependencyReadinessAndCompletion(t *testing.T) {
	entities, storyID := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	bug := entityByTitle(entities, "Bug")
	target, _ := NewEntity(KindTask, "Target", storyID, time.Now())
	entities[target.ID] = target
	if _, err := SetDependencies(entities, target.ID, []ID{first.ID, second.ID, bug.ID}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := EntityState(entities, target.ID); got != StateBlocked {
		t.Fatalf("initial state = %s", got)
	}
	if err := Complete(entities, target.ID, time.Now()); !errors.Is(err, ErrEntityBlocked) {
		t.Fatalf("blocked completion error = %v", err)
	}
	if err := Complete(entities, bug.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if !IsDone(entities, first.ID) {
		t.Fatal("task did not complete automatically after its bug")
	}
	if err := Complete(entities, second.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := EntityState(entities, target.ID); got != StateReady {
		t.Fatalf("ready state = %s", got)
	}
	if err := Complete(entities, target.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := EntityState(entities, target.ID); got != StateDone {
		t.Fatalf("done state = %s", got)
	}
}

func TestEntityStateReadiness(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	bug := entityByTitle(entities, "Bug")
	if got := EntityState(entities, second.ID); got != StateReady {
		t.Fatalf("leaf without dependencies = %s", got)
	}
	if got := EntityState(entities, first.ID); got != StateOpen {
		t.Fatalf("task with active child = %s", got)
	}
	second.DependsOn = []ID{bug.ID}
	if got := EntityState(entities, second.ID); got != StateBlocked {
		t.Fatalf("unfinished dependency = %s", got)
	}
	if err := Complete(entities, bug.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := EntityState(entities, second.ID); got != StateReady {
		t.Fatalf("completed dependency = %s", got)
	}
	if err := Reopen(entities, bug.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	bug.SoftDelete(time.Now())
	if got := EntityState(entities, second.ID); got != StateReady {
		t.Fatalf("deleted dependency = %s", got)
	}
	if got := EntityState(entities, first.ID); got != StateReady {
		t.Fatalf("task with deleted child = %s", got)
	}
}

func TestParentCompletionAndReopen(t *testing.T) {
	now := time.Now()
	epic, _ := NewEntity(KindEpic, "Epic", "", now)
	story, _ := NewEntity(KindStory, "Story", epic.ID, now)
	task, _ := NewEntity(KindTask, "Task", story.ID, now)
	subtask, _ := NewEntity(KindSubtask, "Subtask", task.ID, now)
	bug, _ := NewEntity(KindBug, "Bug", task.ID, now)
	entities := map[ID]*Entity{epic.ID: epic, story.ID: story, task.ID: task, subtask.ID: subtask, bug.ID: bug}
	if IsDone(entities, epic.ID) || IsDone(entities, story.ID) {
		t.Fatal("empty containers are done")
	}
	if err := Complete(entities, task.ID, now); !errors.Is(err, ErrNotManuallyCompletable) {
		t.Fatalf("container completion error = %v", err)
	}
	if err := Complete(entities, subtask.ID, now); err != nil {
		t.Fatal(err)
	}
	if err := Complete(entities, bug.ID, now); err != nil {
		t.Fatal(err)
	}
	for id := range entities {
		if !IsDone(entities, id) {
			t.Fatalf("entity %s is not done", id)
		}
	}
	if err := Reopen(entities, subtask.ID, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	for id := range entities {
		if id == bug.ID {
			continue
		}
		if IsDone(entities, id) {
			t.Fatalf("entity %s stayed done after child reopen", id)
		}
	}
}

func TestDeletedAndMissingDependencies(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	second.DependsOn = []ID{first.ID, "BUG-01JEXAMPLE0000000000000"}
	if got := EntityState(entities, second.ID); got != StateBlocked {
		t.Fatalf("missing dependency state = %s", got)
	}
	second.DependsOn = []ID{first.ID}
	first.SoftDelete(time.Now())
	if got := EntityState(entities, second.ID); got != StateReady {
		t.Fatalf("deleted dependency state = %s", got)
	}
}

func TestDeletedChildrenAreExcluded(t *testing.T) {
	entities, _ := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	bug := entityByTitle(entities, "Bug")
	bug.SoftDelete(time.Now())
	if err := Complete(entities, first.ID, time.Now()); err != nil {
		t.Fatalf("task with deleted child was not completable: %v", err)
	}
}
