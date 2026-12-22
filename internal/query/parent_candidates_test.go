package query

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func parentCandidateEntity(id domain.ID, kind domain.Kind, title, description, parent string, priority int64) *domain.Entity {
	return &domain.Entity{
		ID: id, Kind: kind, Title: title, Description: description,
		ParentID:  domain.ID(parent),
		Priority:  priority,
		CreatedAt: time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC),
	}
}

func parentCandidateIndex() (*Index, map[domain.ID]*domain.Entity) {
	entities := map[domain.ID]*domain.Entity{
		"EPI-1": parentCandidateEntity("EPI-1", domain.KindEpic, "Localization", "", "", 10),
		"EPI-2": parentCandidateEntity("EPI-2", domain.KindEpic, "Reporting", "", "", 10),
		"STO-1": parentCandidateEntity("STO-1", domain.KindStory, "Fix locale escaping", "messages files", "EPI-1", 10),
		"STO-2": parentCandidateEntity("STO-2", domain.KindStory, "Unrelated reporting", "charts", "EPI-1", 10),
		"STO-3": parentCandidateEntity("STO-3", domain.KindStory, "Deleted escaping story", "", "EPI-1", 10),
		"STO-4": parentCandidateEntity("STO-4", domain.KindStory, "Done escaping story", "", "EPI-1", 10),
		"STO-5": parentCandidateEntity("STO-5", domain.KindStory, "Charts reporting", "", "EPI-2", 10),
		"TSK-1": parentCandidateEntity("TSK-1", domain.KindTask, "Fix locale escaping in parser", "", "STO-1", 10),
		"TSK-2": parentCandidateEntity("TSK-2", domain.KindTask, "Charts reporting source", "", "STO-2", 10),
		"TSK-9": parentCandidateEntity("TSK-9", domain.KindTask, "Done escaping task", "", "STO-4", 10),
	}
	entities["STO-3"].DeletedAt = &entities["STO-3"].CreatedAt
	entities["TSK-9"].CompletedAt = &entities["TSK-9"].CreatedAt
	index := NewIndex(entities)
	return index, entities
}

func parentCandidateNames(candidates []ParentCandidate) []string {
	names := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		names = append(names, string(candidate.Entity.ID))
	}
	return names
}

func assertParentFactorShape(t *testing.T, factors []SimilarityFactor, expectedKind domain.Kind) {
	t.Helper()
	if len(factors) != 4 {
		t.Fatalf("factors = %#v", factors)
	}
	want := []string{"title", "description", "kind", "ancestry"}
	for index, factor := range factors {
		if factor.Name != want[index] {
			t.Fatalf("factor %d name = %s, want %s", index, factor.Name, want[index])
		}
	}
	if factors[2].Score != 1 || len(factors[2].Terms) != 1 || factors[2].Terms[0] != string(expectedKind) {
		t.Fatalf("kind factor = %#v, want score 1 with terms [%s]", factors[2], expectedKind)
	}
	total := 0.0
	for _, factor := range factors {
		total += factor.Weight
	}
	if total < 0.99 || total > 1.01 {
		t.Fatalf("factor weights sum to %f", total)
	}
}

func TestParentCandidatesTaskDraftMatchesActiveStories(t *testing.T) {
	index, _ := parentCandidateIndex()
	candidates, err := ParentCandidates(index, domain.KindTask, "Fix locale escaping", "messages files", ParentCandidateOptions{})
	if err != nil {
		t.Fatalf("ParentCandidates: %v", err)
	}
	if names := parentCandidateNames(candidates); len(names) != 3 || names[0] != "STO-1" {
		t.Fatalf("candidates = %v", names)
	}
	for _, candidate := range candidates {
		if candidate.Entity.ID == "STO-3" || candidate.Entity.ID == "STO-4" {
			t.Fatalf("done or deleted story offered: %s", candidate.Entity.ID)
		}
	}
	if candidates[0].Score <= candidates[1].Score {
		t.Fatalf("scores not descending: %f <= %f", candidates[0].Score, candidates[1].Score)
	}
	first := candidates[0]
	if first.Entity.Kind != domain.KindStory {
		t.Fatalf("candidate kind = %s", first.Entity.Kind)
	}
	if len(first.Ancestors) != 1 || first.Ancestors[0].ID != "EPI-1" {
		t.Fatalf("ancestors = %#v", first.Ancestors)
	}
	assertParentFactorShape(t, first.Factors, domain.KindStory)
	if first.Score < 0.5 {
		t.Fatalf("matching story score = %f", first.Score)
	}
	for _, candidate := range candidates {
		if candidate.Entity.Kind != domain.KindStory {
			t.Fatalf("epic offered as direct parent: %#v", candidate.Entity)
		}
	}
}

func TestParentCandidatesBugDraftMatchesActiveTasks(t *testing.T) {
	index, _ := parentCandidateIndex()
	candidates, err := ParentCandidates(index, domain.KindBug, "Locale escaping regression", "", ParentCandidateOptions{})
	if err != nil {
		t.Fatalf("ParentCandidates: %v", err)
	}
	if names := parentCandidateNames(candidates); len(names) != 2 || names[0] != "TSK-1" || names[1] != "TSK-2" {
		t.Fatalf("candidates = %v", names)
	}
	first := candidates[0]
	if first.Entity.Kind != domain.KindTask {
		t.Fatalf("candidate kind = %s", first.Entity.Kind)
	}
	if len(first.Ancestors) != 2 || first.Ancestors[0].ID != "EPI-1" || first.Ancestors[1].ID != "STO-1" {
		t.Fatalf("ancestors = %#v", first.Ancestors)
	}
	assertParentFactorShape(t, first.Factors, domain.KindTask)
	if first.Score <= candidates[1].Score {
		t.Fatalf("scores not descending: %f <= %f", first.Score, candidates[1].Score)
	}
	ancestry := first.Factors[3]
	if ancestry.Score <= 0 || len(ancestry.Terms) == 0 {
		t.Fatalf("ancestry factor = %#v", ancestry)
	}
	for _, candidate := range candidates {
		if candidate.Entity.Kind == domain.KindEpic || candidate.Entity.Kind == domain.KindStory {
			t.Fatalf("non-task offered as bug parent: %#v", candidate.Entity)
		}
	}
}

func TestParentCandidatesExcludesDoneDeletedAndHonorsAncestor(t *testing.T) {
	index, _ := parentCandidateIndex()
	options := ParentCandidateOptions{AncestorID: "EPI-2"}
	candidates, err := ParentCandidates(index, domain.KindTask, "Charts reporting", "", options)
	if err != nil {
		t.Fatalf("ParentCandidates: %v", err)
	}
	if names := parentCandidateNames(candidates); len(names) != 1 || names[0] != "STO-5" {
		t.Fatalf("ancestor filtered candidates = %v", names)
	}
	if len(candidates[0].Ancestors) != 1 || candidates[0].Ancestors[0].ID != "EPI-2" {
		t.Fatalf("ancestors = %#v", candidates[0].Ancestors)
	}
	if nested, err := ParentCandidates(index, domain.KindBug, "Locale escaping regression", "", ParentCandidateOptions{AncestorID: "STO-1"}); err != nil || len(nested) != 1 || nested[0].Entity.ID != "TSK-1" {
		t.Fatalf("nested ancestor = %#v, %v", nested, err)
	}
	if empty, err := ParentCandidates(index, domain.KindBug, "Locale escaping regression", "", ParentCandidateOptions{AncestorID: "STO-5"}); err != nil || len(empty) != 0 {
		t.Fatalf("ancestor without tasks = %#v, %v", empty, err)
	}
	if unknown, err := ParentCandidates(index, domain.KindTask, "Charts reporting", "", ParentCandidateOptions{AncestorID: "EPI-9"}); err != nil || len(unknown) != 0 {
		t.Fatalf("unknown ancestor = %#v, %v", unknown, err)
	}
}

func TestParentCandidatesRankingTieBreakersAreDeterministic(t *testing.T) {
	createdAt := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{
		"EPI-1": parentCandidateEntity("EPI-1", domain.KindEpic, "Delivery", "", "", 10),
		"STO-B": parentCandidateEntity("STO-B", domain.KindStory, "Locale fix work", "", "EPI-1", 10),
		"STO-A": parentCandidateEntity("STO-A", domain.KindStory, "Locale fix work", "", "EPI-1", 10),
	}
	entities["STO-A"].CreatedAt = createdAt.Add(-time.Hour)
	index := NewIndex(entities)
	candidates, err := ParentCandidates(index, domain.KindTask, "Locale fix work", "", ParentCandidateOptions{})
	if err != nil {
		t.Fatalf("ParentCandidates: %v", err)
	}
	if names := parentCandidateNames(candidates); len(names) != 2 || names[0] != "STO-A" || names[1] != "STO-B" {
		t.Fatalf("tie-broken candidates = %v", names)
	}
	repeat, err := ParentCandidates(index, domain.KindTask, "Locale fix work", "", ParentCandidateOptions{})
	if err != nil {
		t.Fatalf("ParentCandidates repeat: %v", err)
	}
	for index := range candidates {
		if candidates[index].Score != repeat[index].Score || candidates[index].Entity.ID != repeat[index].Entity.ID {
			t.Fatalf("repeat changed order: %v vs %v", candidates, repeat)
		}
	}
}

func TestParentCandidatesRespectsLimitAndMinScore(t *testing.T) {
	index, _ := parentCandidateIndex()
	limited, err := ParentCandidates(index, domain.KindTask, "Fix locale escaping", "", ParentCandidateOptions{Limit: 1})
	if err != nil {
		t.Fatalf("ParentCandidates: %v", err)
	}
	if names := parentCandidateNames(limited); len(names) != 1 || names[0] != "STO-1" {
		t.Fatalf("limited candidates = %v", names)
	}
	filtered, err := ParentCandidates(index, domain.KindTask, "Fix locale escaping", "", ParentCandidateOptions{MinScore: 0.45})
	if err != nil {
		t.Fatalf("ParentCandidates: %v", err)
	}
	if names := parentCandidateNames(filtered); len(names) != 1 || names[0] != "STO-1" {
		t.Fatalf("min_score candidates = %v", names)
	}
	if strict, err := ParentCandidates(index, domain.KindTask, "Fix locale escaping", "", ParentCandidateOptions{MinScore: 0.6}); err != nil || len(strict) != 0 {
		t.Fatalf("strict min_score candidates = %v, %v", strict, err)
	}
}

func TestParentCandidatesRussianDraftMatchesRussianStory(t *testing.T) {
	entities := map[domain.ID]*domain.Entity{
		"EPI-1": parentCandidateEntity("EPI-1", domain.KindEpic, "Локализация", "", "", 10),
		"STO-1": parentCandidateEntity("STO-1", domain.KindStory, "Исправить экранирование локалей", "файлы сообщений", "EPI-1", 10),
		"STO-2": parentCandidateEntity("STO-2", domain.KindStory, "Отчёты по графику", "", "EPI-1", 10),
	}
	index := NewIndex(entities)
	candidates, err := ParentCandidates(index, domain.KindTask, "Исправить экранирование локалей", "файлы сообщений", ParentCandidateOptions{})
	if err != nil {
		t.Fatalf("ParentCandidates: %v", err)
	}
	if names := parentCandidateNames(candidates); len(names) != 2 || names[0] != "STO-1" {
		t.Fatalf("candidates = %v", names)
	}
	if candidates[0].Score < 0.5 {
		t.Fatalf("russian match score = %f", candidates[0].Score)
	}
}

func TestParentCandidatesValidatesDraftInput(t *testing.T) {
	index, _ := parentCandidateIndex()
	for _, kind := range []domain.Kind{domain.KindEpic, domain.KindStory, domain.KindSubtask, "", "feature"} {
		if _, err := ParentCandidates(index, kind, "Fix locale escaping", "", ParentCandidateOptions{}); err == nil {
			t.Fatalf("kind %q was accepted", kind)
		} else if !strings.Contains(err.Error(), "unsupported draft kind") {
			t.Fatalf("kind %q error = %v", kind, err)
		}
	}
	if _, err := ParentCandidates(index, domain.KindTask, "", "", ParentCandidateOptions{}); err == nil {
		t.Fatal("empty title was accepted")
	}
	if _, err := ParentCandidates(index, domain.KindTask, "   ", "", ParentCandidateOptions{}); err == nil {
		t.Fatal("blank title was accepted")
	}
}

func TestEffectiveParentCandidateOptions(t *testing.T) {
	effective := EffectiveParentCandidateOptions(ParentCandidateOptions{})
	if effective.Limit != DefaultParentCandidateLimit || effective.MinScore != 0 || effective.AncestorID != "" {
		t.Fatalf("defaults = %#v", effective)
	}
	effective = EffectiveParentCandidateOptions(ParentCandidateOptions{Limit: 3, MinScore: 1.5, AncestorID: "EPI-1"})
	if effective.Limit != 3 || effective.MinScore != 1 {
		t.Fatalf("clamped options = %#v", effective)
	}
	effective = EffectiveParentCandidateOptions(ParentCandidateOptions{Limit: -1, MinScore: -0.5})
	if effective.Limit != DefaultParentCandidateLimit || effective.MinScore != 0 {
		t.Fatalf("clamped options = %#v", effective)
	}
}
