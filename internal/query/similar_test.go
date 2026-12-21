package query

import (
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func similarEntity(id domain.ID, kind domain.Kind, title, description, result string, parent domain.ID, priority int64) *domain.Entity {
	return &domain.Entity{
		ID: id, Kind: kind, Title: title, Description: description, Result: result,
		ParentID: parent, Priority: priority,
		CreatedAt: time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC),
	}
}

func TestSimilarCandidatesRanksAndLimits(t *testing.T) {
	source := similarEntity("TSK-1", domain.KindTask, "Fix locale escaping", "messages files", "", "", 10)
	entities := map[domain.ID]*domain.Entity{
		"TSK-1": source,
		"TSK-2": similarEntity("TSK-2", domain.KindTask, "Fix locale escaping in yaml", "messages files", "", "", 10),
		"TSK-3": similarEntity("TSK-3", domain.KindTask, "Add locale validation", "checks", "", "", 10),
		"TSK-4": similarEntity("TSK-4", domain.KindTask, "Unrelated work", "something else", "", "", 10),
		"EPI-1": similarEntity("EPI-1", domain.KindEpic, "Fix locale escaping epic", "", "", "", 10),
	}
	index := NewIndex(entities)
	candidates := SimilarCandidates(index, source, SimilarOptions{Limit: 2})
	if len(candidates) != 2 {
		t.Fatalf("candidates = %#v", candidates)
	}
	if candidates[0].Entity.ID != "TSK-2" {
		t.Fatalf("first candidate = %s", candidates[0].Entity.ID)
	}
	if candidates[1].Entity.ID != "TSK-3" {
		t.Fatalf("second candidate = %s", candidates[1].Entity.ID)
	}
	if candidates[0].Score <= candidates[1].Score {
		t.Fatalf("scores not descending: %f <= %f", candidates[0].Score, candidates[1].Score)
	}
	if candidates[0].AlreadyRelated {
		t.Fatal("candidate must not be marked as already related")
	}
	for _, candidate := range candidates {
		if len(candidate.Factors) != 6 {
			t.Fatalf("factors = %#v", candidate.Factors)
		}
	}
}

func TestSimilarCandidatesDefaultsExcludeSourceAndUnsupportedKinds(t *testing.T) {
	source := similarEntity("TSK-1", domain.KindTask, "Fix locale", "", "", "", 10)
	entities := map[domain.ID]*domain.Entity{
		"TSK-1": source,
		"EPI-1": similarEntity("EPI-1", domain.KindEpic, "Fix locale epic", "", "", "", 10),
		"STO-1": similarEntity("STO-1", domain.KindStory, "Fix locale story", "", "", "EPI-1", 10),
		"TSK-2": similarEntity("TSK-2", domain.KindTask, "Fix locale again", "", "", "", 10),
		"BUG-1": similarEntity("BUG-1", domain.KindBug, "Locale escaping bug", "", "", "TSK-2", 10),
	}
	index := NewIndex(entities)
	candidates := SimilarCandidates(index, source, SimilarOptions{})
	ids := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		ids = append(ids, string(candidate.Entity.ID))
	}
	if len(ids) != 2 || ids[0] != "TSK-2" || ids[1] != "BUG-1" {
		t.Fatalf("default candidates = %v", ids)
	}

	epicKinds := SimilarCandidates(index, source, SimilarOptions{Kinds: []domain.Kind{domain.KindEpic}})
	if len(epicKinds) != 0 {
		t.Fatalf("epic kinds returned %d candidates", len(epicKinds))
	}
	storyKinds := SimilarCandidates(index, source, SimilarOptions{Kinds: []domain.Kind{domain.KindTask, domain.KindStory}})
	if len(storyKinds) != 1 || storyKinds[0].Entity.ID != "TSK-2" {
		t.Fatalf("story is an unsupported kind and must be dropped: %#v", storyKinds)
	}
}

func TestSimilarCandidatesFiltersStateAndAncestor(t *testing.T) {
	source := similarEntity("TSK-1", domain.KindTask, "Fix locale escaping", "", "", "STO-1", 10)
	doneEntity := similarEntity("TSK-2", domain.KindTask, "Fix locale escaping now", "", "", "STO-1", 10)
	doneTime := doneEntity.CreatedAt.Add(time.Hour)
	doneEntity.CompletedAt = &doneTime
	deletedEntity := similarEntity("TSK-3", domain.KindTask, "Fix locale escaping later", "", "", "STO-1", 10)
	deleted := deletedEntity.CreatedAt
	deletedEntity.DeletedAt = &deleted
	otherBranch := similarEntity("TSK-4", domain.KindTask, "Fix locale escaping elsewhere", "", "", "STO-2", 10)
	entities := map[domain.ID]*domain.Entity{
		"TSK-1": source,
		"TSK-2": doneEntity,
		"TSK-3": deletedEntity,
		"TSK-4": otherBranch,
		"STO-1": similarEntity("STO-1", domain.KindStory, "Locale epic story", "", "", "EPI-1", 10),
		"STO-2": similarEntity("STO-2", domain.KindStory, "Other story", "", "", "EPI-1", 10),
		"EPI-1": similarEntity("EPI-1", domain.KindEpic, "Delivery", "", "", "", 10),
	}
	index := NewIndex(entities)

	defaults := SimilarCandidates(index, source, SimilarOptions{})
	if len(defaults) != 1 || defaults[0].Entity.ID != "TSK-4" {
		t.Fatalf("done and deleted must be excluded by default: %#v", defaults)
	}
	included := SimilarCandidates(index, source, SimilarOptions{IncludeDone: true, IncludeDeleted: true})
	if len(included) != 3 {
		t.Fatalf("included candidates = %#v", included)
	}

	branch := SimilarCandidates(index, source, SimilarOptions{AncestorID: "STO-1", IncludeDone: true, IncludeDeleted: true})
	if len(branch) != 2 {
		t.Fatalf("branch candidates = %#v", branch)
	}
	for _, candidate := range branch {
		if candidate.Entity.ID == "TSK-4" {
			t.Fatal("candidate from another branch leaked")
		}
	}
	ancestor := SimilarCandidates(index, source, SimilarOptions{AncestorID: "EPI-1", IncludeDone: true, IncludeDeleted: true})
	if len(ancestor) != 3 {
		t.Fatalf("epic ancestor candidates = %#v", ancestor)
	}
	if unknown := SimilarCandidates(index, source, SimilarOptions{AncestorID: "EPI-9"}); len(unknown) != 0 {
		t.Fatalf("unknown ancestor returned %d candidates", len(unknown))
	}
}

func TestSimilarCandidatesMinScoreAndTieBreaking(t *testing.T) {
	source := similarEntity("TSK-1", domain.KindTask, "Fix locale escaping", "", "", "", 10)
	first := similarEntity("TSK-2", domain.KindTask, "Locale escaping fix", "", "", "", 20)
	second := similarEntity("TSK-3", domain.KindTask, "Locale escaping fix", "", "", "", 5)
	third := similarEntity("TSK-4", domain.KindTask, "Locale escaping fix", "", "", "", 5)
	third.CreatedAt = first.CreatedAt.Add(-time.Hour)
	entities := map[domain.ID]*domain.Entity{
		"TSK-1": source, "TSK-2": first, "TSK-3": second, "TSK-4": third,
	}
	index := NewIndex(entities)

	candidates := SimilarCandidates(index, source, SimilarOptions{})
	if len(candidates) != 3 {
		t.Fatalf("candidates = %#v", candidates)
	}
	if candidates[0].Entity.ID != "TSK-4" || candidates[1].Entity.ID != "TSK-3" {
		t.Fatalf("higher priority (smaller value) must come first, got %s, %s", candidates[0].Entity.ID, candidates[1].Entity.ID)
	}
	if candidates[2].Entity.ID != "TSK-2" {
		t.Fatalf("last candidate = %s", candidates[2].Entity.ID)
	}

	filtered := SimilarCandidates(index, source, SimilarOptions{MinScore: 0.5})
	if len(filtered) != 3 {
		t.Fatalf("identical titles must pass min_score: %#v", filtered)
	}
	filtered = SimilarCandidates(index, source, SimilarOptions{MinScore: 0.51})
	if len(filtered) != 0 {
		t.Fatalf("min_score above the score must return nothing: %#v", filtered)
	}
}

func TestSimilarCandidatesMarksExistingRelations(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	source := similarEntity("TSK-2", domain.KindTask, "Fix locale escaping", "", "", "", 10)
	related := similarEntity("TSK-1", domain.KindTask, "Fix locale escaping now", "", "", "", 10)
	unrelated := similarEntity("TSK-3", domain.KindTask, "Locale escaping fix", "", "", "", 10)
	entities := map[domain.ID]*domain.Entity{"TSK-1": related, "TSK-2": source, "TSK-3": unrelated}
	if _, err := domain.LinkRelated(entities, "TSK-2", "TSK-1", now); err != nil {
		t.Fatalf("LinkRelated: %v", err)
	}
	index := NewIndex(entities)
	candidates := SimilarCandidates(index, source, SimilarOptions{})
	if len(candidates) != 2 {
		t.Fatalf("candidates = %#v", candidates)
	}
	if candidates[0].Entity.ID != "TSK-3" || candidates[1].Entity.ID != "TSK-1" {
		t.Fatalf("candidates = %#v", candidates)
	}
	if !candidates[1].AlreadyRelated {
		t.Fatal("existing relation was not marked")
	}
	if candidates[0].AlreadyRelated {
		t.Fatal("unrelated candidate was marked as related")
	}
	if candidates[1].Score <= 0 {
		t.Fatalf("related candidate score = %f", candidates[1].Score)
	}
}
