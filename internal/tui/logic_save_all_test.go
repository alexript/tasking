package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/logic"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestLogicSaveAllWritesDirtyBuffersAndReloadsOnce(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "first.lisp", "(defn firstValue [] 1)\n")
	writeTUILogicFile(t, personalDir, "second.lisp", "(defn secondValue [] 2)\n")
	writeTUILogicFile(t, personalDir, "third.lisp", "(defn thirdValue [] 3)\n")
	sources := app.ShowLogicSources()
	editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "first.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	editor.Area.Replace(0, editor.Area.GetTextLength(), "(defn firstValue [] 10)\n")
	sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "second.lisp"))
	editor.Area.Replace(0, editor.Area.GetTextLength(), "(defn secondValue [] 20)\n")
	sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "third.lisp"))

	reloads := make(chan struct{}, 2)
	app.queueUpdate = func(update func()) {
		update()
		reloads <- struct{}{}
	}
	saveAll := func() {
		editor.layout.InputHandler()(tcell.NewEventKey(tcell.KeyCtrlS, 0, tcell.ModShift), func(tview.Primitive) {})
	}
	saveAll()
	select {
	case <-reloads:
	case <-time.After(5 * time.Second):
		t.Fatalf("Save All did not reload the logic layers; status = %q, buffers = %+v", app.Status.GetText(false), sources.buffers.order)
	}
	for name, want := range map[string]string{
		"first.lisp":  "(defn firstValue [] 10)\n",
		"second.lisp": "(defn secondValue [] 20)\n",
		"third.lisp":  "(defn thirdValue [] 3)\n",
	} {
		data, err := os.ReadFile(filepath.Join(personalDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != want {
			t.Errorf("%s = %q, want %q", name, data, want)
		}
	}
	for _, buffer := range sources.buffers.order {
		if buffer.dirty {
			t.Errorf("buffer %s remains dirty after Save All", buffer.name)
		}
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "2") {
		t.Fatalf("Save All status = %q, want saved buffer count", status)
	}

	saveAll()
	select {
	case <-reloads:
		t.Fatal("Save All reloaded with no dirty buffers")
	case <-time.After(50 * time.Millisecond):
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "No logic buffers to save") {
		t.Fatalf("no-dirty status = %q", status)
	}
	if _, ok := sources.buffers.byKey[logicBufferKey(logic.LayerPersonal, "third.lisp")]; !ok {
		t.Fatal("clean buffer was removed by Save All")
	}
}
