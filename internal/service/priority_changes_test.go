package service

import (
	"errors"
	"os"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func TestPlanPriorityChangesNormalizesExplicitChangesAndNoOps(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	first := createPriorityChangeTask(t, service, story.ID, "First", 20)
	second := createPriorityChangeTask(t, service, story.ID, "Second", 30)
	third := createPriorityChangeTask(t, service, story.ID, "Third", 50)
	firstVersion, _ := service.Version(first.ID)
	stale := storage.Version{Digest: "stale", Exists: true}
	noOpPriority := second.Priority
	firstPriority := int64(10)
	thirdPriority := int64(5)

	plan, err := service.PlanPriorityChanges(PriorityChangePlanInput{Changes: []PriorityChange{
		{ID: third.ID, Priority: &thirdPriority},
		{ID: second.ID, Priority: &noOpPriority},
		{ID: first.ID, Priority: &firstPriority, ExpectedVersion: &firstVersion},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !plan.DryRun || len(plan.Changes) != 2 || len(plan.NoOps) != 1 {
		t.Fatalf("plan = %#v", plan)
	}
	if !sort.SliceIsSorted(plan.Changes, func(i, j int) bool { return plan.Changes[i].ID < plan.Changes[j].ID }) {
		t.Fatalf("changes are not sorted: %#v", plan.Changes)
	}
	if plan.NoOps[0].ID != second.ID || plan.NoOps[0].Priority != second.Priority || plan.NoOps[0].CurrentPriority != second.Priority {
		t.Fatalf("no-op = %#v", plan.NoOps[0])
	}
	for _, change := range plan.Changes {
		version, _ := service.Version(change.ID)
		if change.ExpectedVersion != version || change.CurrentPriority == change.Priority {
			t.Fatalf("normalized change = %#v", change)
		}
	}
	if _, err := service.PlanPriorityChanges(PriorityChangePlanInput{Changes: []PriorityChange{{ID: first.ID, Priority: &firstPriority, ExpectedVersion: &stale}}}); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale version error = %v", err)
	}
}

func TestPlanPriorityChangesRejectsInvalidBatchWithoutWriting(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task := createPriorityChangeTask(t, service, story.ID, "Task", 20)
	deleted := createPriorityChangeTask(t, service, story.ID, "Deleted", 30)
	if err := service.Delete(t.Context(), deleted.ID); err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(service.Root(), task.ID)
	before, _ := os.ReadFile(path)
	entitiesBefore := service.Entities()
	priority := int64(10)
	negative := int64(-1)
	unknownID := domain.ID("TSK-01JEXAMPLE0000000000000")
	tests := []struct {
		name  string
		input PriorityChangePlanInput
		want  error
	}{
		{name: "missing priority", input: PriorityChangePlanInput{Changes: []PriorityChange{{ID: task.ID}}}, want: ErrInvalidPriorityChange},
		{name: "negative", input: PriorityChangePlanInput{Changes: []PriorityChange{{ID: task.ID, Priority: &negative}}}, want: ErrInvalidPriorityChange},
		{name: "duplicate", input: PriorityChangePlanInput{Changes: []PriorityChange{{ID: task.ID, Priority: &priority}, {ID: task.ID, Priority: &priority}}}, want: ErrInvalidPriorityChange},
		{name: "unknown", input: PriorityChangePlanInput{Changes: []PriorityChange{{ID: unknownID, Priority: &priority}}}, want: domain.ErrEntityNotFound},
		{name: "deleted", input: PriorityChangePlanInput{Changes: []PriorityChange{{ID: deleted.ID, Priority: &priority}}}, want: ErrInvalidPriorityChange},
		{name: "mixed", input: PriorityChangePlanInput{Changes: []PriorityChange{{ID: task.ID, Priority: &priority}}, RecommendationIDs: []string{"PR1:ready_order:" + string(task.ID)}}, want: ErrInvalidPriorityChange},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := service.PlanPriorityChanges(test.input); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
	after, _ := os.ReadFile(path)
	if !reflect.DeepEqual(before, after) || !reflect.DeepEqual(entitiesBefore, service.Entities()) {
		t.Fatal("invalid or dry-run plan changed storage")
	}
}

func TestPlanPriorityChangesFromRecommendations(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	parent := createPriorityChangeTask(t, service, story.ID, "Parent", 90)
	bugPriority := int64(10)
	if _, err := service.Create(t.Context(), CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: parent.ID, Priority: &bugPriority}); err != nil {
		t.Fatal(err)
	}
	recommendations, err := service.PriorityRecommendations(query.PriorityRecommendationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var selected query.PriorityRecommendation
	for _, recommendation := range recommendations {
		if recommendation.Entity.ID == parent.ID && recommendation.Rule == query.PriorityRuleParentChildMismatch {
			selected = recommendation
		}
	}
	if selected.ID == "" {
		t.Fatalf("recommendations = %#v", recommendations)
	}
	plan, err := service.PlanPriorityChanges(PriorityChangePlanInput{RecommendationIDs: []string{selected.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Changes) != 1 || len(plan.NoOps) != 0 {
		t.Fatalf("plan = %#v", plan)
	}
	change := plan.Changes[0]
	if change.ID != parent.ID || change.CurrentPriority != 90 || change.Priority != 10 || change.RecommendationID != selected.ID {
		t.Fatalf("recommendation change = %#v", change)
	}
	if _, err := service.PlanPriorityChanges(PriorityChangePlanInput{RecommendationIDs: []string{selected.ID, selected.ID}}); !errors.Is(err, ErrInvalidPriorityChange) {
		t.Fatalf("duplicate recommendation error = %v", err)
	}
	if _, err := service.PlanPriorityChanges(PriorityChangePlanInput{RecommendationIDs: []string{"PR1:unknown"}}); !errors.Is(err, ErrUnknownPriorityRecommendation) {
		t.Fatalf("unknown recommendation error = %v", err)
	}
}

func TestNormalizePriorityChangePlanRejectsStaleRecommendation(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	task, err := domain.NewEntity(domain.KindTask, "Task", "STO-01JEXAMPLE0000000000000", now)
	if err != nil {
		t.Fatal(err)
	}
	task.Priority = 30
	version := storage.Version{Digest: "current", Exists: true}
	entities := map[domain.ID]*domain.Entity{task.ID: task}
	versions := map[domain.ID]storage.Version{task.ID: version}
	recommendation := query.PriorityRecommendation{ID: "PR1:ready_order:" + string(task.ID), Entity: task.Clone(), CurrentPriority: 20, SuggestedPriority: 10}
	_, err = normalizePriorityChangePlan(entities, versions, PriorityChangePlanInput{RecommendationIDs: []string{recommendation.ID}}, []query.PriorityRecommendation{recommendation})
	if !errors.Is(err, ErrInvalidPriorityChange) {
		t.Fatalf("stale recommendation error = %v", err)
	}
	second := recommendation
	second.ID = "PR1:sibling_mismatch:" + string(task.ID)
	second.CurrentPriority = 30
	recommendation.CurrentPriority = 30
	_, err = normalizePriorityChangePlan(entities, versions, PriorityChangePlanInput{RecommendationIDs: []string{recommendation.ID, second.ID}}, []query.PriorityRecommendation{recommendation, second})
	if !errors.Is(err, ErrInvalidPriorityChange) {
		t.Fatalf("duplicate entity recommendation error = %v", err)
	}
}

func createPriorityChangeTask(t *testing.T, service *Service, parent domain.ID, title string, priority int64) *domain.Entity {
	t.Helper()
	entity, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: title, ParentID: parent, Priority: &priority})
	if err != nil {
		t.Fatal(err)
	}
	return entity
}
