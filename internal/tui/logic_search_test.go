package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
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

func TestLogicSearchDefinitionsModeJumpsToHookDefinition(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "// readinessRule comment\n\n(defn readinessRule [id] \"ready\")\n(defn caller [id] (readinessRule id))\n")

	screen := app.ShowLogicSources()
	search := screen.ShowLogicSearch()
	search.Input.SetText("readinessRule")
	pressKey(t, search.Layout, tcell.KeyCtrlD, 0)
	if !search.definitionsOnly {
		t.Fatal("Ctrl+D did not enable definition search")
	}
	personalIndex := -1
	for index, match := range search.matches {
		if strings.Contains(match.Text, "comment") || strings.Contains(match.Text, "caller") {
			t.Fatalf("definition mode returned a comment or usage: %+v", match)
		}
		if match.Layer == logic.LayerPersonal && match.File == "mine.lisp" {
			personalIndex = index
			if match.Line != 3 {
				t.Fatalf("personal hook match = %+v, want line 3", match)
			}
		}
	}
	if personalIndex < 0 {
		t.Fatal("personal hook definition missing")
	}

	search.List.SetCurrentItem(personalIndex)
	pressKey(t, search.List, tcell.KeyEnter, 0)
	newDrawnSimulation(t, app, 120, 40)
	row, _, _, _ := screen.editor.Area.GetCursor()
	if app.mode != "logic-editor" || row != 2 {
		t.Fatalf("after definition jump: mode = %q, cursor row = %d; want editor line 3", app.mode, row)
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

func TestLogicSearchRendersLocalizedEmptyStateAtSupportedSizes(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	for _, test := range []struct {
		locale string
		title  string
		empty  string
	}{
		{locale: "en-US", title: "Search sources", empty: "(no matches)"},
		{locale: "ru-RU", title: "Поиск по исходникам", empty: "(нет совпадений)"},
	} {
		t.Run(test.locale, func(t *testing.T) {
			app, _ := newTestApp(t)
			if err := l10n.SetLocale(test.locale); err != nil {
				t.Fatal(err)
			}
			screen := app.ShowLogicSources()
			search := screen.ShowLogicSearch()
			search.Input.SetText("no-such-definition-anywhere")
			for _, size := range [][2]int{{120, 40}, {80, 24}} {
				simulation := newDrawnSimulation(t, app, size[0], size[1])
				content := simulationText(simulation, size[0], size[1])
				for _, wanted := range []string{test.title, test.empty, "Ctrl-D"} {
					if !strings.Contains(content, wanted) {
						t.Fatalf("search at %dx%d does not contain %q:\n%s", size[0], size[1], wanted, content)
					}
				}
			}
			if got := search.List.GetBorderColor(); got != tview.Styles.BorderColor {
				t.Fatalf("border color = %v, want active theme border %v", got, tview.Styles.BorderColor)
			}
		})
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
