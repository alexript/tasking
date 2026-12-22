package service

import (
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func TestServiceAnalyzePrioritiesReflectsExternalChanges(t *testing.T) {
	service := newTestService(t)
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	urgent := int64(30)
	if err := service.Update(t.Context(), task.ID, UpdateInput{Priority: &urgent}); err != nil {
		t.Fatal(err)
	}
	storyPriority := int64(100)
	if err := service.Update(t.Context(), story.ID, UpdateInput{Priority: &storyPriority}); err != nil {
		t.Fatal(err)
	}
	analysis, err := service.AnalyzePriorities(query.PriorityAnalysisOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !analysisHasRecommendationFor(analysis, story.ID, "parent_child_mismatch") {
		t.Fatalf("story recommendation missing: %v", analysis.Recommendations)
	}

	path := storage.EntityPath(service.Root(), task.ID)
	current, err := service.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	external := current.Clone()
	external.Priority = 300
	if _, err := storage.WriteEntityAtomic(service.Root(), external, nil); err != nil {
		t.Fatal(err)
	}
	parsed, err := storage.ReadEntityFile(path)
	if err != nil {
		t.Fatal(err)
	}
	version, err := storage.FileVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	service.ApplyExternal(storage.WatchEvent{Path: path, Entity: parsed, Version: version})

	analysis, err = service.AnalyzePriorities(query.PriorityAnalysisOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if analysisHasRecommendationFor(analysis, story.ID, "parent_child_mismatch") {
		t.Fatalf("stale recommendation survived external change: %v", analysis.Recommendations)
	}
	if analysis.Entities != 3 {
		t.Fatalf("analysis entities = %d", analysis.Entities)
	}
}

func analysisHasRecommendationFor(analysis query.PriorityAnalysis, id domain.ID, rule string) bool {
	for _, recommendation := range analysis.Recommendations {
		if recommendation.Entity.ID == id && recommendation.Rule == rule {
			return true
		}
	}
	return false
}
