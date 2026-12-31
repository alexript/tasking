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

func pressKey(t *testing.T, primitive tview.Primitive, key tcell.Key, ch rune) {
	t.Helper()
	primitive.InputHandler()(tcell.NewEventKey(key, ch, tcell.ModNone), func(tview.Primitive) {})
}

func frontPage(t *testing.T, app *App) tview.Primitive {
	t.Helper()
	_, item := app.Pages.GetFrontPage()
	if item == nil {
		t.Fatal("no front page")
	}
	return item
}

func TestLogicViewerOutlineToggleAndJump(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn first [] 1)\n\n\n(defn second [] 2)\n")

	screen := app.ShowLogicSources()
	builtinCount := len(logic.BuiltinSources())
	screen.List.SetCurrentItem(2 + builtinCount + 1) // the project file
	viewer := screen.OpenSelected()
	if viewer == nil {
		t.Fatal("OpenSelected returned nil")
	}

	page := frontPage(t, app)
	pressKey(t, page, tcell.KeyRune, 'o')

	simulation := newDrawnSimulation(t, app, 120, 40)
	content := simulationText(simulation, 120, 40)
	for _, wanted := range []string{"Definitions", "defn first (line 1)", "defn second (line 4)"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("outline at 120x40 misses %q:\n%s", wanted, content)
		}
	}

	// Selecting the second definition scrolls the viewer to its line.
	outlineList := findOutlineList(t, page)
	outlineList.SetCurrentItem(1)
	pressKey(t, outlineList, tcell.KeyEnter, 0)
	row, _ := viewer.GetScrollOffset()
	if row != 3 {
		t.Fatalf("viewer scroll offset row = %d, want 3 (line 4)", row)
	}

	// 'o' hides the outline, Esc then closes the viewer.
	pressKey(t, page, tcell.KeyRune, 'o')
	if findOutlineList(t, page) != nil {
		t.Fatal("outline still visible after the second 'o'")
	}
	pressKey(t, page, tcell.KeyEscape, 0)
	if app.mode != "logic" || app.activeLogicFile != nil {
		t.Fatalf("after Esc: mode = %q, activeLogicFile = %v", app.mode, app.activeLogicFile)
	}
}

func TestLogicViewerOutlineEmptyFile(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "empty.lisp", "// nothing here\n")

	screen := app.ShowLogicSources()
	builtinCount := len(logic.BuiltinSources())
	screen.List.SetCurrentItem(2 + builtinCount + 1)
	screen.OpenSelected()

	page := frontPage(t, app)
	pressKey(t, page, tcell.KeyRune, 'o')
	simulation := newDrawnSimulation(t, app, 120, 40)
	if content := simulationText(simulation, 120, 40); !strings.Contains(content, "(no definitions)") {
		t.Fatalf("empty outline placeholder missing:\n%s", content)
	}
}

func TestLogicEditorOutlineJumpMovesCursor(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n\n(defn other [] 2)\n")

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	if editor == nil {
		t.Fatal("OpenEditorAt returned nil")
	}
	// Draw once so the text area has laid out its lines before the jump.
	newDrawnSimulation(t, app, 120, 40)
	editor.ToggleOutline()
	if !editor.outlineOpen || editor.outline == nil {
		t.Fatal("outline did not open")
	}
	if editor.outline.List.GetItemCount() != 2 {
		t.Fatalf("outline items = %d, want 2", editor.outline.List.GetItemCount())
	}

	editor.outline.List.SetCurrentItem(1)
	pressKey(t, editor.outline.List, tcell.KeyEnter, 0)
	row, _, _, _ := editor.Area.GetCursor()
	if row != 2 {
		t.Fatalf("cursor row = %d, want 2 (line 3)", row)
	}
	if line, col := editor.GomacsBridge().Buffer().CursorPosition(); line != 2 || col != 0 {
		t.Fatalf("outline jump gomacs cursor = (%d,%d), want (2,0)", line, col)
	}
	if editor.buffer.view.cursorLine != 2 {
		t.Fatalf("outline jump view cursorLine = %d, want 2", editor.buffer.view.cursorLine)
	}

	// Esc closes the outline first, then the editor.
	pressKey(t, editor.layout, tcell.KeyEscape, 0)
	if editor.outlineOpen || app.mode != "logic-editor" {
		t.Fatalf("first Esc: outlineOpen = %v, mode = %q", editor.outlineOpen, app.mode)
	}
	pressKey(t, editor.layout, tcell.KeyEscape, 0)
	if app.mode != "logic" || app.activeLogicEditor != nil {
		t.Fatalf("second Esc: mode = %q, activeLogicEditor = %v", app.mode, app.activeLogicEditor)
	}
}

func TestLogicEditorOutlineToggleRestoresFocus(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")
	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))

	editor.ToggleOutline()
	if !editor.outline.List.HasFocus() {
		t.Fatal("focus did not move to the outline")
	}
	editor.ToggleOutline()
	if !editor.Area.HasFocus() {
		t.Fatal("focus did not return to the editor")
	}
}

func TestByteOffsetOfLine(t *testing.T) {
	content := "a\nbb\nccc\n"
	cases := []struct {
		line int
		want int
	}{
		{1, 0},
		{2, 2},
		{3, 5},
		{4, len(content)},
		{99, len(content)},
	}
	for _, tc := range cases {
		if got := byteOffsetOfLine(content, tc.line); got != tc.want {
			t.Fatalf("byteOffsetOfLine(%q, %d) = %d, want %d", content, tc.line, got, tc.want)
		}
	}
}

// findOutlineList walks a page layout for the outline list, identified by
// its border title.
func findOutlineList(t *testing.T, page tview.Primitive) *tview.List {
	t.Helper()
	if list, ok := page.(*tview.List); ok {
		if strings.Contains(list.GetTitle(), l10n.Tr("tui.logic_outline_title")) {
			return list
		}
		return nil
	}
	if flex, ok := page.(*tview.Flex); ok {
		for index := 0; index < flex.GetItemCount(); index++ {
			if list := findOutlineList(t, flex.GetItem(index)); list != nil {
				return list
			}
		}
	}
	return nil
}
