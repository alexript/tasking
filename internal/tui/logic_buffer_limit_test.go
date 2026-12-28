package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
)

func TestLogicBufferLimitEvictsCleanAndPreservesDirtyBuffers(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	for index := 0; index < maxLogicBuffers+1; index++ {
		writeTUILogicFile(t, personalDir, fmt.Sprintf("f%02d.lisp", index), fmt.Sprintf("(defn value [] %d)\n", index))
	}
	sources := app.ShowLogicSources()
	if viewer := sources.OpenAt(1); viewer == nil {
		t.Fatal("initial built-in viewer did not open")
	}
	for index := 0; index < maxLogicBuffers-1; index++ {
		name := fmt.Sprintf("f%02d.lisp", index)
		if editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, name)); editor == nil {
			t.Fatalf("open %s before the limit", name)
		}
	}
	if got := len(sources.buffers.order); got != maxLogicBuffers {
		t.Fatalf("open buffers = %d, want %d", got, maxLogicBuffers)
	}
	dirty := sources.buffers.byKey[logicBufferKey(logic.LayerPersonal, "f00.lisp")]
	dirty.content = "local unsaved"
	dirty.dirty = true

	name := fmt.Sprintf("f%02d.lisp", maxLogicBuffers-1)
	if editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, name)); editor == nil {
		t.Fatal("clean buffer was not evicted for a new file")
	}
	if got := len(sources.buffers.order); got != maxLogicBuffers {
		t.Fatalf("buffers after eviction = %d, want %d", got, maxLogicBuffers)
	}
	if _, exists := sources.buffers.byKey[logicBufferKey(logic.LayerBuiltin, "base.lisp")]; exists {
		t.Fatal("oldest clean built-in buffer was not evicted")
	}
	if got := sources.buffers.byKey[logicBufferKey(logic.LayerPersonal, "f00.lisp")]; got != dirty || got.content != "local unsaved" {
		t.Fatalf("dirty buffer changed during eviction: %+v", got)
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "16") || !strings.Contains(status, "base.lisp") {
		t.Fatalf("eviction status = %q, want limit and file name", status)
	}

	for _, buffer := range sources.buffers.order {
		buffer.dirty = true
	}
	rejectedName := fmt.Sprintf("f%02d.lisp", maxLogicBuffers)
	if editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, rejectedName)); editor != nil {
		t.Fatal("new buffer opened while every existing buffer was dirty")
	}
	if got := len(sources.buffers.order); got != maxLogicBuffers {
		t.Fatalf("buffers after dirty-limit rejection = %d, want %d", got, maxLogicBuffers)
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "16") || !strings.Contains(status, rejectedName) {
		t.Fatalf("dirty-limit status = %q, want limit and rejected file", status)
	}
	newDrawnSimulation(t, app, 120, 40)
	if editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "f00.lisp")); editor == nil {
		t.Fatal("existing dirty buffer cannot be reopened at the limit")
	}
	if dirty.content != "local unsaved" {
		t.Fatalf("dirty content after limit operations = %q", dirty.content)
	}
}
