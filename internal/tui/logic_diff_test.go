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

func TestLogicDiffScreenNavigationDefinitionsAndTheme(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, personalDir, "rules.lisp", "(defn shared [] 1)\n(defn other [] 0)\n")
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn shared [] 2)\n")

	sources := app.ShowLogicSources()
	editor := sources.OpenEditorAt(projectIndexOf(t, sources, "rules.lisp"))
	pressKey(t, editor.layout, tcell.KeyRune, 'x')
	if app.mode != "logic-diff" {
		t.Fatalf("x opened mode %q, want logic-diff", app.mode)
	}
	diff := sources.ShowLogicDiff()
	text := diff.view.GetText(false)
	for _, wanted := range []string{
		semanticText("- (defn shared [] 1)", app.ColorTheme.Error),
		semanticText("+ (defn shared [] 2)", app.ColorTheme.Accent),
	} {
		if !strings.Contains(text, wanted) {
			t.Fatalf("diff text does not contain %q:\n%s", wanted, text)
		}
	}

	pressKey(t, diff.layout, tcell.KeyRune, 'd')
	if diff.definition != 0 || diff.report.Left.Definition != "shared" || diff.report.Right.Definition != "shared" {
		t.Fatalf("definition mode = %d, sides = %+v / %+v", diff.definition, diff.report.Left, diff.report.Right)
	}
	if strings.Contains(diff.report.Left.Content, "defn other") {
		t.Fatal("definition diff included a different form")
	}
	pressKey(t, diff.layout, tcell.KeyRune, 'p')
	if diff.pair != 0 {
		t.Fatalf("pair index = %d, want 0 after wrapping", diff.pair)
	}
	pressKey(t, diff.layout, tcell.KeyRune, 'n')
	row, _ := diff.view.GetScrollOffset()
	if row < 0 || row >= len(diff.report.Lines) {
		t.Fatalf("scroll row after n = %d, lines = %d", row, len(diff.report.Lines))
	}
	pressKey(t, diff.layout, tcell.KeyRune, 'N')
	previous, _ := diff.view.GetScrollOffset()
	if previous > row {
		t.Fatalf("scroll row after N = %d, previous = %d", previous, row)
	}
	pressKey(t, diff.layout, tcell.KeyEscape, 0)
	if app.mode != "logic-editor" {
		t.Fatalf("mode after close = %q, want logic-editor", app.mode)
	}
}

func TestLogicDiffScreenComparesProjectWithBuiltin(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	content := "(defn readinessRule [id] \"ready\")\n"
	writeTUILogicFile(t, projectDir, "readiness.lisp", content)
	sources := app.ShowLogicSources()
	sources.OpenEditorAt(projectIndexOf(t, sources, "readiness.lisp"))
	diff := sources.ShowLogicDiff()
	for range 2 {
		pressKey(t, diff.layout, tcell.KeyRune, 'p')
	}
	if diff.pair != 1 || diff.report.Left.Layer != logic.LayerBuiltin || diff.report.Right.Layer != logic.LayerProject {
		t.Fatalf("builtin/project diff pair = %d, sides = %+v / %+v", diff.pair, diff.report.Left, diff.report.Right)
	}
	if !diff.report.Left.Exists || !diff.report.Right.Exists {
		t.Fatalf("builtin/project diff sides are missing: %+v / %+v", diff.report.Left, diff.report.Right)
	}
	text := diff.view.GetText(false)
	for _, wanted := range []string{
		semanticText("+ (defn readinessRule [id] \"ready\")", app.ColorTheme.Accent),
		semanticText("- (defn readinessRule [id]", app.ColorTheme.Error),
		"entityActiveChildCount",
	} {
		if !strings.Contains(text, wanted) {
			t.Fatalf("builtin/project diff does not contain %q:\n%s", wanted, text)
		}
	}
	newDrawnSimulation(t, app, 120, 40)

	pressKey(t, diff.layout, tcell.KeyRune, 'd')
	if diff.report.Left.Definition != "readinessRule" || diff.report.Right.Definition != "readinessRule" {
		t.Fatalf("definition-only diff = %+v / %+v", diff.report.Left, diff.report.Right)
	}
	initialChange := diff.current
	pressKey(t, diff.layout, tcell.KeyRune, 'n')
	if len(diff.changes) > 1 && diff.current != initialChange+1 {
		t.Fatalf("n moved change from %d to %d, want %d", initialChange, diff.current, initialChange+1)
	}
	pressKey(t, diff.layout, tcell.KeyRune, 'N')
	if diff.current != initialChange {
		t.Fatalf("N moved change to %d, want initial %d", diff.current, initialChange)
	}
	data, err := os.ReadFile(filepath.Join(projectDir, "readiness.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != content {
		t.Fatalf("read-only diff changed project source to %q", data)
	}
}

func TestLogicDiffScreenShowsNoDifferences(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn shared [] 2)\n")
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "rules.lisp", "(defn shared [] 2)\n")
	sources := app.ShowLogicSources()
	sources.OpenEditorAt(projectIndexOf(t, sources, "rules.lisp"))
	diff := sources.ShowLogicDiff()
	if !diff.report.Equal || !strings.Contains(diff.view.GetText(false), "no differences") {
		t.Fatalf("identical diff = %+v / %q", diff.report, diff.view.GetText(false))
	}
}
