package logic

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeLisp(t *testing.T, directory, name, content string) {
	t.Helper()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestLoadSourcesLayerOrderAndFileOrder(t *testing.T) {
	personal := t.TempDir()
	project := t.TempDir()
	writeLisp(t, personal, "b-personal.lisp", "(defn personalB [] 2)")
	writeLisp(t, personal, "a-personal.lisp", "(defn personalA [] 1)")
	writeLisp(t, personal, "ignored.txt", "(defn ignored [] 0)")
	writeLisp(t, project, "only-project.lisp", "(defn projectOnly [] 3)")

	sources, err := LoadSources(SourcesOptions{PersonalDir: personal, ProjectDir: project})
	if err != nil {
		t.Fatalf("LoadSources: %v", err)
	}
	type key struct {
		layer Layer
		name  string
	}
	order := make([]key, 0, len(sources))
	for _, source := range sources {
		order = append(order, key{source.Layer, source.Name})
	}
	wantSuffix := []key{
		{LayerBuiltin, "base.lisp"},
		{LayerPersonal, "a-personal.lisp"},
		{LayerPersonal, "b-personal.lisp"},
		{LayerProject, "only-project.lisp"},
	}
	if len(order) != len(wantSuffix) {
		t.Fatalf("LoadSources order = %v, want %v", order, wantSuffix)
	}
	for i := range wantSuffix {
		if order[i] != wantSuffix[i] {
			t.Fatalf("LoadSources order = %v, want %v", order, wantSuffix)
		}
	}
}

func TestLoadEngineHigherLayerOverridesDefinition(t *testing.T) {
	project := t.TempDir()
	writeLisp(t, project, "override.lisp", "(defn logicClamp [value low high] (quote overridden))")

	engine, err := LoadEngine(SourcesOptions{ProjectDir: project})
	if err != nil {
		t.Fatalf("LoadEngine: %v", err)
	}
	got, err := engine.Eval("(logicClamp 15 0 10)")
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	if got != "overridden" {
		t.Fatalf("logicClamp = %q, want project-layer override %q", got, "overridden")
	}
}

func TestLoadEngineWithoutOptionalLayers(t *testing.T) {
	engine, err := LoadEngine(SourcesOptions{})
	if err != nil {
		t.Fatalf("LoadEngine: %v", err)
	}
	got, err := engine.Eval("(logicClamp 15 0 10)")
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	if got != "10" {
		t.Fatalf("logicClamp 15 0 10 = %q, want %q", got, "10")
	}
}

func TestLoadEngineMissingLayerDirectories(t *testing.T) {
	if _, err := LoadEngine(SourcesOptions{PersonalDir: filepath.Join(t.TempDir(), "absent"), ProjectDir: filepath.Join(t.TempDir(), "absent")}); err != nil {
		t.Fatalf("LoadEngine with missing layer directories: %v", err)
	}
}

func TestLoadEngineErrorNamesLayerAndFile(t *testing.T) {
	personal := t.TempDir()
	writeLisp(t, personal, "broken.lisp", "(defn broken [x]")

	_, err := LoadEngine(SourcesOptions{PersonalDir: personal})
	if err == nil {
		t.Fatal("LoadEngine: expected an error for a broken source")
	}
	message := err.Error()
	if !strings.Contains(message, "personal") || !strings.Contains(message, "broken.lisp") {
		t.Fatalf("LoadEngine error = %q, want it to name the layer and file", message)
	}
}

func TestDefaultPersonalDir(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	if got, want := DefaultPersonalDir(), filepath.Join(xdg, "tasking", "logic"); got != want {
		t.Fatalf("DefaultPersonalDir = %q, want %q", got, want)
	}
}
