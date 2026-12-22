package service

import (
	"os"
	"reflect"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func TestServicePriorityMetricsUsesCurrentIndexWithoutWriting(t *testing.T) {
	service := newTestService(t)
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	priority := int64(20)
	task, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID, Priority: &priority})
	if err != nil {
		t.Fatal(err)
	}
	priority = 5
	if err := service.Update(t.Context(), task.ID, UpdateInput{Priority: &priority}); err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(service.Root(), task.ID)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	entitiesBefore := service.Entities()
	metrics, err := service.PriorityMetrics(task.ID, query.PriorityMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if metrics.Priority != 5 || metrics.PickWork == nil || metrics.PickWork.Position != 1 || metrics.Depth != 2 {
		t.Fatalf("metrics = %#v", metrics)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(entitiesBefore, service.Entities()) {
		t.Fatal("PriorityMetrics changed storage or entities")
	}
}
