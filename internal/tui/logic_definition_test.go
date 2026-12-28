package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestLogicSymbolAt(t *testing.T) {
	content := "(defn caller [id] (readinessRule id))\n"
	if got := logicSymbolAt(content, 0, strings.Index(content, "readinessRule")+3); got != "readinessRule" {
		t.Fatalf("symbol at name = %q, want readinessRule", got)
	}
	if got := logicSymbolAt(content, 0, 0); got != "readinessRule" {
		t.Fatalf("symbol at line start = %q, want readinessRule", got)
	}
	if got := logicSymbolAt(content, 5, 0); got != "" {
		t.Fatalf("symbol outside content = %q, want empty", got)
	}
}

func TestLogicEditorGoToDefinitionUsesActiveLayer(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn caller [id] (readinessRule id))\n")
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn readinessRule [id] \"ready\")\n")

	sources := app.ShowLogicSources()
	editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "mine.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	offset := strings.Index(editor.Area.GetText(), "readinessRule") + 2
	editor.Area.Select(offset, offset)
	pressKey(t, editor.layout, tcell.KeyRune, 'g')
	if sources.active == nil || sources.active.layer != logic.LayerProject || sources.active.name != "rules.lisp" {
		t.Fatalf("go-to-definition opened %+v, want project/rules.lisp", sources.active)
	}
	newDrawnSimulation(t, app, 120, 40)
	row, _, _, _ := editor.Area.GetCursor()
	if row != 0 {
		t.Fatalf("cursor row = %d, want definition line 1", row)
	}
}

func TestLogicViewerGoToDefinitionUsesActiveLayer(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "usage.lisp", "(defn caller [id] (readinessRule id))\n")
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn readinessRule [id] \"ready\")\n")

	sources := app.ShowLogicSources()
	viewer := sources.OpenAt(projectIndexOf(t, sources, "usage.lisp"))
	viewer.ScrollTo(0, 0)
	pressKey(t, sources.viewer.flex, tcell.KeyRune, 'g')
	if sources.active == nil || sources.active.layer != logic.LayerProject || sources.active.name != "rules.lisp" {
		t.Fatalf("viewer go-to-definition opened %+v, want project/rules.lisp", sources.active)
	}
}
