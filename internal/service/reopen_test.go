package service

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestExplicitContainerReopenAndNewWorkCompletion(t *testing.T) {
	for _, kind := range []domain.Kind{domain.KindEpic, domain.KindStory, domain.KindTask} {
		t.Run(string(kind), func(t *testing.T) {
			service := newTestService(t)
			current := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
			service.now = func() time.Time { return current }
			epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
			story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
			task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
			subtask, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindSubtask, Title: "Subtask", ParentID: task.ID})
			current = current.Add(time.Hour)
			result := "Initial work verified"
			if err := service.CompleteWithResult(t.Context(), subtask.ID, &result); err != nil {
				t.Fatal(err)
			}
			chain := []*domain.Entity{epic, story, task, subtask}
			targetIndex := map[domain.Kind]int{domain.KindEpic: 0, domain.KindStory: 1, domain.KindTask: 2}[kind]
			target := chain[targetIndex]
			reopenedAt := current.Add(time.Hour)
			current = reopenedAt
			if err := service.Reopen(t.Context(), target.ID); err != nil {
				t.Fatal(err)
			}
			for index := 0; index <= targetIndex; index++ {
				entity, _ := service.Get(chain[index].ID)
				if entity.CompletedAt != nil || entity.ReopenedAt == nil || !entity.ReopenedAt.Equal(reopenedAt) {
					t.Fatalf("reopened ancestor %s = %#v", entity.ID, entity)
				}
			}
			loaded, _ := service.Get(target.ID)
			if domain.IsDone(service.Entities(), target.ID) || domain.EntityState(service.Entities(), target.ID) != domain.StateOpen {
				t.Fatalf("explicitly reopened %s state = %s", kind, domain.EntityState(service.Entities(), target.ID))
			}
			version, _ := service.Version(target.ID)
			current = current.Add(time.Hour)
			if err := service.Reopen(t.Context(), target.ID); err != nil {
				t.Fatal(err)
			}
			unchangedVersion, _ := service.Version(target.ID)
			loaded, _ = service.Get(target.ID)
			if unchangedVersion != version || !loaded.ReopenedAt.Equal(reopenedAt) {
				t.Fatalf("idempotent reopen changed entity = %#v", loaded)
			}

			current = current.Add(time.Hour)
			var leaf *domain.Entity
			var err error
			switch kind {
			case domain.KindTask:
				leaf, err = service.Create(t.Context(), CreateInput{Kind: domain.KindBug, Title: "New bug", ParentID: target.ID})
			case domain.KindStory:
				leaf, err = service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "New task", ParentID: target.ID})
			case domain.KindEpic:
				var newStory, newTask *domain.Entity
				newStory, err = service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "New story", ParentID: target.ID})
				if err == nil {
					newTask, err = service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "New task", ParentID: newStory.ID})
				}
				if err == nil {
					leaf, err = service.Create(t.Context(), CreateInput{Kind: domain.KindBug, Title: "New bug", ParentID: newTask.ID})
				}
			}
			if err != nil {
				t.Fatalf("create work under reopened %s: %v", kind, err)
			}
			current = current.Add(time.Hour)
			if leaf.Kind == domain.KindBug {
				result = "New work verified"
				err = service.CompleteWithResult(t.Context(), leaf.ID, &result)
			} else {
				err = service.Complete(t.Context(), leaf.ID)
			}
			if err != nil {
				t.Fatal(err)
			}
			loaded, _ = service.Get(target.ID)
			if loaded.CompletedAt == nil || !loaded.CompletedAt.After(reopenedAt) || loaded.ReopenedAt == nil || !loaded.ReopenedAt.Equal(reopenedAt) {
				t.Fatalf("recompleted %s timestamps = %#v", kind, loaded)
			}
			stored, err := storage.ReadEntityFile(storage.EntityPath(service.Root(), target.ID))
			if err != nil || stored.ReopenedAt == nil || !stored.ReopenedAt.Equal(reopenedAt) || stored.CompletedAt == nil {
				t.Fatalf("stored %s = %#v, %v", kind, stored, err)
			}
		})
	}
}

func TestChildReopenPersistsAncestorAudit(t *testing.T) {
	service := newTestService(t)
	current := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return current }
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	bug, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: task.ID})
	current = current.Add(time.Hour)
	result := "Fixed"
	if err := service.CompleteWithResult(t.Context(), bug.ID, &result); err != nil {
		t.Fatal(err)
	}
	reopenedAt := current.Add(time.Hour)
	current = reopenedAt
	if err := service.Reopen(t.Context(), bug.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []domain.ID{epic.ID, story.ID, task.ID, bug.ID} {
		entity, _ := service.Get(id)
		if entity.CompletedAt != nil || entity.ReopenedAt == nil || !entity.ReopenedAt.Equal(reopenedAt) {
			t.Fatalf("entity %s audit = %#v", id, entity)
		}
		stored, err := storage.ReadEntityFile(storage.EntityPath(service.Root(), id))
		if err != nil || stored.ReopenedAt == nil || !stored.ReopenedAt.Equal(reopenedAt) {
			t.Fatalf("stored entity %s = %#v, %v", id, stored, err)
		}
	}
}

func TestReopenComputedDoneWithoutMarker(t *testing.T) {
	service := newTestService(t)
	current := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return current }
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	current = current.Add(time.Hour)
	if err := service.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	computed, _ := service.Get(story.ID)
	computed.CompletedAt = nil
	if _, err := storage.WriteEntityAtomic(service.Root(), computed, nil); err != nil {
		t.Fatal(err)
	}
	if err := service.Reload(); err != nil {
		t.Fatal(err)
	}
	if !domain.IsDone(service.Entities(), story.ID) {
		t.Fatal("fixture container is not computed done")
	}
	before, _ := service.Version(story.ID)
	reopenedAt := current.Add(time.Hour)
	current = reopenedAt
	if err := service.Reopen(t.Context(), story.ID); err != nil {
		t.Fatal(err)
	}
	loaded, _ := service.Get(story.ID)
	after, _ := service.Version(story.ID)
	if loaded.ReopenedAt == nil || !loaded.ReopenedAt.Equal(reopenedAt) || loaded.CompletedAt != nil || before == after {
		t.Fatalf("computed-done reopen = %#v", loaded)
	}
	stored, err := storage.ReadEntityFile(storage.EntityPath(service.Root(), story.ID))
	if err != nil || stored.ReopenedAt == nil || !stored.ReopenedAt.Equal(reopenedAt) {
		t.Fatalf("stored computed-done reopen = %#v, %v", stored, err)
	}
}

func TestUnrelatedStructuralOperationsPreserveExplicitReopen(t *testing.T) {
	for _, operation := range []string{"create", "complete", "move", "delete", "restore"} {
		t.Run(operation, func(t *testing.T) {
			service := newTestService(t)
			current := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
			service.now = func() time.Time { return current }
			epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
			story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
			task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
			subtask, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindSubtask, Title: "Subtask", ParentID: task.ID})
			otherEpic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Other epic"})
			otherStory, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Other story", ParentID: otherEpic.ID})
			otherSecondStory, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Other second story", ParentID: otherEpic.ID})
			otherTask, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Other task", ParentID: otherStory.ID})
			otherDeleted, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Other deleted", ParentID: otherStory.ID})
			if err := service.Delete(t.Context(), otherDeleted.ID); err != nil {
				t.Fatal(err)
			}
			current = current.Add(time.Hour)
			result := "Done"
			if err := service.CompleteWithResult(t.Context(), subtask.ID, &result); err != nil {
				t.Fatal(err)
			}
			reopenedAt := current.Add(time.Hour)
			current = reopenedAt
			if err := service.Reopen(t.Context(), task.ID); err != nil {
				t.Fatal(err)
			}
			ids := []domain.ID{epic.ID, story.ID, task.ID}
			versions := map[domain.ID]storage.Version{}
			contents := map[domain.ID][]byte{}
			for _, id := range ids {
				versions[id], _ = service.Version(id)
				data, err := os.ReadFile(storage.EntityPath(service.Root(), id))
				if err != nil {
					t.Fatal(err)
				}
				contents[id] = data
			}
			current = current.Add(time.Hour)
			var err error
			switch operation {
			case "create":
				_, err = service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Unrelated epic"})
			case "complete":
				err = service.Complete(t.Context(), otherTask.ID)
			case "move":
				err = service.Move(t.Context(), otherTask.ID, otherSecondStory.ID)
			case "delete":
				err = service.Delete(t.Context(), otherTask.ID)
			case "restore":
				err = service.Restore(t.Context(), otherDeleted.ID)
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range ids {
				entity, _ := service.Get(id)
				version, _ := service.Version(id)
				data, readErr := os.ReadFile(storage.EntityPath(service.Root(), id))
				if readErr != nil || entity.CompletedAt != nil || entity.ReopenedAt == nil || !entity.ReopenedAt.Equal(reopenedAt) || version != versions[id] || !bytes.Equal(data, contents[id]) {
					t.Fatalf("unrelated %s changed reopened entity %s = %#v", operation, id, entity)
				}
			}
		})
	}
}

func TestCompletedChildResultEditPreservesExplicitReopen(t *testing.T) {
	service := newTestService(t)
	current := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return current }
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	subtask, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindSubtask, Title: "Subtask", ParentID: task.ID})
	current = current.Add(time.Hour)
	result := "Initial result"
	if err := service.CompleteWithResult(t.Context(), subtask.ID, &result); err != nil {
		t.Fatal(err)
	}
	reopenedAt := current.Add(time.Hour)
	current = reopenedAt
	if err := service.Reopen(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	ids := []domain.ID{epic.ID, story.ID, task.ID}
	versions := map[domain.ID]storage.Version{}
	contents := map[domain.ID][]byte{}
	for _, id := range ids {
		versions[id], _ = service.Version(id)
		data, err := os.ReadFile(storage.EntityPath(service.Root(), id))
		if err != nil {
			t.Fatal(err)
		}
		contents[id] = data
	}
	current = current.Add(time.Hour)
	result = "Clarified result without a new completion"
	if err := service.CompleteWithResult(t.Context(), subtask.ID, &result); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		entity, _ := service.Get(id)
		version, _ := service.Version(id)
		data, err := os.ReadFile(storage.EntityPath(service.Root(), id))
		if err != nil || entity.CompletedAt != nil || entity.ReopenedAt == nil || !entity.ReopenedAt.Equal(reopenedAt) || version != versions[id] || !bytes.Equal(data, contents[id]) {
			t.Fatalf("result-only edit changed reopened entity %s = %#v", id, entity)
		}
	}
}

func TestReopenDeletedNeverCompletedEntityIsNoOp(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	if err := service.Delete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	before, _ := service.Version(task.ID)
	path := storage.EntityPath(service.Root(), task.ID)
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Reopen(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	entity, _ := service.Get(task.ID)
	after, _ := service.Version(task.ID)
	data, err := os.ReadFile(path)
	if err != nil || entity.ReopenedAt != nil || before != after || !bytes.Equal(contents, data) {
		t.Fatalf("deleted never-completed reopen = %#v", entity)
	}
}

func TestMoveChildUnderExplicitlyReopenedTask(t *testing.T) {
	service := newTestService(t)
	current := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return current }
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	subtask, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindSubtask, Title: "Subtask", ParentID: task.ID})
	otherStory, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Other story", ParentID: epic.ID})
	otherTask, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Other task", ParentID: otherStory.ID})
	bug, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: otherTask.ID})
	current = current.Add(time.Hour)
	result := "Done"
	if err := service.CompleteWithResult(t.Context(), subtask.ID, &result); err != nil {
		t.Fatal(err)
	}
	current = current.Add(time.Hour)
	if err := service.Reopen(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.Move(t.Context(), bug.ID, task.ID); err != nil {
		t.Fatalf("move under explicitly reopened task: %v", err)
	}
	moved, _ := service.Get(bug.ID)
	if moved.ParentID != task.ID {
		t.Fatalf("moved bug = %#v", moved)
	}
}
