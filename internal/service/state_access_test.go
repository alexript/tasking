package service

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestServiceStateAccessMatchesDomain(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()
	result := "Done"

	epic, err := service.Create(ctx, CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	first, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "First", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	bug, err := service.Create(ctx, CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: first.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.SetDependencies(ctx, second.ID, []domain.ID{first.ID}); err != nil {
		t.Fatal(err)
	}
	assertServiceStatesMatchDomain(t, service)

	if err := service.CompleteWithResult(ctx, bug.ID, &result); err != nil {
		t.Fatal(err)
	}
	assertServiceStatesMatchDomain(t, service)

	if err := service.Complete(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	assertServiceStatesMatchDomain(t, service)
	if got := service.EntityState(second.ID); got != domain.StateReady {
		t.Fatalf("state of unblocked task = %s, want ready", got)
	}
	if got := service.BlockedBy(first.ID); len(got) != 1 || got[0] != second.ID {
		t.Fatalf("blocked by first = %#v, want [%s]", got, second.ID)
	}

	if err := service.Complete(ctx, second.ID); err != nil {
		t.Fatal(err)
	}
	assertServiceStatesMatchDomain(t, service)
	if !service.IsDone(story.ID) || !service.IsDone(epic.ID) {
		t.Fatal("ancestors must be done after completing all children")
	}

	if err := service.Reopen(ctx, story.ID); err != nil {
		t.Fatal(err)
	}
	assertServiceStatesMatchDomain(t, service)
	if service.IsDone(story.ID) {
		t.Fatal("reopened story must not be done")
	}

	if err := service.Delete(ctx, epic.ID); err != nil {
		t.Fatal(err)
	}
	assertServiceStatesMatchDomain(t, service)
	if !service.IsHidden(first.ID) || service.EntityState(first.ID) != domain.StateDeleted {
		t.Fatalf("descendant of deleted epic: hidden=%v state=%s", service.IsHidden(first.ID), service.EntityState(first.ID))
	}

	if err := service.Restore(ctx, epic.ID); err != nil {
		t.Fatal(err)
	}
	assertServiceStatesMatchDomain(t, service)
	if service.IsHidden(first.ID) {
		t.Fatal("descendant of restored epic must not be hidden")
	}
}

func TestServiceApplyExternalUpdatesDerivedStates(t *testing.T) {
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
	dependency, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Dependency", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	dependent, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Dependent", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.SetDependencies(ctx, dependent.ID, []domain.ID{dependency.ID}); err != nil {
		t.Fatal(err)
	}
	if service.EntityState(dependent.ID) != domain.StateBlocked {
		t.Fatalf("dependent state = %s, want blocked", service.EntityState(dependent.ID))
	}

	completed := dependency.Clone()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	completed.CompletedAt = &now
	service.ApplyExternal(storage.WatchEvent{Entity: completed, Version: storage.Version{}})
	assertServiceStatesMatchDomain(t, service)
	if service.EntityState(dependent.ID) != domain.StateReady {
		t.Fatalf("dependent state after external completion = %s, want ready", service.EntityState(dependent.ID))
	}

	path := storage.EntityPath(service.Root(), epic.ID)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	service.ApplyExternal(storage.WatchEvent{Path: path, Removed: true})
	assertServiceStatesMatchDomain(t, service)
	if service.EntityState(epic.ID) != domain.StateDeleted {
		t.Fatalf("state of externally removed epic = %s, want deleted", service.EntityState(epic.ID))
	}
}

func assertServiceStatesMatchDomain(t *testing.T, service *Service) {
	t.Helper()
	entities := service.Entities()
	for id := range entities {
		if want, got := domain.EntityState(entities, id), service.EntityState(id); want != got {
			t.Fatalf("state of %s = %s, want %s", id, got, want)
		}
		if want, got := domain.IsDone(entities, id), service.IsDone(id); want != got {
			t.Fatalf("done of %s = %v, want %v", id, got, want)
		}
		if want, got := domain.IsHidden(id, entities), service.IsHidden(id); want != got {
			t.Fatalf("hidden of %s = %v, want %v", id, got, want)
		}
		if want, got := domain.Blocks(entities, id), service.BlockedBy(id); len(want) != len(got) {
			t.Fatalf("blocks of %s = %#v, want %#v", id, got, want)
		}
	}
}
