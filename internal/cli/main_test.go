package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/storage"
)

func TestRunVersion(t *testing.T) {
	ambient := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", ambient)
	if err := os.MkdirAll(filepath.Join(ambient, "tasking"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ambient, "tasking", storage.ConfigFileName), []byte("schema_version: 1\nlocale: ru-RU\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	isolateCLIConfig(t)
	var output bytes.Buffer
	if err := run([]string{"--root", t.TempDir(), "version"}, &output); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "tasking dev (storage schema 1)\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestRootBuildVersionInjection(t *testing.T) {
	isolateCLIConfig(t)
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	name := "tasking"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(t.TempDir(), name)
	build := exec.Command("go", "build", "-ldflags", "-X github.com/alexript/tasking/internal/cli.version=test-version", "-o", binary, ".")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("root build: %v\n%s", err, output)
	}
	output, err := exec.Command(binary, "version").CombinedOutput()
	if err != nil || string(output) != "tasking test-version (storage schema 1)\n" {
		t.Fatalf("version output = %q, error = %v", output, err)
	}
}

func TestHelpPrintsUsageAndSucceeds(t *testing.T) {
	isolateCLIConfig(t)
	for _, argument := range []string{"--help", "-h"} {
		var output, stderr bytes.Buffer
		if code := execute([]string{argument}, &output, &stderr); code != 0 {
			t.Fatalf("%s code = %d, stderr = %s", argument, code, &stderr)
		}
		for _, wanted := range []string{"Usage:", "tui", "init", "mcp", "doctor", "version", "--root", "--theme", "--nerdfont", "--scrollbars", "--search-limit", "--work-selection-mode", "--default-priority-subtask"} {
			if !strings.Contains(output.String(), wanted) {
				t.Fatalf("%s usage does not contain %q:\n%s", argument, wanted, &output)
			}
		}
	}
}

func TestParseFlagsBuildsCLIConfigLayer(t *testing.T) {
	root := t.TempDir()
	isolateCLIConfig(t)
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, storage.ProjectDirName, storage.ConfigFileName), []byte("schema_version: 1\ntheme: project\nnerdfont: always\nscrollbars: true\nsearch:\n  limit: 10\ndefault_priority:\n  task: 20\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	parsedRoot, command, _, cli, err := parseFlags([]string{
		"--root", root,
		"--theme", "cli",
		"--nerdfont", "never",
		"--scrollbars=false",
		"--search-group", "state",
		"--search-sort", "priority",
		"--search-limit", "25",
		"--work-selection-mode", "bugs-first",
		"--default-priority-task", "5",
		"doctor",
	})
	if err != nil {
		t.Fatal(err)
	}
	if parsedRoot != root || command != "doctor" {
		t.Fatalf("root = %q, command = %q", parsedRoot, command)
	}
	effective, err := config.Load(config.LoadOptions{ProjectRoot: root, CLI: cli})
	if err != nil {
		t.Fatal(err)
	}
	if effective.String("theme") != "cli" || effective.Source("theme") != "cli" ||
		effective.String("nerdfont") != "never" || effective.Bool("scrollbars") ||
		effective.String("search.group") != "state" || effective.String("search.sort") != "priority" ||
		effective.String("work.selection_mode") != "bugs-first" || effective.Source("work.selection_mode") != "cli" ||
		mustMainInt(t, effective, "search.limit") != 25 || mustMainInt(t, effective, "default_priority.task") != 5 {
		t.Fatalf("effective config = %#v", effective.Values)
	}
}

func TestFlagsAfterCommand(t *testing.T) {
	root := t.TempDir()
	isolateCLIConfig(t)
	var output bytes.Buffer
	if err := run([]string{"init", "--root", root, "--theme", "light"}, &output); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, storage.ProjectDirName, storage.EntitiesDirName)); err != nil {
		t.Fatal(err)
	}
	effective, err := config.Load(config.LoadOptions{ProjectRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	if effective.String("theme") != "default" {
		t.Fatalf("transient theme was persisted: %q", effective.String("theme"))
	}
}

func TestParseFlagsOmitsUnsetConfigValues(t *testing.T) {
	isolateCLIConfig(t)
	_, _, _, cli, err := parseFlags([]string{"version"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cli) != 0 {
		t.Fatalf("CLI layer = %#v", cli)
	}
}

func TestProjectLockWaitFlag(t *testing.T) {
	isolateCLIConfig(t)
	_, _, _, cli, err := parseFlags([]string{"--project-lock-wait", "7", "version"})
	if err != nil {
		t.Fatal(err)
	}
	lock, _ := cli["lock"].(map[string]any)
	if lock["project_wait_seconds"] != 7 {
		t.Fatalf("CLI layer = %#v", cli)
	}
	effective, err := config.Load(config.LoadOptions{CLI: cli})
	if err != nil {
		t.Fatal(err)
	}
	wait, err := effective.ProjectLockWait()
	if err != nil {
		t.Fatal(err)
	}
	if wait != 7*time.Second || effective.Source("lock.project_wait_seconds") != "cli" {
		t.Fatalf("lock wait = %v, source = %q", wait, effective.Source("lock.project_wait_seconds"))
	}
}

func TestRunTUIRequiresInitializedProject(t *testing.T) {
	isolateCLIConfig(t)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"--root", root}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "tasking init") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunMCPRequiresInitializedProject(t *testing.T) {
	isolateCLIConfig(t)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"--root", root, "mcp"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "tasking init") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInitDoctorAndExitCodes(t *testing.T) {
	isolateCLIConfig(t)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	var output, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "init"}, &output, &stderr); code != 0 {
		t.Fatalf("init code = %d, stderr = %s", code, &stderr)
	}
	configPath := filepath.Join(root, storage.ProjectDirName, storage.ConfigFileName)
	if err := os.WriteFile(configPath, []byte("schema_version: 1\ntheme: project\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if code := execute([]string{"--root", root, "init"}, &output, &stderr); code != 0 {
		t.Fatalf("second init code = %d", code)
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "theme: project") {
		t.Fatal("second init overwrote configuration")
	}

	output.Reset()
	if code := execute([]string{"--root", root, "doctor"}, &output, &stderr); code != 0 {
		t.Fatalf("doctor code = %d, stderr = %s", code, &stderr)
	}
	var report doctorReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if !report.Valid || report.Root != root {
		t.Fatalf("report = %#v", report)
	}

	broken := filepath.Join(root, storage.ProjectDirName, storage.EntitiesDirName, "broken.md")
	if err := os.WriteFile(broken, []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	stderr.Reset()
	if code := execute([]string{"--root", root, "doctor"}, &output, &stderr); code != 1 {
		t.Fatalf("invalid doctor code = %d", code)
	}
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Valid || len(report.Issues) == 0 || report.Issues[0].Code != "parse" {
		t.Fatalf("report = %#v", report)
	}
}

func TestDoctorUninitializedIsStructured(t *testing.T) {
	isolateCLIConfig(t)
	root := t.TempDir()
	var output, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "doctor"}, &output, &stderr); code != 1 {
		t.Fatalf("code = %d", code)
	}
	var report doctorReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Valid || len(report.Issues) != 1 || report.Issues[0].Code != "not_initialized" {
		t.Fatalf("report = %#v", report)
	}
}

func chdirStableEmptyDir(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(os.TempDir(), "tasking-cli-test-cwd", name)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	t.Chdir(dir)
	return dir
}

func TestRunRejectsUnknownCommandBeforeRootDiscovery(t *testing.T) {
	isolateCLIConfig(t)
	chdirStableEmptyDir(t, "unknown-command")
	err := run([]string{"unknown"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "unknown command") || strings.Contains(err.Error(), "project root") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunRejectsPositionalArguments(t *testing.T) {
	isolateCLIConfig(t)
	err := run([]string{"init", "unexpected"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "does not accept positional arguments") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func mustMainInt(t *testing.T, cfg *config.Config, key string) int {
	t.Helper()
	value, err := cfg.Int(key)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestInitCreatesMissingRootDirectory(t *testing.T) {
	isolateCLIConfig(t)
	missing := filepath.Join(t.TempDir(), "new", "project")
	var output, stderr bytes.Buffer
	if code := execute([]string{"init", "--root", missing}, &output, &stderr); code != 0 {
		t.Fatalf("init code = %d, stderr = %s", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(missing, storage.ProjectDirName, storage.ConfigFileName)); err != nil {
		t.Fatalf("initialized storage: %v", err)
	}
	if !strings.Contains(output.String(), "Initialized") {
		t.Fatalf("output = %q", output.String())
	}
}

func TestInitWithoutRootFallsBackToWorkingDirectory(t *testing.T) {
	isolateCLIConfig(t)
	fresh := chdirStableEmptyDir(t, "init-cwd")
	var output, stderr bytes.Buffer
	if code := execute([]string{"init"}, &output, &stderr); code != 0 {
		t.Fatalf("init code = %d, stderr = %s", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(fresh, storage.ProjectDirName, storage.ConfigFileName)); err != nil {
		t.Fatalf("initialized storage: %v", err)
	}
}

func TestInitRootPointingAtFileFailsWithoutLoop(t *testing.T) {
	isolateCLIConfig(t)
	file := filepath.Join(t.TempDir(), "plain.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var output, stderr bytes.Buffer
	if code := execute([]string{"init", "--root", file}, &output, &stderr); code == 0 {
		t.Fatal("init into a file path succeeded")
	}
	if strings.Contains(stderr.String(), "tasking init") {
		t.Fatalf("error advises to run init again: %s", stderr.String())
	}
}
