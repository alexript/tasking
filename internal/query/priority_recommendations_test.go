package query

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestPriorityRecommendationsParentChildMismatch(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 100, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 80, now)
	parent := priorityTestEntity(t, entities, domain.KindTask, "Parent", story.ID, 90, now)
	priorityTestEntity(t, entities, domain.KindBug, "Urgent bug", parent.ID, 10, now)
	index := NewIndex(entities)
	before := index.Snapshot()

	recommendations, err := PriorityRecommendations(index, PriorityRecommendationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	recommendation := findPriorityRecommendation(t, recommendations, parent.ID, PriorityRuleParentChildMismatch)
	if recommendation.ID != "PR1:"+PriorityRuleParentChildMismatch+":"+string(parent.ID) || recommendation.AlgorithmVersion != PriorityRecommendationAlgorithmVersion {
		t.Fatalf("recommendation identity = %#v", recommendation)
	}
	if recommendation.CurrentPriority != 90 || recommendation.SuggestedPriority != 10 || len(recommendation.Reasons) == 0 {
		t.Fatalf("recommendation = %#v", recommendation)
	}
	assertRecommendationFactors(t, recommendation)
	for range 20 {
		repeated, err := PriorityRecommendations(index, PriorityRecommendationOptions{})
		if err != nil || !reflect.DeepEqual(recommendations, repeated) {
			t.Fatalf("repeated recommendations = %#v, error = %v", repeated, err)
		}
	}
	if !reflect.DeepEqual(before, index.Snapshot()) {
		t.Fatal("PriorityRecommendations changed entities")
	}
}

func TestPriorityRecommendationsSiblingAndReadyOrder(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 20, now)
	target := priorityTestEntity(t, entities, domain.KindTask, "Impactful", story.ID, 50, now)
	priorityTestEntity(t, entities, domain.KindTask, "Sibling", story.ID, 10, now)
	blocked := priorityTestEntity(t, entities, domain.KindTask, "Blocked", story.ID, 60, now)
	blocked.DependsOn = []domain.ID{target.ID}

	recommendations, err := PriorityRecommendations(NewIndex(entities), PriorityRecommendationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range []string{PriorityRuleSiblingMismatch, PriorityRuleReadyOrder} {
		recommendation := findPriorityRecommendation(t, recommendations, target.ID, rule)
		if recommendation.SuggestedPriority != 10 || recommendation.Score <= 0 {
			t.Fatalf("%s recommendation = %#v", rule, recommendation)
		}
		assertRecommendationFactors(t, recommendation)
	}
}

func TestPriorityRecommendationsUnblockImpact(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 20, now)
	blocker := priorityTestEntity(t, entities, domain.KindTask, "Blocker", story.ID, 100, now)
	first := priorityTestEntity(t, entities, domain.KindTask, "First", story.ID, 10, now)
	first.DependsOn = []domain.ID{blocker.ID}
	second := priorityTestEntity(t, entities, domain.KindTask, "Second", story.ID, 20, now)
	second.DependsOn = []domain.ID{blocker.ID}
	transitive := priorityTestEntity(t, entities, domain.KindTask, "Transitive", story.ID, 30, now)
	transitive.DependsOn = []domain.ID{first.ID}

	recommendations, err := PriorityRecommendations(NewIndex(entities), PriorityRecommendationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	recommendation := findPriorityRecommendation(t, recommendations, blocker.ID, PriorityRuleUnblockImpact)
	if recommendation.SuggestedPriority != 10 || recommendation.Score <= 0 {
		t.Fatalf("unblock recommendation = %#v", recommendation)
	}
	assertRecommendationFactors(t, recommendation)
	if len(recommendation.Factors) != 3 || recommendation.Factors[0].Name != "unblock_impact" || recommendation.Factors[0].Value != 1 {
		t.Fatalf("impact factors = %#v", recommendation.Factors)
	}
}

func TestPriorityRecommendationsFiltersAndDeleted(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 100, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 80, now)
	parent := priorityTestEntity(t, entities, domain.KindTask, "Parent", story.ID, 90, now)
	priorityTestEntity(t, entities, domain.KindBug, "Bug", parent.ID, 10, now)
	parent.DeletedAt = &now
	index := NewIndex(entities)

	recommendations, err := PriorityRecommendations(index, PriorityRecommendationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if hasPriorityRecommendation(recommendations, parent.ID, PriorityRuleParentChildMismatch) {
		t.Fatalf("deleted parent received recommendation: %#v", recommendations)
	}
	recommendations, err = PriorityRecommendations(index, PriorityRecommendationOptions{IncludeDeleted: true})
	if err != nil {
		t.Fatal(err)
	}
	findPriorityRecommendation(t, recommendations, parent.ID, PriorityRuleParentChildMismatch)

	recommendations, err = PriorityRecommendations(index, PriorityRecommendationOptions{IncludeDeleted: true, Kinds: []domain.Kind{domain.KindTask}})
	if err != nil {
		t.Fatal(err)
	}
	for _, recommendation := range recommendations {
		if recommendation.Entity.Kind != domain.KindTask {
			t.Fatalf("kind filter returned %#v", recommendation)
		}
	}
	recommendations, err = PriorityRecommendations(index, PriorityRecommendationOptions{AncestorID: "EPI-01JEXAMPLE0000000000000"})
	if err != nil || len(recommendations) != 0 {
		t.Fatalf("unknown ancestor recommendations = %#v, error = %v", recommendations, err)
	}
	if _, err := PriorityRecommendations(index, PriorityRecommendationOptions{Kinds: []domain.Kind{"unknown"}}); err == nil {
		t.Fatal("invalid kind accepted")
	}
}

func findPriorityRecommendation(t *testing.T, recommendations []PriorityRecommendation, id domain.ID, rule string) PriorityRecommendation {
	t.Helper()
	for _, recommendation := range recommendations {
		if recommendation.Entity.ID == id && recommendation.Rule == rule {
			return recommendation
		}
	}
	t.Fatalf("recommendation %s for %s not found in %#v", rule, id, recommendations)
	return PriorityRecommendation{}
}

func hasPriorityRecommendation(recommendations []PriorityRecommendation, id domain.ID, rule string) bool {
	for _, recommendation := range recommendations {
		if recommendation.Entity.ID == id && recommendation.Rule == rule {
			return true
		}
	}
	return false
}

func assertRecommendationFactors(t *testing.T, recommendation PriorityRecommendation) {
	t.Helper()
	if len(recommendation.Factors) == 0 {
		t.Fatal("recommendation has no factors")
	}
	total := 0.0
	for _, factor := range recommendation.Factors {
		if factor.Name == "" || factor.Value < 0 || factor.Value > 1 || factor.Weight <= 0 || factor.Contribution < 0 {
			t.Fatalf("invalid factor = %#v", factor)
		}
		total += factor.Contribution
	}
	if math.Abs(total-recommendation.Score) > 0.000002 {
		t.Fatalf("score = %f, factor contributions = %f", recommendation.Score, total)
	}
}
