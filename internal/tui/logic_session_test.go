package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestLogicSessionRestoresDirtyBuffersAndCursorAfterRestart(t *testing.T) {
	app, _ := newTestApp(t)
	root := app.Service.Root()
	personalDir := filepath.Join(root, "xdg-user", "tasking", "logic")
	original := "(defn mine [] 1)\n(defn other [] 2)\n"
	writeTUILogicFile(t, personalDir, "mine.lisp", original)
	sources := app.ShowLogicSources()
	editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "mine.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	local := "(defn mine [] 10)\n(defn other [] 20)\n"
	editor.Area.Replace(0, editor.Area.GetTextLength(), local)
	editor.Area.Select(len(local), len(local))
	sources.OpenAt(1)
	sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "mine.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	wantRow, _, _, _ := editor.Area.GetCursor()
	app.flushSession()
	if _, err := os.Stat(state.Path(root)); err != nil {
		t.Fatalf("session state was not written: %v", err)
	}
	external := "(defn external [] 99)\n"
	writeTUILogicFile(t, personalDir, "mine.lisp", external)

	reopenedService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	restored := reopened.ShowLogicSources()
	if reopened.activeLogicEditor == nil || reopened.mode != "logic-editor" {
		t.Fatalf("restart opened mode %q with editor %v", reopened.mode, reopened.activeLogicEditor)
	}
	buffer := restored.active
	if buffer == nil || !buffer.dirty || buffer.content != local || !buffer.externalReload {
		t.Fatalf("restored buffer = %+v, want dirty local content with external marker", buffer)
	}
	newDrawnSimulation(t, reopened, 120, 40)
	if row, _, _, _ := reopened.activeLogicEditor.Area.GetCursor(); row != wantRow {
		t.Fatalf("restored cursor row = %d, want original row %d", row, wantRow)
	}
	if br := reopened.activeLogicEditor.GomacsBridge(); br == nil || br.Buffer().TextContent() != local || !br.Dirty() {
		t.Fatalf("restored gomacs bridge dirty/text mismatch: %+v", br)
	} else if line, _ := br.Buffer().CursorPosition(); line != wantRow {
		t.Fatalf("restored gomacs cursor line = %d, want %d", line, wantRow)
	}
	if _, ok := restored.buffers.byKey[logicBufferKey(logic.LayerBuiltin, "base.lisp")]; !ok {
		t.Fatal("clean built-in buffer was not restored")
	}

	reopened.activeLogicEditor.Save()
	modal, ok := frontPage(t, reopened).(*tview.Modal)
	if !ok || !reopened.Pages.HasPage("logic-external") {
		t.Fatalf("restored dirty save front page = %T, want external conflict", frontPage(t, reopened))
	}
	modal.SetFocus(2)
	pressKey(t, modal, tcell.KeyEnter, 0)
	data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != external {
		t.Fatalf("restored save overwrote external content to %q", data)
	}
}
