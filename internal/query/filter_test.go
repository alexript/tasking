package query

import (
	"sort"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestFilterEntities(t *testing.T) {
	entities, ids := filterFixture(t)
	minPriority, maxPriority := int64(0), int64(5)
	hasDependencies := true
	hasChildren, noChildren := true, false
	createdFrom := ids["baseTime"].CreatedAt
	tests := []struct {
		name   string
		filter Filter
		want   []string
	}{
		{"kinds", Filter{Kinds: []domain.Kind{domain.KindTask}}, []string{"needle blocked", "done"}},
		{"parent", Filter{ParentID: ids["story"].ID}, []string{"needle blocked", "done"}},
		{"ancestor", Filter{AncestorID: ids["epic"].ID}, []string{"needle blocked", "done", "story", "bug"}},
		{"state blocked", Filter{States: []domain.State{domain.StateBlocked}}, []string{"needle blocked"}},
		{"state done", Filter{States: []domain.State{domain.StateDone}}, []string{"done"}},
		{"deleted only", Filter{States: []domain.State{domain.StateDeleted}}, []string{"deleted"}},
		{"include deleted", Filter{Kinds: []domain.Kind{domain.KindTask}, IncludeDeleted: true}, []string{"needle blocked", "deleted", "done"}},
		{"priority inclusive", Filter{MinPriority: &minPriority, MaxPriority: &maxPriority}, []string{"needle blocked"}},
		{"has dependencies", Filter{HasDependencies: &hasDependencies}, []string{"needle blocked"}},
		{"has children", Filter{HasChildren: &hasChildren}, []string{"epic", "story", "needle blocked"}},
		{"leaf entities", Filter{HasChildren: &noChildren}, []string{"done", "bug"}},
		{"depends on", Filter{DependsOn: ids["done"].ID}, []string{"needle blocked"}},
		{"blocks", Filter{Blocks: ids["blocked"].ID}, []string{"done", "bug"}},
		{"blocks reverse direction", Filter{Blocks: ids["done"].ID}, nil},
		{"created boundary", Filter{Created: DateRange{From: &createdFrom, To: &createdFrom}}, []string{"needle blocked"}},
		{"composite", Filter{Kinds: []domain.Kind{domain.KindTask}, States: []domain.State{domain.StateBlocked}, MaxPriority: &minPriority}, []string{"needle blocked"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			filtered := FilterEntities(entities, test.filter)
			assertFilterTitles(t, filtered, test.want)
		})
	}
}

func TestFilterRunsBeforeFuzzy(t *testing.T) {
	entities, _ := filterFixture(t)
	results := Search(entities, Filter{Kinds: []domain.Kind{domain.KindBug}}, "needle")
	if len(results) != 0 {
		t.Fatalf("filtered entity matched fuzzy query: %#v", results)
	}
	results = Search(entities, Filter{Kinds: []domain.Kind{domain.KindTask}}, "needle")
	if len(results) != 1 || results[0].Entity.Title != "needle blocked" {
		t.Fatalf("results = %#v", results)
	}
}

func TestUpdatedAndCompletedDateFilters(t *testing.T) {
	entities, ids := filterFixture(t)
	from := ids["done"].UpdatedAt
	filtered := FilterEntities(entities, Filter{Updated: DateRange{From: &from}, Completed: DateRange{From: &from}})
	assertFilterTitles(t, filtered, []string{"done"})
}

func TestHasChildrenFilter(t *testing.T) {
	t.Run("deleted children do not count", func(t *testing.T) {
		base := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
		epic, _ := domain.NewEntity(domain.KindEpic, "holder epic", "", base)
		parent, _ := domain.NewEntity(domain.KindStory, "lonely parent", epic.ID, base.Add(time.Hour))
		only, _ := domain.NewEntity(domain.KindTask, "only child", parent.ID, base.Add(2*time.Hour))
		only.SoftDelete(base.Add(3 * time.Hour))
		entities := map[domain.ID]*domain.Entity{epic.ID: epic, parent.ID: parent, only.ID: only}
		withChildren := true
		assertFilterTitles(t, FilterEntities(entities, Filter{HasChildren: &withChildren, IncludeDeleted: true}), []string{"holder epic"})
		withoutChildren := false
		assertFilterTitles(t, FilterEntities(entities, Filter{HasChildren: &withoutChildren, IncludeDeleted: true}), []string{"lonely parent", "only child"})
	})
	t.Run("done children still count", func(t *testing.T) {
		base := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
		epic, _ := domain.NewEntity(domain.KindEpic, "done holder", "", base)
		parent, _ := domain.NewEntity(domain.KindStory, "finished parent", epic.ID, base.Add(time.Hour))
		child, _ := domain.NewEntity(domain.KindTask, "finished child", parent.ID, base.Add(2*time.Hour))
		completed := base.Add(3 * time.Hour)
		child.CompletedAt = &completed
		entities := map[domain.ID]*domain.Entity{epic.ID: epic, parent.ID: parent, child.ID: child}
		withChildren := true
		assertFilterTitles(t, FilterEntities(entities, Filter{HasChildren: &withChildren}), []string{"done holder", "finished parent"})
		withoutChildren := false
		assertFilterTitles(t, FilterEntities(entities, Filter{HasChildren: &withoutChildren}), []string{"finished child"})
	})
	t.Run("index search agrees with map filter", func(t *testing.T) {
		entities, _ := filterFixture(t)
		index := NewIndex(entities)
		withChildren, withoutChildren := true, false
		assertResultTitles(t, index.Search(Filter{HasChildren: &withChildren}, ""), []string{"epic", "story", "needle blocked"})
		assertResultTitles(t, index.Search(Filter{HasChildren: &withoutChildren}, ""), []string{"bug", "done"})
	})
}

func assertResultTitles(t *testing.T, results []Result, want []string) {
	t.Helper()
	got := make([]string, 0, len(results))
	for _, result := range results {
		got = append(got, result.Entity.Title)
	}
	sort.Strings(got)
	sortedWant := append([]string(nil), want...)
	sort.Strings(sortedWant)
	if len(got) != len(sortedWant) {
		t.Fatalf("titles = %#v, want %#v", got, sortedWant)
	}
	for index := range got {
		if got[index] != sortedWant[index] {
			t.Fatalf("titles = %#v, want %#v", got, sortedWant)
		}
	}
}

func assertFilterTitles(t *testing.T, entities map[domain.ID]*domain.Entity, want []string) {
	t.Helper()
	gotSet := map[string]bool{}
	for _, entity := range entities {
		gotSet[entity.Title] = true
	}
	if len(gotSet) != len(want) {
		t.Fatalf("titles = %#v, want %#v", gotSet, want)
	}
	for _, title := range want {
		if !gotSet[title] {
			t.Fatalf("titles = %#v, missing %q", gotSet, title)
		}
	}
}

func filterFixture(t *testing.T) (map[domain.ID]*domain.Entity, map[string]*domain.Entity) {
	t.Helper()
	base := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	epic, _ := domain.NewEntity(domain.KindEpic, "epic", "", base.Add(-time.Hour))
	story, _ := domain.NewEntity(domain.KindStory, "story", epic.ID, base.Add(time.Hour))
	blocked, _ := domain.NewEntity(domain.KindTask, "needle blocked", story.ID, base)
	blocked.Priority = 0
	bug, _ := domain.NewEntity(domain.KindBug, "bug", blocked.ID, base.Add(30*time.Minute))
	done, _ := domain.NewEntity(domain.KindTask, "done", story.ID, base.Add(2*time.Hour))
	done.Priority = 10
	completed := base.Add(3 * time.Hour)
	done.CompletedAt = &completed
	done.UpdatedAt = completed
	blocked.DependsOn = []domain.ID{done.ID, bug.ID}
	deleted, _ := domain.NewEntity(domain.KindTask, "deleted", story.ID, base.Add(4*time.Hour))
	deleted.SoftDelete(base.Add(5 * time.Hour))
	ids := map[string]*domain.Entity{"epic": epic, "story": story, "blocked": blocked, "done": done, "deleted": deleted, "baseTime": blocked, "bug": bug}
	entities := map[domain.ID]*domain.Entity{}
	for _, entity := range ids {
		entities[entity.ID] = entity
	}
	return entities, ids
}
