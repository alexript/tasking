package service

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)
	priority := int64(10)
	epic, err := service.Create(ctx, CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Task", Description: "Body", Priority: &priority, ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	bug, err := service.Create(ctx, CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(service.Ready()); got != 1 {
		t.Fatalf("ready count = %d, want only bug; container task must be excluded", got)
	}

	version, err := service.Version(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	title := "Updated"
	description := "Updated body"
	if err := service.Update(ctx, task.ID, UpdateInput{Title: &title, Description: &description, ExpectedVersion: &version}); err != nil {
		t.Fatal(err)
	}
	if err := service.Update(ctx, task.ID, UpdateInput{Title: &title, ExpectedVersion: &version}); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale version error = %v", err)
	}
	loaded, _ := service.Get(task.ID)
	loaded.Title = "Local mutation"
	again, _ := service.Get(task.ID)
	if again.Title != "Updated" || again.Description != "Updated body\n" {
		t.Fatalf("stored entity = %#v", again)
	}

	secondStory, _ := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Second story", ParentID: epic.ID})
	if err := service.Move(ctx, task.ID, secondStory.ID); err != nil {
		t.Fatal(err)
	}
	secondTask, _ := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Second task", ParentID: secondStory.ID})
	if err := service.AddDependencies(ctx, secondTask.ID, []domain.ID{task.ID}); err != nil {
		t.Fatal(err)
	}
	if err := service.AddDependencies(ctx, task.ID, []domain.ID{secondTask.ID}); !errors.Is(err, domain.ErrDependencyCycle) {
		t.Fatalf("cycle error = %v", err)
	}
	if err := service.RemoveDependencies(ctx, secondTask.ID, []domain.ID{task.ID}); err != nil {
		t.Fatal(err)
	}

	if err := service.Complete(ctx, bug.ID); err != nil {
		t.Fatal(err)
	}
	loaded, _ = service.Get(task.ID)
	if !domain.IsDone(service.Entities(), loaded.ID) {
		t.Fatal("parent task did not complete after bug")
	}
	if err := service.Reopen(ctx, bug.ID); err != nil {
		t.Fatal(err)
	}
	if domain.IsDone(service.Entities(), task.ID) {
		t.Fatal("parent task stayed done after reopen")
	}
	if got := len(service.Ready()); got != 2 {
		t.Fatalf("ready count = %d, want bug and second task", got)
	}

	if err := service.Delete(ctx, secondStory.ID); err != nil {
		t.Fatal(err)
	}
	if len(service.Tree(secondStory.ID)) != 0 || len(service.Tree(task.ID)) != 0 {
		t.Fatal("deleted branch is visible")
	}
	if err := service.Restore(ctx, secondStory.ID); err != nil {
		t.Fatal(err)
	}
	if len(service.Tree(secondStory.ID)) != 1 {
		t.Fatal("restored branch is hidden")
	}
	if roots := service.Tree(""); len(roots) != 1 || roots[0].Entity.ID != epic.ID {
		t.Fatalf("roots = %#v", roots)
	}
}

func TestServiceRejectsInvalidHierarchyWithoutCreatingFile(t *testing.T) {
	service := newTestService(t)
	epic, err := service.Create(context.Background(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.Create(context.Background(), CreateInput{Kind: domain.KindTask, Title: "Wrong", ParentID: epic.ID})
	if err == nil {
		t.Fatal("expected parent validation error")
	}
	if got := len(service.Entities()); got != 1 {
		t.Fatalf("entity count = %d", got)
	}
}

func TestServiceValidateReportsExternalDamage(t *testing.T) {
	service := newTestService(t)
	epic, err := service.Create(context.Background(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storage.EntityPath(service.Root(), epic.ID), []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err := service.Validate()
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) == 0 || issues[0].Code != "parse" {
		t.Fatalf("issues = %#v", issues)
	}
	if err := service.Delete(context.Background(), epic.ID); !errors.Is(err, ErrInvalidProject) {
		t.Fatalf("write to invalid project error = %v", err)
	}
}

func newTestService(t *testing.T) *Service {
	t.Helper()
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	service, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time {
		return time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	}
	return service
}
