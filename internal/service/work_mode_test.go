package service

import (
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
)

func TestServiceAppliesWorkSelectionConfiguration(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	taskPriority := int64(0)
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID, Priority: &taskPriority})
	bugPriority := int64(100)
	bug, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: task.ID, Priority: &bugPriority})
	otherPriority := int64(20)
	other, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Other task", ParentID: story.ID, Priority: &otherPriority})
	result, err := service.PickWork(PickWorkInput{})
	if err != nil || result.Selected.ID != other.ID {
		t.Fatalf("default selected = %#v, error = %v", result.Selected, err)
	}
	cfg := config.Default()
	cfg.Values["work"] = map[string]any{"selection_mode": "bugs-first"}
	if err := service.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	result, err = service.PickWork(PickWorkInput{})
	if err != nil || result.Selected.ID != bug.ID || result.Reason.SelectionGroup != "bug" {
		t.Fatalf("bugs-first selected = %#v, error = %v", result, err)
	}
	ready, err := service.ReadyWork()
	if err != nil || len(ready) != 2 || ready[0].ID != bug.ID || ready[1].ID != other.ID {
		t.Fatalf("ready = %#v, error = %v", ready, err)
	}
	invalid := config.Default()
	invalid.Values["work"] = map[string]any{"selection_mode": "unknown"}
	if err := service.ApplyConfig(invalid); err == nil {
		t.Fatal("invalid mode applied")
	}
	result, err = service.PickWork(PickWorkInput{})
	if err != nil || result.Selected.ID != bug.ID {
		t.Fatalf("active mode changed after invalid config: %#v, %v", result, err)
	}
}
