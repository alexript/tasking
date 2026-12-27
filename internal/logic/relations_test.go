package logic

import (
	"errors"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

// relationFixture extends the dependency fixture with stored relations:
// TSK-1 holds TSK-3 and TSK-OPEN, TSK-OPEN holds TSK-1 back (duplicate
// direction for the dedup branch), SUB-1 holds TSK-2, and EPI-1 holds an
// invalid stored relation that the reverse scan must skip (epics cannot
// hold relations).
func relationFixture() map[domain.ID]*domain.Entity {
	entities := dependencyFixture()
	entities["EPI-1"].RelatedTo = []domain.ID{"TSK-1"}
	entities["TSK-1"].RelatedTo = []domain.ID{"TSK-3", "TSK-OPEN"}
	entities["TSK-OPEN"].RelatedTo = []domain.ID{"TSK-1"}
	entities["SUB-1"].RelatedTo = []domain.ID{"TSK-2"}
	return entities
}

// domainRelationClass derives the expected classification from the actual
// domain behavior of domain.LinkRelated on a cloned fixture.
func domainRelationClass(t *testing.T, entities map[domain.ID]*domain.Entity, id, relatedID domain.ID) string {
	t.Helper()
	cloned := make(map[domain.ID]*domain.Entity, len(entities))
	for candidateID, entity := range entities {
		cloned[candidateID] = entity.Clone()
	}
	created, err := domain.LinkRelated(cloned, id, relatedID, time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC))
	switch {
	case errors.Is(err, domain.ErrEntityNotFound):
		return "missing"
	case errors.Is(err, domain.ErrInvalidRelation):
		if id == relatedID {
			return "self"
		}
		if !cloned[id].Kind.CanHaveRelations() || !cloned[relatedID].Kind.CanHaveRelations() {
			return "invalid_type"
		}
		return "deleted"
	case err != nil:
		t.Fatalf("LinkRelated(%s, %s): unexpected error: %v", id, relatedID, err)
	}
	if created {
		return "ok"
	}
	return "already_linked"
}

// relationClassPairs covers every classification branch, including the
// hidden-but-not-deleted endpoint that the domain permits.
func relationClassPairs() [][2]domain.ID {
	return [][2]domain.ID{
		{"TSK-1", "TSK-NOPE"},       // unknown target
		{"TSK-NOPE", "TSK-1"},       // unknown source
		{"TSK-1", "TSK-1"},          // self
		{"EPI-1", "TSK-1"},          // source epic cannot hold relations
		{"TSK-1", "EPI-1"},          // target epic cannot hold relations
		{"TSK-1", "STO-1"},          // target story cannot hold relations
		{"TSK-1", "BUG-DEL"},        // deleted target
		{"BUG-DEL", "TSK-1"},        // deleted source
		{"TSK-1", "TSK-3"},          // stored on the source
		{"TSK-3", "TSK-1"},          // stored on the other endpoint
		{"TSK-OPEN", "TSK-2"},       // unrelated pair
		{"SUB-1", "TSK-CHAIN-1"},    // subtask endpoint
		{"TSK-1", "TSK-PARENT-DEL"}, // hidden by a deleted ancestor, not deleted itself
	}
}

func assertRelationClassParity(t *testing.T, view *EntityView, entities map[domain.ID]*domain.Entity) {
	t.Helper()
	for _, pair := range relationClassPairs() {
		want := domainRelationClass(t, entities, pair[0], pair[1])
		got, err := view.RelationClass(string(pair[0]), string(pair[1]))
		if err != nil {
			t.Fatalf("RelationClass(%s, %s): %v", pair[0], pair[1], err)
		}
		if got != want {
			t.Fatalf("RelationClass(%s, %s) = %q, domain verdict = %q", pair[0], pair[1], got, want)
		}
	}
}

func TestRelationClassRuleMatchesDomain(t *testing.T) {
	entities := relationFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(t, engine)
	if !engine.HasFunction("relationClassRule") {
		t.Fatal("relationClassRule: expected the built-in source to define the hook")
	}
	assertRelationClassParity(t, view, entities)
}

func TestRelationClassFallbackMatchesDomain(t *testing.T) {
	entities := relationFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	if engine.HasFunction("relationClassRule") {
		t.Fatal("relationClassRule must not be defined without the built-in source")
	}
	assertRelationClassParity(t, view, entities)
}

func TestRelationClassRuleRejectsUnknownClass(t *testing.T) {
	engine := New()
	view := RegisterEntityPrimitives(engine, map[string]HostEntity{
		"TSK-1": {ID: "TSK-1", Kind: "task"},
	})
	if err := engine.Load(`(defn relationClassRule [id relatedID] "surprising")`); err != nil {
		t.Fatal(err)
	}
	if _, err := view.RelationClass("TSK-1", "TSK-2"); err == nil {
		t.Fatal("RelationClass: expected an error for an unknown class")
	}
}

func TestRelatedPrimitiveMatchesDomain(t *testing.T) {
	entities := relationFixture()
	engine := New()
	RegisterEntityPrimitives(engine, DomainView(entities))
	for id := range entities {
		want, err := domain.Related(entities, id)
		if err != nil {
			t.Fatalf("domain.Related(%s): %v", id, err)
		}
		value, err := engine.Call("entityRelated", Str(string(id)))
		if err != nil {
			t.Fatalf("entityRelated(%s): %v", id, err)
		}
		got, ok := value.Strings()
		if !ok {
			t.Fatalf("entityRelated(%s): expected a list of strings, got %s", id, value.StringForm())
		}
		if len(got) == 0 {
			got = nil
		}
		if len(want) == 0 {
			want = nil
		}
		if len(got) != len(want) {
			t.Fatalf("entityRelated(%s) = %v, domain.Related = %v", id, got, want)
		}
		for i := range want {
			if got[i] != string(want[i]) {
				t.Fatalf("entityRelated(%s)[%d] = %q, domain.Related = %v", id, i, got[i], want)
			}
		}
	}
}

// TestRelationHolderRuleMatchesDomain fixes the canonical holder of a new
// pair: the lexicographically smaller ID stores the relation.
func TestRelationHolderRuleMatchesDomain(t *testing.T) {
	engine := New()
	loadBuiltinSources(t, engine)
	pairs := [][2]string{{"TSK-1", "TSK-2"}, {"TSK-2", "TSK-1"}, {"BUG-9", "SUB-9"}}
	for _, pair := range pairs {
		want := pair[0]
		if pair[1] < want {
			want = pair[1]
		}
		value, err := engine.Call("relationHolderRule", Str(pair[0]), Str(pair[1]))
		if err != nil {
			t.Fatalf("relationHolderRule(%s, %s): %v", pair[0], pair[1], err)
		}
		got, ok := value.String()
		if !ok || got != want {
			t.Fatalf("relationHolderRule(%s, %s) = %q, want %q", pair[0], pair[1], value.StringForm(), want)
		}
	}
}

func BenchmarkDomainRelated(b *testing.B) {
	entities := readinessBenchEntities()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			if _, err := domain.Related(entities, id); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkLogicRelated(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	RegisterEntityPrimitives(engine, DomainView(entities))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			if _, err := engine.Call("entityRelated", Str(string(id))); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkGoRelationClass(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			_ = view.goRelationClass(string(id), "STO-A-TSK-5")
		}
	}
}

func BenchmarkLogicRelationClass(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(&testing.B{}, engine)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			if _, err := view.RelationClass(string(id), "STO-A-TSK-5"); err != nil {
				b.Fatal(err)
			}
		}
	}
}
