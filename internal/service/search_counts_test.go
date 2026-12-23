package service

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func TestSearchIncludeCounts(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Counts epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Counts story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	first, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Counts first", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Counts second", ParentID: story.ID}); err != nil {
		t.Fatal(err)
	}
	if err := entityService.Complete(t.Context(), first.ID); err != nil {
		t.Fatal(err)
	}

	limited := entityService.Search(SearchInput{Pattern: "", Limit: 1, IncludeCounts: true})
	if limited.Counts == nil || limited.Counts.Total != 4 || len(limited.Results) != 1 {
		t.Fatalf("limited search counts = %#v, results %d", limited.Counts, len(limited.Results))
	}
	wantStates := map[domain.State]int{
		domain.StateOpen:  2,
		domain.StateReady: 1,
		domain.StateDone:  1,
	}
	if !reflect.DeepEqual(limited.Counts.States, wantStates) {
		t.Fatalf("limited state counts = %#v", limited.Counts.States)
	}
	wantKinds := map[domain.Kind]int{
		domain.KindEpic:  1,
		domain.KindStory: 1,
		domain.KindTask:  2,
	}
	if !reflect.DeepEqual(limited.Counts.Kinds, wantKinds) {
		t.Fatalf("limited kind counts = %#v", limited.Counts.Kinds)
	}

	withoutCounts := entityService.Search(SearchInput{Pattern: ""})
	if withoutCounts.Counts != nil {
		t.Fatalf("counts without request = %#v", withoutCounts.Counts)
	}

	filtered := entityService.Search(SearchInput{
		Pattern:       "",
		Filter:        query.Filter{States: []domain.State{domain.StateReady}},
		IncludeCounts: true,
	})
	if filtered.Counts == nil || filtered.Counts.Total != 1 || len(filtered.Results) != 1 {
		t.Fatalf("filtered search counts = %#v", filtered.Counts)
	}
	if filtered.Counts.States[domain.StateReady] != 1 || filtered.Counts.Kinds[domain.KindTask] != 1 {
		t.Fatalf("filtered counters = %#v", filtered.Counts)
	}

	completed := entityService.Search(SearchInput{
		Pattern:       "",
		Filter:        query.Filter{States: []domain.State{domain.StateDone}},
		IncludeCounts: true,
	})
	if completed.Counts == nil || completed.Counts.Total != 1 || completed.Counts.States[domain.StateDone] != 1 {
		t.Fatalf("done counters = %#v", completed.Counts)
	}
}

func TestSearchCountsWithDeletedChildren(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Deleted epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Deleted story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Deleted task", ParentID: story.ID}); err != nil {
		t.Fatal(err)
	}
	if err := entityService.Delete(t.Context(), story.ID); err != nil {
		t.Fatal(err)
	}
	counts := entityService.Search(SearchInput{Pattern: "", IncludeCounts: true}).Counts
	if counts == nil || counts.Total != 1 || counts.States[domain.StateReady] != 1 || counts.Kinds[domain.KindEpic] != 1 {
		t.Fatalf("visible counts = %#v", counts)
	}
	hidden := entityService.Search(SearchInput{
		Pattern:       "",
		Filter:        query.Filter{States: []domain.State{domain.StateDeleted}},
		IncludeCounts: true,
	}).Counts
	if hidden == nil || hidden.Total != 2 || hidden.States[domain.StateDeleted] != 2 {
		t.Fatalf("hidden counts = %#v", hidden)
	}
}
