package logic

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

// referenceFixture is the snapshot the registry examples and their documented
// results are evaluated against. The registry comparison test fails when an
// example, its documented result, or the fixture drift apart.
func referenceFixture() map[string]HostEntity {
	return map[string]HostEntity{
		"EPI-1": {ID: "EPI-1", Kind: "epic"},
		"STO-1": {ID: "STO-1", Kind: "story", ParentID: "EPI-1", Children: []string{"TSK-1"}},
		"TSK-1": {
			ID: "TSK-1", Kind: "task", ParentID: "STO-1",
			DependsOn: []string{"TSK-2"},
			RelatedTo: []string{"TSK-2"},
			Children:  []string{"SUB-1"},
		},
		"TSK-2": {ID: "TSK-2", Kind: "task", Completed: true, CompletedAt: "2026-12-27T00:00:00Z"},
		"SUB-1": {ID: "SUB-1", Kind: "subtask", ParentID: "TSK-1", Result: "done"},
		"BUG-9": {ID: "BUG-9", Kind: "bug", Deleted: true},
	}
}

// TestRegistryMatchesEngineRegistrations is the divergence guard for the
// primitive registry: the names registered on the engine must be exactly the
// registry entries, and every entry must carry complete reference metadata.
func TestRegistryMatchesEngineRegistrations(t *testing.T) {
	engine := New()
	RegisterEntityPrimitives(engine, referenceFixture())
	var want []string
	for _, primitive := range hostPrimitives() {
		want = append(want, primitive.Name)
		if primitive.Description == "" {
			t.Fatalf("primitive %q: description is required", primitive.Name)
		}
		if primitive.Example == "" || primitive.ExampleResult == "" {
			t.Fatalf("primitive %q: example and documented result are required", primitive.Name)
		}
		if primitive.impl == nil {
			t.Fatalf("primitive %q: implementation is required", primitive.Name)
		}
	}
	sort.Strings(want)
	if got := engine.RegisteredPrimitives(); !reflect.DeepEqual(got, want) {
		t.Fatalf("engine registrations = %v, want the registry %v", got, want)
	}
}

// TestHookNamesMatchManifest guards the hook manifest: HookNames must be the
// manifest's names (the derivation in hooks.go makes this hold today; the
// test fails loudly when a future edit decouples them again), and every hook
// point must carry complete reference metadata.
func TestHookNamesMatchManifest(t *testing.T) {
	want := make([]string, len(hookPoints))
	for i, point := range hookPoints {
		want[i] = point.Name
		if point.Description == "" || point.Example == "" || point.Mode == "" {
			t.Fatalf("hook point %q: description, example, and mode are required", point.Name)
		}
		if point.Result == TypeString && len(point.Allowed) == 0 {
			t.Fatalf("hook point %q: string result without permitted values", point.Name)
		}
	}
	sort.Strings(want)
	if !reflect.DeepEqual(HookNames, want) {
		t.Fatalf("HookNames = %v, want the hook manifest %v", HookNames, want)
	}
}

func TestHostReferenceIsSortedAndUnique(t *testing.T) {
	reference := HostReference()
	assertSortedUniqueNames(t, "primitive", primitiveNames(reference.Primitives))
	assertSortedUniqueNames(t, "hook", hookPointNames(reference.Hooks))
	if len(reference.Primitives) != len(hostPrimitives()) {
		t.Fatalf("reference lists %d primitives, want %d", len(reference.Primitives), len(hostPrimitives()))
	}
	if len(reference.Hooks) != len(hookPoints) {
		t.Fatalf("reference lists %d hook points, want %d", len(reference.Hooks), len(hookPoints))
	}
}

// TestPrimitiveExamplesMatchDocumentedResults evaluates every registry
// example against the reference fixture and requires exactly the documented
// result, so an example cannot drift away from the primitive behavior.
func TestPrimitiveExamplesMatchDocumentedResults(t *testing.T) {
	engine := New()
	RegisterEntityPrimitives(engine, referenceFixture())
	for _, primitive := range HostPrimitives() {
		got, err := engine.Eval(primitive.Example)
		if err != nil {
			t.Fatalf("%s: example %s: %v", primitive.Name, primitive.Example, err)
		}
		if got != primitive.ExampleResult {
			t.Fatalf("%s: example %s = %q, want the documented %q", primitive.Name, primitive.Example, got, primitive.ExampleResult)
		}
	}
}

// TestHookExamplesDefineTheHook loads every hook example and requires it to
// define the documented hook, so an example cannot drift away from the hook
// contract.
func TestHookExamplesDefineTheHook(t *testing.T) {
	for _, hook := range HostHookPoints() {
		engine := New()
		if err := engine.Load(hook.Example); err != nil {
			t.Fatalf("%s: load example: %v", hook.Name, err)
		}
		if !engine.HasFunction(hook.Name) {
			t.Fatalf("%s: example does not define the hook", hook.Name)
		}
	}
}

func TestReferenceMarkdownListsEveryEntry(t *testing.T) {
	markdown := HostReference().Markdown()
	for _, primitive := range HostPrimitives() {
		if !strings.Contains(markdown, "### `"+primitive.Name+"`") {
			t.Fatalf("markdown reference misses primitive %q", primitive.Name)
		}
	}
	for _, hook := range HostHookPoints() {
		if !strings.Contains(markdown, "### `"+hook.Name+"`") {
			t.Fatalf("markdown reference misses hook point %q", hook.Name)
		}
	}
	if again := HostReference().Markdown(); again != markdown {
		t.Fatal("markdown render is not deterministic")
	}
}

func primitiveNames(primitives []Primitive) []string {
	names := make([]string, len(primitives))
	for i, primitive := range primitives {
		names[i] = primitive.Name
	}
	return names
}

func hookPointNames(hooks []HookPoint) []string {
	names := make([]string, len(hooks))
	for i, hook := range hooks {
		names[i] = hook.Name
	}
	return names
}

func assertSortedUniqueNames(t *testing.T, label string, names []string) {
	t.Helper()
	if !sort.StringsAreSorted(names) {
		t.Fatalf("%s names are not sorted: %v", label, names)
	}
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if seen[name] {
			t.Fatalf("duplicate %s name %q", label, name)
		}
		seen[name] = true
	}
}

// TestHookTemplateIsDeterministicNoopCatalog verifies the starter template
// against the manifest: it lists every hook point, stays inert (every
// definition commented out), and renders byte-identically on repeat.
func TestHookTemplateIsDeterministicNoopCatalog(t *testing.T) {
	template := HookTemplate()
	if HookTemplate() != template {
		t.Fatal("hook template is not deterministic")
	}
	for _, hook := range HostHookPoints() {
		if !strings.Contains(template, "// "+hook.signature()) {
			t.Fatalf("template misses the stub signature for %q", hook.Name)
		}
	}
	// Inert: no uncommented definition form may reach the scanner.
	if definitions := ScanDefinitions(template); len(definitions) != 0 {
		t.Fatalf("template scans %d active definitions, want 0 (all stubs commented out)", len(definitions))
	}
	// Uncommenting a stub yields a definition that loads: the example is
	// the manifest example, which the comparison test already exercises.
}

// TestHookPointLookup covers the manifest lookup: every recognized name
// resolves, anything else does not.
func TestHookPointLookup(t *testing.T) {
	for _, name := range HookNames {
		point, ok := HookPointByName(name)
		if !ok || point.Name != name {
			t.Fatalf("HookPointByName(%q) = %+v, %v", name, point, ok)
		}
	}
	if _, ok := HookPointByName("notAHook"); ok {
		t.Fatal("HookPointByName(notAHook) = true, want false")
	}
}

// TestHookErrorContract fixes the error handling of every hook point: an
// invalid result, a wrong argument count, or a failing evaluation rejects
// the operation with an error naming the hook, so a broken override fails
// loudly instead of silently changing the rules.
func TestHookErrorContract(t *testing.T) {
	cases := []struct {
		hook string
		defn string
		call func(*EntityView) error
	}{
		{"readinessRule", `(defn readinessRule [id] 42)`, func(v *EntityView) error { _, err := v.Readiness("TSK-1"); return err }},
		{"readinessRule", `(defn readinessRule [id] "nonsense")`, func(v *EntityView) error { _, err := v.Readiness("TSK-1"); return err }},
		{"dependencyClassRule", `(defn dependencyClassRule [id dep] "nonsense")`, func(v *EntityView) error { _, err := v.DependencyClass("TSK-1", "TSK-2"); return err }},
		{"relationClassRule", `(defn relationClassRule [id rel] "nonsense")`, func(v *EntityView) error { _, err := v.RelationClass("TSK-1", "TSK-2"); return err }},
		{"completionClassRule", `(defn completionClassRule [id] "nonsense")`, func(v *EntityView) error { _, err := v.CompletionClass("TSK-1"); return err }},
		{"reopenRule", `(defn reopenRule [id] (list "NOPE"))`, func(v *EntityView) error { _, err := v.ReopenChain("TSK-1"); return err }},
		{"parentClassRule", `(defn parentClassRule [child parent] "nonsense")`, func(v *EntityView) error { _, err := v.ParentClass("TSK-1", "STO-1"); return err }},
		{"parentAvailabilityRule", `(defn parentAvailabilityRule [parentID] "nonsense")`, func(v *EntityView) error { _, err := v.ParentAvailability("STO-1"); return err }},
		{"parentForCreationRule", `(defn parentForCreationRule [parentID childKind] "nonsense")`, func(v *EntityView) error { _, err := v.ParentForCreation("STO-1", "task"); return err }},
		{"moveClassRule", `(defn moveClassRule [id parentID] "nonsense")`, func(v *EntityView) error { _, err := v.MoveClass("TSK-1", "STO-1"); return err }},
		{"renameRule", `(defn renameRule [title] "nonsense")`, func(v *EntityView) error { _, err := v.RenameClass("x"); return err }},
		{"entityIssueCodesRule", `(defn entityIssueCodesRule [id] (list "bogus_code"))`, func(v *EntityView) error { _, err := v.IssueCodes("TSK-1"); return err }},
		// A wrong argument count is an error too, naming the hook.
		{"renameRule", `(defn renameRule [title extra] "ok")`, func(v *EntityView) error { _, err := v.RenameClass("x"); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.hook+"/"+tc.defn, func(t *testing.T) {
			engine := New()
			view := RegisterEntityPrimitives(engine, referenceFixture())
			if err := engine.Load(tc.defn); err != nil {
				t.Fatalf("load %s: %v", tc.defn, err)
			}
			err := tc.call(view)
			if err == nil {
				t.Fatalf("%s: expected a contract error, got nil", tc.defn)
			}
			if !strings.Contains(err.Error(), tc.hook) {
				t.Fatalf("error = %q, want it to name the hook %q", err.Error(), tc.hook)
			}
		})
	}
}
