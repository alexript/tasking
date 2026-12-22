package service

import (
	"os"
	"reflect"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestServiceTaskComplexityDoesNotWrite(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID, Description: "- First result\n- Second result"})
	if err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(service.Root(), task.ID)
	before, _ := os.ReadFile(path)
	entitiesBefore := service.Entities()
	assessment, err := service.TaskComplexity(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !assessment.Applicable || assessment.Score <= 0 || len(assessment.Signals) == 0 {
		t.Fatalf("assessment = %#v", assessment)
	}
	after, _ := os.ReadFile(path)
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(entitiesBefore, service.Entities()) {
		t.Fatal("TaskComplexity changed source storage")
	}
}
