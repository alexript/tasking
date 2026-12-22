package service

import (
	"os"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func TestFindComplexTasksThroughService(t *testing.T) {
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Backend", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	otherStory, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Frontend", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	complexTask, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindTask, Title: "Implement services and queries", ParentID: story.ID,
		Description: "- Update internal/service/service.go\n- Add internal/query/complexity.go\n- Update CLI documentation in README.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	simpleTask, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Bump dependency", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	otherTask, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindTask, Title: "Rework interface and storage", ParentID: otherStory.ID,
		Description: "- Update internal/tui/app.go\n- Update internal/storage/project.go",
	})
	if err != nil {
		t.Fatal(err)
	}

	candidates, err := base.FindComplexTasks(query.ComplexTasksOptions{})
	if err != nil {
		t.Fatalf("FindComplexTasks: %v", err)
	}
	if len(candidates) != 3 {
		t.Fatalf("candidates = %#v", candidates)
	}
	if candidates[0].Entity.ID != complexTask.ID || candidates[1].Entity.ID != otherTask.ID || candidates[0].Assessment.Score <= candidates[1].Assessment.Score {
		t.Fatalf("ranking = %#v", candidates)
	}
	if candidates[2].Entity.ID != simpleTask.ID || candidates[2].Assessment.Score != 0 {
		t.Fatalf("simple candidate = %#v", candidates[2])
	}
	for _, candidate := range candidates {
		if candidate.Entity.Kind != domain.KindTask {
			t.Fatalf("non-task candidate: %#v", candidate.Entity)
		}
		if candidate.State == "" || candidate.Assessment.AlgorithmVersion != query.ComplexityAlgorithmVersion {
			t.Fatalf("candidate summary incomplete: %#v", candidate)
		}
	}

	repeat, err := base.FindComplexTasks(query.ComplexTasksOptions{})
	if err != nil {
		t.Fatalf("FindComplexTasks repeat: %v", err)
	}
	for index := range candidates {
		if candidates[index].Entity.ID != repeat[index].Entity.ID || candidates[index].Assessment.Score != repeat[index].Assessment.Score {
			t.Fatalf("repeat changed order: %#v vs %#v", candidates, repeat)
		}
	}

	limited, err := base.FindComplexTasks(query.ComplexTasksOptions{Limit: 1, MinScore: 0.2})
	if err != nil || len(limited) != 1 || limited[0].Entity.ID != complexTask.ID {
		t.Fatalf("limited candidates = %#v, %v", limited, err)
	}
}

func TestFindComplexTasksTracksMutationsAndExternalChanges(t *testing.T) {
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Backend", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	complexTask, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindTask, Title: "Implement services and queries", ParentID: story.ID,
		Description: "- Update internal/service/service.go\n- Add internal/query/complexity.go\n- Update CLI documentation in README.md",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := base.FindComplexTasks(query.ComplexTasksOptions{}); err != nil {
		t.Fatalf("FindComplexTasks: %v", err)
	}
	if err := base.Complete(t.Context(), complexTask.ID); err != nil {
		t.Fatal(err)
	}
	active, err := base.FindComplexTasks(query.ComplexTasksOptions{})
	if err != nil || len(active) != 0 {
		t.Fatalf("completed task still recommended: %#v, %v", active, err)
	}
	included, err := base.FindComplexTasks(query.ComplexTasksOptions{IncludeDone: true})
	if err != nil || len(included) != 1 || included[0].Entity.ID != complexTask.ID {
		t.Fatalf("include done = %#v, %v", included, err)
	}
	if included[0].State != domain.StateDone || included[0].Assessment.Applicable {
		t.Fatalf("done candidate = %#v", included[0])
	}
	if err := base.Delete(t.Context(), complexTask.ID); err != nil {
		t.Fatal(err)
	}
	afterDelete, err := base.FindComplexTasks(query.ComplexTasksOptions{IncludeDone: true})
	if err != nil || len(afterDelete) != 0 {
		t.Fatalf("deleted task still recommended: %#v, %v", afterDelete, err)
	}

	external, err := domain.NewEntity(domain.KindTask, "Implement external services and queries", story.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	external.Description = "- Update internal/service/service.go\n- Add internal/query/complexity.go\n- Update CLI documentation in README.md"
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
	afterExternal, err := base.FindComplexTasks(query.ComplexTasksOptions{MinScore: 0.5})
	if err != nil {
		t.Fatalf("FindComplexTasks after external: %v", err)
	}
	if len(afterExternal) != 1 || afterExternal[0].Entity.ID != external.ID {
		t.Fatalf("external entity missing from candidates: %#v", afterExternal)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	base.ApplyExternal(storage.WatchEvent{Path: path, Removed: true})
	remaining, err := base.FindComplexTasks(query.ComplexTasksOptions{MinScore: 0.5})
	if err != nil || len(remaining) != 0 {
		t.Fatalf("removed external entity still ranked: %#v, %v", remaining, err)
	}
}
