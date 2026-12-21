package query

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestIndexRelationsBothDirections(t *testing.T) {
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

	if _, err := domain.LinkRelated(entities, first.ID, second.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := domain.LinkRelated(entities, bug.ID, second.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	applyAll(t, index, entities)
	assertMatchesRebuild(t, index)

	if got := index.Related(first.ID); !reflect.DeepEqual(got, []domain.ID{second.ID}) {
		t.Fatalf("related first = %#v", got)
	}
	expectedSecond := []domain.ID{first.ID, bug.ID}
	if bug.ID < first.ID {
		expectedSecond = []domain.ID{bug.ID, first.ID}
	}
	if got := index.Related(second.ID); !reflect.DeepEqual(got, expectedSecond) {
		t.Fatalf("related second = %#v", got)
	}
	if got := index.Related(epic.ID); len(got) != 0 {
		t.Fatalf("related epic = %#v", got)
	}

	if _, err := domain.UnlinkRelated(entities, bug.ID, second.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	applyAll(t, index, entities)
	assertMatchesRebuild(t, index)
	if got := index.Related(second.ID); !reflect.DeepEqual(got, []domain.ID{first.ID}) {
		t.Fatalf("related after unlink = %#v", got)
	}

	index.Remove(bug.ID)
	assertMatchesRebuild(t, index)
	if got := index.Related(first.ID); !reflect.DeepEqual(got, []domain.ID{second.ID}) {
		t.Fatalf("related after remove = %#v", got)
	}
}

func applyAll(t *testing.T, index *Index, entities map[domain.ID]*domain.Entity) {
	t.Helper()
	ids := make([]domain.ID, 0, len(entities))
	for id := range entities {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		index.Apply(entities[id].Clone())
	}
}
