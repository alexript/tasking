package logic

import (
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func at(value string) *time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return &parsed
}

// readinessFixture builds a domain graph covering every EntityState branch:
// ready, blocked, open, done by marker, done by children, hidden by deleted
// ancestor, deleted dependency skipped, missing dependency blocking, the
// reopened container rule, and a dependency cycle.
func readinessFixture() map[domain.ID]*domain.Entity {
	entities := map[domain.ID]*domain.Entity{
		"EPI-1":           {ID: "EPI-1", Kind: domain.KindEpic},
		"STO-1":           {ID: "STO-1", Kind: domain.KindStory, ParentID: "EPI-1"},
		"TSK-1":           {ID: "TSK-1", Kind: domain.KindTask, ParentID: "STO-1"},
		"TSK-2":           {ID: "TSK-2", Kind: domain.KindTask, ParentID: "STO-1", DependsOn: []domain.ID{"TSK-1"}},
		"TSK-3":           {ID: "TSK-3", Kind: domain.KindTask, ParentID: "STO-1", DependsOn: []domain.ID{"TSK-DONE"}},
		"TSK-DONE":        {ID: "TSK-DONE", Kind: domain.KindTask, ParentID: "STO-1", CompletedAt: at("2026-12-01T10:00:00Z")},
		"TSK-MISSING-DEP": {ID: "TSK-MISSING-DEP", Kind: domain.KindTask, ParentID: "STO-1", DependsOn: []domain.ID{"TSK-NOPE"}},
		"TSK-DELETED-DEP": {ID: "TSK-DELETED-DEP", Kind: domain.KindTask, ParentID: "STO-1", DependsOn: []domain.ID{"BUG-DEL"}},
		"BUG-DEL":         {ID: "BUG-DEL", Kind: domain.KindBug, ParentID: "TSK-1", DeletedAt: at("2026-12-02T10:00:00Z")},
		"TSK-PARENT-DEL":  {ID: "TSK-PARENT-DEL", Kind: domain.KindTask, ParentID: "STO-DEL"},
		"STO-DEL":         {ID: "STO-DEL", Kind: domain.KindStory, ParentID: "EPI-1", DeletedAt: at("2026-12-03T10:00:00Z")},
		"TSK-CYCLE-A":     {ID: "TSK-CYCLE-A", Kind: domain.KindTask, ParentID: "STO-1", DependsOn: []domain.ID{"TSK-CYCLE-B"}},
		"TSK-CYCLE-B":     {ID: "TSK-CYCLE-B", Kind: domain.KindTask, ParentID: "STO-1", DependsOn: []domain.ID{"TSK-CYCLE-A"}},
		"SUB-1":           {ID: "SUB-1", Kind: domain.KindSubtask, ParentID: "TSK-OPEN"},
		"TSK-OPEN":        {ID: "TSK-OPEN", Kind: domain.KindTask, ParentID: "STO-1"},
		"TSK-REOPENED": {
			ID: "TSK-REOPENED", Kind: domain.KindTask, ParentID: "STO-1",
			ReopenedAt: at("2026-12-10T10:00:00Z"),
		},
		"SUB-OLD": {
			ID: "SUB-OLD", Kind: domain.KindSubtask, ParentID: "TSK-REOPENED",
			CompletedAt: at("2026-12-05T10:00:00Z"),
		},
		"STO-ALLDONE": {ID: "STO-ALLDONE", Kind: domain.KindStory, ParentID: "EPI-1"},
		"TSK-CHILD-DONE": {
			ID: "TSK-CHILD-DONE", Kind: domain.KindTask, ParentID: "STO-ALLDONE",
			CompletedAt: at("2026-12-04T10:00:00Z"),
		},
	}
	return entities
}

func assertReadinessParity(t *testing.T, view *EntityView, entities map[domain.ID]*domain.Entity) {
	t.Helper()
	for id := range entities {
		want := string(domain.EntityState(entities, id))
		got, err := view.Readiness(string(id))
		if err != nil {
			t.Fatalf("Readiness(%s): %v", id, err)
		}
		if got != want {
			t.Fatalf("Readiness(%s) = %q, domain.EntityState = %q", id, got, want)
		}
	}
}

func TestReadinessRuleMatchesDomain(t *testing.T) {
	entities := readinessFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	for _, source := range BuiltinSources() {
		if err := engine.Load(source.Content); err != nil {
			t.Fatalf("Load %q: %v", source.Name, err)
		}
	}
	if !engine.HasFunction("readinessRule") {
		t.Fatal("readinessRule: expected the built-in source to define the hook")
	}
	assertReadinessParity(t, view, entities)
}

func TestReadinessFallbackMatchesDomain(t *testing.T) {
	entities := readinessFixture()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	if engine.HasFunction("readinessRule") {
		t.Fatal("readinessRule must not be defined without the built-in source")
	}
	assertReadinessParity(t, view, entities)
}

func TestReadinessRuleRejectsUnknownState(t *testing.T) {
	engine := New()
	view := RegisterEntityPrimitives(engine, map[string]HostEntity{
		"TSK-1": {ID: "TSK-1", Kind: "task"},
	})
	if err := engine.Load(`(defn readinessRule [id] "surprising")`); err != nil {
		t.Fatal(err)
	}
	if _, err := view.Readiness("TSK-1"); err == nil {
		t.Fatal("Readiness: expected an error for an unknown state")
	}
}

func TestReadinessLayerOverrideWins(t *testing.T) {
	engine := New()
	view := RegisterEntityPrimitives(engine, map[string]HostEntity{
		"TSK-1": {ID: "TSK-1", Kind: "task"},
	})
	for _, source := range BuiltinSources() {
		if err := engine.Load(source.Content); err != nil {
			t.Fatalf("Load %q: %v", source.Name, err)
		}
	}
	// A project-style override loaded after the built-in layer wins.
	if err := engine.Load(`(defn readinessRule [id] "open")`); err != nil {
		t.Fatal(err)
	}
	got, err := view.Readiness("TSK-1")
	if err != nil {
		t.Fatal(err)
	}
	if got != "open" {
		t.Fatalf("Readiness with override = %q, want %q", got, "open")
	}
}

// readinessBenchEntities builds a wide project: one epic, ten stories, each
// with ten tasks, every task depending on the previous one.
func readinessBenchEntities() map[domain.ID]*domain.Entity {
	entities := map[domain.ID]*domain.Entity{
		"EPI-1": {ID: "EPI-1", Kind: domain.KindEpic},
	}
	for story := 0; story < 10; story++ {
		storyID := domain.ID("STO-" + string(rune('A'+story)))
		entities[storyID] = &domain.Entity{ID: storyID, Kind: domain.KindStory, ParentID: "EPI-1"}
		for task := 0; task < 10; task++ {
			taskID := domain.ID(string(storyID) + "-TSK-" + string(rune('0'+task)))
			entity := &domain.Entity{ID: taskID, Kind: domain.KindTask, ParentID: storyID}
			if task > 0 {
				entity.DependsOn = []domain.ID{domain.ID(string(storyID) + "-TSK-" + string(rune('0'+task-1)))}
			}
			if task%3 == 0 {
				entity.CompletedAt = at("2026-12-01T10:00:00Z")
			}
			entities[taskID] = entity
		}
	}
	return entities
}

func BenchmarkDomainEntityState(b *testing.B) {
	entities := readinessBenchEntities()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			_ = domain.EntityState(entities, id)
		}
	}
}

func BenchmarkLogicReadiness(b *testing.B) {
	entities := readinessBenchEntities()
	engine := New()
	view := RegisterEntityPrimitives(engine, DomainView(entities))
	for _, source := range BuiltinSources() {
		if err := engine.Load(source.Content); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for id := range entities {
			if _, err := view.Readiness(string(id)); err != nil {
				b.Fatal(err)
			}
		}
	}
}
