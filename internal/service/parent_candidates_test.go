package service

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
)

func TestFindParentCandidatesThroughService(t *testing.T) {
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Localization"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Fix locale escaping", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	other, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Unrelated reporting", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping in parser", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}

	drafts := []struct {
		kind       domain.Kind
		title      string
		wantKind   domain.Kind
		wantFirst  domain.ID
		wantParent domain.Kind
	}{
		{kind: domain.KindTask, title: "Fix locale escaping", wantKind: domain.KindStory, wantFirst: story.ID, wantParent: domain.KindStory},
		{kind: domain.KindBug, title: "Locale escaping regression", wantKind: domain.KindTask, wantFirst: task.ID, wantParent: domain.KindTask},
	}
	for _, draft := range drafts {
		candidates, err := base.FindParentCandidates(draft.kind, draft.title, "", query.ParentCandidateOptions{})
		if err != nil {
			t.Fatalf("FindParentCandidates(%s): %v", draft.kind, err)
		}
		if len(candidates) == 0 || candidates[0].Entity.ID != draft.wantFirst {
			t.Fatalf("draft %s candidates = %#v", draft.kind, candidates)
		}
		for _, candidate := range candidates {
			if candidate.Entity.Kind != draft.wantKind {
				t.Fatalf("candidate kind = %s, want %s", candidate.Entity.Kind, draft.wantKind)
			}
		}
		if expected, err := query.ExpectedParentKind(draft.kind); err != nil || expected != draft.wantParent {
			t.Fatalf("ExpectedParentKind(%s) = %s, %v", draft.kind, expected, err)
		}
	}
	limited, err := base.FindParentCandidates(domain.KindTask, "Fix locale escaping", "", query.ParentCandidateOptions{Limit: 1})
	if err != nil || len(limited) != 1 || limited[0].Entity.ID != story.ID {
		t.Fatalf("limited candidates = %#v, %v", limited, err)
	}
	all, err := base.FindParentCandidates(domain.KindTask, "Fix locale escaping", "", query.ParentCandidateOptions{})
	if err != nil || len(all) != 2 || all[1].Entity.ID != other.ID {
		t.Fatalf("all candidates = %#v, %v", all, err)
	}
}

func TestFindParentCandidatesTracksMutations(t *testing.T) {
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Locale fix", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Other work", ParentID: epic.ID}); err != nil {
		t.Fatal(err)
	}
	candidates, err := base.FindParentCandidates(domain.KindTask, "Locale fix", "", query.ParentCandidateOptions{})
	if err != nil || len(candidates) != 2 || candidates[0].Entity.ID != story.ID {
		t.Fatalf("candidates = %#v, %v", candidates, err)
	}
	child, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Only child", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := base.Complete(t.Context(), child.ID); err != nil {
		t.Fatal(err)
	}
	empty, err := base.FindParentCandidates(domain.KindTask, "Locale fix", "", query.ParentCandidateOptions{})
	if err != nil || len(empty) != 1 || empty[0].Entity.ID == story.ID {
		t.Fatalf("done story still offered: %#v, %v", empty, err)
	}
	extra, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Locale fix follow-up", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	after, err := base.FindParentCandidates(domain.KindTask, "Locale fix", "", query.ParentCandidateOptions{})
	if err != nil || len(after) != 2 || after[0].Entity.ID != extra.ID {
		t.Fatalf("new story not visible: %#v, %v", after, err)
	}
}

func TestFindParentCandidatesValidatesInput(t *testing.T) {
	base := newTestService(t)
	for _, kind := range []domain.Kind{domain.KindEpic, domain.KindStory, domain.KindSubtask} {
		if _, err := base.FindParentCandidates(kind, "Title", "", query.ParentCandidateOptions{}); err == nil || !strings.Contains(err.Error(), "unsupported draft kind") {
			t.Fatalf("kind %q error = %v", kind, err)
		}
	}
	if _, err := base.FindParentCandidates(domain.KindTask, "  ", "", query.ParentCandidateOptions{}); err == nil || !strings.Contains(err.Error(), "title is required") {
		t.Fatalf("blank title error = %v", err)
	}
}
