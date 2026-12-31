package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogicGomacsAdapterHooksNoFileIOAndTwoWaySync(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	initialText := "(defn mine [] 1)\n"
	writeTUILogicFile(t, personalDir, "mine.lisp", initialText)
	diskPath := filepath.Join(personalDir, "mine.lisp")

	screen := app.ShowLogicSources()
	screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	editor := screen.editor
	buffer := editor.buffer
	br := editor.GomacsBridge()
	if br == nil || br.Buffer() == nil {
		t.Fatal("GomacsBridge is nil after opening editor")
	}
	if got := br.Buffer().TextContent(); got != initialText || buffer.content != initialText {
		t.Fatalf("initial sync mismatch: gomacs=%q logicBuffer=%q", got, buffer.content)
	}
	wantKey := logicBufferKey(buffer.layer, buffer.name)
	if editor.GomacsManager().ActiveKey() != wantKey {
		t.Fatalf("active gomacs key = %q, want %q", editor.GomacsManager().ActiveKey(), wantKey)
	}

	// Edit through the gomacs EditorBuffer and push via hooks.
	edited := "(defn mine [] 42)\n"
	br.Buffer().SetTextContent(edited)
	br.Buffer().SetCursorPosition(0, 12)
	editor.SyncFromGomacs()

	if buffer.content != edited || editor.Area.GetText() != edited {
		t.Fatalf("SetContent hook did not update logicBuffer/Area: logic=%q area=%q", buffer.content, editor.Area.GetText())
	}
	if !buffer.dirty || !br.Dirty() || !br.Buffer().Dirty {
		t.Fatalf("dirty state not synced two-way: buffer=%v bridge=%v editorbuf=%v", buffer.dirty, br.Dirty(), br.Buffer().Dirty)
	}
	if buffer.view.cursorLine != 0 || buffer.view.cursorColumn != 12 {
		t.Fatalf("cursor not synced via SetCursor hook: view=(%d,%d), want (0,12)", buffer.view.cursorLine, buffer.view.cursorColumn)
	}
	// Saving baseline / file on disk untouched: hooks perform NO file I/O.
	diskBefore, err := os.ReadFile(diskPath)
	if err != nil || string(diskBefore) != initialText {
		t.Fatalf("disk file changed before Save: %q err=%v", diskBefore, err)
	}

	// Cursor-only sync from gomacs keeps content untouched.
	br.Buffer().SetCursorPosition(0, 4)
	editor.SyncFromGomacs()
	if editor.Area.GetText() != edited || buffer.view.cursorColumn != 4 {
		t.Fatalf("cursor-only sync changed content or wrong column: content=%q col=%d", editor.Area.GetText(), buffer.view.cursorColumn)
	}

	// Save through existing service/version mechanism persists and clears dirty everywhere.
	editor.Save()
	if buffer.dirty || br.Dirty() || br.Buffer().Dirty {
		t.Fatalf("dirty flags still set after Save: buffer=%v bridge=%v gomacs=%v", buffer.dirty, br.Dirty(), br.Buffer().Dirty)
	}
	diskAfter, err := os.ReadFile(diskPath)
	if err != nil || string(diskAfter) != edited {
		t.Fatalf("Save did not write exact edited content to disk: %q err=%v", diskAfter, err)
	}

	// Host TextArea edits propagate back into gomacs EditorBuffer via SetChangedFunc sync.
	hostEdit := "(defn mine [] 7)\n"
	editor.Area.Replace(0, editor.Area.GetTextLength(), hostEdit)
	if buffer.content != hostEdit || br.Buffer().TextContent() != hostEdit || !br.Dirty() {
		t.Fatalf("host->gomacs sync failed: logic=%q gomacs=%q gomacsDirty=%v", buffer.content, br.Buffer().TextContent(), br.Dirty())
	}
}

func TestLogicGomacsAdapterMultiBufferTabsAndCursorPreservation(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "one.lisp", "(defn a [] 1)\n(abc xxxx)\n(ccc yyyy)\n")
	writeTUILogicFile(t, personalDir, "two.lisp", "(defn b [] 2)\n(defn c [] 3)\n")
	writeTUILogicFile(t, personalDir, "three.lisp", "(defn p [] 9)\n")

	screen := app.ShowLogicSources()
	screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "one.lisp"))
	screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "two.lisp"))
	screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "three.lisp"))
	editor := screen.editor
	mgr := editor.GomacsManager()

	orderedKeys := make([]string, 0, len(screen.buffers.order))
	for _, b := range screen.buffers.order {
		orderedKeys = append(orderedKeys, logicGomacsBufferKey(b))
	}
	if strings.Join(mgr.Keys(), ",") != strings.Join(orderedKeys, ",") {
		t.Fatalf("gomacs tab keys = %v, want host tab order %v", mgr.Keys(), orderedKeys)
	}

	// Active buffer is currently last opened (index 2); switch to first ("one.lisp").
	brOne := mgr.Bridge(orderedKeys[0])
	if brOne == nil {
		t.Fatal("bridge for first buffer missing")
	}
	// Cycle until first buffer active via host switchBuffer.
	for screen.active != screen.buffers.order[0] {
		screen.switchBuffer(1)
	}
	if editor.GomacsManager().ActiveKey() != orderedKeys[0] {
		t.Fatalf("gomacs active key after switch = %q, want %q", mgr.ActiveKey(), orderedKeys[0])
	}

	newDrawnSimulation(t, app, 120, 40)
	// Place cursor at line 2 (index 1) byte column 4 on "(abc xxxx)".
	textOne := editor.Area.GetText()
	offsetOne := byteOffsetOfLine(textOne, 2) + 4
	editor.Area.Select(offsetOne, offsetOne)
	editor.stashBuffer()
	bufferOne := screen.buffers.order[0]
	if bufferOne.view.cursorLine != 1 || bufferOne.view.cursorColumn != 4 {
		t.Fatalf("stashed cursor = (%d,%d), want (1,4)", bufferOne.view.cursorLine, bufferOne.view.cursorColumn)
	}
	if line, col := brOne.Buffer().CursorPosition(); line != 1 || col != 4 {
		t.Fatalf("gomacs cursor after stash = (%d,%d), want (1,4)", line, col)
	}

	// Switch to second buffer and set its own cursor at line 0 byte column 5.
	screen.switchBuffer(1)
	bufferTwo := screen.active
	brTwo := editor.GomacsBridge()
	offsetTwo := byteOffsetOfLine(editor.Area.GetText(), 1) + 5
	newDrawnSimulation(t, app, 120, 40)
	editor.Area.Select(offsetTwo, offsetTwo)
	editor.stashBuffer()
	if bufferTwo.view.cursorColumn != 5 {
		t.Fatalf("second buffer cursor col = %d, want 5", bufferTwo.view.cursorColumn)
	}

	// Switch back to first: its line AND byte column must be restored, not reset.
	screen.switchBuffer(-1)
	if screen.active != bufferOne {
		t.Fatal("switch back did not select first buffer")
	}
	newDrawnSimulation(t, app, 120, 40)
	if bufferOne.view.cursorLine != 1 || bufferOne.view.cursorColumn != 4 || editor.currentAreaByteColumn() != 4 {
		t.Fatalf("first buffer cursor not restored: view=(%d,%d) areaByteCol=%d, want col 4 on line index 1",
			bufferOne.view.cursorLine, bufferOne.view.cursorColumn, editor.currentAreaByteColumn())
	}
	if line, col := brOne.Buffer().CursorPosition(); line != 1 || col != 4 {
		t.Fatalf("active gomacs cursor for first = (%d,%d), want (1,4)", line, col)
	}
	if line, col := brTwo.Buffer().CursorPosition(); line != 0 || col != 5 {
		t.Fatalf("second gomacs bridge cursor was clobbered = (%d,%d), want (0,5)", line, col)
	}
	// Tab-bar/multi-buffer reconciliation after dropping a middle buffer.
	dropKey := logicGomacsBufferKey(bufferTwo)
	screen.buffers.drop(bufferTwo)
	screen.renderTabs()
	if mgr.Bridge(dropKey) != nil {
		t.Fatal("dropped buffer still has bridge in gomacs manager")
	}
	remainingKeys := make([]string, 0, len(screen.buffers.order))
	for _, b := range screen.buffers.order {
		remainingKeys = append(remainingKeys, logicGomacsBufferKey(b))
	}
	if strings.Join(mgr.Keys(), ",") != strings.Join(remainingKeys, ",") {
		t.Fatalf("manager keys after drop = %v, want %v", mgr.Keys(), remainingKeys)
	}
}
