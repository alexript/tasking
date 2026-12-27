package logic

import (
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

// parentFixture reuses the completion fixture and adds a done parent for
// the availability/creation branches.
func parentFixture() map[domain.ID]*domain.Entity {
	entities := completionFixture()
	entities["TSK-DONE-PARENT"] = &domain.Entity{
		ID: "TSK-DONE-PARENT", Kind: domain.KindTask, ParentID: "STO-1",
		CompletedAt: at("2026-12-20T10:00:00Z"),
	}
	return entities
}

// parentClassPairs covers every parentClassRule branch. The expected class
// is validated exactly for representative pairs and cross-checked against
// domain.ValidateParent for the ok/error dichotomy on every pair.
func parentClassPairs(entities map[domain.ID]*domain.Entity) []struct {
	child, parent, want string
} {
	pairs := []struct{ child, parent, want string }{
		{"TSK-1", "STO-1", "ok"},
		{"STO-1", "EPI-1", "ok"},
		{"SUB-1", "TSK-OPEN", "ok"},
		{"BUG-1", "TSK-1", "ok"},
		{"EPI-1", "", "ok"},
		{"EPI-1", "STO-1", "epic_parent"},
		{"TSK-1", "", "parent_required"},
		{"TSK-1", "TSK-1", "wrong_kind"},
		{"TSK-1", "EPI-1", "wrong_kind"},
		{"STO-1", "STO-1", "wrong_kind"},
		{"TSK-1", "SUB-1", "wrong_kind"},
	}
	for id := range entities {
		if entities[id].Kind == domain.KindEpic {
			pairs = append(pairs, struct{ child, parent, want string }{string(id), "", "ok"})
		}
	}
	return pairs
}

func assertParentClassParity(t *testing.T, view *EntityView, entities map[domain.ID]*domain.Entity) {
	t.Helper()
	for _, pair := range parentClassPairs(entities) {
		got, err := view.ParentClass(pair.child, pair.parent)
		if err != nil {
			t.Fatalf("ParentClass(%s, %s): %v", pair.child, pair.parent, err)
		}
		if got != pair.want {
			t.Fatalf("ParentClass(%s, %s) = %q, want %q", pair.child, pair.parent, got, pair.want)
		}
		// Cross-check the ok/error dichotomy against domain.ValidateParent.
		cloned := make(map[domain.ID]*domain.Entity, len(entities))
		for candidateID, entity := range entities {
			cloned[candidateID] = entity.Clone()
		}
		var parent *domain.Entity
		if pair.parent != "" {
			parent = cloned[domain.ID(pair.parent)]
		}
		err = domain.ValidateParent(cloned[domain.ID(pair.child)], parent)
		if (err == nil) != (pair.want == "ok") {
			t.Fatalf("ParentClass(%s, %s) = %q but domain.ValidateParent err = %v", pair.child, pair.parent, pair.want, err)
		}
	}
}

func TestParentClassRuleMatchesDomain(t *testing.T) {
	entities := parentFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(t, engine)
	if !engine.HasFunction("parentClassRule") {
		t.Fatal("parentClassRule: expected the built-in source to define the hook")
	}
	assertParentClassParity(t, view, entities)
}

func TestParentClassFallbackMatchesDomain(t *testing.T) {
	entities := parentFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	if engine.HasFunction("parentClassRule") {
		t.Fatal("parentClassRule must not be defined without the built-in source")
	}
	assertParentClassParity(t, view, entities)
}

func TestParentClassRuleRejectsUnknownClass(t *testing.T) {
	engine := New()
	view := RegisterEntityPrimitives(engine, map[string]HostEntity{
		"TSK-1": {ID: "TSK-1", Kind: "task"},
	})
	if err := engine.Load(`(defn parentClassRule [childID parentID] "surprising")`); err != nil {
		t.Fatal(err)
	}
	if _, err := view.ParentClass("TSK-1", "STO-1"); err == nil {
		t.Fatal("ParentClass: expected an error for an unknown class")
	}
}

func TestParentAvailabilityMatchesDomain(t *testing.T) {
	entities := parentFixture()
	cases := []struct{ parent, want string }{
		{"", "ok"},
		{"STO-1", "ok"},
		{"EPI-1", "ok"},
		{"TSK-DONE-PARENT", "done_parent"},
		{"STO-DEL", "deleted_parent"},
		{"TSK-PARENT-DEL", "deleted_parent"},
		{"TSK-NOPE", "ok"}, // unknown parents resolve elsewhere in the domain
	}
	assert := func(t *testing.T, view *EntityView) {
		t.Helper()
		for _, tc := range cases {
			got, err := view.ParentAvailability(tc.parent)
			if err != nil {
				t.Fatalf("ParentAvailability(%q): %v", tc.parent, err)
			}
			if got != tc.want {
				t.Fatalf("ParentAvailability(%q) = %q, want %q", tc.parent, got, tc.want)
			}
			err = domain.ValidateParentAvailability(entities, domain.ID(tc.parent))
			if (err == nil) != (tc.want == "ok") {
				t.Fatalf("ParentAvailability(%q) = %q but domain.ValidateParentAvailability err = %v", tc.parent, tc.want, err)
			}
		}
	}
	t.Run("hook", func(t *testing.T) {
		engine := New()
		view := RegisterEntityPrimitives(engine, DomainView(entities))
		loadBuiltinSources(t, engine)
		assert(t, view)
	})
	t.Run("fallback", func(t *testing.T) {
		engine := New()
		view := RegisterEntityPrimitives(engine, DomainView(entities))
		assert(t, view)
	})
}

func TestParentForCreationMatchesDomain(t *testing.T) {
	entities := parentFixture()
	cases := []struct {
		parent, kind, want string
	}{
		{"", "task", "ok"},
		{"STO-1", "task", "ok"},
		{"TSK-DONE-PARENT", "subtask", "reopen"},
		{"TSK-DONE-PARENT", "bug", "reopen"},
		{"TSK-DONE-PARENT", "task", "done_parent"},
		{"STO-DEL", "subtask", "deleted_parent"},
		{"TSK-NOPE", "task", "ok"}, // unknown parents pass to creation checks
	}
	assert := func(t *testing.T, view *EntityView) {
		t.Helper()
		for _, tc := range cases {
			got, err := view.ParentForCreation(tc.parent, tc.kind)
			if err != nil {
				t.Fatalf("ParentForCreation(%q, %q): %v", tc.parent, tc.kind, err)
			}
			if got != tc.want {
				t.Fatalf("ParentForCreation(%q, %q) = %q, want %q", tc.parent, tc.kind, got, tc.want)
			}
			reopen, err := domain.ValidateParentForCreation(entities, domain.ID(tc.parent), domain.Kind(tc.kind))
			if err != nil {
				if tc.want == "ok" || tc.want == "reopen" {
					t.Fatalf("ParentForCreation(%q, %q) = %q but domain.ValidateParentForCreation err = %v", tc.parent, tc.kind, tc.want, err)
				}
				continue
			}
			wantReopen := tc.want == "reopen"
			if (len(reopen) > 0) != wantReopen {
				t.Fatalf("ParentForCreation(%q, %q) = %q but domain reopen list = %v", tc.parent, tc.kind, tc.want, reopen)
			}
		}
	}
	t.Run("hook", func(t *testing.T) {
		engine := New()
		view := RegisterEntityPrimitives(engine, DomainView(entities))
		loadBuiltinSources(t, engine)
		assert(t, view)
	})
	t.Run("fallback", func(t *testing.T) {
		engine := New()
		view := RegisterEntityPrimitives(engine, DomainView(entities))
		assert(t, view)
	})
}

func TestMoveClassMatchesDomain(t *testing.T) {
	entities := parentFixture()
	cases := []struct{ id, parent, want string }{
		{"EPI-1", "", "ok"},
		{"EPI-1", "STO-1", "epic_parent"},
		{"TSK-1", "", "parent_required"},
		{"TSK-1", "TSK-1", "own_parent"},
		{"TSK-1", "EPI-1", "ok"}, // Move checks the shape, not the target kind
		{"TSK-1", "TSK-NOPE", "ok"},
	}
	assert := func(t *testing.T, view *EntityView) {
		t.Helper()
		for _, tc := range cases {
			got, err := view.MoveClass(tc.id, tc.parent)
			if err != nil {
				t.Fatalf("MoveClass(%s, %q): %v", tc.id, tc.parent, err)
			}
			if got != tc.want {
				t.Fatalf("MoveClass(%s, %q) = %q, want %q", tc.id, tc.parent, got, tc.want)
			}
			cloned := entities[domain.ID(tc.id)].Clone()
			err = cloned.Move(domain.ID(tc.parent))
			if (err == nil) != (tc.want == "ok") {
				t.Fatalf("MoveClass(%s, %q) = %q but domain.Move err = %v", tc.id, tc.parent, tc.want, err)
			}
		}
	}
	t.Run("hook", func(t *testing.T) {
		engine := New()
		view := RegisterEntityPrimitives(engine, DomainView(entities))
		loadBuiltinSources(t, engine)
		assert(t, view)
	})
	t.Run("fallback", func(t *testing.T) {
		engine := New()
		view := RegisterEntityPrimitives(engine, DomainView(entities))
		assert(t, view)
	})
}

func TestRenameClassMatchesDomain(t *testing.T) {
	cases := []struct{ title, want string }{
		{"new title", "ok"},
		{"  padded  ", "ok"},
		{"", "title_required"},
		{"   ", "title_required"},
	}
	assert := func(t *testing.T, view *EntityView) {
		t.Helper()
		for _, tc := range cases {
			got, err := view.RenameClass(tc.title)
			if err != nil {
				t.Fatalf("RenameClass(%q): %v", tc.title, err)
			}
			if got != tc.want {
				t.Fatalf("RenameClass(%q) = %q, want %q", tc.title, got, tc.want)
			}
			entity := &domain.Entity{ID: "TSK-1", Kind: domain.KindTask, Title: "old"}
			err = entity.Rename(tc.title)
			if (err == nil) != (tc.want == "ok") {
				t.Fatalf("RenameClass(%q) = %q but domain.Rename err = %v", tc.title, tc.want, err)
			}
		}
	}
	t.Run("hook", func(t *testing.T) {
		engine := New()
		view := RegisterEntityPrimitives(engine, map[string]HostEntity{})
		loadBuiltinSources(t, engine)
		assert(t, view)
	})
	t.Run("fallback", func(t *testing.T) {
		engine := New()
		view := RegisterEntityPrimitives(engine, map[string]HostEntity{})
		assert(t, view)
	})
}

// issueFixture adds invalid cross-reference data on top of the parent
// fixture: a wrong-kind parent, a missing dependency, a dependency on an
// epic, a missing relation, a relation to an epic, and a relation stored
// twice on the same holder. The relation fixture already carries a
// cross-holder duplicate pair (TSK-1 <-> TSK-OPEN) and a dependency cycle
// (TSK-CYCLE-A <-> TSK-CYCLE-B).
func issueFixture() map[domain.ID]*domain.Entity {
	entities := parentFixture()
	entities["TSK-BAD-PARENT"] = &domain.Entity{ID: "TSK-BAD-PARENT", Kind: domain.KindTask, ParentID: "TSK-1"}
	entities["TSK-BAD-DEPS"] = &domain.Entity{
		ID: "TSK-BAD-DEPS", Kind: domain.KindTask, ParentID: "STO-1",
		DependsOn: []domain.ID{"TSK-NOPE", "EPI-1", "TSK-1"},
	}
	entities["TSK-BAD-RELS"] = &domain.Entity{
		ID: "TSK-BAD-RELS", Kind: domain.KindTask, ParentID: "STO-1",
		RelatedTo: []domain.ID{"TSK-NOPE", "EPI-1"},
	}
	entities["TSK-DUP-RELS"] = &domain.Entity{
		ID: "TSK-DUP-RELS", Kind: domain.KindTask, ParentID: "STO-1",
		RelatedTo: []domain.ID{"TSK-1", "TSK-1"},
	}
	return entities
}

// TestIssueCodesMatchesStorage compares the full per-entity issue code
// list with storage.ValidateEntities: the six structural codes from the
// lisp rule plus duplicate_relation and dependency_cycle from the host
// graph primitives, in the validator's per-entity order.
func TestIssueCodesMatchesStorage(t *testing.T) {
	entities := issueFixture()
	wantByEntity := map[domain.ID][]string{}
	for _, issue := range storage.ValidateEntities(entities) {
		wantByEntity[domain.ID(issue.EntityID)] = append(wantByEntity[domain.ID(issue.EntityID)], issue.Code)
	}
	assert := func(t *testing.T, view *EntityView) {
		t.Helper()
		for id := range entities {
			got, err := view.IssueCodes(string(id))
			if err != nil {
				t.Fatalf("IssueCodes(%s): %v", id, err)
			}
			want := wantByEntity[id]
			if len(got) == 0 {
				got = nil
			}
			if len(want) == 0 {
				want = nil
			}
			if len(got) != len(want) {
				t.Fatalf("IssueCodes(%s) = %v, storage codes = %v", id, got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("IssueCodes(%s)[%d] = %q, storage codes = %v", id, i, got[i], want)
				}
			}
		}
	}
	t.Run("hook", func(t *testing.T) {
		engine := New()
		view := RegisterEntityPrimitives(engine, DomainView(entities))
		loadBuiltinSources(t, engine)
		if !engine.HasFunction("entityIssueCodesRule") {
			t.Fatal("entityIssueCodesRule: expected the built-in source to define the hook")
		}
		assert(t, view)
	})
	t.Run("fallback", func(t *testing.T) {
		engine := New()
		view := RegisterEntityPrimitives(engine, DomainView(entities))
		if engine.HasFunction("entityIssueCodesRule") {
			t.Fatal("entityIssueCodesRule must not be defined without the built-in source")
		}
		assert(t, view)
	})
}

func TestIssueCodesRuleRejectsUnknownCode(t *testing.T) {
	engine := New()
	view := RegisterEntityPrimitives(engine, map[string]HostEntity{
		"TSK-1": {ID: "TSK-1", Kind: "task"},
	})
	if err := engine.Load(`(defn entityIssueCodesRule [id] (quote ("mystery")))`); err != nil {
		t.Fatal(err)
	}
	if _, err := view.IssueCodes("TSK-1"); err == nil {
		t.Fatal("IssueCodes: expected an error for an unknown code")
	}
}

func BenchmarkGoParentClass(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			_ = view.goParentClass(string(id), "STO-A")
		}
	}
}

func BenchmarkLogicParentClass(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(&testing.B{}, engine)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			if _, err := view.ParentClass(string(id), "STO-A"); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkGoIssueCodes(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			_ = view.goIssueCodes(string(id))
		}
	}
}

func BenchmarkLogicIssueCodes(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	loadBuiltinSources(&testing.B{}, engine)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			if _, err := view.IssueCodes(string(id)); err != nil {
				b.Fatal(err)
			}
		}
	}
}
