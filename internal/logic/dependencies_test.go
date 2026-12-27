package logic

import (
	"errors"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

// dependencyFixture extends the readiness fixture with a dependency chain
// (CHAIN-3 -> CHAIN-2 -> CHAIN-1) so that cycle verdicts can be exercised
// on pairs that are not already linked.
func dependencyFixture() map[domain.ID]*domain.Entity {
	entities := readinessFixture()
	entities["TSK-CHAIN-1"] = &domain.Entity{ID: "TSK-CHAIN-1", Kind: domain.KindTask, ParentID: "STO-1"}
	entities["TSK-CHAIN-2"] = &domain.Entity{ID: "TSK-CHAIN-2", Kind: domain.KindTask, ParentID: "STO-1", DependsOn: []domain.ID{"TSK-CHAIN-1"}}
	entities["TSK-CHAIN-3"] = &domain.Entity{ID: "TSK-CHAIN-3", Kind: domain.KindTask, ParentID: "STO-1", DependsOn: []domain.ID{"TSK-CHAIN-2"}}
	return entities
}

// domainDependencyClass derives the expected classification from the actual
// domain behavior: the verdict of domain.SetDependencies when the candidate
// is appended to the entity's dependencies. Pairs where the candidate is
// already a dependency and the target reaches back (domain no-ops on an
// unchanged set instead of reporting the cycle) must not be used here.
func domainDependencyClass(t *testing.T, entities map[domain.ID]*domain.Entity, id, dependencyID domain.ID) string {
	t.Helper()
	cloned := make(map[domain.ID]*domain.Entity, len(entities))
	for candidateID, entity := range entities {
		cloned[candidateID] = entity.Clone()
	}
	combined := append(append([]domain.ID(nil), cloned[id].DependsOn...), dependencyID)
	_, err := domain.SetDependencies(cloned, id, combined, time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC))
	switch {
	case errors.Is(err, domain.ErrEntityNotFound):
		return "missing"
	case errors.Is(err, domain.ErrInvalidDependency):
		return "invalid_type"
	case errors.Is(err, domain.ErrDependencyCycle):
		if id == dependencyID {
			return "self"
		}
		return "cycle"
	case err != nil:
		t.Fatalf("SetDependencies(%s, %s): unexpected error: %v", id, dependencyID, err)
	}
	if domain.IsHidden(dependencyID, cloned) {
		return "hidden"
	}
	return "ok"
}

// dependencyClassPairs lists (entity, candidate dependency) pairs covering
// every classification branch. Pairs whose candidate already forms a cycle
// while being an existing dependency are excluded: domain.SetDependencies
// short-circuits an unchanged set with no error, while the classifier
// reports the cycle.
func dependencyClassPairs() [][2]domain.ID {
	return [][2]domain.ID{
		{"TSK-1", "TSK-1"},             // self
		{"TSK-1", "TSK-NOPE"},          // missing
		{"EPI-1", "TSK-1"},             // source epic cannot have dependencies
		{"STO-1", "TSK-1"},             // source story cannot have dependencies
		{"TSK-1", "EPI-1"},             // target epic cannot serve as dependency
		{"TSK-1", "STO-1"},             // target story cannot serve as dependency
		{"TSK-CHAIN-1", "TSK-CHAIN-3"}, // transitive cycle: chain-3 reaches chain-1
		{"TSK-1", "TSK-2"},             // direct cycle: TSK-2 already depends on TSK-1
		{"TSK-1", "BUG-DEL"},           // deleted target
		{"TSK-1", "TSK-PARENT-DEL"},    // target hidden under a deleted ancestor
		{"TSK-1", "TSK-DONE"},          // completed target is allowed
		{"TSK-1", "TSK-3"},             // unrelated entities
		{"TSK-OPEN", "SUB-1"},          // subtask as a dependency
		{"TSK-2", "TSK-1"},             // already a dependency, no cycle back
		{"TSK-CHAIN-3", "TSK-CHAIN-1"}, // upstream of the chain
	}
}

func TestDependencyClassRuleMatchesDomain(t *testing.T) {
	entities := dependencyFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(t, engine)
	if !engine.HasFunction("dependencyClassRule") {
		t.Fatal("dependencyClassRule: expected the built-in source to define the hook")
	}
	for _, pair := range dependencyClassPairs() {
		want := domainDependencyClass(t, entities, pair[0], pair[1])
		got, err := view.DependencyClass(string(pair[0]), string(pair[1]))
		if err != nil {
			t.Fatalf("DependencyClass(%s, %s): %v", pair[0], pair[1], err)
		}
		if got != want {
			t.Fatalf("DependencyClass(%s, %s) = %q, domain verdict = %q", pair[0], pair[1], got, want)
		}
	}
}

func TestDependencyClassFallbackMatchesDomain(t *testing.T) {
	entities := dependencyFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	if engine.HasFunction("dependencyClassRule") {
		t.Fatal("dependencyClassRule must not be defined without the built-in source")
	}
	for _, pair := range dependencyClassPairs() {
		want := domainDependencyClass(t, entities, pair[0], pair[1])
		got, err := view.DependencyClass(string(pair[0]), string(pair[1]))
		if err != nil {
			t.Fatalf("DependencyClass(%s, %s): %v", pair[0], pair[1], err)
		}
		if got != want {
			t.Fatalf("DependencyClass(%s, %s) = %q, domain verdict = %q", pair[0], pair[1], got, want)
		}
	}
}

// TestDependencyClassExistingCycleDependency documents the deliberate
// difference from domain.SetDependencies: when the candidate is already a
// dependency and the target reaches back, the classifier still reports the
// cycle while SetDependencies no-ops on the unchanged set.
func TestDependencyClassExistingCycleDependency(t *testing.T) {
	entities := dependencyFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(t, engine)
	for _, pair := range [][2]string{{"TSK-CYCLE-A", "TSK-CYCLE-B"}, {"TSK-CYCLE-B", "TSK-CYCLE-A"}} {
		got, err := view.DependencyClass(pair[0], pair[1])
		if err != nil {
			t.Fatalf("DependencyClass(%s, %s): %v", pair[0], pair[1], err)
		}
		if got != "cycle" {
			t.Fatalf("DependencyClass(%s, %s) = %q, want %q", pair[0], pair[1], got, "cycle")
		}
	}
}

func TestDependencyClassRuleRejectsUnknownClass(t *testing.T) {
	engine := New()
	view := RegisterEntityPrimitives(engine, map[string]HostEntity{
		"TSK-1": {ID: "TSK-1", Kind: "task"},
	})
	if err := engine.Load(`(defn dependencyClassRule [id dependencyID] "surprising")`); err != nil {
		t.Fatal(err)
	}
	if _, err := view.DependencyClass("TSK-1", "TSK-2"); err == nil {
		t.Fatal("DependencyClass: expected an error for an unknown class")
	}
}

func TestBlocksPrimitiveMatchesDomain(t *testing.T) {
	entities := dependencyFixture()
	engine := New()
	RegisterEntityPrimitives(engine, DomainView(entities))
	for id := range entities {
		want := domain.Blocks(entities, id)
		value, err := engine.Call("entityBlocks", Str(string(id)))
		if err != nil {
			t.Fatalf("entityBlocks(%s): %v", id, err)
		}
		got, ok := value.Strings()
		if !ok {
			t.Fatalf("entityBlocks(%s): expected a list of strings, got %s", id, value.StringForm())
		}
		if len(got) == 0 {
			got = nil
		}
		if len(want) == 0 {
			want = nil
		}
		if len(got) != len(want) {
			t.Fatalf("entityBlocks(%s) = %v, domain.Blocks = %v", id, got, want)
		}
		for i := range want {
			if got[i] != string(want[i]) {
				t.Fatalf("entityBlocks(%s)[%d] = %q, domain.Blocks = %q", id, i, got[i], want[i])
			}
		}
	}
}

func loadBuiltinSources(t testing.TB, engine *Engine) {
	t.Helper()
	for _, source := range BuiltinSources() {
		if err := engine.Load(source.Content); err != nil {
			t.Fatalf("Load %q: %v", source.Name, err)
		}
	}
}

func BenchmarkDomainBlocks(b *testing.B) {
	entities := readinessBenchEntities()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			_ = domain.Blocks(entities, id)
		}
	}
}

func BenchmarkLogicBlocks(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	RegisterEntityPrimitives(engine, DomainView(entities))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			if _, err := engine.Call("entityBlocks", Str(string(id))); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkGoDependencyClass(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			_ = view.goDependencyClass(string(id), "EPI-1")
		}
	}
}

func BenchmarkLogicDependencyClass(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(&testing.B{}, engine)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			if _, err := view.DependencyClass(string(id), "STO-A-TSK-5"); err != nil {
				b.Fatal(err)
			}
		}
	}
}
