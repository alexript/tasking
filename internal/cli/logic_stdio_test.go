package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/storage"
)

func TestLogicCLIRealProjectWorkflow(t *testing.T) {
	isolateCLIConfig(t)
	moduleRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	binary := buildReleaseBinary(t, moduleRoot, "tasking-logic-cli", ".")
	root := t.TempDir()
	run := func(wantStatus int, arguments ...string) string {
		t.Helper()
		command := exec.Command(binary, append([]string{"--root", root}, arguments...)...)
		output, err := command.CombinedOutput()
		if status := command.ProcessState.ExitCode(); status != wantStatus {
			t.Fatalf("%v status = %d, want %d; error = %v\n%s", arguments, status, wantStatus, err, output)
		}
		return string(output)
	}

	if output := run(0, "init"); !strings.Contains(output, "Initialized") {
		t.Fatalf("init output = %q", output)
	}
	project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(project, "rules.lisp")
	if err := os.WriteFile(path, []byte("(defn readinessRule [id] \"ready\") // before\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{"layer: project", "file: rules.lisp", "defn readinessRule"} {
		if output := run(0, "logic", "list"); !strings.Contains(output, wanted) {
			t.Fatalf("logic list misses %q:\n%s", wanted, output)
		}
	}
	if output := run(0, "logic", "show", "readinessRule"); !strings.Contains(output, "before") {
		t.Fatalf("logic show before = %q", output)
	}
	if output := run(0, "logic", "validate"); !strings.Contains(output, "logic valid") {
		t.Fatalf("logic validate = %q", output)
	}

	if err := os.WriteFile(path, []byte("(defn readinessRule [id] \"ready\") // after\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if output := run(0, "logic", "reload"); !strings.Contains(output, "0 errors") {
		t.Fatalf("logic reload = %q", output)
	}
	if output := run(0, "logic", "show", "readinessRule"); !strings.Contains(output, "after") {
		t.Fatalf("logic show after reload = %q", output)
	}
	var report doctorReport
	if output := run(0, "doctor"); json.Unmarshal([]byte(output), &report) != nil || !report.Valid {
		t.Fatalf("doctor output = %q, report = %+v", output, report)
	}
	if output := run(0, "version"); !strings.Contains(output, "tasking dev") {
		t.Fatalf("version output = %q", output)
	}

	if err := os.WriteFile(path, []byte("(defn broken [x]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	output := run(1, "logic", "reload")
	for _, wanted := range []string{"1 errors", "rules.lisp", "parser needs more input", "reload reported 1 errors"} {
		if !strings.Contains(output, wanted) {
			t.Fatalf("broken reload misses %q:\n%s", wanted, output)
		}
	}
}
