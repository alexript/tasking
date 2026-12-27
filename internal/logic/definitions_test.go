package logic

import (
	"testing"
)

func TestScanDefinitionsFindsBuiltinHooks(t *testing.T) {
	found := map[string]Definition{}
	for _, source := range BuiltinSources() {
		for _, definition := range ScanDefinitions(source.Content) {
			if definition.Kind != "defn" {
				t.Fatalf("built-in %s: definition kind = %q, want defn", source.Name, definition.Kind)
			}
			if definition.Line < 1 {
				t.Fatalf("built-in %s: definition %s line = %d, want >= 1", source.Name, definition.Name, definition.Line)
			}
			found[definition.Name] = definition
		}
	}
	for _, hook := range HookNames {
		if _, ok := found[hook]; !ok {
			t.Fatalf("built-in sources do not define hook %q", hook)
		}
	}
	if _, ok := found["logicAppend"]; !ok {
		t.Fatal("built-in sources do not define logicAppend")
	}
}

func TestScanDefinitionsSkipsCommentsAndStrings(t *testing.T) {
	source := `// (defn lineComment [a] a)
; (defn semiComment [a] a)
(defn real [a] a) ; trailing (defn trailing [a] a)
(def str "; (defn inString [a] a)")
(def str2 "// not a comment")
`
	definitions := ScanDefinitions(source)
	if len(definitions) != 3 {
		t.Fatalf("definitions = %+v, want real/str/str2 only", definitions)
	}
	if definitions[0].Name != "real" || definitions[0].Line != 3 {
		t.Fatalf("first definition = %+v, want real at line 3", definitions[0])
	}
	if definitions[1].Name != "str" || definitions[2].Name != "str2" {
		t.Fatalf("definitions = %+v, want str and str2", definitions)
	}
}

func TestScanDefinitionsHandlesMultilineFormsAndNestedDefs(t *testing.T) {
	source := `(defn outer [x]
  (defn inner [y] y)
  x)

(defmac unless [c body]
  (list (quote cond) c nil body))
`
	definitions := ScanDefinitions(source)
	if len(definitions) != 2 {
		t.Fatalf("definitions = %+v, want outer and unless (nested inner invisible)", definitions)
	}
	if definitions[0].Name != "outer" || definitions[0].Line != 1 {
		t.Fatalf("first definition = %+v, want outer at line 1", definitions[0])
	}
	if definitions[1].Kind != "defmac" || definitions[1].Name != "unless" || definitions[1].Line != 5 {
		t.Fatalf("second definition = %+v, want defmac unless at line 5", definitions[1])
	}
}

func TestScanDefinitionsHandlesEscapedAndMultilineStrings(t *testing.T) {
	source := "(def quoted \"line one\n(defn hidden [a] a)\")\n" +
		"(def escaped \"say \\\"(defn alsoHidden [a] a)\\\"\")\n" +
		"(defn visible [a] a)\n"
	definitions := ScanDefinitions(source)
	if len(definitions) != 3 {
		t.Fatalf("definitions = %+v, want quoted, escaped, and visible", definitions)
	}
	names := map[string]bool{}
	for _, definition := range definitions {
		names[definition.Name] = true
	}
	if names["hidden"] || names["alsoHidden"] {
		t.Fatalf("definitions = %+v, string content must stay invisible", definitions)
	}
	if definitions[2].Name != "visible" || definitions[2].Line != 4 {
		t.Fatalf("last definition = %+v, want visible at line 4", definitions[2])
	}
}

func TestDefinitionContentStopsAtMatchingParenthesis(t *testing.T) {
	content := "(defn shared [x] // closing ) in a comment\n  (println \"closing ) in a string\")\n  (+ x 1))\n(defn next [] 2)\n"
	definitions := ScanDefinitions(content)
	if len(definitions) != 2 {
		t.Fatalf("definitions = %+v, want shared and next", definitions)
	}
	got := DefinitionContent(content, definitions[0])
	want := "(defn shared [x] // closing ) in a comment\n  (println \"closing ) in a string\")\n  (+ x 1))\n"
	if got != want {
		t.Fatalf("DefinitionContent = %q, want %q", got, want)
	}
	if got := DefinitionContent(content, Definition{Name: "broken", Kind: "defn", Line: 99}); got != "" {
		t.Fatalf("invalid definition span = %q, want empty", got)
	}
}

func TestScanDefinitionsEmptySource(t *testing.T) {
	if definitions := ScanDefinitions(""); len(definitions) != 0 {
		t.Fatalf("definitions = %v, want none", definitions)
	}
}

func TestActiveHooksReflectsLoadedSources(t *testing.T) {
	sources := []LayeredSource{
		{Layer: LayerBuiltin, Name: "base.lisp", Content: "(defn readinessRule [id] \"ready\")\n"},
		{Layer: LayerProject, Name: "rules.lisp", Content: "(defn myRule [id] 1)\n(defn renameRule [t] \"ok\")\n"},
		{Layer: LayerProject, Name: "broken.lisp", Content: "(defn broken ["},
	}
	active := ActiveHooks(sources)
	want := []string{"readinessRule", "renameRule"}
	if len(active) != len(want) {
		t.Fatalf("active hooks = %v, want %v", active, want)
	}
	for index := range want {
		if active[index] != want[index] {
			t.Fatalf("active hooks = %v, want %v", active, want)
		}
	}
}

func TestSortedDefinitionsOrdersByNameThenLine(t *testing.T) {
	definitions := SortedDefinitions([]Definition{
		{Kind: "defn", Name: "zed", Line: 2},
		{Kind: "defn", Name: "ay", Line: 5},
		{Kind: "defn", Name: "ay", Line: 1},
	})
	if definitions[0].Name != "ay" || definitions[0].Line != 1 || definitions[1].Line != 5 || definitions[2].Name != "zed" {
		t.Fatalf("sorted definitions = %+v, want ay:1, ay:5, zed:2", definitions)
	}
}
