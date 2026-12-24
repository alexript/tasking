package query

import (
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func analysisProjectFixture(t *testing.T) (*Index, map[domain.ID]*domain.Entity) {
	t.Helper()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 40, now)
	target := priorityTestEntity(t, entities, domain.KindTask, "Target", story.ID, 20, now)
	other := priorityTestEntity(t, entities, domain.KindTask, "Other", story.ID, 10, now)
	_ = other
	direct := priorityTestEntity(t, entities, domain.KindTask, "Direct", story.ID, 30, now)
	direct.DependsOn = []domain.ID{target.ID}
	transitive := priorityTestEntity(t, entities, domain.KindTask, "Transitive", story.ID, 40, now)
	transitive.DependsOn = []domain.ID{direct.ID}
	otherEpic := priorityTestEntity(t, entities, domain.KindEpic, "Other epic", "", 60, now)
	otherStory := priorityTestEntity(t, entities, domain.KindStory, "Other story", otherEpic.ID, 50, now)
	priorityTestEntity(t, entities, domain.KindTask, "Outside", otherStory.ID, 5, now)
	return NewIndex(entities), entities
}

func recommendationTargets(analysis PriorityAnalysis) []string {
	labels := make([]string, 0, len(analysis.Recommendations))
	for _, recommendation := range analysis.Recommendations {
		labels = append(labels, recommendation.Rule+":"+recommendation.Entity.Title)
	}
	return labels
}

func TestAnalyzePrioritiesProjectScope(t *testing.T) {
	index, _ := analysisProjectFixture(t)
	analysis, err := AnalyzePriorities(index, PriorityAnalysisOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if analysis.AlgorithmVersion != PriorityAnalysisAlgorithmVersion || analysis.Entities != 9 {
		t.Fatalf("analysis header = %#v", analysis)
	}
	if len(analysis.Observations) != 0 {
		t.Fatalf("observations = %#v", analysis.Observations)
	}
	expected := []string{"ready_order:Target", "parent_child_mismatch:Story", "sibling_mismatch:Target", "parent_child_mismatch:Other story", "sibling_mismatch:Direct", "parent_child_mismatch:Epic", "parent_child_mismatch:Other epic"}
	if got := recommendationTargets(analysis); !reflect.DeepEqual(got, expected) {
		t.Fatalf("recommendation order = %v, want %v", got, expected)
	}
	for position := 1; position < len(analysis.Recommendations); position++ {
		if analysis.Recommendations[position-1].Score < analysis.Recommendations[position].Score {
			t.Fatalf("scores are not descending: %v", analysis.Recommendations)
		}
	}
	last := analysis.Recommendations[len(analysis.Recommendations)-2:]
	if last[0].Entity.Kind != domain.KindEpic || last[1].Entity.Kind != domain.KindEpic || last[0].Entity.Priority >= last[1].Entity.Priority {
		t.Fatalf("equal-score tie-breakers are not deterministic by priority: %#v", last)
	}
	repeat, err := AnalyzePriorities(index, PriorityAnalysisOptions{})
	if err != nil {
		t.Fatal(err)
	}
	first, err := json.Marshal(analysis)
	if err != nil {
		t.Fatal(err)
	}
	second, err := json.Marshal(repeat)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("analysis is not stable:\n%s\n%s", first, second)
	}
}

func TestAnalyzePrioritiesEntityScope(t *testing.T) {
	index, entities := analysisProjectFixture(t)
	target := analysisFind(t, entities, domain.KindTask, "Target")
	analysis, err := AnalyzePriorities(index, PriorityAnalysisOptions{ID: target.ID})
	if err != nil {
		t.Fatal(err)
	}
	if analysis.ID != target.ID || analysis.Entities != 1 || analysis.Observations == nil || len(analysis.Observations) != 0 {
		t.Fatalf("entity scope header = %#v", analysis)
	}
	expected := []string{"ready_order:Target", "sibling_mismatch:Target"}
	if got := recommendationTargets(analysis); !reflect.DeepEqual(got, expected) {
		t.Fatalf("entity recommendations = %v, want %v", got, expected)
	}
	for _, recommendation := range analysis.Recommendations {
		if recommendation.Entity.ID != target.ID {
			t.Fatalf("foreign recommendation %#v in entity scope", recommendation.Entity.ID)
		}
	}
	epicAnalysis, err := AnalyzePriorities(index, PriorityAnalysisOptions{ID: target.ParentID})
	if err != nil {
		t.Fatal(err)
	}
	if epicAnalysis.Entities != 1 || len(epicAnalysis.Recommendations) != 1 || epicAnalysis.Recommendations[0].Rule != "parent_child_mismatch" {
		t.Fatalf("story analysis = %#v", epicAnalysis)
	}
	if _, err := AnalyzePriorities(index, PriorityAnalysisOptions{ID: "TSK-01JEXAMPLE0000000000000"}); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown entity error = %v", err)
	}
}

func TestAnalyzePrioritiesUnblockScope(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 1, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 2, now)
	blocker := priorityTestEntity(t, entities, domain.KindTask, "Blocker", story.ID, 50, now)
	first := priorityTestEntity(t, entities, domain.KindTask, "First", story.ID, 10, now)
	first.DependsOn = []domain.ID{blocker.ID}
	second := priorityTestEntity(t, entities, domain.KindTask, "Second", story.ID, 20, now)
	second.DependsOn = []domain.ID{blocker.ID}
	index := NewIndex(entities)

	analysis, err := AnalyzePriorities(index, PriorityAnalysisOptions{})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, recommendation := range analysis.Recommendations {
		if recommendation.Rule != "unblock_impact" || recommendation.Entity.ID != blocker.ID {
			continue
		}
		found = true
		if recommendation.CurrentPriority != 50 || recommendation.SuggestedPriority != 10 || recommendation.Score <= 0 {
			t.Fatalf("unblock recommendation = %#v", recommendation)
		}
	}
	if !found {
		t.Fatalf("unblock recommendation missing: %v", recommendationTargets(analysis))
	}
	single, err := AnalyzePriorities(index, PriorityAnalysisOptions{ID: blocker.ID})
	if err != nil {
		t.Fatal(err)
	}
	if single.Entities != 1 || len(single.Recommendations) == 0 {
		t.Fatalf("blocker analysis = %#v", single)
	}
	for _, recommendation := range single.Recommendations {
		if recommendation.Entity.ID != blocker.ID {
			t.Fatalf("foreign recommendation %#v in entity scope", recommendation.Entity.ID)
		}
	}
}

func TestAnalyzePrioritiesAncestorScope(t *testing.T) {
	index, entities := analysisProjectFixture(t)
	storyEntity := analysisFind(t, entities, domain.KindStory, "Story")
	analysis, err := AnalyzePriorities(index, PriorityAnalysisOptions{AncestorID: storyEntity.ID})
	if err != nil {
		t.Fatal(err)
	}
	if analysis.AncestorID != storyEntity.ID || analysis.Entities != 4 {
		t.Fatalf("branch header = %#v", analysis)
	}
	expected := []string{"ready_order:Target", "sibling_mismatch:Target", "sibling_mismatch:Direct"}
	if got := recommendationTargets(analysis); !reflect.DeepEqual(got, expected) {
		t.Fatalf("branch recommendations = %v, want %v", got, expected)
	}
	for _, recommendation := range analysis.Recommendations {
		if recommendation.Entity.ParentID != storyEntity.ID {
			t.Fatalf("foreign recommendation %#v outside branch", recommendation.Entity.ID)
		}
	}
	epicEntity := analysisFind(t, entities, domain.KindEpic, "Epic")
	epicAnalysis, err := AnalyzePriorities(index, PriorityAnalysisOptions{AncestorID: epicEntity.ID})
	if err != nil {
		t.Fatal(err)
	}
	if epicAnalysis.Entities != 5 || len(epicAnalysis.Recommendations) == 0 {
		t.Fatalf("epic branch analysis = %#v", epicAnalysis)
	}
	if _, err := AnalyzePriorities(index, PriorityAnalysisOptions{AncestorID: "STO-01JEXAMPLE0000000000000"}); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown ancestor error = %v", err)
	}
}

func TestAnalyzePrioritiesObservations(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 40, now)
	missingID := domain.ID("TSK-01JEXAMPLE0000000000000")
	dependent := priorityTestEntity(t, entities, domain.KindTask, "Dependent", story.ID, 20, now)
	dependent.DependsOn = []domain.ID{missingID}
	invalid := priorityTestEntity(t, entities, domain.KindTask, "Invalid", story.ID, 20, now)
	invalid.DependsOn = []domain.ID{epic.ID}
	orphan := priorityTestEntity(t, entities, domain.KindTask, "Orphan", missingID, 20, now)
	root := priorityTestEntity(t, entities, domain.KindTask, "Root", epic.ID, 20, now)
	root.ParentID = ""
	nested := priorityTestEntity(t, entities, domain.KindTask, "Nested", root.ID, 20, now)
	index := NewIndex(entities)

	analysis, err := AnalyzePriorities(index, PriorityAnalysisOptions{})
	if err != nil {
		t.Fatal(err)
	}
	type expectedObservation struct {
		rule     string
		entity   domain.ID
		severity PrioritySeverity
	}
	expected := []expectedObservation{
		{"missing_parent", orphan.ID, PrioritySeverityCritical},
		{"ancestor_not_epic", root.ID, PrioritySeverityWarning},
		{"ancestor_not_epic", nested.ID, PrioritySeverityWarning},
		{"invalid_dependency", invalid.ID, PrioritySeverityWarning},
		{"missing_dependency", dependent.ID, PrioritySeverityWarning},
	}
	sort.Slice(expected, func(i, j int) bool {
		if prioritySeverityRank(expected[i].severity) != prioritySeverityRank(expected[j].severity) {
			return prioritySeverityRank(expected[i].severity) < prioritySeverityRank(expected[j].severity)
		}
		if expected[i].rule != expected[j].rule {
			return expected[i].rule < expected[j].rule
		}
		return expected[i].entity < expected[j].entity
	})
	if len(analysis.Observations) != len(expected) {
		t.Fatalf("observations = %#v", analysis.Observations)
	}
	for position, want := range expected {
		got := analysis.Observations[position]
		qualifier := ""
		switch want.rule {
		case "invalid_dependency":
			qualifier = ":" + string(epic.ID)
		case "missing_dependency":
			qualifier = ":" + string(missingID)
		}
		wantID := "PA1:" + want.rule + ":" + string(want.entity) + qualifier
		if got.ID != wantID || got.Rule != want.rule || got.EntityID != want.entity || got.Severity != want.severity || got.Detail == "" {
			t.Fatalf("observation %d = %#v, want %#v", position, got, want)
		}
	}
	repeat, err := AnalyzePriorities(index, PriorityAnalysisOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(analysis.Observations, repeat.Observations) {
		t.Fatalf("observation order is not stable: %#v vs %#v", analysis.Observations, repeat.Observations)
	}
}

func TestAnalyzePrioritiesFilters(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 40, now)
	priorityTestEntity(t, entities, domain.KindTask, "First", story.ID, 10, now)
	priorityTestEntity(t, entities, domain.KindTask, "Second", story.ID, 20, now)
	done := priorityTestEntity(t, entities, domain.KindTask, "Done", story.ID, 5, now)
	done.CompletedAt = &now
	deleted := priorityTestEntity(t, entities, domain.KindTask, "Deleted", story.ID, 1, now)
	deleted.DeletedAt = &now
	index := NewIndex(entities)

	analysis, err := AnalyzePriorities(index, PriorityAnalysisOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if analysis.Entities != 4 || len(analysis.Recommendations) != 2 {
		t.Fatalf("default analysis = %#v", analysis)
	}
	included, err := AnalyzePriorities(index, PriorityAnalysisOptions{IncludeDone: true, IncludeDeleted: true})
	if err != nil {
		t.Fatal(err)
	}
	if included.Entities != 6 || len(included.Recommendations) != 2 || included.Recommendations[0].SuggestedPriority != 1 {
		t.Fatalf("included analysis = %#v", included)
	}
	kindFiltered, err := AnalyzePriorities(index, PriorityAnalysisOptions{Kinds: []domain.Kind{domain.KindTask}})
	if err != nil {
		t.Fatal(err)
	}
	if kindFiltered.Entities != 2 || len(kindFiltered.Recommendations) != 0 {
		t.Fatalf("kind filtered analysis = %#v", kindFiltered)
	}
	scored, err := AnalyzePriorities(index, PriorityAnalysisOptions{MinScore: 0.4})
	if err != nil {
		t.Fatal(err)
	}
	if len(scored.Recommendations) != 1 || scored.Recommendations[0].Entity.ID != story.ID || scored.Recommendations[0].Score < 0.4 {
		t.Fatalf("min score analysis = %#v", scored)
	}
	limited, err := AnalyzePriorities(index, PriorityAnalysisOptions{MinScore: 0.1, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(limited.Recommendations) != 1 || limited.Recommendations[0].Entity.ID != story.ID {
		t.Fatalf("limited analysis = %#v", limited)
	}
	if _, err := AnalyzePriorities(index, PriorityAnalysisOptions{ID: epic.ID, AncestorID: story.ID}); err == nil {
		t.Fatal("mutually exclusive scopes were accepted")
	}
	if _, err := AnalyzePriorities(index, PriorityAnalysisOptions{Kinds: []domain.Kind{"feature"}}); err == nil {
		t.Fatal("invalid kind was accepted")
	}
	if _, err := AnalyzePriorities(index, PriorityAnalysisOptions{Limit: -1}); err == nil {
		t.Fatal("negative limit was accepted")
	}
	if _, err := AnalyzePriorities(index, PriorityAnalysisOptions{MinScore: 1.5}); err == nil {
		t.Fatal("out of range min_score was accepted")
	}
	if _, err := AnalyzePriorities(nil, PriorityAnalysisOptions{}); err == nil {
		t.Fatal("nil index was accepted")
	}
}

func TestEffectivePriorityAnalysisOptions(t *testing.T) {
	effective := EffectivePriorityAnalysisOptions(PriorityAnalysisOptions{})
	if effective.Limit != DefaultAnalysisLimit || effective.MinScore != 0 || len(effective.Kinds) != 5 {
		t.Fatalf("default effective options = %#v", effective)
	}
	effective = EffectivePriorityAnalysisOptions(PriorityAnalysisOptions{Limit: 3, MinScore: 2, Kinds: []domain.Kind{domain.KindBug, "feature"}})
	if effective.Limit != 3 || effective.MinScore != 1 || len(effective.Kinds) != 1 || effective.Kinds[0] != domain.KindBug {
		t.Fatalf("clamped effective options = %#v", effective)
	}
}

func analysisFind(t *testing.T, entities map[domain.ID]*domain.Entity, kind domain.Kind, title string) *domain.Entity {
	t.Helper()
	for _, entity := range entities {
		if entity.Kind == kind && entity.Title == title {
			return entity
		}
	}
	t.Fatalf("entity %s %q not found", kind, title)
	return nil
}

func TestAnalyzePrioritiesEmptyProject(t *testing.T) {
	analysis, err := AnalyzePriorities(NewIndex(map[domain.ID]*domain.Entity{}), PriorityAnalysisOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if analysis.Entities != 0 || len(analysis.Observations) != 0 || len(analysis.Recommendations) != 0 {
		t.Fatalf("empty analysis = %#v", analysis)
	}
}

func TestAnalyzePrioritiesPreservesUnicodeReasons(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Корневой эпик 🚀", "", 10, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "История с высоким приоритетом 世界", epic.ID, 80, now)
	parent := priorityTestEntity(t, entities, domain.KindTask, "Задача с наибольшим приоритетом", story.ID, 90, now)
	priorityTestEntity(t, entities, domain.KindBug, "Несрочная ошибка", parent.ID, 10, now)
	analysis, err := AnalyzePriorities(NewIndex(entities), PriorityAnalysisOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(analysis.Recommendations) == 0 {
		t.Fatal("Unicode mismatch did not produce a recommendation")
	}
	found := false
	for _, recommendation := range analysis.Recommendations {
		for _, reason := range recommendation.Reasons {
			found = found || strings.Contains(reason, "Корневой эпик 🚀") || strings.Contains(reason, "История с высоким приоритетом 世界") || strings.Contains(reason, "Задача с наибольшим приоритетом")
		}
	}
	if !found {
		t.Fatalf("Unicode titles missing from reasons: %#v", analysis.Recommendations)
	}
}
