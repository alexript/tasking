package service

import (
	"errors"
	"sort"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func priorityApplyFixture(t *testing.T) (*Service, domain.ID, domain.ID, domain.ID) {
	t.Helper()
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Backend", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	first := createPriorityChangeTask(t, base, story.ID, "First", 10)
	second := createPriorityChangeTask(t, base, story.ID, "Second", 20)
	third := createPriorityChangeTask(t, base, story.ID, "Third", 30)
	return base, first.ID, second.ID, third.ID
}

func priorityValue(value int64) *int64 { return &value }

func TestApplyPriorityChangesAppliesBatch(t *testing.T) {
	base, first, second, third := priorityApplyFixture(t)
	before, err := base.Version(second)
	if err != nil {
		t.Fatal(err)
	}

	result, err := base.ApplyPriorityChanges(t.Context(), PriorityChangePlanInput{Changes: []PriorityChange{
		{ID: third, Priority: priorityValue(40)},
		{ID: first, Priority: priorityValue(5)},
		{ID: second, Priority: priorityValue(20)},
	}})
	if err != nil {
		t.Fatalf("ApplyPriorityChanges: %v", err)
	}
	if len(result.Applied) != 2 || len(result.NoOps) != 1 {
		t.Fatalf("result = %#v", result)
	}
	appliedByID := map[domain.ID]AppliedPriorityChange{}
	for _, change := range result.Applied {
		appliedByID[change.ID] = change
	}
	firstApplied := appliedByID[first]
	thirdApplied := appliedByID[third]
	if firstApplied.ID == "" || firstApplied.PreviousPriority != 10 || firstApplied.Priority != 5 || !firstApplied.Version.Exists {
		t.Fatalf("first applied = %#v", firstApplied)
	}
	if thirdApplied.ID == "" || thirdApplied.PreviousPriority != 30 || thirdApplied.Priority != 40 {
		t.Fatalf("second applied = %#v", thirdApplied)
	}
	if !sort.SliceIsSorted(result.Applied, func(left, right int) bool { return result.Applied[left].ID < result.Applied[right].ID }) {
		t.Fatalf("applied not sorted: %#v", result.Applied)
	}
	if result.NoOps[0].ID != second || result.NoOps[0].Priority != 20 || result.NoOps[0].Version.Digest != before.Digest {
		t.Fatalf("no-op = %#v", result.NoOps[0])
	}

	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	firstEntity, _ := loaded.Get(first)
	thirdEntity, _ := loaded.Get(third)
	if firstEntity.Priority != 5 || thirdEntity.Priority != 40 {
		t.Fatalf("disk priorities = %d, %d", firstEntity.Priority, thirdEntity.Priority)
	}
	secondEntity, _ := loaded.Get(second)
	if secondEntity.Priority != 20 {
		t.Fatalf("no-op priority changed: %d", secondEntity.Priority)
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after apply: %#v, %v", issues, err)
	}
}

func TestApplyPriorityChangesIdempotent(t *testing.T) {
	base, first, _, third := priorityApplyFixture(t)
	result, err := base.ApplyPriorityChanges(t.Context(), PriorityChangePlanInput{Changes: []PriorityChange{
		{ID: first, Priority: priorityValue(5)}, {ID: third, Priority: priorityValue(40)},
	}})
	if err != nil || len(result.Applied) != 2 {
		t.Fatalf("first apply = %#v, %v", result, err)
	}
	appliedByID := map[domain.ID]AppliedPriorityChange{}
	for _, change := range result.Applied {
		appliedByID[change.ID] = change
	}
	firstVersion := appliedByID[first].Version
	thirdVersion := appliedByID[third].Version

	repeat, err := base.ApplyPriorityChanges(t.Context(), PriorityChangePlanInput{Changes: []PriorityChange{
		{ID: first, Priority: priorityValue(5)}, {ID: third, Priority: priorityValue(40)},
	}})
	if err != nil {
		t.Fatalf("repeat apply: %v", err)
	}
	if len(repeat.Applied) != 0 || len(repeat.NoOps) != 2 {
		t.Fatalf("repeat result = %#v", repeat)
	}
	noOpByID := map[domain.ID]AppliedPriorityChange{}
	for _, change := range repeat.NoOps {
		noOpByID[change.ID] = change
	}
	if noOpByID[first].Version.Digest != firstVersion.Digest || noOpByID[third].Version.Digest != thirdVersion.Digest {
		t.Fatalf("no-op versions changed: %#v", repeat.NoOps)
	}
	updated, err := base.Get(first)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Priority != 5 {
		t.Fatalf("priority drifted: %d", updated.Priority)
	}
}

func TestApplyPriorityChangesRejectsStaleVersionWithoutWrites(t *testing.T) {
	base, first, second, _ := priorityApplyFixture(t)
	version, err := base.Version(first)
	if err != nil {
		t.Fatal(err)
	}
	stale := version
	stale.Digest = "0000000000000000000000000000000000000000000000000000000000000000"
	_, err = base.ApplyPriorityChanges(t.Context(), PriorityChangePlanInput{Changes: []PriorityChange{
		{ID: second, Priority: priorityValue(99)},
		{ID: first, Priority: priorityValue(5), ExpectedVersion: &stale},
	}})
	if !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale version error = %v", err)
	}
	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	firstEntity, _ := loaded.Get(first)
	secondEntity, _ := loaded.Get(second)
	if firstEntity.Priority != 10 || secondEntity.Priority != 20 {
		t.Fatalf("partial write detected: %d, %d", firstEntity.Priority, secondEntity.Priority)
	}
}

func TestApplyPriorityChangesFromRecommendations(t *testing.T) {
	base, _, _, _ := priorityApplyFixture(t)
	recommendations, err := base.PriorityRecommendations(query.PriorityRecommendationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(recommendations) == 0 {
		t.Fatal("no recommendations produced")
	}
	recommendation := recommendations[0]

	result, err := base.ApplyPriorityChanges(t.Context(), PriorityChangePlanInput{RecommendationIDs: []string{recommendation.ID}})
	if err != nil {
		t.Fatalf("ApplyPriorityChanges: %v", err)
	}
	if len(result.Applied) != 1 || result.Applied[0].ID != recommendation.Entity.ID {
		t.Fatalf("result = %#v", result)
	}
	if result.Applied[0].Priority != recommendation.SuggestedPriority || result.Applied[0].RecommendationID != recommendation.ID {
		t.Fatalf("applied = %#v, recommendation = %#v", result.Applied[0], recommendation)
	}
	if _, err := base.ApplyPriorityChanges(t.Context(), PriorityChangePlanInput{RecommendationIDs: []string{recommendation.ID}}); !errors.Is(err, ErrUnknownPriorityRecommendation) {
		t.Fatalf("repeat recommendation error = %v", err)
	}
}
