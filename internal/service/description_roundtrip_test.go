package service

import (
	"testing"

	"github.com/alexript/tasking/internal/domain"
)

func TestEntityDescriptionRoundTripIsStable(t *testing.T) {
	service := newTestService(t)
	description := "line one\nline two"
	created, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic", Description: description})
	if err != nil {
		t.Fatal(err)
	}
	if created.Description != description {
		t.Fatalf("created description = %q, want %q", created.Description, description)
	}
	trailing := description + "\n"
	trailingEntity, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Trailing", Description: trailing})
	if err != nil {
		t.Fatal(err)
	}
	if trailingEntity.Description != description {
		t.Fatalf("trailing description = %q, want %q", trailingEntity.Description, description)
	}
	version, err := service.Version(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{description, trailing} {
		candidate := value
		if err := service.Update(t.Context(), created.ID, UpdateInput{Description: &candidate, ExpectedVersion: &version}); err != nil {
			t.Fatal(err)
		}
		after, err := service.Version(created.ID)
		if err != nil {
			t.Fatal(err)
		}
		if after != version {
			t.Fatalf("no-op description update %q changed version %#v -> %#v", value, version, after)
		}
		loaded, err := service.Get(created.ID)
		if err != nil {
			t.Fatal(err)
		}
		if loaded.Description != description {
			t.Fatalf("loaded description = %q, want %q", loaded.Description, description)
		}
	}
}

func TestRegressionPlanDescriptionRoundTripIsStable(t *testing.T) {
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
	description := "line one\nline two"
	plan, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{EntityID: task.ID, Title: "Plan", Description: description})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Description != description {
		t.Fatalf("created plan description = %q, want %q", plan.Description, description)
	}
	version, err := service.RegressionPlanVersion(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{description, description + "\n"} {
		candidate := value
		changed, err := service.UpdateRegressionPlan(t.Context(), plan.ID, UpdateRegressionPlanInput{Description: &candidate, ExpectedVersion: &version})
		if err != nil {
			t.Fatal(err)
		}
		if changed {
			t.Fatalf("no-op description update %q reported a change", value)
		}
		after, err := service.RegressionPlanVersion(plan.ID)
		if err != nil {
			t.Fatal(err)
		}
		if after != version {
			t.Fatalf("no-op description update %q changed version %#v -> %#v", value, version, after)
		}
		loaded, err := service.GetRegressionPlan(plan.ID)
		if err != nil {
			t.Fatal(err)
		}
		if loaded.Description != description {
			t.Fatalf("loaded plan description = %q, want %q", loaded.Description, description)
		}
	}
}
