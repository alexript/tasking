package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

var reopenTestNow = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

func completedAncestorChain(t *testing.T) (*Service, *domain.Entity, *domain.Entity, *domain.Entity) {
	t.Helper()
	service := newTestService(t)
	ctx := context.Background()
	epic, err := service.Create(ctx, CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	subtask, err := service.Create(ctx, CreateInput{Kind: domain.KindSubtask, Title: "Subtask", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	result := "Done"
	if err := service.CompleteWithResult(ctx, subtask.ID, &result); err != nil {
		t.Fatal(err)
	}
	for _, entity := range []*domain.Entity{epic, story, task} {
		loaded, err := service.Get(entity.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !domain.IsDone(service.Entities(), entity.ID) || loaded.CompletedAt == nil {
			t.Fatalf("fixture ancestor %s is not done", entity.ID)
		}
	}
	return service, epic, story, task
}

func TestCreateLeafWorkInCompletedTaskReopensAncestors(t *testing.T) {
	for _, kind := range []domain.Kind{domain.KindBug, domain.KindSubtask} {
		t.Run(string(kind), func(t *testing.T) {
			service, epic, story, task := completedAncestorChain(t)
			before := map[domain.ID]storage.Version{}
			for _, id := range []domain.ID{epic.ID, story.ID, task.ID} {
				version, err := service.Version(id)
				if err != nil {
					t.Fatal(err)
				}
				before[id] = version
			}
			outcome, err := service.CreateWithReopen(t.Context(), CreateInput{Kind: kind, Title: "Follow-up", ParentID: task.ID})
			if err != nil {
				t.Fatal(err)
			}
			expected := []domain.ID{task.ID, story.ID, epic.ID}
			if len(outcome.Reopened) != len(expected) {
				t.Fatalf("reopened = %v, want %v", outcome.Reopened, expected)
			}
			for index, id := range expected {
				if outcome.Reopened[index] != id {
					t.Fatalf("reopened = %v, want %v", outcome.Reopened, expected)
				}
			}
			for _, id := range expected {
				loaded, err := service.Get(id)
				if err != nil {
					t.Fatal(err)
				}
				if loaded.CompletedAt != nil {
					t.Fatalf("%s kept completed_at after reopen", id)
				}
				if loaded.ReopenedAt == nil || !loaded.ReopenedAt.Equal(reopenTestNow) {
					t.Fatalf("%s reopened_at = %v, want %v", id, loaded.ReopenedAt, reopenTestNow)
				}
				version, err := service.Version(id)
				if err != nil {
					t.Fatal(err)
				}
				if version == before[id] {
					t.Fatalf("%s version did not change", id)
				}
				if state := domain.EntityState(service.Entities(), id); state != domain.StateOpen {
					t.Fatalf("%s state = %s, want open", id, state)
				}
			}
			child, err := service.Get(outcome.Entity.ID)
			if err != nil {
				t.Fatal(err)
			}
			if child.ParentID != task.ID {
				t.Fatalf("created child parent = %s", child.ParentID)
			}
			if err := service.Reload(); err != nil {
				t.Fatal(err)
			}
			stored, err := storage.ReadEntityFile(storage.EntityPath(service.Root(), task.ID))
			if err != nil {
				t.Fatal(err)
			}
			if stored.CompletedAt != nil || stored.ReopenedAt == nil {
				t.Fatalf("stored reopened task = %#v", stored)
			}
			data, err := storage.MarshalEntity(stored)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), "reopened_at: "+reopenTestNow.UTC().Format("2006-01-02T15:04:05Z")) {
				t.Fatalf("stored task markdown lacks reopen audit: %s", data)
			}
		})
	}
}

func TestCreateInCompletedTaskLeavesOpenAncestorsUntouched(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	epic, err := service.Create(ctx, CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	sibling, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Sibling", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	subtask, err := service.Create(ctx, CreateInput{Kind: domain.KindSubtask, Title: "Subtask", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	result := "Done"
	if err := service.CompleteWithResult(ctx, subtask.ID, &result); err != nil {
		t.Fatal(err)
	}
	if !domain.IsDone(service.Entities(), task.ID) {
		t.Fatal("fixture task is not done")
	}
	if domain.IsDone(service.Entities(), story.ID) {
		t.Fatal("story with an open sibling task is done")
	}
	outcome, err := service.CreateWithReopen(ctx, CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(outcome.Reopened) != 1 || outcome.Reopened[0] != task.ID {
		t.Fatalf("reopened = %v, want [%s]", outcome.Reopened, task.ID)
	}
	reopenedTask, err := service.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reopenedTask.CompletedAt != nil || reopenedTask.ReopenedAt == nil {
		t.Fatalf("reopened task = %#v", reopenedTask)
	}
	for _, entity := range []*domain.Entity{epic, story, sibling} {
		loaded, err := service.Get(entity.ID)
		if err != nil {
			t.Fatal(err)
		}
		if loaded.CompletedAt != nil || loaded.ReopenedAt != nil {
			t.Fatalf("open ancestor %s was modified: %#v", entity.ID, loaded)
		}
	}
}

func TestRepeatedCreateInReopenedTaskKeepsAudit(t *testing.T) {
	service, _, _, task := completedAncestorChain(t)
	ctx := context.Background()
	first, err := service.CreateWithReopen(ctx, CreateInput{Kind: domain.KindBug, Title: "First bug", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Reopened) != 3 {
		t.Fatalf("first reopen = %v", first.Reopened)
	}
	reopened, err := service.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	audit := *reopened.ReopenedAt
	second, err := service.CreateWithReopen(ctx, CreateInput{Kind: domain.KindBug, Title: "Second bug", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Reopened) != 0 {
		t.Fatalf("second create reopened = %v", second.Reopened)
	}
	loaded, err := service.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ReopenedAt == nil || !loaded.ReopenedAt.Equal(audit) {
		t.Fatalf("reopened_at changed on repeat: %v -> %v", audit, loaded.ReopenedAt)
	}
}

func TestCreateUnderCompletedStoryStillRejected(t *testing.T) {
	service, _, story, _ := completedAncestorChain(t)
	if _, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID}); !errors.Is(err, domain.ErrInvalidParent) {
		t.Fatalf("task under done story error = %v", err)
	}
}

func TestCreateUnderHiddenParentStillRejected(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	epic, err := service.Create(ctx, CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Doomed", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Delete(ctx, story.ID); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []domain.Kind{domain.KindTask, domain.KindBug} {
		if _, err := service.Create(ctx, CreateInput{Kind: kind, Title: "Under deleted", ParentID: story.ID}); !errors.Is(err, domain.ErrInvalidParent) {
			t.Fatalf("%s under deleted parent error = %v", kind, err)
		}
	}
}
