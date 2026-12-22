package service

import (
	"os"
	"reflect"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestServicePreviewPriorityChangesIsIsolatedAndReadOnly(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	first := createPriorityChangeTask(t, service, story.ID, "First", 30)
	createPriorityChangeTask(t, service, story.ID, "Second", 20)
	path := storage.EntityPath(service.Root(), first.ID)
	before, _ := os.ReadFile(path)
	entitiesBefore := service.Entities()
	priority := int64(5)
	preview, err := service.PreviewPriorityChanges(PriorityChangePlanInput{Changes: []PriorityChange{{ID: first.ID, Priority: &priority}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Changes) != 1 || preview.Changes[0].After.Priority != 5 || len(preview.ReadyWork) != 2 {
		t.Fatalf("preview = %#v", preview)
	}
	after, _ := os.ReadFile(path)
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(entitiesBefore, service.Entities()) {
		t.Fatal("preview changed source storage")
	}
}
