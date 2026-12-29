package query

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestIndexIncrementalUpdatesMatchRebuild(t *testing.T) {
	now := time.Now()
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	story, _ := domain.NewEntity(domain.KindStory, "Story", epic.ID, now)
	first, _ := domain.NewEntity(domain.KindTask, "First", story.ID, now)
	second, _ := domain.NewEntity(domain.KindTask, "Second", story.ID, now)
	bug, _ := domain.NewEntity(domain.KindBug, "Bug", first.ID, now)
	entities := map[domain.ID]*domain.Entity{
		epic.ID: epic, story.ID: story, first.ID: first, second.ID: second, bug.ID: bug,
	}
	index := NewIndex(entities)
	assertMatchesRebuild(t, index)

	updated := first.Clone()
	updated.Title = "Переименованная задача"
	updated.Description = "Unicode описание"
	index.Apply(updated)
	assertMatchesRebuild(t, index)
	if !strings.Contains(index.Text(first.ID), "unicode описание") {
		t.Fatalf("normalized text = %q", index.Text(first.ID))
	}

	moved := first.Clone()
	moved.ParentID = second.ID
	index.Apply(moved)
	assertMatchesRebuild(t, index)
	if got := index.Children(second.ID); !reflect.DeepEqual(got, []domain.ID{first.ID}) {
		t.Fatalf("children = %#v", got)
	}

	withDependencies := second.Clone()
	withDependencies.DependsOn = []domain.ID{first.ID, bug.ID}
	index.Apply(withDependencies)
	assertMatchesRebuild(t, index)
	if got := index.BlockedBy(first.ID); !reflect.DeepEqual(got, []domain.ID{second.ID}) {
		t.Fatalf("blocks = %#v", got)
	}

	completed := bug.Clone()
	completed.CompletedAt = &now
	index.Apply(completed)
	assertMatchesRebuild(t, index)
	if got := index.StateIDs(domain.StateDone); !hasID(got, bug.ID) {
		t.Fatalf("done IDs = %#v", got)
	}

	deleted := first.Clone()
	deleted.ParentID = second.ID
	deleted.SoftDelete(now)
	index.Apply(deleted)
	assertMatchesRebuild(t, index)
	index.Remove(deleted.ID)
	assertMatchesRebuild(t, index)
}

func TestIndexSearchMatchesFullScan(t *testing.T) {
	entities, ids := filterFixture(t)
	index := NewIndex(entities)
	tests := []struct {
		name    string
		filter  Filter
		pattern string
	}{
		{name: "all"},
		{name: "text", pattern: "needle"},
		{name: "parent", filter: Filter{ParentID: ids["story"].ID}},
		{name: "kind", filter: Filter{Kinds: []domain.Kind{domain.KindTask}}},
		{name: "state", filter: Filter{States: []domain.State{domain.StateReady, domain.StateBlocked}}},
		{name: "depends on", filter: Filter{DependsOn: ids["done"].ID}},
		{name: "blocks", filter: Filter{Blocks: ids["blocked"].ID}},
		{name: "composite", filter: Filter{ParentID: ids["story"].ID, Kinds: []domain.Kind{domain.KindTask}}, pattern: "needle"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			expected := Search(entities, test.filter, test.pattern)
			actual := index.Search(test.filter, test.pattern)
			if !reflect.DeepEqual(actual, expected) {
				t.Fatalf("indexed search = %#v, full scan = %#v", actual, expected)
			}
		})
	}
}

func TestIndexSearchWildcardPatternMatchesFilteredKind(t *testing.T) {
	now := time.Now()
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	storyOne, _ := domain.NewEntity(domain.KindStory, "Story one", epic.ID, now)
	storyTwo, _ := domain.NewEntity(domain.KindStory, "Story two", epic.ID, now)
	task, _ := domain.NewEntity(domain.KindTask, "Task", storyOne.ID, now)
	entities := map[domain.ID]*domain.Entity{storyOne.ID: storyOne, storyTwo.ID: storyTwo, task.ID: task}
	index := NewIndex(entities)

	results := index.Search(Filter{Kinds: []domain.Kind{domain.KindStory}}, "*")
	if len(results) != 2 {
		t.Fatalf("wildcard results = %#v", results)
	}
}

func TestIndexLookupsAreSortedAndDetached(t *testing.T) {
	now := time.Now()
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	story, _ := domain.NewEntity(domain.KindStory, "Story", epic.ID, now)
	entities := map[domain.ID]*domain.Entity{epic.ID: epic, story.ID: story}
	index := NewIndex(entities)
	if got := index.KindIDs(domain.KindStory); !reflect.DeepEqual(got, []domain.ID{story.ID}) {
		t.Fatalf("kind IDs = %#v", got)
	}
	if got := index.Dependencies(story.ID); len(got) != 0 {
		t.Fatalf("dependencies = %#v", got)
	}
	entity, ok := index.Entity(epic.ID)
	if !ok {
		t.Fatal("entity not found")
	}
	entity.Title = "Changed"
	again, _ := index.Entity(epic.ID)
	if again.Title == "Changed" {
		t.Fatal("index entity was mutated externally")
	}
}

func assertMatchesRebuild(t *testing.T, index *Index) {
	t.Helper()
	rebuilt := NewIndex(index.Snapshot())
	if !reflect.DeepEqual(index.ByParent, rebuilt.ByParent) ||
		!reflect.DeepEqual(index.ByKind, rebuilt.ByKind) ||
		!reflect.DeepEqual(index.ByDependency, rebuilt.ByDependency) ||
		!reflect.DeepEqual(index.Blocks, rebuilt.Blocks) ||
		!reflect.DeepEqual(index.ByState, rebuilt.ByState) ||
		!reflect.DeepEqual(index.hidden, rebuilt.hidden) ||
		!reflect.DeepEqual(index.done, rebuilt.done) ||
		!reflect.DeepEqual(index.NormalizedText, rebuilt.NormalizedText) ||
		!reflect.DeepEqual(index.corpus, rebuilt.corpus) {
		t.Fatalf("incremental index differs from rebuild\nincremental: %#v\nrebuilt: %#v", index, rebuilt)
	}
}

func hasID(ids []domain.ID, wanted domain.ID) bool {
	for _, id := range ids {
		if id == wanted {
			return true
		}
	}
	return false
}
