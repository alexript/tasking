package logic

import (
	"sort"
	"testing"
)

func TestBuiltinSourcesNonEmptyAndSorted(t *testing.T) {
	sources := BuiltinSources()
	if len(sources) == 0 {
		t.Fatal("BuiltinSources: expected at least one embedded source")
	}
	names := make([]string, len(sources))
	for i, source := range sources {
		if source.Name == "" {
			t.Fatalf("BuiltinSources[%d]: empty name", i)
		}
		if source.Content == "" {
			t.Fatalf("BuiltinSources[%d] %q: empty content", i, source.Name)
		}
		names[i] = source.Name
	}
	if !sort.StringsAreSorted(names) {
		t.Fatalf("BuiltinSources: names not sorted: %v", names)
	}
}

func TestBuiltinSourcesDeterministic(t *testing.T) {
	first, second := BuiltinSources(), BuiltinSources()
	if len(first) != len(second) {
		t.Fatalf("BuiltinSources: lengths differ between calls: %d and %d", len(first), len(second))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("BuiltinSources[%d]: differs between calls", i)
		}
	}
}

func TestBuiltinSourcesLoadInEngine(t *testing.T) {
	engine := New()
	for _, source := range BuiltinSources() {
		if err := engine.Load(source.Content); err != nil {
			t.Fatalf("Load built-in source %q: %v", source.Name, err)
		}
	}
	got, err := engine.Eval("(logicClamp 15 0 10)")
	if err != nil {
		t.Fatalf("Eval logicClamp: %v", err)
	}
	if got != "10" {
		t.Fatalf("logicClamp 15 0 10 = %q, want %q", got, "10")
	}
}
