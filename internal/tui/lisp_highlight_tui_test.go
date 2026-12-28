package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
)

func TestLogicScreensHighlightZygomysAtSupportedSizes(t *testing.T) {
	content := "(defn demo [id] \"ok\") // cond \"missing\" ; —\n" +
		"(defn next [] `raw`)\n" +
		"(defn open [] \"unterminated\n" +
		"(defn after [] \"closed\")\n"
	lines := strings.Split(content, "\n")
	for _, mode := range []string{"viewer", "editor"} {
		for _, size := range []struct {
			width, height int
		}{{120, 40}, {80, 24}} {
			t.Run(mode, func(t *testing.T) {
				app, _ := newTestApp(t)
				colors := theme.Default()
				colors.Accent = tcell.GetColor("#110203")
				colors.Muted = tcell.GetColor("#040506")
				colors.Highlight = tcell.GetColor("#070809")
				colors.Styles.GraphicsColor = tcell.GetColor("#0d0e0f")
				app.ColorTheme = colors
				projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
				writeTUILogicFile(t, projectDir, "rules.lisp", content)
				sources := app.ShowLogicSources()
				index := projectIndexOf(t, sources, "rules.lisp")
				var viewer *detailsPanel
				var editor *LogicEditorScreen
				if mode == "viewer" {
					viewer = sources.OpenAt(index)
				} else {
					editor = sources.OpenEditorAt(index)
				}
				simulation := newDrawnSimulation(t, app, size.width, size.height)
				var x, y int
				if viewer != nil {
					x, y, _, _ = viewer.GetInnerRect()
				} else {
					x, y, _, _ = editor.Area.GetInnerRect()
				}
				assertColor := func(row int, fragment string, want tcell.Color) {
					t.Helper()
					column := len([]rune(lines[row][:strings.Index(lines[row], fragment)]))
					assertLispCellColor(t, simulation, x+column, y+row, want)
				}

				commentColumn := len([]rune(lines[0][:strings.Index(lines[0], "//")]))
				for column := commentColumn; column < len([]rune(lines[0])); column++ {
					assertLispCellColor(t, simulation, x+column, y, colors.Muted)
				}
				assertColor(0, "[", colors.Styles.GraphicsColor)
				assertColor(0, "]", colors.Styles.GraphicsColor)
				assertColor(1, "`raw`", colors.Highlight)
				assertColor(3, "defn", colors.Accent)
				assertColor(3, "\"closed\"", colors.Highlight)
			})
		}
	}
}

func assertLispCellColor(t *testing.T, screen tcell.SimulationScreen, x, y int, want tcell.Color) {
	t.Helper()
	primary, _, style, _ := screen.GetContent(x, y)
	foreground, _, _ := style.Decompose()
	if foreground != want {
		t.Fatalf("foreground at %d,%d (%q) = %v, want %v", x, y, primary, foreground, want)
	}
}
