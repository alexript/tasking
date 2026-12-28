package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestLogicViewerCopyFileToProject(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	content := "(defn personalRule [] 1)\n"
	writeTUILogicFile(t, personalDir, "personal.lisp", content)
	sources := app.ShowLogicSources()
	if sources.OpenAt(personalLogicEntryIndex(t, sources, "personal.lisp")) == nil {
		t.Fatal("personal source viewer did not open")
	}
	newDrawnSimulation(t, app, 120, 40)

	pressKey(t, sources.viewer.flex, tcell.KeyRune, 'c')

	data, err := os.ReadFile(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName, "personal.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != content {
		t.Fatalf("copied project source = %q, want %q", data, content)
	}
	if app.activeLogicEditor == nil || sources.active.layer != logic.LayerProject {
		t.Fatalf("copy opened %+v in mode %q, want project editor", sources.active, app.mode)
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "Project") || !strings.Contains(status, "personal.lisp") {
		t.Fatalf("copy status = %q, want target layer and file", status)
	}
}

func TestLogicViewerCopyDefinitionFromOutline(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	content := "(defn first [] 1)\n\n(defn second [] 2)\n"
	writeTUILogicFile(t, personalDir, "definitions.lisp", content)
	sources := app.ShowLogicSources()
	sources.OpenAt(personalLogicEntryIndex(t, sources, "definitions.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	pressKey(t, sources.viewer.flex, tcell.KeyRune, 'o')
	sources.viewer.outline.List.SetCurrentItem(1)

	pressKey(t, sources.viewer.flex, tcell.KeyRune, 'C')

	data, err := os.ReadFile(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName, "definitions.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "(defn second [] 2)\n"; got != want {
		t.Fatalf("copied definition = %q, want %q", got, want)
	}
	if app.activeLogicEditor == nil || app.activeLogicEditor.Area.GetText() != string(data) {
		t.Fatal("copied definition did not open in the project editor")
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "second") || !strings.Contains(status, "Project") {
		t.Fatalf("definition copy status = %q, want definition and target layer", status)
	}
}

func TestLogicDiffCopyFileToProject(t *testing.T) {
	app, _ := newTestApp(t)
	builtin := logic.BuiltinSources()[0]
	sources := app.ShowLogicSources()
	sources.OpenAt(1)
	diff := sources.ShowLogicDiff()
	pressKey(t, diff.layout, tcell.KeyRune, 'p')
	newDrawnSimulation(t, app, 120, 40)

	pressKey(t, diff.layout, tcell.KeyRune, 'c')

	data, err := os.ReadFile(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName, builtin.Name))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != builtin.Content {
		t.Fatalf("diff copied %q, want exact built-in content", data)
	}
	if diff.pair != 1 || !diff.report.Equal {
		t.Fatalf("diff after copy: pair = %d, equal = %v", diff.pair, diff.report.Equal)
	}
	if app.mode != "logic-diff" {
		t.Fatalf("copy changed mode to %q, want logic-diff", app.mode)
	}
}

func TestLogicDiffCopySelectedDefinition(t *testing.T) {
	app, _ := newTestApp(t)
	builtin := logic.BuiltinSources()[0]
	sources := app.ShowLogicSources()
	sources.OpenAt(1)
	diff := sources.ShowLogicDiff()
	newDrawnSimulation(t, app, 120, 40)

	pressKey(t, diff.layout, tcell.KeyRune, 'C')
	if status := app.Status.GetText(false); !strings.Contains(status, "select a definition") {
		t.Fatalf("whole-file C status = %q, want localized selection error", status)
	}
	pressKey(t, diff.layout, tcell.KeyRune, 'd')
	pressKey(t, diff.layout, tcell.KeyRune, 'C')

	definitions := logic.ScanDefinitions(builtin.Content)
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic", builtin.Name))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), logic.DefinitionContent(builtin.Content, definitions[0]); got != want {
		t.Fatalf("diff copied definition = %q, want %q", got, want)
	}
	if !diff.report.Equal || diff.report.Left.Definition != definitions[0].Name || diff.report.Right.Definition != definitions[0].Name {
		t.Fatalf("definition diff after copy = %+v", diff.report)
	}
}
