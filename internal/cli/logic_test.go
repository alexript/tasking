package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/logic"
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
	if code := execute([]string{"--root", root, "logic", "bogus"}, &output, &stderr); code != 1 {
		t.Fatalf("logic bogus code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), `"logic bogus"`) {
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

func TestLogicShowPrintsFilesAndWinningDefinitions(t *testing.T) {
	isolateCLIConfig(t)
	root := initLogicProject(t)
	writePersonalLogic(t, "mine.lisp", "(defn mine [] 1)\n(defn readinessRule [id] \"personal\")\n")
	project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "mine.lisp"), []byte("(defn mine [] 2)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "rules.lisp"), []byte("(defn rules [] 3)\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var files, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "logic", "show", "mine.lisp"}, &files, &stderr); code != 0 {
		t.Fatalf("logic show file code = %d, stderr = %s", code, &stderr)
	}
	text := files.String()
	personal := strings.Index(text, "layer: personal\nfile: mine.lisp")
	projectOrigin := strings.Index(text, "layer: project\nfile: mine.lisp")
	if personal < 0 || projectOrigin <= personal || !strings.Contains(text, "(defn mine [] 1)") || !strings.Contains(text, "(defn mine [] 2)") {
		t.Fatalf("logic show same-named files output:\n%s", text)
	}

	var definition bytes.Buffer
	stderr.Reset()
	if code := execute([]string{"logic", "show", "--root", root, "readinessRule"}, &definition, &stderr); code != 0 {
		t.Fatalf("logic show definition code = %d, stderr = %s", code, &stderr)
	}
	text = definition.String()
	for _, wanted := range []string{
		"layer: personal\nfile: mine.lisp\ndefinition: defn readinessRule (line 2)\n",
		`(defn readinessRule [id] "personal")`,
	} {
		if !strings.Contains(text, wanted) {
			t.Fatalf("logic show definition misses %q:\n%s", wanted, text)
		}
	}
	if strings.Contains(text, "layer: builtin") {
		t.Fatalf("logic show returned a shadowed definition:\n%s", text)
	}

	var projectDefinition bytes.Buffer
	stderr.Reset()
	if code := execute([]string{"--root", root, "logic", "show", "rules"}, &projectDefinition, &stderr); code != 0 {
		t.Fatalf("logic show project definition code = %d, stderr = %s", code, &stderr)
	}
	if !strings.Contains(projectDefinition.String(), "layer: project\nfile: rules.lisp\ndefinition: defn rules (line 1)\n") {
		t.Fatalf("logic show project definition output:\n%s", projectDefinition.String())
	}
}

func TestLogicReloadCommand(t *testing.T) {
	isolateCLIConfig(t)
	root := initLogicProject(t)
	var output, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "logic", "reload"}, &output, &stderr); code != 0 {
		t.Fatalf("logic reload code = %d, stderr = %s", code, &stderr)
	}
	if !strings.Contains(output.String(), "logic reloaded:") || !strings.Contains(output.String(), "0 errors") {
		t.Fatalf("logic reload output = %q", output.String())
	}
}

func TestRunLogicReloadAppliesExternalChanges(t *testing.T) {
	isolateCLIConfig(t)
	root := initLogicProject(t)
	project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(project, "rules.lisp")
	if err := os.WriteFile(path, []byte("(defn readinessRule [id] \"before\")\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entityService, err := openService(root, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	value, err := entityService.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "before" {
		t.Fatalf("initial hook = %s, %v; want before", value.StringForm(), err)
	}
	if err := os.WriteFile(path, []byte("(defn readinessRule [id] \"after\")\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	value, err = entityService.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "before" {
		t.Fatalf("hook before CLI reload = %s, %v; want before", value.StringForm(), err)
	}

	var output bytes.Buffer
	if err := runLogicReload(entityService, &output); err != nil {
		t.Fatalf("runLogicReload: %v", err)
	}
	value, err = entityService.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "after" {
		t.Fatalf("hook after CLI reload = %s, %v; want after", value.StringForm(), err)
	}
	if !strings.Contains(output.String(), "0 errors") {
		t.Fatalf("reload output = %q, want clean report", output.String())
	}
}

func TestLogicReloadCommandReportsDiagnostics(t *testing.T) {
	isolateCLIConfig(t)
	root := initLogicProject(t)
	project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "broken.lisp"), []byte("(defn broken [x]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var output, stderr bytes.Buffer
	if code := execute([]string{"logic", "reload", "--root", root}, &output, &stderr); code != 1 {
		t.Fatalf("broken logic reload code = %d, want 1; stderr = %s", code, &stderr)
	}
	for _, wanted := range []string{"1 errors", "project broken.lisp", "parser needs more input"} {
		if !strings.Contains(output.String(), wanted) {
			t.Fatalf("reload output %q does not contain %q", output.String(), wanted)
		}
	}
	if !strings.Contains(stderr.String(), "reload reported 1 errors") {
		t.Fatalf("reload stderr = %q", stderr.String())
	}
}

func TestLogicValidateCommand(t *testing.T) {
	t.Run("valid layers", func(t *testing.T) {
		isolateCLIConfig(t)
		root := initLogicProject(t)
		var output, stderr bytes.Buffer
		if code := execute([]string{"--root", root, "logic", "validate"}, &output, &stderr); code != 0 {
			t.Fatalf("logic validate code = %d, stderr = %s", code, &stderr)
		}
		if !strings.Contains(output.String(), "logic valid") {
			t.Fatalf("logic validate output = %q", output.String())
		}
	})

	for _, test := range []struct {
		name    string
		content string
		want    string
	}{
		{name: "hook contract", content: "(defn readinessRule [id] \"surprising\")\n", want: "unexpected result"},
		{name: "parse error", content: "(defn broken [x]\n", want: "parser"},
	} {
		t.Run(test.name, func(t *testing.T) {
			isolateCLIConfig(t)
			root := initLogicProject(t)
			project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
			if err := os.MkdirAll(project, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(project, "rules.lisp"), []byte(test.content), 0o644); err != nil {
				t.Fatal(err)
			}
			var output, stderr bytes.Buffer
			if code := execute([]string{"logic", "validate", "--root", root}, &output, &stderr); code != 1 {
				t.Fatalf("logic validate code = %d, want 1; stderr = %s", code, &stderr)
			}
			for _, wanted := range []string{"project", "rules.lisp", "__main:", test.want} {
				if !strings.Contains(stderr.String(), wanted) {
					t.Fatalf("stderr %q does not contain %q", stderr.String(), wanted)
				}
			}
		})
	}
}

func TestLogicShowValidatesArgumentsAndTarget(t *testing.T) {
	isolateCLIConfig(t)
	root := initLogicProject(t)
	for name, arguments := range map[string][]string{
		"missing": {"logic", "show"},
		"extra":   {"logic", "show", "one", "two"},
	} {
		var output, stderr bytes.Buffer
		if code := execute(append([]string{"--root", root}, arguments...), &output, &stderr); code != 1 {
			t.Fatalf("%s argument code = %d, stderr = %s", name, code, &stderr)
		}
		if !strings.Contains(stderr.String(), "usage: tasking logic show") {
			t.Fatalf("%s argument stderr = %q", name, stderr.String())
		}
	}
	var output, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "logic", "show", "missing"}, &output, &stderr); code != 1 {
		t.Fatalf("missing target code = %d, stderr = %s", code, &stderr)
	}
	if !strings.Contains(stderr.String(), "no source file or active definition") {
		t.Fatalf("missing target stderr = %q", stderr.String())
	}
}
