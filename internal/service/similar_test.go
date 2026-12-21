package service

import (
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
)

func TestSimilarCandidatesThroughService(t *testing.T) {
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Locale epic story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	source, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	related, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping now", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	unrelated, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Locale escaping fix", ParentID: story.ID})
	if err != nil || unrelated == nil {
		t.Fatal(err)
	}
	done, err := base.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping later", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.LinkRelated(t.Context(), source.ID, related.ID); err != nil {
		t.Fatal(err)
	}
	if err := base.Complete(t.Context(), done.ID); err != nil {
		t.Fatal(err)
	}

	candidates, err := base.SimilarCandidates(source.ID, query.SimilarOptions{})
	if err != nil {
		t.Fatalf("SimilarCandidates: %v", err)
	}
	ids := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		ids = append(ids, string(candidate.Entity.ID))
	}
	if len(ids) != 2 || ids[0] != string(unrelated.ID) || ids[1] != string(related.ID) {
		t.Fatalf("candidate ids = %v", ids)
	}
	if !candidates[1].AlreadyRelated {
		t.Fatal("existing relation was not marked")
	}
	if candidates[0].Score < 0.55 || candidates[0].Score > 0.56 {
		t.Fatalf("identical title with same kind and parent must score about 0.55, got %f", candidates[0].Score)
	}

	if _, err := base.SimilarCandidates("TSK-99", query.SimilarOptions{}); err == nil {
		t.Fatal("missing source entity was accepted")
	}
}
