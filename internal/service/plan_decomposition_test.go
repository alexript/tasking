package service

import (
	"strings"
	"sync"
	"testing"
	"time"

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

func TestPlanDecompositionConcurrentUpdate(t *testing.T) {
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

	const iterations = 50
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for index := range iterations {
			title := "Implement storage layer " + strings.Repeat("x", index+1)
			if err := base.Update(t.Context(), task.ID, UpdateInput{Title: &title}); err != nil {
				errs <- err
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for range iterations {
			_, version, err := base.PlanDecomposition(task.ID, query.DecompositionOptions{})
			if err != nil {
				errs <- err
				return
			}
			if !version.Exists {
				errs <- domain.ErrEntityNotFound
				return
			}
		}
	}()
	close(start)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("concurrent PlanDecomposition and Update deadlocked")
	}
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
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
