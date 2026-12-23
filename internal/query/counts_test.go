package query

import (
	"reflect"
	"testing"

	"github.com/alexript/tasking/internal/domain"
)

func TestCountResults(t *testing.T) {
	entities, _ := filterFixture(t)
	results := Search(entities, Filter{}, "")
	counts := CountResults(results, entities)
	wantStates := map[domain.State]int{
		domain.StateOpen:    2,
		domain.StateBlocked: 1,
		domain.StateReady:   1,
		domain.StateDone:    1,
	}
	if counts.Total != len(results) || counts.Total != 5 || !reflect.DeepEqual(counts.States, wantStates) {
		t.Fatalf("counts = %#v, results %d", counts, len(results))
	}
	wantKinds := map[domain.Kind]int{
		domain.KindEpic:  1,
		domain.KindStory: 1,
		domain.KindTask:  2,
		domain.KindBug:   1,
	}
	if !reflect.DeepEqual(counts.Kinds, wantKinds) {
		t.Fatalf("kind counts = %#v", counts.Kinds)
	}
}

func TestCountResultsIncludeDeleted(t *testing.T) {
	entities, _ := filterFixture(t)
	results := Search(entities, Filter{IncludeDeleted: true}, "")
	counts := CountResults(results, entities)
	wantStates := map[domain.State]int{
		domain.StateOpen:    2,
		domain.StateBlocked: 1,
		domain.StateReady:   1,
		domain.StateDone:    1,
		domain.StateDeleted: 1,
	}
	if counts.Total != 6 || !reflect.DeepEqual(counts.States, wantStates) {
		t.Fatalf("counts = %#v", counts)
	}
	if counts.Kinds[domain.KindTask] != 3 {
		t.Fatalf("kind counts = %#v", counts.Kinds)
	}
}

func TestCountResultsEmpty(t *testing.T) {
	entities, _ := filterFixture(t)
	results := Search(entities, Filter{Kinds: []domain.Kind{domain.KindEpic}}, "missing pattern")
	counts := CountResults(results, entities)
	if counts.Total != 0 || counts.States == nil || len(counts.States) != 0 || counts.Kinds == nil || len(counts.Kinds) != 0 {
		t.Fatalf("counts = %#v", counts)
	}
}
