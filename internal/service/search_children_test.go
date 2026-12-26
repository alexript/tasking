package service

import (
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func TestSearchHasChildrenFilter(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Children epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Children story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Children task", ParentID: story.ID}); err != nil {
		t.Fatal(err)
	}
	empty, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Children empty story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	disposable, err := entityService.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Children disposable", ParentID: empty.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := entityService.Delete(t.Context(), disposable.ID); err != nil {
		t.Fatal(err)
	}

	withChildren := true
	result := entityService.Search(SearchInput{Filter: query.Filter{HasChildren: &withChildren}})
	assertSearchTitles(t, result, []string{"Children epic", "Children story"})

	withoutChildren := false
	result = entityService.Search(SearchInput{Filter: query.Filter{HasChildren: &withoutChildren}})
	assertSearchTitles(t, result, []string{"Children task", "Children empty story"})

	result = entityService.Search(SearchInput{Filter: query.Filter{
		Kinds:       []domain.Kind{domain.KindStory},
		HasChildren: &withoutChildren,
	}})
	assertSearchTitles(t, result, []string{"Children empty story"})
}

func assertSearchTitles(t *testing.T, result SearchResult, want []string) {
	t.Helper()
	got := map[string]bool{}
	for _, match := range result.Results {
		got[match.Entity.Title] = true
	}
	if len(got) != len(want) {
		t.Fatalf("titles = %#v, want %#v", got, want)
	}
	for _, title := range want {
		if !got[title] {
			t.Fatalf("titles = %#v, missing %q", got, title)
		}
	}
}
