package service

import (
	"errors"
	"sync"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestDocumentsLifecycleIsolationAndEntityCompletion(t *testing.T) {
	entityService := newTestService(t)
	epic, _ := entityService.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	secondStory, _ := entityService.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Second story", ParentID: epic.ID})
	task, _ := entityService.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	subtask, _ := entityService.Create(t.Context(), CreateInput{Kind: domain.KindSubtask, Title: "Subtask", ParentID: task.ID})
	bug, _ := entityService.Create(t.Context(), CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: task.ID})
	entities := []*domain.Entity{epic, story, task, subtask, bug}
	for _, entity := range entities {
		document, err := entityService.CreateDocument(t.Context(), DocumentCreateInput{EntityID: entity.ID, Title: "Notes for " + entity.Title, Content: "# " + entity.Title})
		if err != nil || document.EntityID != entity.ID {
			t.Fatalf("document for %s = %#v, %v", entity.Kind, document, err)
		}
		if got := len(entityService.ListDocuments(entity.ID)); got != 1 {
			t.Fatalf("documents for %s = %d", entity.ID, got)
		}
	}
	first, err := entityService.CreateDocument(t.Context(), DocumentCreateInput{EntityID: task.ID, Title: "Research", Content: "Initial"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := entityService.CreateDocument(t.Context(), DocumentCreateInput{EntityID: task.ID, Title: "Specification", Content: "Second"})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(entityService.ListDocuments(task.ID)); got != 3 {
		t.Fatalf("task document count = %d", got)
	}
	if results := entityService.Search(SearchInput{Pattern: "Research"}); len(results.Results) != 0 {
		t.Fatalf("document leaked into entity search = %#v", results.Results)
	}
	title := "Updated research"
	content := "Updated **Markdown** 世界"
	if _, err := entityService.UpdateDocument(t.Context(), first.ID, DocumentUpdateInput{Title: &title, Content: &content}); err != nil {
		t.Fatal(err)
	}
	if err := entityService.Move(t.Context(), task.ID, secondStory.ID); err != nil {
		t.Fatal(err)
	}
	loaded, _ := entityService.GetDocument(first.ID)
	if loaded.EntityID != task.ID || loaded.Title != title || loaded.Content != content+"\n" {
		t.Fatalf("document after move = %#v", loaded)
	}
	if err := entityService.DeleteDocument(t.Context(), first.ID); err != nil {
		t.Fatal(err)
	}
	if got := len(entityService.ListDocuments(task.ID)); got != 2 {
		t.Fatalf("documents after delete = %d", got)
	}
	loaded, _ = entityService.GetDocument(first.ID)
	if loaded.DeletedAt == nil {
		t.Fatal("document was physically removed")
	}
	if _, err := entityService.GetDocument(second.ID); err != nil {
		t.Fatal(err)
	}

	independent, _ := entityService.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Independent", ParentID: secondStory.ID})
	if _, err := entityService.CreateDocument(t.Context(), DocumentCreateInput{EntityID: independent.ID, Title: "Notes"}); err != nil {
		t.Fatal(err)
	}
	if err := entityService.Complete(t.Context(), independent.ID); err != nil {
		t.Fatalf("document affected entity completion: %v", err)
	}
	if _, err := entityService.CreateDocument(t.Context(), DocumentCreateInput{EntityID: "TSK-missing", Title: "Invalid"}); !errors.Is(err, domain.ErrInvalidDocument) {
		t.Fatalf("missing entity error = %v", err)
	}
}

func TestDocumentConcurrentWritesAndVersionConflict(t *testing.T) {
	entityService := newTestService(t)
	epic, _ := entityService.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	document, err := entityService.CreateDocument(t.Context(), DocumentCreateInput{EntityID: epic.ID, Title: "Initial"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := Open(entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for index, current := range []*Service{entityService, other} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			title := string(rune('A' + index))
			for range 5 {
				if _, err := current.UpdateDocument(t.Context(), document.ID, DocumentUpdateInput{Title: &title}); err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	version, err := storage.FileVersion(storage.DocumentPath(entityService.Root(), document.ID))
	if err != nil {
		t.Fatal(err)
	}
	version.Digest = "stale"
	if _, err := entityService.UpdateDocument(t.Context(), document.ID, DocumentUpdateInput{ExpectedVersion: &version}); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("version conflict = %v", err)
	}
}
