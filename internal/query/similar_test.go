package query

import (
	"fmt"
	"math"
	"testing"
	"time"

	"golang.org/x/text/unicode/norm"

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

func TestSimilarCandidatesIDFDemotesTemplatesAndPrefersSameBranch(t *testing.T) {
	source := similarEntity("TSK-1", domain.KindTask, "MCP tasking locale search", "", "", "STO-1", 10)
	sameBranch := similarEntity("TSK-2", domain.KindTask, "MCP tasking locale editor", "", "", "STO-2", 10)
	crossBranch := similarEntity("TSK-3", domain.KindTask, "MCP tasking locale regression", "", "", "STO-3", 10)
	entities := map[domain.ID]*domain.Entity{
		"TSK-1": source, "TSK-2": sameBranch, "TSK-3": crossBranch,
		"STO-1": similarEntity("STO-1", domain.KindStory, "Source story", "", "", "EPI-1", 10),
		"STO-2": similarEntity("STO-2", domain.KindStory, "Related story", "", "", "EPI-1", 10),
		"STO-3": similarEntity("STO-3", domain.KindStory, "Other story", "", "", "EPI-2", 10),
		"EPI-1": similarEntity("EPI-1", domain.KindEpic, "Search", "", "", "", 10),
		"EPI-2": similarEntity("EPI-2", domain.KindEpic, "Regression", "", "", "", 10),
	}
	index := NewIndex(entities)
	before := SimilarCandidates(index, source, SimilarOptions{})
	beforeSame := similarCandidateByID(t, before, "TSK-2")
	beforeCross := similarCandidateByID(t, before, "TSK-3")
	if beforeSame.Score <= beforeCross.Score {
		t.Fatalf("same branch score %f <= cross-branch %f", beforeSame.Score, beforeCross.Score)
	}
	for _, factor := range beforeSame.Factors {
		if factor.Name == "title" {
			if len(factor.DistinctiveTerms) != 3 || factor.DistinctiveTerms[0] != "locale" {
				t.Fatalf("distinctive terms = %#v", factor.DistinctiveTerms)
			}
		}
	}
	fillerIDs := []domain.ID{}
	for fillerIndex := range 6 {
		id := domain.ID(fmt.Sprintf("TSK-filler-%d", fillerIndex))
		fillerIDs = append(fillerIDs, id)
		entity := similarEntity(id, domain.KindTask, fmt.Sprintf("MCP tasking template %d", fillerIndex), "", "", "STO-1", 10)
		entities[id] = entity
		index.Apply(entity)
	}
	after := SimilarCandidates(index, source, SimilarOptions{})
	afterSame := similarCandidateByID(t, after, "TSK-2")
	if afterSame.Score >= beforeSame.Score {
		t.Fatalf("template terms were not demoted: before %f, after %f", beforeSame.Score, afterSame.Score)
	}
	if afterSame.Score <= similarCandidateByID(t, after, "TSK-3").Score {
		t.Fatal("same-branch candidate lost its rank after incremental IDF update")
	}
	for _, id := range fillerIDs {
		delete(entities, id)
		index.Remove(id)
	}
	restored := SimilarCandidates(index, source, SimilarOptions{})
	if restoredScore := similarCandidateByID(t, restored, "TSK-2").Score; restoredScore != beforeSame.Score {
		t.Fatalf("restored score = %f, want %f", restoredScore, beforeSame.Score)
	}
}

func TestEffectiveSimilarOptions(t *testing.T) {
	effective := EffectiveSimilarOptions(SimilarOptions{})
	if effective.Limit != DefaultSimilarLimit || effective.MinScore != 0 || effective.IncludeDone || effective.IncludeDeleted {
		t.Fatalf("defaults = %#v", effective)
	}
	if len(effective.Kinds) != 3 || effective.Kinds[0] != domain.KindTask || effective.Kinds[1] != domain.KindSubtask || effective.Kinds[2] != domain.KindBug {
		t.Fatalf("default kinds = %#v", effective.Kinds)
	}
	negative := EffectiveSimilarOptions(SimilarOptions{Limit: -5, MinScore: 2.5, Kinds: []domain.Kind{domain.KindTask, domain.KindEpic}})
	if negative.Limit != DefaultSimilarLimit || negative.MinScore != 1 {
		t.Fatalf("clamped options = %#v", negative)
	}
	if len(negative.Kinds) != 1 || negative.Kinds[0] != domain.KindTask {
		t.Fatalf("unsupported kinds must be dropped: %#v", negative.Kinds)
	}
}

func similarCandidateByID(t *testing.T, candidates []SimilarCandidate, id domain.ID) SimilarCandidate {
	t.Helper()
	for _, candidate := range candidates {
		if candidate.Entity.ID == id {
			return candidate
		}
	}
	t.Fatalf("candidate %s not found in %#v", id, candidates)
	return SimilarCandidate{}
}

func TestSimilarCandidatesUnicodeAndEmptyDescriptions(t *testing.T) {
	source := similarEntity("TSK-1", domain.KindTask, "Fix café menu rendering", "", "", "", 10)
	decomposed := similarEntity("TSK-2", domain.KindTask, norm.NFD.String("Fix café menu rendering"), "", "", "", 10)
	cyrillic := similarEntity("TSK-3", domain.KindTask, "Починить экранирование локали", "", "", "", 10)
	other := similarEntity("TSK-4", domain.KindTask, "Совсем другая работа", "", "", "", 10)
	entities := map[domain.ID]*domain.Entity{
		"TSK-1": source, "TSK-2": decomposed, "TSK-3": cyrillic, "TSK-4": other,
	}
	index := NewIndex(entities)
	candidates := SimilarCandidates(index, source, SimilarOptions{})
	if len(candidates) != 3 {
		t.Fatalf("candidates = %#v", candidates)
	}
	if candidates[0].Entity.ID != "TSK-2" {
		t.Fatalf("NFD title must match NFC source, got %s", candidates[0].Entity.ID)
	}
	if candidates[0].Score < 0.49 {
		t.Fatalf("normalized identical title score = %f", candidates[0].Score)
	}
	if candidates[1].Entity.ID != "TSK-3" || candidates[2].Entity.ID != "TSK-4" {
		t.Fatalf("unrelated Unicode titles must tie on the kind factor and break by ID: %#v", candidates)
	}
	for _, candidate := range candidates {
		if math.IsNaN(candidate.Score) {
			t.Fatalf("score is NaN for %s", candidate.Entity.ID)
		}
		if math.Abs(candidate.Score-SimilarityWeightKind) < 1e-9 {
			for _, factor := range candidate.Factors {
				if factor.Name == "description" && factor.Score != 0 {
					t.Fatalf("empty description factor = %#v", factor)
				}
			}
		}
	}
	if math.Abs(candidates[1].Score-SimilarityWeightKind) > 1e-9 {
		t.Fatalf("kind-only score = %f, want %f", candidates[1].Score, SimilarityWeightKind)
	}
}

func TestSimilarCandidatesEqualScoresBreakByID(t *testing.T) {
	source := similarEntity("TSK-4", domain.KindTask, "Fix locale escaping", "", "", "", 10)
	entities := map[domain.ID]*domain.Entity{"TSK-4": source}
	for _, id := range []domain.ID{"TSK-1", "TSK-2", "TSK-3"} {
		entities[id] = similarEntity(id, domain.KindTask, "Fix locale escaping", "", "", "", 10)
	}
	index := NewIndex(entities)
	candidates := SimilarCandidates(index, source, SimilarOptions{})
	if len(candidates) != 3 {
		t.Fatalf("candidates = %#v", candidates)
	}
	for i, want := range []domain.ID{"TSK-1", "TSK-2", "TSK-3"} {
		if candidates[i].Entity.ID != want {
			t.Fatalf("equal scores must break by ascending ID: %#v", candidates)
		}
		if i > 0 && candidates[i].Score != candidates[i-1].Score {
			t.Fatalf("scores must stay equal: %f != %f", candidates[i].Score, candidates[i-1].Score)
		}
	}
}
