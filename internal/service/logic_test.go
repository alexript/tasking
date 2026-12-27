package service

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
)

func TestLogicSourcesGroupsLayersInOrder(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "z-personal.lisp", "(defn zed [] 1)\n")
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "a-personal.lisp", "(defn ay [] 2)")
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "rules.lisp", "(defn rules [] 3)\n\n")

	report := service.LogicSources()
	if len(report.Groups) != 3 {
		t.Fatalf("groups = %d, want 3", len(report.Groups))
	}
	if report.Groups[0].Layer != logic.LayerBuiltin || report.Groups[1].Layer != logic.LayerPersonal || report.Groups[2].Layer != logic.LayerProject {
		t.Fatalf("group layers = %v, want builtin/personal/project", []logic.Layer{report.Groups[0].Layer, report.Groups[1].Layer, report.Groups[2].Layer})
	}
	if len(report.Groups[0].Files) == 0 {
		t.Fatal("built-in group has no files")
	}
	for _, file := range report.Groups[0].Files {
		if file.Layer != logic.LayerBuiltin || file.Content == "" || file.LineCount == 0 {
			t.Fatalf("built-in file = %+v, want layer, content, and line count", file)
		}
	}
	personal := report.Groups[1].Files
	if len(personal) != 2 || personal[0].Name != "a-personal.lisp" || personal[1].Name != "z-personal.lisp" {
		t.Fatalf("personal files = %+v, want sorted a-personal/z-personal", personal)
	}
	if personal[0].LineCount != 1 || personal[1].LineCount != 1 {
		t.Fatalf("personal line counts = %d/%d, want 1/1", personal[0].LineCount, personal[1].LineCount)
	}
	projectFiles := report.Groups[2].Files
	if len(projectFiles) != 1 || projectFiles[0].Name != "rules.lisp" {
		t.Fatalf("project files = %+v, want rules.lisp", projectFiles)
	}
	if projectFiles[0].LineCount != 2 {
		t.Fatalf("project line count = %d, want 2", projectFiles[0].LineCount)
	}
	if len(report.Issues) != 0 {
		t.Fatalf("issues = %v, want none", report.Issues)
	}
}

func TestLogicSourcesMissingLayersGiveEmptyGroups(t *testing.T) {
	service, _ := newLogicTestService(t)
	report := service.LogicSources()
	if len(report.Groups) != 3 {
		t.Fatalf("groups = %d, want 3", len(report.Groups))
	}
	if len(report.Groups[1].Files) != 0 || len(report.Groups[2].Files) != 0 {
		t.Fatalf("missing layers: personal = %+v, project = %+v, want empty groups", report.Groups[1].Files, report.Groups[2].Files)
	}
	if len(report.Issues) != 0 {
		t.Fatalf("issues = %v, want none", report.Issues)
	}
}

func TestLogicSourcesUnreadableLayerDirectoryIsAnIssue(t *testing.T) {
	service, xdg := newLogicTestService(t)
	personalPath := filepath.Join(xdg, "tasking", "logic")
	if err := os.MkdirAll(filepath.Dir(personalPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(personalPath, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	report := service.LogicSources()
	if len(report.Issues) != 1 {
		t.Fatalf("issues = %v, want exactly one", report.Issues)
	}
	if report.Issues[0].Layer != logic.LayerPersonal {
		t.Fatalf("issue layer = %v, want personal", report.Issues[0].Layer)
	}
	if len(report.Groups[1].Files) != 0 {
		t.Fatalf("personal files = %+v, want empty group", report.Groups[1].Files)
	}
}

func newLogicTestService(t *testing.T) (*Service, string) {
	t.Helper()
	service := newTestService(t)
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	return service, xdg
}

func writeLogicLayerFile(t *testing.T, directory, name, content string) {
	t.Helper()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSaveLogicSourceCreatesOverwritesAndLocks(t *testing.T) {
	service, xdg := newLogicTestService(t)
	version, err := service.SaveLogicSource("mine.lisp", "(defn mine [] 1)\n", nil)
	if err != nil {
		t.Fatalf("SaveLogicSource: %v", err)
	}
	if !version.Exists {
		t.Fatal("version.Exists = false, want true")
	}
	data, err := os.ReadFile(filepath.Join(xdg, "tasking", "logic", "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "(defn mine [] 1)\n" {
		t.Fatalf("file content = %q", data)
	}
	next, err := service.SaveLogicSource("mine.lisp", "(defn mine [] 2)\n", &version)
	if err != nil {
		t.Fatalf("SaveLogicSource with expected version: %v", err)
	}
	if next == version {
		t.Fatal("version did not change after overwrite")
	}
	if _, err := service.SaveLogicSource("mine.lisp", "stale\n", &version); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale save error = %v, want version conflict", err)
	}
}

func TestSaveLogicSourceRejectsInvalidNames(t *testing.T) {
	service, _ := newLogicTestService(t)
	for _, name := range []string{"", "../escape.lisp", "nested/mine.lisp", "mine.txt", "mine"} {
		if _, err := service.SaveLogicSource(name, "x\n", nil); err == nil {
			t.Fatalf("SaveLogicSource(%q): expected an error", name)
		}
	}
}

func TestCopyLogicSourceToPersonal(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName), "rules.lisp", "(defn rules [] 3)\n")

	builtin := logic.BuiltinSources()[0]
	version, err := service.CopyLogicSourceToPersonal(logic.LayerBuiltin, builtin.Name)
	if err != nil {
		t.Fatalf("CopyLogicSourceToPersonal(builtin): %v", err)
	}
	if !version.Exists {
		t.Fatal("version.Exists = false, want true")
	}
	data, err := os.ReadFile(filepath.Join(xdg, "tasking", "logic", builtin.Name))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != builtin.Content {
		t.Fatalf("copied content = %q, want built-in %q", data, builtin.Content)
	}
	if _, err := service.CopyLogicSourceToPersonal(logic.LayerBuiltin, builtin.Name); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("second copy error = %v, want version conflict", err)
	}
	if _, err := service.CopyLogicSourceToPersonal(logic.LayerProject, "rules.lisp"); err != nil {
		t.Fatalf("CopyLogicSourceToPersonal(project): %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(xdg, "tasking", "logic", "rules.lisp")); err != nil || string(data) != "(defn rules [] 3)\n" {
		t.Fatalf("copied project content = %q, err = %v", data, err)
	}
	if _, err := service.CopyLogicSourceToPersonal(logic.LayerPersonal, "mine.lisp"); err == nil {
		t.Fatal("copy from personal layer: expected an error")
	}
	if _, err := service.CopyLogicSourceToPersonal(logic.LayerBuiltin, "absent.lisp"); err == nil {
		t.Fatal("copy of a missing built-in source: expected an error")
	}
}
