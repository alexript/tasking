package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
)

func TestLogicViewerHighlightsLispWithTheme(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	content := "(and t \"ok\" 42) // note\n"
	writeTUILogicFile(t, projectDir, "rules.lisp", content)

	screen := app.ShowLogicSources()
	viewer := screen.OpenAt(projectIndex(t, screen))
	if viewer == nil {
		t.Fatal("read-only viewer did not open")
	}
	if got, want := viewer.GetText(false), highlightLisp(content, app.ColorTheme); got != want {
		t.Fatalf("viewer highlighted text = %q, want %q", got, want)
	}
	if app.activeLogicEditor != nil {
		t.Fatal("read-only viewer opened the editor")
	}
}

func TestLogicViewerHighlightsCellsWithThemeAtSupportedSizes(t *testing.T) {
	for _, size := range []struct {
		name          string
		width, height int
	}{{"wide", 120, 40}, {"narrow", 80, 24}} {
		t.Run(size.name, func(t *testing.T) {
			app, _ := newTestApp(t)
			projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
			writeTUILogicFile(t, projectDir, "rules.lisp", "(and t \"ok\" 42) // note\n")
			colors := theme.Default()
			colors.Accent = tcell.GetColor("#110203")
			colors.Muted = tcell.GetColor("#040506")
			colors.Highlight = tcell.GetColor("#070809")
			colors.Styles.SecondaryTextColor = tcell.GetColor("#0a0b0c")
			colors.Styles.GraphicsColor = tcell.GetColor("#0d0e0f")
			app.ColorTheme = colors

			sources := app.ShowLogicSources()
			viewer := sources.OpenAt(projectIndex(t, sources))
			if viewer == nil {
				t.Fatal("read-only viewer did not open")
			}
			simulation := newDrawnSimulation(t, app, size.width, size.height)
			x, y, width, height := viewer.GetInnerRect()
			if width < 17 || height < 1 {
				t.Fatalf("viewer inner rectangle at %dx%d is %dx%d, want the source line to fit", size.width, size.height, width, height)
			}
			for name, check := range map[string]struct {
				offset int
				color  tcell.Color
			}{
				"punctuation": {0, colors.Styles.GraphicsColor},
				"keyword":     {1, colors.Accent},
				"string":      {7, colors.Highlight},
				"number":      {12, colors.Styles.SecondaryTextColor},
				"comment":     {16, colors.Muted},
			} {
				_, _, style, _ := simulation.GetContent(x+check.offset, y)
				foreground, _, _ := style.Decompose()
				if foreground != check.color {
					t.Errorf("%s foreground at %dx%d = %v, want %v", name, size.width, size.height, foreground, check.color)
				}
			}
			content := simulationText(simulation, size.width, size.height)
			for _, wanted := range []string{"project/rules.lisp", `(and t "ok" 42) // note`} {
				if !strings.Contains(content, wanted) {
					t.Errorf("viewer at %dx%d does not contain %q:\n%s", size.width, size.height, wanted, content)
				}
			}
		})
	}
}

func TestLogicReloadKeepsDirtyEditorContent(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	dirty := "(defn mine [] 99)\n"
	editor.Area.Replace(0, editor.Area.GetTextLength(), dirty)
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 2)\n")
	reloadAndWait(t, app, screen)

	if got := editor.Area.GetText(); got != dirty || !screen.active.dirty {
		t.Fatalf("dirty editor after reload = %q, dirty = %v; want preserved edits", got, screen.active.dirty)
	}
}

func TestLogicViewerReloadAppliesExternalChangesThroughQueue(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn readinessRule [id] \"before\")\n")

	screen := app.ShowLogicSources()
	viewer := screen.OpenAt(projectIndex(t, screen))
	updated := "(defn readinessRule [id] \"after\") // external update\n"
	writeTUILogicFile(t, projectDir, "rules.lisp", updated)
	reloadAndWait(t, app, screen)

	if screen.active.content != updated {
		t.Fatalf("active buffer after reload = %q, want %q", screen.active.content, updated)
	}
	if got, want := viewer.GetText(false), highlightLisp(updated, app.ColorTheme); got != want {
		t.Fatalf("viewer after reload = %q, want highlighted external content %q", got, want)
	}
	if strings.Contains(viewer.GetText(true), `"before"`) {
		t.Fatal("viewer kept the stale source after reload")
	}
	value, err := app.Service.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "after" {
		t.Fatalf("hook after viewer reload = %s, %v; want after", value.StringForm(), err)
	}
	if !screen.active.externalReload || !strings.Contains(viewer.GetTitle(), "external update") {
		t.Fatalf("viewer title after external reload = %q, want the external-update marker", viewer.GetTitle())
	}
}
