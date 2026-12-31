package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/theme"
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
	personalKey := logicBufferKey(logic.LayerPersonal, "mine.lisp")
	projectKey := logicBufferKey(logic.LayerProject, "rules.lisp")
	if line, _ := editor.GomacsManager().Bridge(personalKey).Buffer().CursorPosition(); line != 4 {
		t.Fatalf("personal gomacs cursor after stash = line %d, want 4", line)
	}

	// Tab from the editor cycles to the project buffer, also in the editor.
	pressKey(t, screen.editor.layout, tcell.KeyTab, 0)
	if app.mode != "logic-editor" || screen.active.name != "rules.lisp" {
		t.Fatalf("after Tab: mode = %q, active = %q", app.mode, screen.active.name)
	}
	if editor.GomacsManager().ActiveKey() != projectKey {
		t.Fatalf("active gomacs key after Tab = %q, want %q", editor.GomacsManager().ActiveKey(), projectKey)
	}
	if line, _ := editor.GomacsManager().Bridge(personalKey).Buffer().CursorPosition(); line != 4 {
		t.Fatalf("background personal gomacs cursor lost line 4: got %d", line)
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
	if line, _ := editor.GomacsManager().Bridge(personalKey).Buffer().CursorPosition(); line != 4 {
		t.Fatalf("restored personal gomacs cursor line = %d, want 4", line)
	}

	// Shift-Tab cycles backwards to the project buffer.
	pressKey(t, screen.editor.layout, tcell.KeyBacktab, 0)
	if app.mode != "logic-editor" || screen.active.name != "rules.lisp" {
		t.Fatalf("after Backtab: mode = %q, active = %q", app.mode, screen.active.name)
	}
	if editor.GomacsManager().ActiveKey() != projectKey {
		t.Fatalf("active gomacs key after Backtab = %q, want %q", editor.GomacsManager().ActiveKey(), projectKey)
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
	if br := editor.GomacsBridge(); !br.Dirty() || !br.Buffer().Dirty || br.Buffer().TextContent() != "(defn mine [] 2)\n" {
		t.Fatalf("gomacs bridge dirty state after edit = %v/%v", br.Dirty(), br.Buffer().Dirty)
	}
	simulation := newDrawnSimulation(t, app, 120, 40)
	if content := simulationText(simulation, 120, 40); !strings.Contains(content, "personal/mine.lisp*") {
		t.Fatalf("dirty tab missing:\n%s", content)
	}
	editor.Save()
	if screen.active.dirty {
		t.Fatal("buffer still dirty after save")
	}
	if br := editor.GomacsBridge(); br.Dirty() || br.Buffer().Dirty {
		t.Fatal("gomacs bridge still dirty after save")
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
	newDrawnSimulation(t, app, 120, 40)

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

func TestLogicTabBarUsesActiveAndInactiveThemeStyles(t *testing.T) {
	for _, mode := range []string{"viewer", "editor"} {
		for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
			t.Run(mode, func(t *testing.T) {
				app, _ := newTestApp(t)
				colors := theme.Default()
				colors.Highlight = tcell.GetColor("#010203")
				colors.Muted = tcell.GetColor("#040506")
				colors.Styles.ContrastBackgroundColor = tcell.GetColor("#070809")
				colors.Styles.PrimitiveBackgroundColor = tcell.GetColor("#0a0b0c")
				app.ColorTheme = colors
				projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
				writeTUILogicFile(t, projectDir, "a.lisp", "(defn a [] 1)\n")
				writeTUILogicFile(t, projectDir, "b.lisp", "(defn b [] 2)\n")
				sources := app.ShowLogicSources()
				for _, name := range []string{"a.lisp", "b.lisp"} {
					if mode == "viewer" {
						sources.OpenAt(projectIndexOf(t, sources, name))
					} else {
						sources.OpenEditorAt(projectIndexOf(t, sources, name))
					}
				}
				simulation := newDrawnSimulation(t, app, size.width, size.height)
				if len(sources.tabStarts) != 2 {
					t.Fatalf("visible tabs = %d, want 2", len(sources.tabStarts))
				}
				assertTabStyle(t, simulation, sources.tabStarts[0]+1, 1, colors.Muted, colors.Styles.PrimitiveBackgroundColor)
				assertTabStyle(t, simulation, sources.tabStarts[1]+1, 1, colors.Highlight, colors.Styles.ContrastBackgroundColor)
			})
		}
	}
}

func TestLogicTabBarOverflowHasNoHitTargetAtEllipsis(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	names := []string{"first-long-name.lisp", "second-long-name.lisp", "third-long-name.lisp", "fourth-long-name.lisp"}
	for _, name := range names {
		writeTUILogicFile(t, projectDir, name, "(defn other [] 1)\n")
	}
	sources := app.ShowLogicSources()
	for _, name := range names {
		sources.OpenAt(projectIndexOf(t, sources, name))
	}
	simulation := newDrawnSimulation(t, app, 80, 24)
	x, y, _, _ := sources.viewer.tabs.GetRect()
	_, _, width, _ := sources.viewer.tabs.GetInnerRect()
	if len(sources.tabStarts) >= len(names) {
		t.Fatalf("all %d tabs fit into width %d, want overflow", len(sources.tabStarts), width)
	}
	ellipsisX := -1
	for column := 0; column < width; column++ {
		if char, _, _, _ := simulation.GetContent(x+column, y); char == '…' {
			ellipsisX = x + column
			break
		}
	}
	if ellipsisX < 0 {
		t.Fatal("overflow does not show an ellipsis")
	}
	if index := sources.tabIndexAt(ellipsisX); index != -1 {
		t.Fatalf("ellipsis hit target = %d, want -1", index)
	}
	before := sources.active
	mouse := tcell.NewEventMouse(ellipsisX, y, tcell.Button1, tcell.ModNone)
	sources.viewer.tabs.GetMouseCapture()(tview.MouseLeftClick, mouse)
	if sources.active != before {
		t.Fatal("clicking the overflow ellipsis switched the buffer")
	}
}

func assertTabStyle(t *testing.T, screen tcell.SimulationScreen, x, y int, foreground, background tcell.Color) {
	t.Helper()
	_, _, style, _ := screen.GetContent(x, y)
	gotForeground, gotBackground, _ := style.Decompose()
	if gotForeground != foreground || gotBackground != background {
		t.Fatalf("tab style at %d/%d = %v/%v, want %v/%v", x, y, gotForeground, gotBackground, foreground, background)
	}
}

func TestLogicBufferSwitchingAppearsInHintsAndHelp(t *testing.T) {
	for _, mode := range []string{"viewer", "editor"} {
		app, _ := newTestApp(t)
		projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
		writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [] 1)\n")
		sources := app.ShowLogicSources()
		if mode == "viewer" {
			sources.OpenAt(projectIndexOf(t, sources, "rules.lisp"))
		} else {
			sources.OpenEditorAt(projectIndexOf(t, sources, "rules.lisp"))
		}
		hints := app.Actions.HintsFor(app.frontPage())
		if !strings.Contains(hints, "Tab/Backtab") || !strings.Contains(hints, l10n.Tr("action.logic_switch_buffer")) {
			t.Fatalf("%s hints = %q", mode, hints)
		}
		if strings.Contains(app.Actions.HintsFor("main"), l10n.Tr("action.logic_switch_buffer")) {
			t.Fatal("buffer switching leaked into main-page hints")
		}
		help := app.ShowHelp().GetText(true)
		if !strings.Contains(help, l10n.Tr("action.logic_switch_buffer")) {
			t.Fatalf("help does not contain buffer switching: %q", help)
		}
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
