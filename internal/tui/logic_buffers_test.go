package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestLogicBuffersOpenFilesAndRenderTabs(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [] 2)\n")

	screen := app.ShowLogicSources()
	screen.OpenAt(projectIndex(t, screen))
	if got := len(screen.buffers.list()); got != 1 {
		t.Fatalf("buffers = %d, want 1", got)
	}
	screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	if got := len(screen.buffers.list()); got != 2 {
		t.Fatalf("buffers = %d, want 2", got)
	}

	// The tab bar of the editor page shows both buffers with the layer
	// prefix; the active one sits in brackets.
	simulation := newDrawnSimulation(t, app, 120, 40)
	content := simulationText(simulation, 120, 40)
	for _, wanted := range []string{"personal/mine.lisp", "project/rules.lisp"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("tab bar misses %q:\n%s", wanted, content)
		}
	}
	if !strings.Contains(content, "[personal/mine.lisp]") {
		t.Fatalf("active buffer not marked in the tab bar:\n%s", content)
	}

	// Reopening a file that is already open reuses its buffer.
	screen.OpenAt(projectIndex(t, screen))
	if got := len(screen.buffers.list()); got != 2 {
		t.Fatalf("buffers after reopen = %d, want still 2", got)
	}
}

func TestLogicBufferSwitchingKeepsPositions(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n\n\n\n(defn tail [] 2)\n")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [] 2)\n")

	screen := app.ShowLogicSources()
	screen.OpenAt(projectIndex(t, screen))
	viewer := screen.viewer.view
	viewer.ScrollTo(0, 0)

	// Open the personal buffer in the editor and move the cursor down.
	screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	editor := screen.editor
	newDrawnSimulation(t, app, 120, 40)                                                                        // lay out the text area
	editor.Area.Select(byteOffsetOfLine(editor.Area.GetText(), 5), byteOffsetOfLine(editor.Area.GetText(), 5)) // line 5
	editor.stashBuffer()

	// Tab from the editor cycles to the project buffer, also in the editor.
	pressKey(t, screen.editor.layout, tcell.KeyTab, 0)
	if app.mode != "logic-editor" || screen.active.name != "rules.lisp" {
		t.Fatalf("after Tab: mode = %q, active = %q", app.mode, screen.active.name)
	}

	// Tab again wraps back to the personal buffer, cursor restored at line 5
	// after the next draw.
	pressKey(t, screen.editor.layout, tcell.KeyTab, 0)
	if app.mode != "logic-editor" || screen.active.name != "mine.lisp" {
		t.Fatalf("after second Tab: mode = %q, active = %q", app.mode, screen.active.name)
	}
	newDrawnSimulation(t, app, 120, 40)
	row, _, _, _ := editor.Area.GetCursor()
	if row != 4 {
		t.Fatalf("cursor row = %d, want 4 (line 5)", row)
	}

	// Shift-Tab cycles backwards to the project buffer.
	pressKey(t, screen.editor.layout, tcell.KeyBacktab, 0)
	if app.mode != "logic-editor" || screen.active.name != "rules.lisp" {
		t.Fatalf("after Backtab: mode = %q, active = %q", app.mode, screen.active.name)
	}
}

func TestLogicBufferDirtyIndicatorClearsOnSave(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")

	screen := app.ShowLogicSources()
	screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	editor := screen.editor
	newDrawnSimulation(t, app, 120, 40)
	editor.Area.Select(0, 0)
	editor.Area.Replace(0, editor.Area.GetTextLength(), "(defn mine [] 2)\n")
	if !screen.active.dirty {
		t.Fatal("buffer not marked dirty after an edit")
	}
	simulation := newDrawnSimulation(t, app, 120, 40)
	if content := simulationText(simulation, 120, 40); !strings.Contains(content, "personal/mine.lisp*") {
		t.Fatalf("dirty tab missing:\n%s", content)
	}
	editor.Save()
	if screen.active.dirty {
		t.Fatal("buffer still dirty after save")
	}
	simulation = newDrawnSimulation(t, app, 120, 40)
	if content := simulationText(simulation, 120, 40); strings.Contains(content, "personal/mine.lisp*") {
		t.Fatalf("dirty marker survived the save:\n%s", content)
	}
	data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "(defn mine [] 2)\n" {
		t.Fatalf("saved content = %q", data)
	}
}

func TestLogicEditorUndoRedoIsIndependentPerBuffer(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [] 2)\n")

	screen := app.ShowLogicSources()
	screen.OpenAt(projectIndex(t, screen))
	editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	personalEdit := "(defn mine [] 10)\n"
	editor.Area.Replace(0, editor.Area.GetTextLength(), personalEdit)

	pressKey(t, editor.layout, tcell.KeyTab, 0)
	projectEdit := "(defn rules [] 20)\n"
	editor.Area.Replace(0, editor.Area.GetTextLength(), projectEdit)
	editor.Save()
	pressKey(t, editor.layout, tcell.KeyCtrlZ, 0)
	if got := editor.Area.GetText(); got != "(defn rules [] 2)\n" {
		t.Fatalf("project undo = %q", got)
	}
	if !screen.active.dirty {
		t.Fatal("project buffer is clean after undoing the saved edit")
	}
	pressKey(t, editor.layout, tcell.KeyCtrlY, 0)
	if got := editor.Area.GetText(); got != projectEdit {
		t.Fatalf("project redo = %q, want %q", got, projectEdit)
	}
	if screen.active.dirty {
		t.Fatal("project buffer is dirty after redoing the saved edit")
	}

	pressKey(t, editor.layout, tcell.KeyTab, 0)
	if got := editor.Area.GetText(); got != personalEdit {
		t.Fatalf("personal text after switching = %q, want %q", got, personalEdit)
	}
	pressKey(t, editor.layout, tcell.KeyCtrlZ, 0)
	if got := editor.Area.GetText(); got != "(defn mine [] 1)\n" {
		t.Fatalf("personal undo = %q", got)
	}
	if screen.active.dirty {
		t.Fatal("personal buffer is dirty after undoing back to its saved text")
	}

	alternateEdit := "(defn mine [] 11)\n"
	editor.Area.Replace(0, editor.Area.GetTextLength(), alternateEdit)
	pressKey(t, editor.layout, tcell.KeyCtrlY, 0)
	if got := editor.Area.GetText(); got != alternateEdit {
		t.Fatalf("redo after a new edit = %q, want %q", got, alternateEdit)
	}

	pressKey(t, editor.layout, tcell.KeyTab, 0)
	if got := editor.Area.GetText(); got != projectEdit {
		t.Fatalf("project text after personal edits = %q, want %q", got, projectEdit)
	}
}

func TestLogicViewerScrollRestoredOnSwitch(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	var rules strings.Builder
	for i := 0; i < 30; i++ {
		rules.WriteString("// filler\n")
	}
	rules.WriteString("(defn rules [] 2)\n")
	writeTUILogicFile(t, projectDir, "rules.lisp", rules.String())
	writeTUILogicFile(t, projectDir, "other.lisp", "(defn other [] 3)\n")

	screen := app.ShowLogicSources()
	screen.OpenAt(builtinIndexOf(t, screen, "readiness.lisp"))
	viewer := screen.viewer.view
	viewer.ScrollTo(10, 0)
	pressKey(t, screen.viewer.flex, tcell.KeyTab, 0) // single buffer: stays
	if got := len(screen.buffers.list()); got != 1 {
		t.Fatalf("buffers = %d, want 1", got)
	}
	screen.OpenAt(projectIndexOf(t, screen, "other.lisp"))
	if got := len(screen.buffers.list()); got != 2 {
		t.Fatalf("buffers = %d, want 2", got)
	}
	// Switch back to the built-in buffer in the viewer: the scroll position
	// is restored.
	screen.showBuffer(screen.buffers.list()[0])
	row, _ := viewer.GetScrollOffset()
	if row != 10 {
		t.Fatalf("scroll row = %d, want 10", row)
	}
}

func builtinIndexOf(t *testing.T, screen *LogicSourcesScreen, name string) int {
	t.Helper()
	for index, entry := range screen.entries {
		if !entry.header && entry.file.Layer == logic.LayerBuiltin && entry.file.Name == name {
			return index
		}
	}
	t.Fatalf("no built-in entry named %q", name)
	return -1
}

func TestLogicTabBarMouseClickSwitchesBuffer(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "a.lisp", "(defn a [] 1)\n")
	writeTUILogicFile(t, projectDir, "b.lisp", "(defn b [] 2)\n")

	screen := app.ShowLogicSources()
	screen.OpenAt(projectIndexOf(t, screen, "a.lisp"))
	screen.OpenAt(projectIndexOf(t, screen, "b.lisp"))
	if screen.active.name != "b.lisp" {
		t.Fatalf("active = %q, want b.lisp", screen.active.name)
	}

	// Click inside the first tab label.
	start := screen.tabStarts[0]
	mouse := tcell.NewEventMouse(start+1, 0, tcell.Button1, tcell.ModNone)
	action, event := screen.viewer.tabs.GetMouseCapture()(tview.MouseLeftClick, mouse)
	if action != tview.MouseConsumed || event != nil {
		t.Fatalf("click not consumed: action = %v, event = %v", action, event)
	}
	if screen.active.name != "a.lisp" {
		t.Fatalf("active after click = %q, want a.lisp", screen.active.name)
	}
}

func projectIndex(t *testing.T, screen *LogicSourcesScreen) int {
	t.Helper()
	return projectIndexOf(t, screen, "rules.lisp")
}

func projectIndexOf(t *testing.T, screen *LogicSourcesScreen, name string) int {
	t.Helper()
	for index, entry := range screen.entries {
		if !entry.header && entry.file.Layer == logic.LayerProject && entry.file.Name == name {
			return index
		}
	}
	t.Fatalf("no project entry named %q", name)
	return -1
}
