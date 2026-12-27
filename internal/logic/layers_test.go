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
		{LayerBuiltin, "completion.lisp"},
		{LayerBuiltin, "dependencies.lisp"},
		{LayerBuiltin, "hierarchy.lisp"},
		{LayerBuiltin, "readiness.lisp"},
		{LayerBuiltin, "relations.lisp"},
		{LayerBuiltin, "validation.lisp"},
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

func TestLoadEngineResolvesDefinitionConflictsDeterministically(t *testing.T) {
	t.Run("project beats personal and built-in", func(t *testing.T) {
		personal := t.TempDir()
		project := t.TempDir()
		writeLisp(t, personal, "override.lisp", `(defn logicClamp [value low high] (quote personal))`)
		writeLisp(t, project, "override.lisp", `(defn logicClamp [value low high] (quote project))`)

		engine, err := LoadEngine(SourcesOptions{PersonalDir: personal, ProjectDir: project})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := engine.Eval("(logicClamp 15 0 10)"); err != nil || got != "project" {
			t.Fatalf("logicClamp = %q, %v; want project", got, err)
		}
	})

	t.Run("personal wins when project is empty", func(t *testing.T) {
		personal := t.TempDir()
		writeLisp(t, personal, "override.lisp", `(defn logicClamp [value low high] (quote personal))`)

		engine, err := LoadEngine(SourcesOptions{PersonalDir: personal, ProjectDir: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := engine.Eval("(logicClamp 15 0 10)"); err != nil || got != "personal" {
			t.Fatalf("logicClamp = %q, %v; want personal", got, err)
		}
	})

	t.Run("built-in wins when upper layers are empty", func(t *testing.T) {
		engine, err := LoadEngine(SourcesOptions{PersonalDir: t.TempDir(), ProjectDir: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := engine.Eval("(logicClamp 15 0 10)"); err != nil || got != "10" {
			t.Fatalf("logicClamp = %q, %v; want built-in 10", got, err)
		}
	})

	t.Run("later files and definitions win within a layer", func(t *testing.T) {
		personal := t.TempDir()
		writeLisp(t, personal, "a.lisp", `(defn shared [] "from-a")`)
		writeLisp(t, personal, "b.lisp", "(defn shared [] \"first-in-b\")\n(defn shared [] \"last-in-b\")")

		engine, err := LoadEngine(SourcesOptions{PersonalDir: personal, ProjectDir: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := engine.Eval("(shared)"); err != nil || got != `"last-in-b"` {
			t.Fatalf("shared = %q, %v; want quoted last-in-b", got, err)
		}
	})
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

func TestLoadWithDiagnosticsSkipsBrokenSource(t *testing.T) {
	project := t.TempDir()
	writeLisp(t, project, "broken.lisp", "(defn broken [x]")

	engine, issues := LoadWithDiagnostics(SourcesOptions{ProjectDir: project})
	if len(issues) != 1 {
		t.Fatalf("LoadWithDiagnostics issues = %v, want exactly one", issues)
	}
	issue := issues[0]
	if issue.Layer != LayerProject || issue.File != "broken.lisp" {
		t.Fatalf("issue location = %s %q, want project broken.lisp", issue.Layer, issue.File)
	}
	if issue.Message == "" {
		t.Fatal("issue carries no message")
	}
	if _, err := engine.Eval("(logicClamp 15 0 10)"); err != nil {
		t.Fatalf("built-in definitions must keep working after a broken project source: %v", err)
	}
}

func TestLoadWithDiagnosticsFallsBackToLowerLayerDefinition(t *testing.T) {
	project := t.TempDir()
	writeLisp(t, project, "override.lisp", "(defn logicClamp [value low high] (quote overridden)\n")

	engine, issues := LoadWithDiagnostics(SourcesOptions{ProjectDir: project})
	if len(issues) != 1 {
		t.Fatalf("LoadWithDiagnostics issues = %v, want exactly one", issues)
	}
	got, err := engine.Eval("(logicClamp 15 0 10)")
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	if got != "10" {
		t.Fatalf("logicClamp = %q, want built-in fallback %q", got, "10")
	}
}

func TestLoadWithDiagnosticsCollectsAllBrokenSourcesInOrder(t *testing.T) {
	personal := t.TempDir()
	project := t.TempDir()
	writeLisp(t, personal, "a-broken.lisp", "(defn a [x]")
	writeLisp(t, project, "b-broken.lisp", "(defn b [x]")
	writeLisp(t, project, "c-broken.lisp", "(defn c [x]")

	_, issues := LoadWithDiagnostics(SourcesOptions{PersonalDir: personal, ProjectDir: project})
	if len(issues) != 3 {
		t.Fatalf("LoadWithDiagnostics issues = %v, want three", issues)
	}
	want := []struct {
		layer Layer
		file  string
	}{
		{LayerPersonal, "a-broken.lisp"},
		{LayerProject, "b-broken.lisp"},
		{LayerProject, "c-broken.lisp"},
	}
	for i, w := range want {
		if issues[i].Layer != w.layer || issues[i].File != w.file {
			t.Fatalf("issues[%d] = %s %q, want %s %q", i, issues[i].Layer, issues[i].File, w.layer, w.file)
		}
	}
}

func TestLoadWithDiagnosticsUnreadableDirectory(t *testing.T) {
	notDir := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(notDir, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	engine, issues := LoadWithDiagnostics(SourcesOptions{PersonalDir: notDir})
	if len(issues) != 1 {
		t.Fatalf("LoadWithDiagnostics issues = %v, want exactly one", issues)
	}
	if issues[0].Layer != LayerPersonal {
		t.Fatalf("issue layer = %s, want personal", issues[0].Layer)
	}
	if _, err := engine.Eval("(logicClamp 15 0 10)"); err != nil {
		t.Fatalf("built-in definitions must keep working after an unreadable directory: %v", err)
	}
}

func TestLoadWithDiagnosticsCleanLayers(t *testing.T) {
	project := t.TempDir()
	writeLisp(t, project, "extra.lisp", "(defn extra [] 1)")
	engine, issues := LoadWithDiagnostics(SourcesOptions{ProjectDir: project})
	if len(issues) != 0 {
		t.Fatalf("LoadWithDiagnostics issues = %v, want none", issues)
	}
	if got, err := engine.Eval("(extra)"); err != nil || got != "1" {
		t.Fatalf("Eval extra = %q, %v; want %q", got, err, "1")
	}
}

func TestLoadIssueString(t *testing.T) {
	issue := LoadIssue{Layer: LayerProject, File: "broken.lisp", Position: "__main:2", Message: "boom"}
	got := issue.String()
	if !strings.Contains(got, "project") || !strings.Contains(got, "broken.lisp") || !strings.Contains(got, "__main:2") || !strings.Contains(got, "boom") {
		t.Fatalf("LoadIssue.String() = %q, want it to include layer, file, position, and message", got)
	}
}

func TestReloaderPicksUpLayerChanges(t *testing.T) {
	project := t.TempDir()
	writeLisp(t, project, "extra.lisp", "(defn extra [] 1)")
	reloader := NewReloader(SourcesOptions{ProjectDir: project})

	if got, err := reloader.Engine().Eval("(extra)"); err != nil || got != "1" {
		t.Fatalf("Eval extra = %q, %v; want %q", got, err, "1")
	}
	if issues := reloader.Issues(); len(issues) != 0 {
		t.Fatalf("Issues = %v, want none", issues)
	}

	// External change: the new definition is invisible until Reload.
	writeLisp(t, project, "extra.lisp", "(defn extra [] 2)")
	if got, err := reloader.Engine().Eval("(extra)"); err != nil || got != "1" {
		t.Fatalf("Eval extra before reload = %q, %v; want %q", got, err, "1")
	}
	reloader.Reload()
	if got, err := reloader.Engine().Eval("(extra)"); err != nil || got != "2" {
		t.Fatalf("Eval extra after reload = %q, %v; want %q", got, err, "2")
	}
}

func TestReloaderRefreshesIssues(t *testing.T) {
	project := t.TempDir()
	writeLisp(t, project, "extra.lisp", "(defn extra [] 1)")
	reloader := NewReloader(SourcesOptions{ProjectDir: project})
	if len(reloader.Issues()) != 0 {
		t.Fatalf("Issues = %v, want none", reloader.Issues())
	}
	previous := reloader.Engine()

	writeLisp(t, project, "extra.lisp", "(defn extra []")
	if reloader.Reload() {
		t.Fatal("broken reload replaced the active engine")
	}
	if issues := reloader.Issues(); len(issues) != 1 || issues[0].File != "extra.lisp" {
		t.Fatalf("Issues after breaking a file = %v, want one issue for extra.lisp", issues)
	}
	if reloader.Engine() != previous {
		t.Fatal("broken reload changed the engine pointer")
	}
	if got, err := reloader.Engine().Eval("(extra)"); err != nil || got != "1" {
		t.Fatalf("previous extra = %q, %v; want the last consistent definition", got, err)
	}

	writeLisp(t, project, "extra.lisp", "(defn extra [] 2)")
	if !reloader.Reload() {
		t.Fatal("fixed reload did not replace the active engine")
	}
	if len(reloader.Issues()) != 0 {
		t.Fatalf("Issues after fixing a file = %v, want none", reloader.Issues())
	}
	if got, err := reloader.Engine().Eval("(extra)"); err != nil || got != "2" {
		t.Fatalf("fixed extra = %q, %v; want 2", got, err)
	}
}
