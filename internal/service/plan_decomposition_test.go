package service

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
)

func TestPlanDecompositionThroughService(t *testing.T) {
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Backend", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindTask, Title: "Implement storage layer", ParentID: story.ID,
		Description: "- Update internal/storage/project.go\n- Add internal/storage/documents.go\n- Update CLI documentation in README.md",
	})
	if err != nil {
		t.Fatal(err)
	}

	plan, version, err := base.PlanDecomposition(task.ID, query.DecompositionOptions{})
	if err != nil {
		t.Fatalf("PlanDecomposition: %v", err)
	}
	if plan.AlgorithmVersion != query.DecompositionPlannerVersion || len(plan.Drafts) != 3 {
		t.Fatalf("plan = %#v", plan)
	}
	expectedVersion, err := base.Version(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if version.Digest != expectedVersion.Digest || version.Exists != expectedVersion.Exists {
		t.Fatalf("source version = %#v, want %#v", version, expectedVersion)
	}
	repeat, repeatVersion, err := base.PlanDecomposition(task.ID, query.DecompositionOptions{})
	if err != nil || repeat.Fingerprint != plan.Fingerprint || repeatVersion.Digest != version.Digest {
		t.Fatalf("repeat plan fingerprint = %q, version = %#v, %v", repeat.Fingerprint, repeatVersion, err)
	}
}

func TestPlanDecompositionValidatesThroughService(t *testing.T) {
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Backend", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := base.PlanDecomposition("TSK-unknown", query.DecompositionOptions{}); err == nil {
		t.Fatal("unknown ID was accepted")
	}
	if _, _, err := base.PlanDecomposition(story.ID, query.DecompositionOptions{}); err == nil || !strings.Contains(err.Error(), "applies only to tasks") {
		t.Fatalf("story error = %v", err)
	}
	task, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindTask, Title: "Implement storage layer", ParentID: story.ID,
		Description: "- Update internal/storage/project.go\n- Add internal/storage/documents.go",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := base.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := base.PlanDecomposition(task.ID, query.DecompositionOptions{}); err == nil || !strings.Contains(err.Error(), "task state is done") {
		t.Fatalf("done task error = %v", err)
	}
}
