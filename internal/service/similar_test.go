package service

import (
	"os"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func TestSimilarCandidatesThroughService(t *testing.T) {
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Locale epic story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	source, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	related, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping now", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	unrelated, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Locale escaping fix", ParentID: story.ID})
	if err != nil || unrelated == nil {
		t.Fatal(err)
	}
	done, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping later", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.LinkRelated(t.Context(), source.ID, related.ID); err != nil {
		t.Fatal(err)
	}
	if err := base.Complete(t.Context(), done.ID); err != nil {
		t.Fatal(err)
	}

	candidates, err := base.SimilarCandidates(source.ID, query.SimilarOptions{})
	if err != nil {
		t.Fatalf("SimilarCandidates: %v", err)
	}
	ids := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		ids = append(ids, string(candidate.Entity.ID))
	}
	if len(ids) != 2 || ids[0] != string(unrelated.ID) || ids[1] != string(related.ID) {
		t.Fatalf("candidate ids = %v", ids)
	}
	if !candidates[1].AlreadyRelated {
		t.Fatal("existing relation was not marked")
	}
	if candidates[0].Score < 0.55 || candidates[0].Score > 0.56 {
		t.Fatalf("identical title with same kind and parent must score about 0.55, got %f", candidates[0].Score)
	}

	if _, err := base.SimilarCandidates("TSK-99", query.SimilarOptions{}); err == nil {
		t.Fatal("missing source entity was accepted")
	}
}

func TestSimilarCandidatesTracksProjectMutations(t *testing.T) {
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	storyA, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Backend", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	otherEpic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Platform"})
	if err != nil {
		t.Fatal(err)
	}
	storyB, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Frontend", ParentID: otherEpic.ID})
	if err != nil {
		t.Fatal(err)
	}
	source, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping", ParentID: storyA.ID})
	if err != nil {
		t.Fatal(err)
	}
	mirror, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping in yaml", ParentID: storyA.ID})
	if err != nil {
		t.Fatal(err)
	}
	other, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping in json", ParentID: storyB.ID})
	if err != nil {
		t.Fatal(err)
	}

	assertOrder := func(options query.SimilarOptions, want ...domain.ID) {
		t.Helper()
		candidates, err := base.SimilarCandidates(source.ID, options)
		if err != nil {
			t.Fatalf("SimilarCandidates: %v", err)
		}
		if len(candidates) != len(want) {
			t.Fatalf("candidates = %#v, want %v", candidates, want)
		}
		for index, candidate := range candidates {
			if candidate.Entity.ID != want[index] {
				t.Fatalf("candidates = %#v, want %v", candidates, want)
			}
		}
	}

	assertOrder(query.SimilarOptions{}, mirror.ID, other.ID)

	renamed := "Restructure config files"
	if err := base.Update(t.Context(), mirror.ID, UpdateInput{Title: &renamed}); err != nil {
		t.Fatal(err)
	}
	assertOrder(query.SimilarOptions{}, other.ID, mirror.ID)
	assertOrder(query.SimilarOptions{AncestorID: storyB.ID}, other.ID)

	if err := base.Move(t.Context(), other.ID, storyA.ID); err != nil {
		t.Fatal(err)
	}
	assertOrder(query.SimilarOptions{AncestorID: storyB.ID})

	if err := base.Complete(t.Context(), mirror.ID); err != nil {
		t.Fatal(err)
	}
	assertOrder(query.SimilarOptions{}, other.ID)
	assertOrder(query.SimilarOptions{IncludeDone: true}, other.ID, mirror.ID)

	if err := base.Delete(t.Context(), other.ID); err != nil {
		t.Fatal(err)
	}
	assertOrder(query.SimilarOptions{IncludeDone: true}, mirror.ID)
	if err := base.Restore(t.Context(), other.ID); err != nil {
		t.Fatal(err)
	}
	assertOrder(query.SimilarOptions{IncludeDone: true}, other.ID, mirror.ID)
}

func TestSimilarCandidatesTracksExternalWatcher(t *testing.T) {
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Backend", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	source, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}

	external, err := domain.NewEntity(domain.KindTask, "Fix locale escaping in yaml", story.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	external.Priority = 10
	path := storage.EntityPath(base.Root(), external.ID)
	if _, err := storage.WriteEntityAtomic(base.Root(), external, nil); err != nil {
		t.Fatal(err)
	}
	created, err := storage.ReadEntityFile(path)
	if err != nil {
		t.Fatal(err)
	}
	createdVersion, err := storage.FileVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	base.ApplyExternal(storage.WatchEvent{Path: path, Entity: created, Version: createdVersion})

	candidates, err := base.SimilarCandidates(source.ID, query.SimilarOptions{})
	if err != nil {
		t.Fatalf("SimilarCandidates: %v", err)
	}
	if len(candidates) != 1 || candidates[0].Entity.ID != external.ID {
		t.Fatalf("external entity missing from candidates: %#v", candidates)
	}

	updated := created.Clone()
	if err := updated.Rename("Restructure config files"); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.WriteEntityAtomic(base.Root(), updated, nil); err != nil {
		t.Fatal(err)
	}
	updatedEntity, err := storage.ReadEntityFile(path)
	if err != nil {
		t.Fatal(err)
	}
	updatedVersion, err := storage.FileVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	base.ApplyExternal(storage.WatchEvent{Path: path, Entity: updatedEntity, Version: updatedVersion})

	filtered, err := base.SimilarCandidates(source.ID, query.SimilarOptions{MinScore: 0.4})
	if err != nil {
		t.Fatalf("SimilarCandidates: %v", err)
	}
	if len(filtered) != 0 {
		t.Fatalf("renamed external entity still ranks as similar: %#v", filtered)
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	base.ApplyExternal(storage.WatchEvent{Path: path, Removed: true})
	remaining, err := base.SimilarCandidates(source.ID, query.SimilarOptions{})
	if err != nil {
		t.Fatalf("SimilarCandidates: %v", err)
	}
	if len(remaining) != 0 {
		t.Fatalf("removed external entity still ranked: %#v", remaining)
	}
}
