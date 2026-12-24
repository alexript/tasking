package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/l10n"
)

func TestDependencyReadinessAndCompletion(t *testing.T) {
	entities, storyID := dependencyEntities(t)
	first := entityByTitle(entities, "First")
	second := entityByTitle(entities, "Second")
	bug := entityByTitle(entities, "Bug")
	bug.Result = "Fixed"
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
	bug.Result = "Fixed"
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
	if _, err := Reopen(entities, bug.ID, time.Now()); err != nil {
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
	subtask.Result = "Implemented"
	bug.Result = "Fixed"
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
	if _, err := Reopen(entities, subtask.ID, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	reopenedAt := now.Add(time.Hour)
	for id, entity := range entities {
		if id == bug.ID {
			continue
		}
		if IsDone(entities, id) {
			t.Fatalf("entity %s stayed done after child reopen", id)
		}
		if entity.ReopenedAt == nil || !entity.ReopenedAt.Equal(reopenedAt) {
			t.Fatalf("entity %s reopened_at = %v", id, entity.ReopenedAt)
		}
	}
	recompletedAt := reopenedAt.Add(time.Hour)
	if err := Complete(entities, subtask.ID, recompletedAt); err != nil {
		t.Fatal(err)
	}
	if subtask.CompletedAt == nil || !subtask.CompletedAt.Equal(recompletedAt) || subtask.ReopenedAt == nil || !subtask.ReopenedAt.Equal(reopenedAt) {
		t.Fatalf("recompleted subtask timestamps = %#v", subtask)
	}
}

func TestExplicitContainerReopenWaitsForNewCompletion(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	story, _ := NewEntity(KindStory, "Story", "EPI-01JEXAMPLE0000000000000", now)
	task, _ := NewEntity(KindTask, "Task", story.ID, now)
	subtask, _ := NewEntity(KindSubtask, "Subtask", task.ID, now)
	subtask.Result = "Implemented"
	entities := map[ID]*Entity{story.ID: story, task.ID: task, subtask.ID: subtask}
	if err := Complete(entities, subtask.ID, now); err != nil {
		t.Fatal(err)
	}
	task.CompletedAt = &now
	reopenedAt := now.Add(time.Hour)
	if _, err := Reopen(entities, task.ID, reopenedAt); err != nil {
		t.Fatal(err)
	}
	if IsDone(entities, task.ID) || EntityState(entities, task.ID) != StateOpen {
		t.Fatalf("explicitly reopened task state = %s", EntityState(entities, task.ID))
	}
	if _, err := Reopen(entities, task.ID, reopenedAt.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if !task.ReopenedAt.Equal(reopenedAt) {
		t.Fatalf("idempotent reopen changed timestamp = %v", task.ReopenedAt)
	}
	newCompletion := reopenedAt.Add(time.Hour)
	subtask.CompletedAt = &newCompletion
	if !IsDone(entities, task.ID) {
		t.Fatal("task stayed open after a descendant completed after reopened_at")
	}
}

func TestReopenComputedDoneContainerWithoutMarker(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	story, _ := NewEntity(KindStory, "Story", "EPI-01JEXAMPLE0000000000000", now)
	task, _ := NewEntity(KindTask, "Task", story.ID, now)
	entities := map[ID]*Entity{story.ID: story, task.ID: task}
	if err := Complete(entities, task.ID, now); err != nil {
		t.Fatal(err)
	}
	if story.CompletedAt != nil || !IsDone(entities, story.ID) {
		t.Fatal("fixture is not computed done with a nil marker")
	}
	reopenedAt := now.Add(time.Hour)
	if _, err := Reopen(entities, story.ID, reopenedAt); err != nil {
		t.Fatal(err)
	}
	if story.ReopenedAt == nil || !story.ReopenedAt.Equal(reopenedAt) || IsDone(entities, story.ID) {
		t.Fatalf("computed-done story reopen = %#v", story)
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

func TestCompleteRefusalNamesUnfinishedChildren(t *testing.T) {
	locale := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(locale) })
	if err := l10n.SetLocale("en-US"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	epic, _ := NewEntity(KindEpic, "Epic", "", now)
	story, _ := NewEntity(KindStory, "Story", epic.ID, now)
	task, _ := NewEntity(KindTask, "Task", story.ID, now)
	entities := map[ID]*Entity{epic.ID: epic, story.ID: story, task.ID: task}
	if err := Complete(entities, story.ID, now); !errors.Is(err, ErrNotManuallyCompletable) {
		t.Fatalf("container completion error = %v", err)
	} else if !strings.Contains(err.Error(), string(task.ID)) || !strings.Contains(err.Error(), "unfinished children") {
		t.Fatalf("refusal does not name the unfinished child: %v", err)
	}
	emptyEpic, _ := NewEntity(KindEpic, "Empty epic", "", now)
	entities[emptyEpic.ID] = emptyEpic
	if err := Complete(entities, emptyEpic.ID, now); !errors.Is(err, ErrNotManuallyCompletable) {
		t.Fatalf("empty epic completion error = %v", err)
	} else if strings.Contains(err.Error(), string(emptyEpic.ID)) || !strings.Contains(err.Error(), "automatically") {
		t.Fatalf("empty epic refusal = %v", err)
	}
}
