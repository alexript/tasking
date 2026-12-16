package query

import (
	"reflect"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestSortResults(t *testing.T) {
	now := time.Now()
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	story, _ := domain.NewEntity(domain.KindStory, "Story", epic.ID, now)
	first, _ := domain.NewEntity(domain.KindTask, "Beta", story.ID, now)
	first.Priority = 20
	first.CreatedAt = now.Add(time.Hour)
	second, _ := domain.NewEntity(domain.KindTask, "Alpha", story.ID, now.Add(2*time.Hour))
	second.Priority = 0
	second.DependsOn = []domain.ID{"BUG-1", "BUG-2"}
	third, _ := domain.NewEntity(domain.KindTask, "Alpha", story.ID, now.Add(2*time.Hour))
	third.Priority = 0
	third.DependsOn = []domain.ID{"BUG-1"}
	results := []Result{{Entity: first, Score: 100}, {Entity: second, Score: 300}, {Entity: third, Score: 300}}
	entities := map[domain.ID]*domain.Entity{
		epic.ID: epic, story.ID: story, first.ID: first, second.ID: second, third.ID: third,
	}

	relevance := SortResults(results, entities, SortSpec{Field: SortRelevance})
	if relevance[0].Score != 300 || relevance[2].Score != 100 {
		t.Fatalf("relevance order = %#v", relevance)
	}
	if relevance[0].Entity.ID > relevance[1].Entity.ID {
		t.Fatal("equal relevance is not ordered by ID")
	}
	priority := SortResults(results, entities, SortSpec{Field: SortPriority})
	if priority[2].Entity.ID != first.ID {
		t.Fatalf("priority order = %#v", priority)
	}
	dependencies := SortResults(results, entities, SortSpec{Field: SortDependencies})
	if len(dependencies[0].Entity.DependsOn) != 0 || len(dependencies[2].Entity.DependsOn) != 2 {
		t.Fatalf("dependency order = %#v", dependencies)
	}
	descending := SortResults(results, entities, SortSpec{Field: SortDependencies, Descending: true})
	if len(descending[0].Entity.DependsOn) != 2 || len(descending[2].Entity.DependsOn) != 0 {
		t.Fatalf("descending order = %#v", descending)
	}
	created := SortResults(results, entities, SortSpec{Field: SortCreated})
	if created[0].Entity.ID != first.ID {
		t.Fatalf("created order = %#v", created)
	}
	title := SortResults(results, entities, SortSpec{Field: SortTitle})
	if title[0].Entity.ID > title[1].Entity.ID || title[2].Entity.Title != "Beta" {
		t.Fatalf("title order = %#v", title)
	}
	if !reflect.DeepEqual(results[0].Entity.ID, first.ID) {
		t.Fatal("input results were reordered")
	}
}

func TestSortDependenciesCountsOnlyActiveBlockers(t *testing.T) {
	now := time.Now()
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	story, _ := domain.NewEntity(domain.KindStory, "Story", epic.ID, now)
	firstDone, _ := domain.NewEntity(domain.KindTask, "First done", story.ID, now)
	secondDone, _ := domain.NewEntity(domain.KindTask, "Second done", story.ID, now)
	firstDone.CompletedAt = &now
	secondDone.CompletedAt = &now
	deleted, _ := domain.NewEntity(domain.KindTask, "Deleted", story.ID, now)
	deleted.SoftDelete(now)
	active, _ := domain.NewEntity(domain.KindTask, "Active", story.ID, now)
	manyCompleted, _ := domain.NewEntity(domain.KindTask, "Many completed", story.ID, now)
	manyCompleted.DependsOn = []domain.ID{firstDone.ID, secondDone.ID, deleted.ID}
	oneActive, _ := domain.NewEntity(domain.KindTask, "One active", story.ID, now)
	oneActive.DependsOn = []domain.ID{active.ID}
	unblocked, _ := domain.NewEntity(domain.KindTask, "Unblocked", story.ID, now)
	entities := map[domain.ID]*domain.Entity{}
	for _, entity := range []*domain.Entity{epic, story, firstDone, secondDone, deleted, active, manyCompleted, oneActive, unblocked} {
		entities[entity.ID] = entity
	}
	if got := len(domain.BlockedDependencies(entities, manyCompleted.ID)); got != 0 {
		t.Fatalf("active blockers = %d", got)
	}
	results := []Result{{Entity: oneActive}, {Entity: manyCompleted}, {Entity: unblocked}}
	ascending := SortResults(results, entities, SortSpec{Field: SortDependencies})
	if ascending[2].Entity.ID != oneActive.ID || ascending[0].Entity.ID > ascending[1].Entity.ID {
		t.Fatalf("ascending order = %#v", ascending)
	}
	descending := SortResults(results, entities, SortSpec{Field: SortDependencies, Descending: true})
	if descending[0].Entity.ID != oneActive.ID || descending[1].Entity.ID > descending[2].Entity.ID {
		t.Fatalf("descending order = %#v", descending)
	}
}

func TestGroupResults(t *testing.T) {
	entities, ids := filterFixture(t)
	results := []Result{
		{Entity: ids["blocked"]}, {Entity: ids["done"]}, {Entity: ids["story"]}, {Entity: ids["epic"]},
	}
	parentGroups := GroupResults(results, entities, GroupOptions{Field: GroupParent})
	if got := groupKeys(parentGroups); !reflect.DeepEqual(got, []string{"(root)", string(ids["epic"].ID), string(ids["story"].ID)}) {
		t.Fatalf("parent groups = %#v", got)
	}
	kindGroups := GroupResults(results, entities, GroupOptions{Field: GroupKind})
	if got := groupKeys(kindGroups); !reflect.DeepEqual(got, []string{"epic", "story", "task"}) {
		t.Fatalf("kind groups = %#v", got)
	}
	stateGroups := GroupResults(results, entities, GroupOptions{Field: GroupState})
	if got := groupKeys(stateGroups); !reflect.DeepEqual(got, []string{"blocked", "done", "open"}) {
		t.Fatalf("state groups = %#v", got)
	}
	ids["epic"].Priority = 0
	ids["story"].Priority = 50
	ids["blocked"].Priority = 5
	ids["done"].Priority = 5000
	priorityGroups := GroupResults(results, entities, GroupOptions{Field: GroupPriority})
	if got := groupKeys(priorityGroups); !reflect.DeepEqual(got, []string{"critical", "high", "normal", "backlog"}) {
		t.Fatalf("priority groups = %#v", got)
	}
	none := GroupResults(results, entities, GroupOptions{})
	if len(none) != 1 || len(none[0].Results) != len(results) {
		t.Fatalf("none groups = %#v", none)
	}
}

func groupKeys(groups []Group) []string {
	keys := make([]string, len(groups))
	for index, group := range groups {
		keys[index] = group.Key
	}
	return keys
}
