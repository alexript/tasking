package service

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func TestStageTwoEndToEnd(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)
	epic, _ := service.Create(ctx, CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	first := createStageTask(t, service, story.ID, "Реализовать fuzzy поиск", 1)
	second := createStageTask(t, service, story.ID, "Fix storage", 2)
	container := createStageTask(t, service, story.ID, "Parent", 100)
	bug, _ := service.Create(ctx, CreateInput{Kind: domain.KindBug, Title: "Fix blocker bug", ParentID: container.ID, Priority: int64Pointer(0)})
	target := createStageTask(t, service, story.ID, "Integrate search", 10)
	if err := service.AddDependencies(ctx, target.ID, []domain.ID{first.ID, second.ID, bug.ID}); err != nil {
		t.Fatal(err)
	}
	if err := service.AddDependencies(ctx, first.ID, []domain.ID{target.ID}); !errors.Is(err, domain.ErrDependencyCycle) {
		t.Fatalf("cycle error = %v", err)
	}

	entities := service.Entities()
	if got := domain.EntityState(entities, target.ID); got != domain.StateBlocked {
		t.Fatalf("target state = %s", got)
	}
	search := service.Search(SearchInput{
		Pattern: "поиск",
		Filter:  query.Filter{Kinds: []domain.Kind{domain.KindTask}},
		Sort:    query.SortSpec{Field: query.SortRelevance},
		Group:   query.GroupOptions{Field: query.GroupKind},
	})
	if len(search.Results) != 1 || search.Results[0].Entity.ID != first.ID || len(search.Results[0].Highlights[query.MatchTitle]) == 0 {
		t.Fatalf("search = %#v", search)
	}
	blocked := service.Search(SearchInput{Filter: query.Filter{States: []domain.State{domain.StateBlocked}}})
	if len(blocked.Results) != 1 || blocked.Results[0].Entity.ID != target.ID {
		t.Fatalf("blocked results = %#v", blocked.Results)
	}
	groups := query.GroupResults(query.Fuzzy(entities, ""), entities, query.GroupOptions{Field: query.GroupPriority})
	if len(groups) == 0 {
		t.Fatal("priority groups are empty")
	}
	index := query.NewIndex(entities)
	if len(index.StateIDs(domain.StateBlocked)) != 1 {
		t.Fatalf("blocked index = %#v", index.StateIDs(domain.StateBlocked))
	}

	initial, err := service.PickWork(PickWorkInput{AncestorID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	repeated, _ := service.PickWork(PickWorkInput{AncestorID: epic.ID})
	if !reflect.DeepEqual(initial, repeated) {
		t.Fatal("PickWork is not reproducible")
	}
	if initial.Selected.ID != bug.ID || initial.Reason.Priority != 0 {
		t.Fatalf("initial work = %#v", initial)
	}
	result := "Fixed"
	if err := service.Update(ctx, bug.ID, UpdateInput{Result: &result}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []domain.ID{bug.ID, first.ID, second.ID} {
		if err := service.Complete(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	entities = service.Entities()
	if got := domain.EntityState(entities, target.ID); got != domain.StateReady {
		t.Fatalf("unblocked target state = %s", got)
	}
	next, _ := service.PickWork(PickWorkInput{AncestorID: epic.ID})
	if next.Selected.ID != target.ID || next.Reason.AppliedFilters.AncestorID != epic.ID {
		t.Fatalf("next work = %#v", next)
	}
	if err := service.Complete(ctx, target.ID); err != nil {
		t.Fatal(err)
	}
	if !domain.IsDone(service.Entities(), target.ID) {
		t.Fatal("target did not complete")
	}

	path := storage.EntityPath(service.Root(), second.ID)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	damaged := strings.Replace(string(data), "completed_at:", "depends_on: [BUG-01JEXAMPLE0000000000000]\ncompleted_at:", 1)
	if err := os.WriteFile(path, []byte(damaged), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err := service.Validate()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, issue := range issues {
		if issue.Code == "missing_dependency" {
			found = true
		}
	}
	if !found {
		t.Fatalf("issues = %#v", issues)
	}
}

func createStageTask(t *testing.T, service *Service, parent domain.ID, title string, priority int64) *domain.Entity {
	t.Helper()
	entity, err := service.Create(context.Background(), CreateInput{
		Kind: domain.KindTask, Title: title, ParentID: parent, Priority: &priority,
	})
	if err != nil {
		t.Fatal(err)
	}
	return entity
}

func int64Pointer(value int64) *int64 { return &value }
