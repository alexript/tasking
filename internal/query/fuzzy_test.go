package query

import (
	"reflect"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/sahilm/fuzzy"
)

func TestFuzzyRanksTitleAboveDescription(t *testing.T) {
	now := time.Now()
	title, _ := domain.NewEntity(domain.KindTask, "Поиск задачи", "STO-01JEXAMPLE0000000000000", now)
	description, _ := domain.NewEntity(domain.KindTask, "Другое", "STO-01JEXAMPLE0000000000000", now)
	description.Description = "Здесь есть поиск в описании"
	english, _ := domain.NewEntity(domain.KindTask, "Implement fuzzy search", "STO-01JEXAMPLE0000000000000", now)
	entities := map[domain.ID]*domain.Entity{title.ID: title, description.ID: description, english.ID: english}

	results := Fuzzy(entities, "поиск")
	if len(results) < 2 || results[0].Entity.ID != title.ID {
		t.Fatalf("results = %#v", results)
	}
	if got, want := results[0].Highlights[MatchTitle], []int{0, 1, 2, 3, 4}; !reflect.DeepEqual(got, want) {
		t.Fatalf("title highlights = %#v, want %#v", got, want)
	}

	results = Fuzzy(entities, "IFS")
	if len(results) == 0 || results[0].Entity.ID != english.ID {
		t.Fatalf("English results = %#v", results)
	}
	if len(results[0].Highlights[MatchTitle]) == 0 {
		t.Fatal("English title has no highlights")
	}
}

func TestFuzzyUnicodeIndexesAndScore(t *testing.T) {
	entity, _ := domain.NewEntity(domain.KindTask, "Задача: поиск", "STO-01JEXAMPLE0000000000000", time.Now())
	entity.Description = "поиск"
	results := Fuzzy(map[domain.ID]*domain.Entity{entity.ID: entity}, "поиск")
	if len(results) != 1 {
		t.Fatalf("results = %#v", results)
	}
	if got, want := results[0].Highlights[MatchTitle], []int{8, 9, 10, 11, 12}; !reflect.DeepEqual(got, want) {
		t.Fatalf("title highlights = %#v, want %#v", got, want)
	}
	if got, want := results[0].Highlights[MatchDescription], []int{0, 1, 2, 3, 4}; !reflect.DeepEqual(got, want) {
		t.Fatalf("description highlights = %#v, want %#v", got, want)
	}

	unicodeMatch := fuzzy.Find("поиск", []string{"Поиск"})[0]
	asciiMatch := fuzzy.Find("query", []string{"query"})[0]
	if got, want := normalizedScore(unicodeMatch), asciiMatch.Score; got != want {
		t.Fatalf("normalized Unicode score = %d, want %d (raw %d)", got, want, unicodeMatch.Score)
	}
}

func TestFuzzyWildcardPatternMatchesAll(t *testing.T) {
	now := time.Now()
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	first, _ := domain.NewEntity(domain.KindStory, "First story", epic.ID, now)
	second, _ := domain.NewEntity(domain.KindStory, "Second story", epic.ID, now)
	entities := map[domain.ID]*domain.Entity{first.ID: first, second.ID: second}

	for _, pattern := range []string{"*", "**"} {
		results := Fuzzy(entities, pattern)
		if len(results) != 2 {
			t.Fatalf("pattern %q results = %#v", pattern, results)
		}
	}
	results := Fuzzy(entities, "stor*")
	if len(results) != 2 {
		t.Fatalf("pattern stor* results = %#v", results)
	}
}

func TestFuzzyExactIDHasHighestPriority(t *testing.T) {
	entity, _ := domain.NewEntity(domain.KindTask, string(domain.ID("TSK-01JEXAMPLE0000000000000")), "STO-01JEXAMPLE0000000000000", time.Now())
	entities := map[domain.ID]*domain.Entity{entity.ID: entity}
	results := Fuzzy(entities, string(entity.ID))
	if len(results) != 1 || results[0].Score != 1_000_000_000 {
		t.Fatalf("results = %#v", results)
	}
	if got := results[0].Highlights[MatchID]; len(got) != len([]rune(string(entity.ID))) {
		t.Fatalf("ID highlights = %#v", got)
	}
}

func TestFuzzyExactIDOutranksLongTitleMatch(t *testing.T) {
	id := domain.ID("TSK-01JEXAMPLE0000000000000")
	exact, _ := domain.NewEntity(domain.KindTask, "Exact ID", "STO-01JEXAMPLE0000000000000", time.Now())
	exact.ID = id
	long, _ := domain.NewEntity(domain.KindTask, string(id), "STO-01JEXAMPLE0000000000000", time.Now())
	entities := map[domain.ID]*domain.Entity{exact.ID: exact, long.ID: long}
	results := Fuzzy(entities, string(id))
	if len(results) != 2 || results[0].Entity.ID != id || results[0].Score != exactIDScore || results[1].Score >= exactIDScore {
		t.Fatalf("results = %#v", results)
	}
	sorted := SortResults(results, entities, SortSpec{Field: SortRelevance})
	if sorted[0].Entity.ID != id {
		t.Fatalf("relevance sort lost exact ID: %#v", sorted)
	}
}

func TestFuzzyEmptyPatternAndNoMatch(t *testing.T) {
	first, _ := domain.NewEntity(domain.KindTask, "First", "STO-01JEXAMPLE0000000000000", time.Now())
	second, _ := domain.NewEntity(domain.KindTask, "Second", "STO-01JEXAMPLE0000000000000", time.Now())
	entities := map[domain.ID]*domain.Entity{second.ID: second, first.ID: first}
	results := Fuzzy(entities, "")
	if len(results) != 2 || results[0].Entity.ID > results[1].Entity.ID {
		t.Fatalf("empty pattern results = %#v", results)
	}
	if results := Fuzzy(entities, "no-such-text"); len(results) != 0 {
		t.Fatalf("unexpected matches = %#v", results)
	}
}
