package service

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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
	version, err := service.SaveLogicSource(logic.LayerPersonal, "mine.lisp", "(defn mine [] 1)\n", nil)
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
	next, err := service.SaveLogicSource(logic.LayerPersonal, "mine.lisp", "(defn mine [] 2)\n", &version)
	if err != nil {
		t.Fatalf("SaveLogicSource with expected version: %v", err)
	}
	if next == version {
		t.Fatal("version did not change after overwrite")
	}
	if _, err := service.SaveLogicSource(logic.LayerPersonal, "mine.lisp", "stale\n", &version); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale save error = %v, want version conflict", err)
	}
}

func TestSaveLogicSourceRejectsInvalidContentWithoutWriting(t *testing.T) {
	service, xdg := newLogicTestService(t)
	path := filepath.Join(xdg, "tasking", "logic", "mine.lisp")
	original := "(defn mine [] 1)\n"
	version, err := service.SaveLogicSource(logic.LayerPersonal, "mine.lisp", original, nil)
	if err != nil {
		t.Fatal(err)
	}

	_, err = service.SaveLogicSource(logic.LayerPersonal, "mine.lisp", "(defn broken [x]\n", &version)
	var validationErr *LogicValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("invalid save error = %v, want LogicValidationError", err)
	}
	if validationErr.Issue.Layer != logic.LayerPersonal || validationErr.Issue.File != "mine.lisp" || validationErr.Issue.Message == "" {
		t.Fatalf("validation issue = %+v", validationErr.Issue)
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != original {
		t.Fatalf("invalid save changed the file to %q", data)
	}
	current, err := storage.FileVersion(path)
	if err != nil || current != version {
		t.Fatalf("version after rejected save = %+v, %v; want unchanged %+v", current, err, version)
	}
}

func TestSaveLogicSourceRejectsInvalidNames(t *testing.T) {
	service, _ := newLogicTestService(t)
	for _, name := range []string{"", "../escape.lisp", "nested/mine.lisp", "mine.txt", "mine"} {
		if _, err := service.SaveLogicSource(logic.LayerPersonal, name, "x\n", nil); err == nil {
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

func TestCopyLogicSourceBetweenLayers(t *testing.T) {
	service, xdg := newLogicTestService(t)
	personalDir := filepath.Join(xdg, "tasking", "logic")
	projectDir := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")
	builtin := logic.BuiltinSources()[0]

	tests := []struct {
		name    string
		source  logic.Layer
		target  logic.Layer
		file    string
		content string
		path    string
	}{
		{name: "builtin to personal", source: logic.LayerBuiltin, target: logic.LayerPersonal, file: builtin.Name, content: builtin.Content, path: filepath.Join(personalDir, builtin.Name)},
		{name: "builtin to project", source: logic.LayerBuiltin, target: logic.LayerProject, file: builtin.Name, content: builtin.Content, path: filepath.Join(projectDir, builtin.Name)},
		{name: "personal to project", source: logic.LayerPersonal, target: logic.LayerProject, file: "mine.lisp", content: "(defn mine [] 1)\n", path: filepath.Join(projectDir, "mine.lisp")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			version, err := service.CopyLogicSource(test.source, test.target, test.file)
			if err != nil {
				t.Fatalf("CopyLogicSource: %v", err)
			}
			if !version.Exists {
				t.Fatal("copied version does not exist")
			}
			data, err := os.ReadFile(test.path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != test.content {
				t.Fatalf("copied content = %q, want %q", data, test.content)
			}
			if _, err := service.CopyLogicSource(test.source, test.target, test.file); !errors.Is(err, storage.ErrVersionConflict) {
				t.Fatalf("second copy error = %v, want version conflict", err)
			}
		})
	}
}

func TestCopyLogicSourceRejectsInvalidDirections(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "mine.lisp", "(defn mine [] 1)\n")
	writeLogicLayerFile(t, filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName), "rules.lisp", "(defn rules [] 2)\n")

	for _, pair := range [][2]logic.Layer{
		{logic.LayerBuiltin, logic.LayerBuiltin},
		{logic.LayerPersonal, logic.LayerPersonal},
		{logic.LayerProject, logic.LayerProject},
		{logic.LayerPersonal, logic.LayerBuiltin},
		{logic.LayerProject, logic.LayerBuiltin},
		{logic.LayerProject, logic.LayerPersonal},
	} {
		if _, err := service.CopyLogicSource(pair[0], pair[1], "mine.lisp"); err == nil {
			t.Fatalf("copy from %s to %s: expected an error", pair[0], pair[1])
		}
	}
	if _, err := service.CopyLogicSource(logic.LayerPersonal, logic.LayerProject, "absent.lisp"); err == nil {
		t.Fatal("copy of a missing personal source: expected an error")
	}
	if _, err := service.CopyLogicSource(logic.LayerPersonal, logic.LayerProject, "../escape.lisp"); err == nil {
		t.Fatal("copy with an invalid name: expected an error")
	}
}

func TestRenameLogicSource(t *testing.T) {
	service, xdg := newLogicTestService(t)
	for _, layer := range []logic.Layer{logic.LayerPersonal, logic.LayerProject} {
		t.Run(layer.String(), func(t *testing.T) {
			directory := filepath.Join(xdg, "tasking", "logic")
			if layer == logic.LayerProject {
				directory = filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
			}
			oldName := layer.String() + "-old.lisp"
			newName := layer.String() + "-new.lisp"
			content := "(defn " + layer.String() + "Rule [] 1)\n"
			writeLogicLayerFile(t, directory, oldName, content)

			version, err := service.RenameLogicSource(layer, oldName, newName)
			if err != nil {
				t.Fatalf("RenameLogicSource: %v", err)
			}
			if !version.Exists {
				t.Fatal("renamed version does not exist")
			}
			if _, err := os.Stat(filepath.Join(directory, oldName)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("old source still exists: %v", err)
			}
			if data, err := os.ReadFile(filepath.Join(directory, newName)); err != nil || string(data) != content {
				t.Fatalf("renamed content = %q, err = %v", data, err)
			}
			if _, err := service.ReadLogicSource(layer, oldName); err == nil {
				t.Fatal("old name remains readable through the service")
			}
			if file, err := service.ReadLogicSource(layer, newName); err != nil || file.Content != content {
				t.Fatalf("new source = %+v, err = %v", file, err)
			}
		})
	}
}

func TestRenameLogicSourceRejectsInvalidOperations(t *testing.T) {
	service, xdg := newLogicTestService(t)
	directory := filepath.Join(xdg, "tasking", "logic")
	writeLogicLayerFile(t, directory, "old.lisp", "old\n")
	writeLogicLayerFile(t, directory, "target.lisp", "target\n")

	if _, err := service.RenameLogicSource(logic.LayerPersonal, "old.lisp", "target.lisp"); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("existing target error = %v, want version conflict", err)
	}
	for name, want := range map[string]string{"old.lisp": "old\n", "target.lisp": "target\n"} {
		if data, err := os.ReadFile(filepath.Join(directory, name)); err != nil || string(data) != want {
			t.Fatalf("source after conflict %s = %q, err = %v", name, data, err)
		}
	}
	for _, name := range []string{"", "../escape.lisp", "nested/mine.lisp", "mine.txt"} {
		if _, err := service.RenameLogicSource(logic.LayerPersonal, name, "new.lisp"); err == nil {
			t.Fatalf("invalid old name %q: expected an error", name)
		}
		if _, err := service.RenameLogicSource(logic.LayerPersonal, "old.lisp", name); err == nil {
			t.Fatalf("invalid new name %q: expected an error", name)
		}
	}
	if _, err := service.RenameLogicSource(logic.LayerPersonal, "old.lisp", "old.lisp"); err == nil {
		t.Fatal("same-name rename: expected an error")
	}
	if _, err := service.RenameLogicSource(logic.LayerPersonal, "missing.lisp", "new.lisp"); err == nil || !strings.Contains(err.Error(), "no personal source") {
		t.Fatalf("missing source error = %v", err)
	}
	if _, err := service.RenameLogicSource(logic.LayerBuiltin, "base.lisp", "new.lisp"); err == nil {
		t.Fatal("built-in rename: expected an error")
	}
}

func TestRenameLogicSourceRefreshesDiagnostics(t *testing.T) {
	service, xdg := newLogicTestService(t)
	directory := filepath.Join(xdg, "tasking", "logic")
	writeLogicLayerFile(t, directory, "broken-old.lisp", "(defn broken [])\n")
	if diagnostics := service.LogicDiagnostics(); len(diagnostics) != 1 || diagnostics[0].File != "broken-old.lisp" {
		t.Fatalf("initial diagnostics = %+v", diagnostics)
	}
	if _, err := service.RenameLogicSource(logic.LayerPersonal, "broken-old.lisp", "broken-new.lisp"); err != nil {
		t.Fatalf("RenameLogicSource: %v", err)
	}
	if diagnostics := service.LogicDiagnostics(); len(diagnostics) != 1 || diagnostics[0].File != "broken-new.lisp" {
		t.Fatalf("diagnostics after rename = %+v", diagnostics)
	}
}

func TestDeleteLogicSource(t *testing.T) {
	service, xdg := newLogicTestService(t)
	for _, layer := range []logic.Layer{logic.LayerPersonal, logic.LayerProject} {
		t.Run(layer.String(), func(t *testing.T) {
			directory := filepath.Join(xdg, "tasking", "logic")
			if layer == logic.LayerProject {
				directory = filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
			}
			name := layer.String() + "-delete.lisp"
			writeLogicLayerFile(t, directory, name, "(defn deletedRule [] 1)\n")

			if err := service.DeleteLogicSource(layer, name); err != nil {
				t.Fatalf("DeleteLogicSource: %v", err)
			}
			if _, err := os.Stat(filepath.Join(directory, name)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("deleted source still exists: %v", err)
			}
			if _, err := service.ReadLogicSource(layer, name); err == nil {
				t.Fatal("deleted source remains readable through the service")
			}
		})
	}
}

func TestDeleteLogicSourceRejectsInvalidOperations(t *testing.T) {
	service, _ := newLogicTestService(t)
	for _, name := range []string{"", "../escape.lisp", "nested/mine.lisp", "mine.txt"} {
		if err := service.DeleteLogicSource(logic.LayerPersonal, name); err == nil {
			t.Fatalf("invalid name %q: expected an error", name)
		}
	}
	if err := service.DeleteLogicSource(logic.LayerPersonal, "missing.lisp"); err == nil || !strings.Contains(err.Error(), "no personal source") {
		t.Fatalf("missing source error = %v", err)
	}
	if err := service.DeleteLogicSource(logic.LayerBuiltin, "base.lisp"); err == nil {
		t.Fatal("built-in delete: expected an error")
	}
	if _, err := service.ReadLogicSource(logic.LayerBuiltin, "base.lisp"); err != nil {
		t.Fatalf("built-in source changed after rejected delete: %v", err)
	}
}

func TestDeleteLogicSourceRefreshesDiagnostics(t *testing.T) {
	service, xdg := newLogicTestService(t)
	directory := filepath.Join(xdg, "tasking", "logic")
	writeLogicLayerFile(t, directory, "broken.lisp", "(defn broken [])\n")
	if diagnostics := service.LogicDiagnostics(); len(diagnostics) != 1 || diagnostics[0].File != "broken.lisp" {
		t.Fatalf("initial diagnostics = %+v", diagnostics)
	}
	if err := service.DeleteLogicSource(logic.LayerPersonal, "broken.lisp"); err != nil {
		t.Fatalf("DeleteLogicSource: %v", err)
	}
	if diagnostics := service.LogicDiagnostics(); len(diagnostics) != 0 {
		t.Fatalf("diagnostics after delete = %+v, want empty", diagnostics)
	}
}

func TestCopyLogicDefinitionBetweenLayers(t *testing.T) {
	service, xdg := newLogicTestService(t)
	personalDir := filepath.Join(xdg, "tasking", "logic")
	projectDir := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	definitionText := func(content, name string) string {
		for _, definition := range logic.ScanDefinitions(content) {
			if definition.Name == name {
				return logic.DefinitionContent(content, definition)
			}
		}
		return ""
	}

	builtin := logic.BuiltinSources()[0]
	if _, err := service.CopyLogicDefinition(logic.LayerBuiltin, logic.LayerPersonal, "logicClamp"); err != nil {
		t.Fatalf("copy built-in definition to personal: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(personalDir, builtin.Name))
	if err != nil {
		t.Fatal(err)
	}
	if want := definitionText(builtin.Content, "logicClamp"); string(data) != want {
		t.Fatalf("personal definition = %q, want %q", data, want)
	}
	if _, err := service.CopyLogicDefinition(logic.LayerBuiltin, logic.LayerProject, "logicClamp"); err != nil {
		t.Fatalf("copy built-in definition to project: %v", err)
	}

	writeLogicLayerFile(t, personalDir, "mine.lisp", "(defn shared [x] (+ x 1))\n(defn other [] 0)\n")
	writeLogicLayerFile(t, projectDir, "mine.lisp", "// keep this comment\n")
	if _, err := service.CopyLogicDefinition(logic.LayerPersonal, logic.LayerProject, "shared"); err != nil {
		t.Fatalf("copy personal definition to project: %v", err)
	}
	data, err = os.ReadFile(filepath.Join(projectDir, "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "// keep this comment\n\n") || !strings.Contains(text, "(defn shared [x] (+ x 1))") || strings.Contains(text, "defn other") {
		t.Fatalf("project definition copy = %q, want preserved comment and shared only", text)
	}
	before := text
	if _, err := service.CopyLogicDefinition(logic.LayerPersonal, logic.LayerProject, "shared"); err == nil {
		t.Fatal("duplicate definition copy: expected an error")
	}
	data, err = os.ReadFile(filepath.Join(projectDir, "mine.lisp"))
	if err != nil || string(data) != before {
		t.Fatalf("duplicate copy changed target = %q, err = %v", data, err)
	}
	if _, err := service.CopyLogicDefinition(logic.LayerProject, logic.LayerPersonal, "shared"); err == nil {
		t.Fatal("copy to a lower layer: expected an error")
	}
	if _, err := service.CopyLogicDefinition(logic.LayerPersonal, logic.LayerProject, "absent"); err == nil {
		t.Fatal("copy of a missing definition: expected an error")
	}
}

func TestLogicDefinitionsMarkWinnersInLoadOrder(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "mine.lisp", "(defn mine [] 1)\n(defn shared [] \"personal\")\n")
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "rules.lisp", "(defn shared [] \"project\")\n")

	origins := service.LogicDefinitions()
	if len(origins) == 0 {
		t.Fatal("no definitions found")
	}
	// Load order: built-in sources first, then personal, then project.
	lastLayer := logic.LayerBuiltin
	for _, origin := range origins {
		if origin.Layer < lastLayer {
			t.Fatalf("origins out of load order at %+v", origin)
		}
		lastLayer = origin.Layer
	}
	byName := make(map[string][]LogicDefinitionOrigin)
	for _, origin := range origins {
		byName[origin.Name] = append(byName[origin.Name], origin)
	}
	shared := byName["shared"]
	if len(shared) != 2 {
		t.Fatalf("shared definitions = %+v, want personal and project occurrences", shared)
	}
	if shared[0].Winner || !shared[1].Winner {
		t.Fatalf("shared winners = %v/%v, want personal overridden by project", shared[0].Winner, shared[1].Winner)
	}
	if shared[0].Layer != logic.LayerPersonal || shared[1].Layer != logic.LayerProject {
		t.Fatalf("shared layers = %v/%v, want personal/project", shared[0].Layer, shared[1].Layer)
	}
	mine := byName["mine"]
	if len(mine) != 1 || !mine[0].Winner || mine[0].Layer != logic.LayerPersonal {
		t.Fatalf("mine = %+v, want one winning personal occurrence", mine)
	}
	winners := 0
	for _, origin := range origins {
		if origin.Winner {
			winners++
		}
	}
	if winners != len(byName) {
		t.Fatalf("winners = %d, want one per distinct name %d", winners, len(byName))
	}
}

func TestLogicDefinitionByNameReturnsWinningOrigin(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "mine.lisp", "(defn shared [] \"personal\")\n")
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "rules.lisp", "(defn shared [] \"project\")\n")

	origin, ok := service.LogicDefinitionByName("shared")
	if !ok || origin.Layer != logic.LayerProject || origin.File != "rules.lisp" || origin.Line != 1 || !origin.Winner {
		t.Fatalf("shared origin = %+v, ok = %v; want project/rules.lisp:1", origin, ok)
	}
	if _, ok := service.LogicDefinitionByName("absent"); ok {
		t.Fatal("absent definition unexpectedly resolved")
	}
}

func TestLogicDefinitionsReadsLineNumbers(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "lined.lisp", "(defn first [] 1)\n\n(defn second [] 2)\n")

	origins := service.LogicDefinitions()
	var first, second *LogicDefinitionOrigin
	for i := range origins {
		if origins[i].File != "lined.lisp" {
			continue
		}
		switch origins[i].Name {
		case "first":
			first = &origins[i]
		case "second":
			second = &origins[i]
		}
	}
	if first == nil || first.Line != 1 {
		t.Fatalf("first = %+v, want line 1", first)
	}
	if second == nil || second.Line != 3 {
		t.Fatalf("second = %+v, want line 3", second)
	}
}

func TestCreateLogicSourceWritesChosenLayer(t *testing.T) {
	service, xdg := newLogicTestService(t)

	personal, err := service.CreateLogicSource(logic.LayerPersonal, "mine.lisp", "// personal\n")
	if err != nil {
		t.Fatalf("CreateLogicSource(personal): %v", err)
	}
	if !personal.Exists {
		t.Fatal("personal version.Exists = false, want true")
	}
	data, err := os.ReadFile(filepath.Join(xdg, "tasking", "logic", "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "// personal\n" {
		t.Fatalf("personal content = %q", data)
	}

	project, err := service.CreateLogicSource(logic.LayerProject, "rules.lisp", "// project\n")
	if err != nil {
		t.Fatalf("CreateLogicSource(project): %v", err)
	}
	if !project.Exists {
		t.Fatal("project version.Exists = false, want true")
	}
	data, err = os.ReadFile(filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName, "rules.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "// project\n" {
		t.Fatalf("project content = %q", data)
	}

	// Create-only: a second write reports the conflict instead of overwriting.
	if _, err := service.CreateLogicSource(logic.LayerPersonal, "mine.lisp", "changed\n"); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("second create error = %v, want version conflict", err)
	}
	if _, err := service.CreateLogicSource(logic.LayerProject, "rules.lisp", "changed\n"); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("second project create error = %v, want version conflict", err)
	}
}

func TestCreateLogicSourceRejectsInvalidTargets(t *testing.T) {
	service, xdg := newLogicTestService(t)
	if _, err := service.CreateLogicSource(logic.LayerBuiltin, "base.lisp", "x\n"); err == nil {
		t.Fatal("create in the built-in layer: expected an error")
	}
	if _, err := service.CreateLogicSource(logic.LayerPersonal, "nested/mine.lisp", "x\n"); err == nil {
		t.Fatal("create with a nested name: expected an error")
	}
	if _, err := service.CreateLogicSource(logic.LayerPersonal, "notes.txt", "x\n"); err == nil {
		t.Fatal("create with a non-.lisp name: expected an error")
	}
	if _, err := service.CreateLogicSource(logic.LayerPersonal, "broken.lisp", "(defn broken [x]\n"); err == nil {
		t.Fatal("create with invalid content: expected an error")
	}
	if _, err := os.Stat(filepath.Join(xdg, "tasking", "logic", "broken.lisp")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid create left a file behind: %v", err)
	}
}

func TestSaveLogicSourceWritesProjectLayer(t *testing.T) {
	service, _ := newLogicTestService(t)

	version, err := service.SaveLogicSource(logic.LayerProject, "rules.lisp", "(defn rules [] 1)\n", nil)
	if err != nil {
		t.Fatalf("SaveLogicSource(project): %v", err)
	}
	data, err := os.ReadFile(filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName, "rules.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "(defn rules [] 1)\n" {
		t.Fatalf("project content = %q", data)
	}
	next, err := service.SaveLogicSource(logic.LayerProject, "rules.lisp", "(defn rules [] 2)\n", &version)
	if err != nil {
		t.Fatalf("project save with expected version: %v", err)
	}
	if next == version {
		t.Fatal("project version did not change after overwrite")
	}
	if _, err := service.SaveLogicSource(logic.LayerProject, "rules.lisp", "stale\n", &version); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale project save error = %v, want version conflict", err)
	}
	if _, err := service.SaveLogicSource(logic.LayerBuiltin, "base.lisp", "x\n", nil); err == nil {
		t.Fatal("save into the built-in layer: expected an error")
	}
}

func TestSearchLogicFilesFuzzyRanksNamesDeterministically(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "mine.lisp", "(defn mine [] 1)\n")
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "rules.lisp", "(defn rules [] 2)\n")

	all := service.SearchLogicFiles("")
	if len(all) == 0 || all[0].File.Layer != logic.LayerBuiltin {
		t.Fatalf("empty file search = %+v, want built-in first", all)
	}
	matches := service.SearchLogicFiles("rules")
	if len(matches) == 0 {
		t.Fatal("fuzzy file search returned no rules.lisp")
	}
	if matches[0].File.Name != "rules.lisp" || matches[0].File.Layer != logic.LayerProject {
		t.Fatalf("top fuzzy match = %+v, want project/rules.lisp", matches[0])
	}
	again := service.SearchLogicFiles("rules")
	if !reflect.DeepEqual(matches, again) {
		t.Fatalf("fuzzy search changed between calls: %+v / %+v", matches, again)
	}
}

func TestSearchLogicSourcesFindsOccurrencesInDeterministicOrder(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "mine.lisp", "(defn mine [] 1)\n// Readiness policy\n")
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "rules.lisp", "(defn rules [] 2) ; readiness\n")

	matches := service.SearchLogicSources("readiness")
	if len(matches) == 0 {
		t.Fatal("no matches for 'readiness'")
	}
	// Layer order: built-in first, then personal, then project; files by
	// name within a layer; lines top to bottom.
	lastLayer := logic.LayerBuiltin
	for _, match := range matches {
		if match.Layer < lastLayer {
			t.Fatalf("matches out of layer order at %+v", match)
		}
		lastLayer = match.Layer
		if match.File == "" || match.Line <= 0 || match.Column <= 0 || match.Text == "" {
			t.Fatalf("incomplete match: %+v", match)
		}
		if !strings.Contains(strings.ToLower(match.Text), "readiness") {
			t.Fatalf("context line %q does not contain the query", match.Text)
		}
	}
	// Case-insensitive: the personal file mentions "Readiness".
	personalFound := false
	for _, match := range matches {
		if match.Layer == logic.LayerPersonal && match.File == "mine.lisp" && match.Line == 2 {
			personalFound = true
		}
	}
	if !personalFound {
		t.Fatalf("personal match missing: %+v", matches)
	}
	// Multiple occurrences on one line produce multiple matches with
	// increasing columns.
	writeLogicLayerFile(t, project, "dup.lisp", "(defn dup [] 1) ; readiness and readiness again\n")
	columns := []int{}
	for _, match := range service.SearchLogicSources("readiness") {
		if match.File == "dup.lisp" {
			columns = append(columns, match.Column)
		}
	}
	if len(columns) != 2 || columns[0] >= columns[1] {
		t.Fatalf("dup.lisp columns = %v, want two ascending matches", columns)
	}
}

func TestSearchLogicDefinitionsFindsNamesInsteadOfUsages(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "mine.lisp", "// readinessRule in a comment\n(defn readinessRule [id] \"ready\")\n(defn caller [id] (readinessRule id))\n(def readinessValue 1)\n(defmac readinessMacro [] nil)\n")

	matches := service.SearchLogicDefinitions("READINESS")
	personal := []LogicMatch{}
	for _, match := range matches {
		if match.Layer == logic.LayerPersonal && match.File == "mine.lisp" {
			personal = append(personal, match)
			if strings.Contains(match.Text, "comment") || strings.Contains(match.Text, "caller") {
				t.Fatalf("definition search returned a comment or usage: %+v", match)
			}
		}
	}
	if len(personal) != 3 {
		t.Fatalf("personal definition matches = %+v, want readinessRule/readinessValue/readinessMacro and no usages", personal)
	}
	if personal[0].Line != 2 || personal[0].Column != 7 || !strings.Contains(personal[0].Text, "defn readinessRule") {
		t.Fatalf("readinessRule match = %+v, want its defn form at line 2", personal[0])
	}
	if len(matches) <= len(personal) {
		t.Fatalf("definition search omitted built-in hook points: %+v", matches)
	}
	if got := service.SearchLogicDefinitions(""); got != nil {
		t.Fatalf("empty definition query matches = %v, want nil", got)
	}
}

func TestSearchLogicSourcesEmptyQueryAndNoMatches(t *testing.T) {
	service, _ := newLogicTestService(t)
	if got := service.SearchLogicSources(""); got != nil {
		t.Fatalf("empty query matches = %v, want nil", got)
	}
	if got := service.SearchLogicSources("no-such-string-anywhere"); len(got) != 0 {
		t.Fatalf("no-match query matches = %v, want empty", got)
	}
}
