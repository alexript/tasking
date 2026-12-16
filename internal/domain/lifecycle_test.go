package domain

import (
	"testing"
	"time"
)

func TestSoftDeleteHidesBranchWithoutCascadingMarkers(t *testing.T) {
	now := time.Now()
	epic, _ := NewEntity(KindEpic, "Epic", "", now)
	story, _ := NewEntity(KindStory, "Story", epic.ID, now)
	task, _ := NewEntity(KindTask, "Task", story.ID, now)
	other, _ := NewEntity(KindTask, "Other", story.ID, now)
	entities := map[ID]*Entity{epic.ID: epic, story.ID: story, task.ID: task, other.ID: other}

	if !task.SoftDelete(now.Add(time.Minute)) {
		t.Fatal("first deletion did not change entity")
	}
	if task.SoftDelete(now.Add(2 * time.Minute)) {
		t.Fatal("second deletion changed entity")
	}
	if !story.SoftDelete(now.Add(3 * time.Minute)) {
		t.Fatal("parent deletion did not change entity")
	}
	for id := range entities {
		if !IsHidden(id, entities) && id != epic.ID {
			t.Fatalf("entity %s is visible", id)
		}
	}
	if other.DeletedAt != nil {
		t.Fatal("parent deletion cascaded marker to child")
	}
	if len(VisibleEntities(entities)) != 1 {
		t.Fatal("only epic should remain visible")
	}

	if !story.Restore(now.Add(4 * time.Minute)) {
		t.Fatal("restore did not change entity")
	}
	if IsHidden(other.ID, entities) {
		t.Fatal("independent child did not reappear")
	}
	if !IsHidden(task.ID, entities) {
		t.Fatal("individually deleted child became visible")
	}
	if story.Restore(now.Add(5 * time.Minute)) {
		t.Fatal("second restore changed entity")
	}
	if task.Restore(now.Add(6 * time.Minute)); IsHidden(task.ID, entities) {
		t.Fatal("restored child is hidden")
	}
}

func TestIsHiddenDetectsParentCycle(t *testing.T) {
	first, _ := NewEntity(KindTask, "First", "STO-01JEXAMPLE0000000000000", time.Now())
	second, _ := NewEntity(KindTask, "Second", first.ID, time.Now())
	first.ParentID = second.ID
	entities := map[ID]*Entity{first.ID: first, second.ID: second}
	if !IsHidden(first.ID, entities) {
		t.Fatal("cycle was not hidden")
	}
}
