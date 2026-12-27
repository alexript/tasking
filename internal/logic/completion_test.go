package logic

import (
	"errors"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

// completionFixture extends the relation fixture with entities covering the
// completion branches: a bug without a completion report, a subtask with a
// report, and a task whose only child is completed (automatic completion
// refusal with no unfinished children named).
func completionFixture() map[domain.ID]*domain.Entity {
	entities := relationFixture()
	entities["BUG-1"] = &domain.Entity{ID: "BUG-1", Kind: domain.KindBug, ParentID: "TSK-1"}
	entities["SUB-RESULT"] = &domain.Entity{ID: "SUB-RESULT", Kind: domain.KindSubtask, ParentID: "TSK-OPEN", Result: "reported"}
	entities["TSK-BY-CHILDREN"] = &domain.Entity{ID: "TSK-BY-CHILDREN", Kind: domain.KindTask, ParentID: "STO-1"}
	entities["SUB-DONE-3"] = &domain.Entity{
		ID: "SUB-DONE-3", Kind: domain.KindSubtask, ParentID: "TSK-BY-CHILDREN",
		CompletedAt: at("2026-12-04T10:00:00Z"), Result: "done",
	}
	return entities
}

// domainCompletionClass derives the expected classification from the actual
// behavior of domain.Complete on a cloned fixture. The already_done verdict
// is read from the original entity because a successful Complete sets the
// marker on the clone.
func domainCompletionClass(t *testing.T, entities map[domain.ID]*domain.Entity, id domain.ID) string {
	t.Helper()
	cloned := make(map[domain.ID]*domain.Entity, len(entities))
	for candidateID, entity := range entities {
		cloned[candidateID] = entity.Clone()
	}
	err := domain.Complete(cloned, id, time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC))
	switch {
	case errors.Is(err, domain.ErrEntityNotFound):
		return "missing"
	case errors.Is(err, domain.ErrNotManuallyCompletable):
		if domain.IsHidden(id, cloned) {
			return "hidden"
		}
		return "container"
	case errors.Is(err, domain.ErrEntityBlocked):
		return "blocked"
	case errors.Is(err, domain.ErrResultRequired):
		return "result_required"
	case err != nil:
		t.Fatalf("Complete(%s): unexpected error: %v", id, err)
	}
	if entities[id].CompletedAt != nil {
		return "already_done"
	}
	return "ok"
}

func assertCompletionClassParity(t *testing.T, view *EntityView, entities map[domain.ID]*domain.Entity) {
	t.Helper()
	for id := range entities {
		want := domainCompletionClass(t, entities, id)
		got, err := view.CompletionClass(string(id))
		if err != nil {
			t.Fatalf("CompletionClass(%s): %v", id, err)
		}
		if got != want {
			t.Fatalf("CompletionClass(%s) = %q, domain verdict = %q", id, got, want)
		}
	}
}

func TestCompletionClassRuleMatchesDomain(t *testing.T) {
	entities := completionFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(t, engine)
	if !engine.HasFunction("completionClassRule") {
		t.Fatal("completionClassRule: expected the built-in source to define the hook")
	}
	assertCompletionClassParity(t, view, entities)
}

func TestCompletionClassFallbackMatchesDomain(t *testing.T) {
	entities := completionFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	if engine.HasFunction("completionClassRule") {
		t.Fatal("completionClassRule must not be defined without the built-in source")
	}
	assertCompletionClassParity(t, view, entities)
}

func TestCompletionClassRuleRejectsUnknownClass(t *testing.T) {
	engine := New()
	view := RegisterEntityPrimitives(engine, map[string]HostEntity{
		"TSK-1": {ID: "TSK-1", Kind: "task"},
	})
	if err := engine.Load(`(defn completionClassRule [id] "surprising")`); err != nil {
		t.Fatal(err)
	}
	if _, err := view.CompletionClass("TSK-1"); err == nil {
		t.Fatal("CompletionClass: expected an error for an unknown class")
	}
}

// assertReopenChainParity compares the reopen decision with the reopened
// list of domain.Reopen on a cloned fixture for every entity.
func assertReopenChainParity(t *testing.T, view *EntityView, entities map[domain.ID]*domain.Entity) {
	t.Helper()
	for id := range entities {
		cloned := make(map[domain.ID]*domain.Entity, len(entities))
		for candidateID, entity := range entities {
			cloned[candidateID] = entity.Clone()
		}
		want, err := domain.Reopen(cloned, id, time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC))
		if err != nil {
			t.Fatalf("domain.Reopen(%s): %v", id, err)
		}
		got, err := view.ReopenChain(string(id))
		if err != nil {
			t.Fatalf("ReopenChain(%s): %v", id, err)
		}
		if len(got) == 0 {
			got = nil
		}
		if len(want) == 0 {
			want = nil
		}
		if len(got) != len(want) {
			t.Fatalf("ReopenChain(%s) = %v, domain.Reopen = %v", id, got, want)
		}
		for i := range want {
			if got[i] != string(want[i]) {
				t.Fatalf("ReopenChain(%s)[%d] = %q, domain.Reopen = %v", id, i, got[i], want)
			}
		}
	}
}

func TestReopenChainRuleMatchesDomain(t *testing.T) {
	entities := completionFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(t, engine)
	if !engine.HasFunction("reopenRule") {
		t.Fatal("reopenRule: expected the built-in source to define the hook")
	}
	assertReopenChainParity(t, view, entities)
}

func TestReopenChainFallbackMatchesDomain(t *testing.T) {
	entities := completionFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	if engine.HasFunction("reopenRule") {
		t.Fatal("reopenRule must not be defined without the built-in source")
	}
	assertReopenChainParity(t, view, entities)
}

func TestReopenChainRuleRejectsUnknownEntity(t *testing.T) {
	engine := New()
	view := RegisterEntityPrimitives(engine, map[string]HostEntity{
		"TSK-1": {ID: "TSK-1", Kind: "task"},
	})
	if err := engine.Load(`(defn reopenRule [id] (quote ("TSK-NOPE")))`); err != nil {
		t.Fatal(err)
	}
	if _, err := view.ReopenChain("TSK-1"); err == nil {
		t.Fatal("ReopenChain: expected an error for an unknown entity in the chain")
	}
}

func BenchmarkGoCompletionClass(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			_ = view.goCompletionClass(string(id))
		}
	}
}

func BenchmarkLogicCompletionClass(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(&testing.B{}, engine)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			if _, err := view.CompletionClass(string(id)); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkGoReopenChain(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			_ = view.goReopenChain(string(id))
		}
	}
}

func BenchmarkLogicReopenChain(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(&testing.B{}, engine)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			if _, err := view.ReopenChain(string(id)); err != nil {
				b.Fatal(err)
			}
		}
	}
}
