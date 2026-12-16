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
	if got := index.StateIDs(domain.StateDone); !containsID(got, bug.ID) {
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
		!reflect.DeepEqual(index.NormalizedText, rebuilt.NormalizedText) {
		t.Fatalf("incremental index differs from rebuild\nincremental: %#v\nrebuilt: %#v", index, rebuilt)
	}
}

func containsID(ids []domain.ID, wanted domain.ID) bool {
	for _, id := range ids {
		if id == wanted {
			return true
		}
	}
	return false
}
