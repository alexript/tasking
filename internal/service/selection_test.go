package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestSelectionReturnsEntityStateDependenciesAndBlocks(t *testing.T) {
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
	first, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "First", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	third, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Third", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	bug, err := service.Create(ctx, CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: first.ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []domain.ID{second.ID, third.ID} {
		if err := service.SetDependencies(ctx, id, []domain.ID{first.ID}); err != nil {
			t.Fatal(err)
		}
	}

	selection, err := service.Selection(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if selection.Entity == nil || selection.Entity.ID != second.ID || selection.Entity.Title != "Second" {
		t.Fatalf("selection entity = %#v", selection.Entity)
	}
	if selection.State != domain.StateBlocked {
		t.Fatalf("selection state = %s, want blocked", selection.State)
	}
	if len(selection.Dependencies) != 1 {
		t.Fatalf("dependencies = %#v", selection.Dependencies)
	}
	dependency := selection.Dependencies[0]
	if dependency.ID != first.ID || dependency.Title != "First" || dependency.Kind != domain.KindTask || dependency.Missing {
		t.Fatalf("dependency ref = %#v", dependency)
	}
	if dependency.State != domain.StateOpen {
		t.Fatalf("dependency state = %s, want open", dependency.State)
	}
	if len(selection.Blocks) != 0 {
		t.Fatalf("blocks = %#v", selection.Blocks)
	}

	blockedSelection, err := service.Selection(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(blockedSelection.Dependencies) != 0 {
		t.Fatalf("dependencies = %#v", blockedSelection.Dependencies)
	}
	if len(blockedSelection.Blocks) != 2 {
		t.Fatalf("blocks = %#v", blockedSelection.Blocks)
	}
	if blockedSelection.Blocks[0].ID != second.ID || blockedSelection.Blocks[1].ID != third.ID {
		t.Fatalf("blocks are not sorted by ID: %#v", blockedSelection.Blocks)
	}
	if blockedSelection.Blocks[0].Title != "Second" || blockedSelection.Blocks[0].State != domain.StateBlocked {
		t.Fatalf("first block ref = %#v", blockedSelection.Blocks[0])
	}

	result := "Done"
	if err := service.CompleteWithResult(ctx, bug.ID, &result); err != nil {
		t.Fatal(err)
	}
	if err := service.Complete(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	selection, err = service.Selection(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if selection.State != domain.StateReady {
		t.Fatalf("state after dependency completion = %s, want ready", selection.State)
	}
	if selection.Dependencies[0].State != domain.StateDone {
		t.Fatalf("dependency state after completion = %s, want done", selection.Dependencies[0].State)
	}
}

func TestSelectionReportsMissingDependencyAndUnknownEntity(t *testing.T) {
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
	first, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "First", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	missing := domain.ID("TSK-00MISSING000000000000000")
	dangling, err := domain.NewEntity(domain.KindTask, "Dangling", story.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	dangling.DependsOn = []domain.ID{missing, first.ID}
	service.ApplyExternal(storage.WatchEvent{Entity: dangling})

	selection, err := service.Selection(dangling.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(selection.Dependencies) != 2 {
		t.Fatalf("dependencies = %#v", selection.Dependencies)
	}
	missingRef := selection.Dependencies[0]
	if missingRef.ID != missing || !missingRef.Missing || missingRef.Title != "" || missingRef.State != domain.StateDeleted {
		t.Fatalf("missing ref = %#v", missingRef)
	}
	knownRef := selection.Dependencies[1]
	if knownRef.ID != first.ID || knownRef.Missing || knownRef.Title != "First" {
		t.Fatalf("known ref = %#v", knownRef)
	}
	knownSelection, err := service.Selection(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(knownSelection.Blocks) != 1 || knownSelection.Blocks[0].ID != dangling.ID {
		t.Fatalf("blocks = %#v", knownSelection.Blocks)
	}

	if _, err := service.Selection(missing); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("selection of unknown entity = %v, want ErrEntityNotFound", err)
	}
}

func TestSelectionEntityIsACloneAndReportsDeletedRefs(t *testing.T) {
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
	first, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "First", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.SetDependencies(ctx, second.ID, []domain.ID{first.ID}); err != nil {
		t.Fatal(err)
	}

	selection, err := service.Selection(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	selection.Entity.Title = "Mutated"
	stored, err := service.Get(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Title != "Second" {
		t.Fatalf("selection leaked a live entity: title = %q", stored.Title)
	}

	if err := service.Delete(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	selection, err = service.Selection(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(selection.Dependencies) != 1 {
		t.Fatalf("dependencies = %#v", selection.Dependencies)
	}
	deletedRef := selection.Dependencies[0]
	if deletedRef.ID != first.ID || deletedRef.Missing || deletedRef.Title != "First" || deletedRef.State != domain.StateDeleted {
		t.Fatalf("deleted ref = %#v", deletedRef)
	}

	refs := service.Refs([]domain.ID{epic.ID, first.ID, domain.ID("TSK-00MISSING000000000000000")})
	if len(refs) != 3 {
		t.Fatalf("refs = %#v", refs)
	}
	if refs[0].ID != epic.ID || refs[0].Missing || refs[0].State != domain.StateOpen {
		t.Fatalf("epic ref = %#v", refs[0])
	}
	if refs[1].ID != first.ID || refs[1].Missing || refs[1].State != domain.StateDeleted {
		t.Fatalf("deleted ref = %#v", refs[1])
	}
	if !refs[2].Missing || refs[2].State != domain.StateDeleted {
		t.Fatalf("unknown ref = %#v", refs[2])
	}
}
