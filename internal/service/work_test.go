package service

import (
	"math"
	"os"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func TestPickWorkRanking(t *testing.T) {
	entities, story := pickWorkFixture(t)
	highImpact := newWorkTask(t, entities, story, "High impact", 10, time.Now().Add(-3*time.Hour))
	lowImpact := newWorkTask(t, entities, story, "Low impact", 10, time.Now().Add(-2*time.Hour))
	blockedOne := newWorkTask(t, entities, story, "Blocked one", 20, time.Now())
	blockedTwo := newWorkTask(t, entities, story, "Blocked two", 20, time.Now())
	transitive := newWorkTask(t, entities, story, "Transitive", 20, time.Now())
	blockedOne.DependsOn = []domain.ID{highImpact.ID}
	blockedTwo.DependsOn = []domain.ID{highImpact.ID}
	transitive.DependsOn = []domain.ID{blockedOne.ID}
	lowBlocked := newWorkTask(t, entities, story, "Low blocked", 20, time.Now())
	lowBlocked.DependsOn = []domain.ID{lowImpact.ID}

	result, err := PickWork(entities, PickWorkInput{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Selected.ID != highImpact.ID {
		t.Fatalf("selected = %s, want %s", result.Selected.ID, highImpact.ID)
	}
	if result.Reason.TransitivelyUnblockedCount != 3 || result.Reason.DirectlyUnblockedCount != 2 {
		t.Fatalf("reason = %#v", result.Reason)
	}
	if len(result.Alternatives) == 0 || result.Alternatives[0].ID != lowImpact.ID {
		t.Fatalf("alternatives = %#v", result.Alternatives)
	}
	wantBlocked := []domain.ID{blockedOne.ID, blockedTwo.ID, transitive.ID, lowBlocked.ID}
	sort.Slice(wantBlocked, func(i, j int) bool { return wantBlocked[i] < wantBlocked[j] })
	for range 50 {
		result, err = PickWork(entities, PickWorkInput{})
		if err != nil {
			t.Fatal(err)
		}
		gotBlocked := make([]domain.ID, len(result.BlockedCandidates))
		for index, candidate := range result.BlockedCandidates {
			gotBlocked[index] = candidate.Entity.ID
		}
		if !reflect.DeepEqual(gotBlocked, wantBlocked) {
			t.Fatalf("blocked candidates = %#v, want %#v", gotBlocked, wantBlocked)
		}
	}
	priority := newWorkTask(t, entities, story, "Highest priority", 0, time.Now())
	result, _ = PickWork(entities, PickWorkInput{})
	if result.Selected.ID != priority.ID {
		t.Fatal("priority did not dominate unblock count")
	}
}

func TestPickWorkFiltersAndEmptyResult(t *testing.T) {
	entities, story := pickWorkFixture(t)
	first := newWorkTask(t, entities, story, "First", 10, time.Now())
	second := newWorkTask(t, entities, story, "Second", 10, time.Now().Add(time.Hour))
	result, err := PickWork(entities, PickWorkInput{AncestorID: story, Kinds: []domain.Kind{domain.KindTask}, ExcludeIDs: []domain.ID{first.ID}, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if result.Selected.ID != second.ID {
		t.Fatalf("selected = %s", result.Selected.ID)
	}
	result, _ = PickWork(entities, PickWorkInput{ExcludeIDs: []domain.ID{first.ID, second.ID}})
	if result.Selected != nil || len(result.Alternatives) != 0 {
		t.Fatalf("empty result = %#v", result)
	}
	second.DependsOn = []domain.ID{"BUG-01JEXAMPLE0000000000000"}
	result, _ = PickWork(entities, PickWorkInput{ExcludeIDs: []domain.ID{first.ID}})
	if result.Selected != nil || len(result.BlockedCandidates) != 1 || len(result.BlockedCandidates[0].BlockingDependencies) != 1 {
		t.Fatalf("blocked result = %#v", result)
	}
	if _, err := PickWork(entities, PickWorkInput{Limit: -1}); err == nil {
		t.Fatal("negative limit accepted")
	}
	if _, err := PickWork(entities, PickWorkInput{Kinds: []domain.Kind{domain.KindEpic}}); err == nil {
		t.Fatal("unworkable kind accepted")
	}
}

func TestPickWorkUsesCreationAndIDTieBreakers(t *testing.T) {
	entities, story := pickWorkFixture(t)
	now := time.Now()
	older := newWorkTask(t, entities, story, "Older", 10, now)
	newer := newWorkTask(t, entities, story, "Newer", 10, now.Add(time.Hour))
	result, _ := PickWork(entities, PickWorkInput{})
	if result.Selected.ID != older.ID {
		t.Fatal("creation date tie-breaker failed")
	}
	newer.CreatedAt = older.CreatedAt
	result, _ = PickWork(entities, PickWorkInput{})
	var wanted domain.ID = older.ID
	if newer.ID < wanted {
		wanted = newer.ID
	}
	if result.Selected.ID != wanted {
		t.Fatalf("ID tie-breaker selected %s, want %s", result.Selected.ID, wanted)
	}
}

func TestReadyWorkMatchesPickWorkRanking(t *testing.T) {
	entities, story := pickWorkFixture(t)
	highImpact := newWorkTask(t, entities, story, "High impact", 10, time.Now().Add(-3*time.Hour))
	newWorkTask(t, entities, story, "Low impact", 10, time.Now().Add(-2*time.Hour))
	blockedOne := newWorkTask(t, entities, story, "Blocked one", 20, time.Now())
	blockedTwo := newWorkTask(t, entities, story, "Blocked two", 20, time.Now())
	transitive := newWorkTask(t, entities, story, "Transitive", 20, time.Now())
	blockedOne.DependsOn = []domain.ID{highImpact.ID}
	blockedTwo.DependsOn = []domain.ID{highImpact.ID}
	transitive.DependsOn = []domain.ID{blockedOne.ID}
	bug, err := domain.NewEntity(domain.KindBug, "Ready bug", highImpact.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	bug.Priority = 5
	entities[bug.ID] = bug
	subtask, err := domain.NewEntity(domain.KindSubtask, "Ready subtask", highImpact.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	subtask.Priority = 15
	entities[subtask.ID] = subtask

	result, err := PickWork(entities, PickWorkInput{Kinds: []domain.Kind{domain.KindTask, domain.KindSubtask, domain.KindBug}, Limit: math.MaxInt})
	if err != nil {
		t.Fatal(err)
	}
	expected := []*domain.Entity{result.Selected}
	expected = append(expected, result.Alternatives...)
	ready, err := ReadyWork(entities)
	if err != nil {
		t.Fatal(err)
	}
	if len(ready) != len(expected) {
		t.Fatalf("ready count = %d, want %d", len(ready), len(expected))
	}
	foundSubtask := false
	for index := range ready {
		if ready[index].ID != expected[index].ID {
			t.Fatalf("ready order = %#v", ready)
		}
		if ready[index].Kind == domain.KindSubtask {
			foundSubtask = true
		}
	}
	if !foundSubtask {
		t.Fatalf("ready work does not include subtasks: %#v", ready)
	}
	if ready[0].ID != bug.ID {
		t.Fatalf("priority did not dominate: %s", ready[0].ID)
	}
}

func TestServicePickWorkDoesNotChangeStorage(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	path := storage.EntityPath(service.Root(), task.ID)
	before, _ := os.ReadFile(path)
	entitiesBefore := service.Entities()
	result, err := service.PickWork(PickWorkInput{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Selected.ID != task.ID {
		t.Fatalf("selected = %s", result.Selected.ID)
	}
	after, _ := os.ReadFile(path)
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(entitiesBefore, service.Entities()) {
		t.Fatal("PickWork changed storage or entities")
	}
}

func pickWorkFixture(t *testing.T) (map[domain.ID]*domain.Entity, domain.ID) {
	t.Helper()
	now := time.Now()
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	story, _ := domain.NewEntity(domain.KindStory, "Story", epic.ID, now)
	return map[domain.ID]*domain.Entity{epic.ID: epic, story.ID: story}, story.ID
}

func newWorkTask(t *testing.T, entities map[domain.ID]*domain.Entity, parent domain.ID, title string, priority int64, created time.Time) *domain.Entity {
	t.Helper()
	entity, err := domain.NewEntity(domain.KindTask, title, parent, created)
	if err != nil {
		t.Fatal(err)
	}
	entity.Priority = priority
	entities[entity.ID] = entity
	return entity
}

func TestBugsFirstSelectionMode(t *testing.T) {
	entities, story := pickWorkFixture(t)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	task := newWorkTask(t, entities, story, "Highest priority task", 0, now)
	container := newWorkTask(t, entities, story, "Bug parent", 10, now)
	lowBug, err := domain.NewEntity(domain.KindBug, "Lower priority bug", container.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	lowBug.Priority = 100
	entities[lowBug.ID] = lowBug
	highBug, err := domain.NewEntity(domain.KindBug, "Higher priority bug", container.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	highBug.Priority = 50
	entities[highBug.ID] = highBug
	subtask, err := domain.NewEntity(domain.KindSubtask, "Subtask", container.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	subtask.Priority = 10
	entities[subtask.ID] = subtask

	defaultResult, err := PickWork(entities, PickWorkInput{Limit: math.MaxInt})
	if err != nil {
		t.Fatal(err)
	}
	if defaultResult.Selected.ID != task.ID || defaultResult.Reason.SelectionMode != domain.WorkSelectionDefault || defaultResult.Reason.SelectionGroup != "all" {
		t.Fatalf("default result = %#v", defaultResult)
	}
	bugsFirst, err := PickWork(entities, PickWorkInput{Limit: math.MaxInt, SelectionMode: domain.WorkSelectionBugsFirst})
	if err != nil {
		t.Fatal(err)
	}
	ordered := []*domain.Entity{bugsFirst.Selected}
	ordered = append(ordered, bugsFirst.Alternatives...)
	want := []domain.ID{highBug.ID, lowBug.ID, task.ID, subtask.ID}
	if len(ordered) != len(want) {
		t.Fatalf("bugs-first order = %#v", ordered)
	}
	for index := range want {
		if ordered[index].ID != want[index] {
			t.Fatalf("bugs-first order = %#v", ordered)
		}
	}
	if bugsFirst.Reason.SelectionMode != domain.WorkSelectionBugsFirst || bugsFirst.Reason.SelectionGroup != "bug" {
		t.Fatalf("bugs-first reason = %#v", bugsFirst.Reason)
	}
	ready, err := query.ReadyWorkWithMode(entities, domain.WorkSelectionBugsFirst)
	if err != nil {
		t.Fatal(err)
	}
	if len(ready) != 4 || ready[0].ID != highBug.ID || ready[1].ID != lowBug.ID || ready[2].ID != task.ID || ready[3].ID != subtask.ID {
		t.Fatalf("ready bugs-first = %#v", ready)
	}
	for range 20 {
		repeated, err := PickWork(entities, PickWorkInput{Limit: math.MaxInt, SelectionMode: domain.WorkSelectionBugsFirst})
		if err != nil || !reflect.DeepEqual(bugsFirst, repeated) {
			t.Fatalf("repeated bugs-first = %#v, error = %v", repeated, err)
		}
	}
	if _, err := PickWork(entities, PickWorkInput{SelectionMode: "unknown"}); err == nil {
		t.Fatal("unknown selection mode accepted")
	}
}
