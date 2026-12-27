package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/storage"
)

func initLogicProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	return root
}

func writePersonalLogic(t *testing.T, name, content string) {
	t.Helper()
	configHome := os.Getenv("XDG_CONFIG_HOME")
	dir := filepath.Join(configHome, "tasking", "logic")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLogicListPrintsLayersFilesDefinitionsAndOrigins(t *testing.T) {
	isolateCLIConfig(t)
	root := initLogicProject(t)
	writePersonalLogic(t, "mine.lisp", "(defn mine [] 1)\n(defn readinessRule [id] \"ready\")\n")
	project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "rules.lisp"), []byte("(defn rules [] 3)\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var output, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "logic", "list"}, &output, &stderr); code != 0 {
		t.Fatalf("logic list code = %d, stderr = %s", code, &stderr)
	}
	text := output.String()
	for _, want := range []string{
		"layer: builtin\n",
		"layer: personal\n",
		"layer: project\n",
		"  file: mine.lisp\n",
		"  file: rules.lisp\n",
		"    defn mine (line 1)\n",
		"    defn rules (line 1)\n",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("logic list output misses %q:\n%s", want, text)
		}
	}
	// The personal readinessRule overrides the built-in one: the built-in
	// occurrence must point at the personal origin.
	if !strings.Contains(text, "[overridden by personal/mine.lisp:2]") {
		t.Fatalf("logic list output misses the built-in override origin:\n%s", text)
	}
	// Deterministic output: a second run is byte-identical.
	again := new(bytes.Buffer)
	stderr.Reset()
	if code := execute([]string{"--root", root, "logic", "list"}, again, &stderr); code != 0 {
		t.Fatalf("second logic list code = %d", code)
	}
	if again.String() != text {
		t.Fatalf("logic list output is not deterministic:\nfirst:\n%s\nsecond:\n%s", text, again.String())
	}
}

func TestLogicListAcceptsRootAfterSubcommand(t *testing.T) {
	isolateCLIConfig(t)
	root := initLogicProject(t)
	var output, stderr bytes.Buffer
	if code := execute([]string{"logic", "list", "--root", root}, &output, &stderr); code != 0 {
		t.Fatalf("logic list --root code = %d, stderr = %s", code, &stderr)
	}
	if !strings.Contains(output.String(), "layer: builtin\n") {
		t.Fatalf("logic list --root output:\n%s", output.String())
	}
}

func TestLogicListRejectsUnknownSubcommand(t *testing.T) {
	isolateCLIConfig(t)
	root := initLogicProject(t)
	var output, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "logic", "show"}, &output, &stderr); code != 1 {
		t.Fatalf("logic show code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), `"logic show"`) {
		t.Fatalf("stderr = %q, want the unknown command name", stderr.String())
	}
}

func TestLogicWithoutSubcommandPrintsUsage(t *testing.T) {
	isolateCLIConfig(t)
	root := initLogicProject(t)
	var output, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "logic"}, &output, &stderr); code != 0 {
		t.Fatalf("logic code = %d, stderr = %s", code, &stderr)
	}
	if !strings.Contains(output.String(), "logic") || !strings.Contains(output.String(), "doctor") {
		t.Fatalf("logic without a subcommand must print the usage:\n%s", output.String())
	}
}

func TestLogicListReportsLoadIssues(t *testing.T) {
	isolateCLIConfig(t)
	root := initLogicProject(t)
	// A layer path that is a regular file makes the directory unreadable;
	// the listing stays usable and reports the issue.
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if err := os.MkdirAll(filepath.Join(configHome, "tasking"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configHome, "tasking", "logic"), []byte("not a dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	var output, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "logic", "list"}, &output, &stderr); code != 0 {
		t.Fatalf("logic list code = %d, stderr = %s", code, &stderr)
	}
	if !strings.Contains(output.String(), "issue:") {
		t.Fatalf("logic list output misses the load issue:\n%s", output.String())
	}
}
