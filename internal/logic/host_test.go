package logic

import (
	"testing"
)

func hostFixture() map[string]HostEntity {
	return map[string]HostEntity{
		"TSK-1": {
			ID: "TSK-1", Kind: "task", ParentID: "STO-1",
			DependsOn: []string{"TSK-2", "TSK-0"}, Children: []string{"SUB-1"},
			Completed: false,
		},
		"TSK-2": {ID: "TSK-2", Kind: "task", Completed: true},
		"STO-1": {ID: "STO-1", Kind: "story", Children: []string{"TSK-1"}},
		"BUG-9": {ID: "BUG-9", Kind: "bug", Deleted: true},
	}
}

func TestHostEntityPrimitives(t *testing.T) {
	engine := New()
	RegisterEntityPrimitives(engine, hostFixture())

	cases := []struct {
		expression string
		want       string
	}{
		{"(entityExists \"TSK-1\")", "true"},
		{"(entityExists \"NOPE\")", "false"},
		{"(entityKind \"TSK-1\")", "\"task\""},
		{"(entityKind \"NOPE\")", "\"\""},
		{"(entityParent \"TSK-1\")", "\"STO-1\""},
		{"(entityDeleted \"BUG-9\")", "true"},
		{"(entityDeleted \"TSK-1\")", "false"},
		{"(entityCompleted \"TSK-2\")", "true"},
		{"(entityCompleted \"TSK-1\")", "false"},
		{"(entityDependsOn \"TSK-1\")", "(\"TSK-2\" \"TSK-0\")"},
		{"(entityChildren \"STO-1\")", "(\"TSK-1\")"},
	}
	for _, tc := range cases {
		got, err := engine.Eval(tc.expression)
		if err != nil {
			t.Fatalf("Eval %s: %v", tc.expression, err)
		}
		if got != tc.want {
			t.Fatalf("Eval %s = %q, want %q", tc.expression, got, tc.want)
		}
	}
}

func TestHostPrimitivesRejectWrongArguments(t *testing.T) {
	engine := New()
	RegisterEntityPrimitives(engine, hostFixture())
	if _, err := engine.Eval("(entityKind)"); err == nil {
		t.Fatal("entityKind without arguments: expected an error")
	}
	if _, err := engine.Eval("(entityKind 42)"); err == nil {
		t.Fatal("entityKind with a non-string argument: expected an error")
	}
}

func TestHostSnapshotIsStable(t *testing.T) {
	entities := hostFixture()
	engine := New()
	RegisterEntityPrimitives(engine, entities)
	entities["TSK-1"] = HostEntity{ID: "TSK-1", Kind: "story", Completed: true}

	got, err := engine.Eval("(entityKind \"TSK-1\")")
	if err != nil {
		t.Fatal(err)
	}
	if got != "\"task\"" {
		t.Fatalf("entityKind after mutating the caller's map = %q, want the snapshot value %q", got, "\"task\"")
	}
}

func TestEngineHasFunction(t *testing.T) {
	engine := New()
	if engine.HasFunction("missingFn") {
		t.Fatal("HasFunction: expected false for an undefined function")
	}
	if err := engine.Load("(defn definedFn [] 1)"); err != nil {
		t.Fatal(err)
	}
	if !engine.HasFunction("definedFn") {
		t.Fatal("HasFunction: expected true for a defined function")
	}
	if err := engine.Load("(def notAFunction 7)"); err != nil {
		t.Fatal(err)
	}
	if engine.HasFunction("notAFunction") {
		t.Fatal("HasFunction: expected false for a non-function binding")
	}
}

func TestValueStringsRoundTrip(t *testing.T) {
	value := Strings("a", "b", "c")
	got, ok := value.Strings()
	if !ok || len(got) != 3 || got[0] != "a" || got[2] != "c" {
		t.Fatalf("Strings() = %v, %v; want [a b c]", got, ok)
	}
	if _, ok := Int(1).Strings(); ok {
		t.Fatal("Int value reported itself as a string list")
	}
	if _, ok := Str("single").Strings(); ok {
		t.Fatal("plain Str value reported itself as a string list")
	}
}
