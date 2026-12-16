package query

import (
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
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
	if got := results[0].Highlights[MatchTitle]; len(got) != len([]rune("поиск")) {
		t.Fatalf("title highlights = %#v", got)
	}

	results = Fuzzy(entities, "IFS")
	if len(results) == 0 || results[0].Entity.ID != english.ID {
		t.Fatalf("English results = %#v", results)
	}
	if len(results[0].Highlights[MatchTitle]) == 0 {
		t.Fatal("English title has no highlights")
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
