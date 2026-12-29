package service

import (
	"bytes"
	"errors"
	"os"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func completeLeaf(t *testing.T, service *Service, id domain.ID) {
	t.Helper()
	result := "Done"
	if err := service.CompleteWithResult(t.Context(), id, &result); err != nil {
		t.Fatal(err)
	}
}

func TestResultPersistenceAndRequiredMCPCompletion(t *testing.T) {
	entityService := newTestService(t)
	epic, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	initial := "Created result"
	task, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID, Result: &initial})
	if err != nil || task.Result != initial {
		t.Fatalf("created task = %#v, %v", task, err)
	}
	updated := "## Result\n\nImplemented and verified."
	if err := entityService.Update(t.Context(), task.ID, UpdateInput{Result: &updated}); err != nil {
		t.Fatal(err)
	}
	stored, err := storage.ReadEntityFile(storage.EntityPath(entityService.Root(), task.ID))
	if err != nil || stored.Result != updated {
		t.Fatalf("stored result = %q, %v", stored.Result, err)
	}

	bug, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(entityService.Root(), bug.ID)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := entityService.CompleteWithResult(t.Context(), bug.ID, nil); !errors.Is(err, domain.ErrResultRequired) {
		t.Fatalf("missing result error = %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("failed completion changed file: %v", err)
	}
	loaded, _ := entityService.Get(bug.ID)
	if loaded.CompletedAt != nil || domain.EntityState(entityService.Entities(), bug.ID) == domain.StateDone {
		t.Fatalf("failed completion changed entity = %#v", loaded)
	}

	fixed := "Fixed nil handling; service and protocol tests pass."
	if err := entityService.CompleteWithResult(t.Context(), bug.ID, &fixed); err != nil {
		t.Fatal(err)
	}
	loaded, _ = entityService.Get(bug.ID)
	if loaded.CompletedAt == nil || loaded.Result != fixed {
		t.Fatalf("completed bug = %#v", loaded)
	}
	short := "Done"
	if err := entityService.CompleteWithResult(t.Context(), bug.ID, &short); err != nil {
		t.Fatal(err)
	}
	loaded, _ = entityService.Get(bug.ID)
	if loaded.Result != fixed {
		t.Fatalf("repeated completion replaced result = %q", loaded.Result)
	}
	if err := entityService.Reopen(t.Context(), bug.ID); err != nil {
		t.Fatal(err)
	}
	blank := " \n\t"
	if err := entityService.Update(t.Context(), bug.ID, UpdateInput{Result: &blank}); err != nil {
		t.Fatal(err)
	}
	if err := entityService.CompleteWithResult(t.Context(), bug.ID, nil); !errors.Is(err, domain.ErrResultRequired) {
		t.Fatalf("reopened completion error = %v", err)
	}
	if err := entityService.CompleteWithResult(t.Context(), bug.ID, &fixed); err != nil {
		t.Fatal(err)
	}

	preserved, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindBug, Title: "Preserved result", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	detailed := "## Implementation\n\nDetailed result must survive completion."
	if err := entityService.Update(t.Context(), preserved.ID, UpdateInput{Result: &detailed}); err != nil {
		t.Fatal(err)
	}
	if err := entityService.CompleteWithResult(t.Context(), preserved.ID, &short); err != nil {
		t.Fatal(err)
	}
	loaded, _ = entityService.Get(preserved.ID)
	if loaded.CompletedAt == nil || loaded.Result != detailed {
		t.Fatalf("completion with existing result = %#v", loaded)
	}
}
