package query

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestPreviewPriorityChangesShowsDirectAndIndirectRankingImpact(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 100, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 90, now)
	first := priorityTestEntity(t, entities, domain.KindTask, "First", story.ID, 30, now)
	second := priorityTestEntity(t, entities, domain.KindTask, "Second", story.ID, 20, now)
	third := priorityTestEntity(t, entities, domain.KindTask, "Third", story.ID, 10, now)
	index := NewIndex(entities)
	before := index.Snapshot()

	preview, err := PreviewPriorityChanges(index, map[domain.ID]int64{first.ID: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Changes) != 1 || preview.Changes[0].NoOp {
		t.Fatalf("changes = %#v", preview.Changes)
	}
	change := preview.Changes[0]
	if change.ID != first.ID || change.Before.Priority != 30 || change.After.Priority != 5 || change.Before.State != change.After.State {
		t.Fatalf("entity diff = %#v", change)
	}
	for name, ranking := range map[string][]PriorityRankingChange{"sibling": preview.Sibling, "branch": preview.Branch, "ready": preview.ReadyWork, "pick": preview.PickWork} {
		if len(ranking) != 3 {
			t.Fatalf("%s ranking = %#v", name, ranking)
		}
		assertRankingPosition(t, name+" changed", ranking, first.ID, 3, 1)
		assertRankingPosition(t, name+" indirect", ranking, second.ID, 2, 3)
		assertRankingPosition(t, name+" other indirect", ranking, third.ID, 1, 2)
	}
	repeated, err := PreviewPriorityChanges(index, map[domain.ID]int64{first.ID: 5})
	if err != nil || !reflect.DeepEqual(preview, repeated) {
		t.Fatalf("repeated preview = %#v, error = %v", repeated, err)
	}
	if !reflect.DeepEqual(before, index.Snapshot()) {
		t.Fatal("preview changed source index")
	}
	if _, err := PreviewPriorityChanges(index, map[domain.ID]int64{"TSK-01JEXAMPLE0000000000000": 1}); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown entity error = %v", err)
	}
}

func TestPreviewPriorityChangesExplainsNewTieBreakers(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 100, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 90, now)
	target := priorityTestEntity(t, entities, domain.KindTask, "Target", story.ID, 30, now)
	sibling := priorityTestEntity(t, entities, domain.KindTask, "Sibling", story.ID, 20, now)
	if target.ID > sibling.ID {
		delete(entities, target.ID)
		delete(entities, sibling.ID)
		target.ID, sibling.ID = sibling.ID, target.ID
		entities[target.ID] = target
		entities[sibling.ID] = sibling
	}
	first := priorityTestEntity(t, entities, domain.KindTask, "First blocked", story.ID, 40, now)
	first.DependsOn = []domain.ID{target.ID}
	second := priorityTestEntity(t, entities, domain.KindTask, "Second blocked", story.ID, 50, now)
	second.DependsOn = []domain.ID{target.ID}

	beforeReady, err := ReadyWork(entities)
	if err != nil {
		t.Fatal(err)
	}
	afterEntities := cloneEntities(entities)
	afterEntities[target.ID].Priority = 20
	afterReady, err := ReadyWork(afterEntities)
	if err != nil {
		t.Fatal(err)
	}
	if len(beforeReady) != 2 || len(afterReady) != 2 || beforeReady[1].ID != target.ID || afterReady[0].ID != target.ID {
		t.Fatalf("unexpected fixture ranking: before=%#v after=%#v", beforeReady, afterReady)
	}
	preview, err := PreviewPriorityChanges(NewIndex(entities), map[domain.ID]int64{target.ID: 20})
	if err != nil {
		t.Fatal(err)
	}
	ready := findRankingChange(t, preview.ReadyWork, target.ID)
	if len(ready.TieBreakers) != 4 || !strings.Contains(ready.TieBreakers[0], "transitive_unblock_impact=2") {
		t.Fatalf("ready tie-breakers = %#v", ready.TieBreakers)
	}
	siblingChange := findRankingChange(t, preview.Sibling, target.ID)
	if len(siblingChange.TieBreakers) != 1 || !strings.Contains(siblingChange.TieBreakers[0], "id=") {
		t.Fatalf("sibling tie-breakers = %#v", siblingChange.TieBreakers)
	}
	if len(ready.Reasons) == 0 || !strings.Contains(ready.Reasons[0], "Priority changed from 30 to 20") {
		t.Fatalf("reasons = %#v", ready.Reasons)
	}
}

func TestPreviewPriorityChangesSeparatesNoOp(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 100, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 90, now)
	task := priorityTestEntity(t, entities, domain.KindTask, "Task", story.ID, 20, now)
	preview, err := PreviewPriorityChanges(NewIndex(entities), map[domain.ID]int64{task.ID: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Changes) != 1 || !preview.Changes[0].NoOp || len(preview.Sibling) != 0 || len(preview.Branch) != 0 || len(preview.ReadyWork) != 0 || len(preview.PickWork) != 0 {
		t.Fatalf("no-op preview = %#v", preview)
	}
}

func findRankingChange(t *testing.T, changes []PriorityRankingChange, id domain.ID) PriorityRankingChange {
	t.Helper()
	for _, change := range changes {
		if change.ID == id {
			return change
		}
	}
	t.Fatalf("ranking change for %s not found in %#v", id, changes)
	return PriorityRankingChange{}
}

func assertRankingPosition(t *testing.T, name string, changes []PriorityRankingChange, id domain.ID, before, after int) {
	t.Helper()
	change := findRankingChange(t, changes, id)
	if change.Before == nil || change.After == nil || change.Before.Position != before || change.After.Position != after {
		t.Fatalf("%s = %#v, want %d -> %d", name, change, before, after)
	}
	if id == change.ID && len(change.Reasons) == 0 {
		t.Fatalf("%s has no reasons", name)
	}
}
