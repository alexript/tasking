package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestLogicSearchFindsMatchesAndJumpsToViewer(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "// Readiness policy\n(defn mine [] 1)\n")

	screen := app.ShowLogicSources()
	search := screen.ShowLogicSearch()
	search.Input.SetText("readiness")

	if len(search.matches) == 0 {
		t.Fatal("no matches for 'readiness'")
	}
	labels := listLabels(search.List)
	joined := strings.Join(labels, "\n")
	if !strings.Contains(joined, "personal/mine.lisp:1:") {
		t.Fatalf("result list misses the personal match:\n%s", joined)
	}

	// Jump to the personal match: the file opens in the editor with the
	// cursor at the match line.
	personalIndex := -1
	for index, match := range search.matches {
		if match.Layer == logic.LayerPersonal && match.File == "mine.lisp" {
			personalIndex = index
		}
	}
	if personalIndex < 0 {
		t.Fatal("personal match missing")
	}
	search.List.SetCurrentItem(personalIndex)
	pressKey(t, search.List, tcell.KeyEnter, 0)
	if app.mode != "logic-editor" || screen.active == nil || screen.active.name != "mine.lisp" {
		t.Fatalf("after jump: mode = %q, active = %v", app.mode, screen.active)
	}
	newDrawnSimulation(t, app, 120, 40)
	row, _, _, _ := screen.editor.Area.GetCursor()
	if row != 0 {
		t.Fatalf("cursor row = %d, want 0 (line 1)", row)
	}
}

func TestLogicSearchJumpsToViewerForBuiltinMatches(t *testing.T) {
	app, _ := newTestApp(t)
	screen := app.ShowLogicSources()
	search := screen.ShowLogicSearch()
	search.Input.SetText("readinessRule")

	if len(search.matches) == 0 {
		t.Fatal("no matches for 'readinessRule'")
	}
	search.List.SetCurrentItem(0)
	first := search.matches[0]
	if first.Layer != logic.LayerBuiltin {
		t.Fatalf("first match = %+v, want a built-in layer match", first)
	}
	pressKey(t, search.List, tcell.KeyEnter, 0)
	if app.mode != "logic-file" || screen.viewer == nil {
		t.Fatalf("after jump: mode = %q, want logic-file", app.mode)
	}
	row, _ := screen.viewer.view.GetScrollOffset()
	if row != first.Line-1 {
		t.Fatalf("viewer scroll row = %d, want %d", row, first.Line-1)
	}
}

func TestLogicSearchNoMatchesPlaceholderAndEscape(t *testing.T) {
	app, _ := newTestApp(t)
	screen := app.ShowLogicSources()
	search := screen.ShowLogicSearch()
	search.Input.SetText("no-such-string-anywhere")

	labels := listLabels(search.List)
	if len(labels) != 1 || !strings.Contains(labels[0], "no matches") {
		t.Fatalf("placeholder = %v, want the no-matches label", labels)
	}

	// Enter on the placeholder does not jump anywhere.
	pressKey(t, search.List, tcell.KeyEnter, 0)
	if app.mode != "logic-search" {
		t.Fatalf("mode = %q, want logic-search (no jump on the placeholder)", app.mode)
	}
	pressKey(t, search.Layout, tcell.KeyEscape, 0)
	if app.mode != "logic" {
		t.Fatalf("mode after Esc = %q, want logic", app.mode)
	}
}

func TestLogicSearchIncludesProjectLayer(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [id] 1) ; entityDependsPath\n")

	screen := app.ShowLogicSources()
	search := screen.ShowLogicSearch()
	search.Input.SetText("entityDependsPath")

	found := false
	for _, match := range search.matches {
		if match.Layer == logic.LayerProject && match.File == "rules.lisp" {
			found = true
		}
	}
	if !found {
		t.Fatalf("project match missing in %+v", search.matches)
	}
}
