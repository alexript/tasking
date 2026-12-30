package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestLogicDeleteConfirmsAndDropsDirtyBuffer(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	original := "(defn mine [] 1)\n"
	dirty := "(defn mine [] 2)\n"
	writeTUILogicFile(t, personalDir, "mine.lisp", original)
	writeTUILogicFile(t, personalDir, "keep.lisp", "(defn keep [] 1)\n")
	sources := app.ShowLogicSources()
	index := personalLogicEntryIndex(t, sources, "mine.lisp")
	editor := sources.OpenEditorAt(index)
	simulation := newDrawnSimulation(t, app, 120, 40)
	editor.Area.Replace(0, editor.Area.GetTextLength(), dirty)
	editor.Close()
	if sources.buffers.byKey[logicBufferKey(logic.LayerPersonal, "mine.lisp")] == nil {
		t.Fatal("expected open buffer before delete")
	}
	sources.List.SetCurrentItem(index)

	if hints := app.Actions.HintsFor("logic"); !strings.Contains(hints, "D") || !strings.Contains(hints, "Delete logic source") {
		t.Fatalf("logic hints do not advertise D delete: %q", hints)
	}

	// Enter on the default button cancels because Cancel is focused first.
	pressKey(t, sources.Layout, tcell.KeyRune, 'D')
	if !app.Pages.HasPage("logic-delete-confirm") || app.mode != "logic" {
		t.Fatalf("after D pages/mode = confirm %v, mode %q", app.Pages.HasPage("logic-delete-confirm"), app.mode)
	}
	confirmModal, ok := frontPage(t, app).(*tview.Modal)
	if !ok {
		t.Fatalf("front page = %T, want modal", frontPage(t, app))
	}
	simulation = newDrawnSimulation(t, app, 120, 40)
	if content := strings.Join(strings.Fields(strings.NewReplacer("║", " ", "═", " ").Replace(simulationText(simulation, 120, 40))), " "); !strings.Contains(content, "Delete logic source mine.lisp from the Personal layer?") {
		t.Fatalf("confirmation modal text missing:\n%s", content)
	}
	pressKey(t, confirmModal, tcell.KeyEnter, 0)
	if app.Pages.HasPage("logic-delete-confirm") || app.mode != "logic" {
		t.Fatalf("default Enter did not cancel modal: mode %q", app.mode)
	}
	if _, err := os.Stat(filepath.Join(personalDir, "mine.lisp")); err != nil {
		t.Fatalf("default Enter deleted the file: %v", err)
	}

	// Escape cancels without touching disk or buffer.
	pressKey(t, sources.Layout, tcell.KeyRune, 'D')
	pressKey(t, frontPage(t, app), tcell.KeyEscape, 0)
	if app.Pages.HasPage("logic-delete-confirm") || app.mode != "logic" {
		t.Fatalf("Esc did not close confirmation: mode %q", app.mode)
	}
	if _, err := os.Stat(filepath.Join(personalDir, "mine.lisp")); err != nil {
		t.Fatalf("Esc deleted the file: %v", err)
	}
	if sources.buffers.byKey[logicBufferKey(logic.LayerPersonal, "mine.lisp")] == nil {
		t.Fatal("Esc dropped the open buffer")
	}

	// Confirm deletes from disk, drops dirty buffer and updates session/list.
	sources.List.SetCurrentItem(index)
	pressKey(t, sources.Layout, tcell.KeyRune, 'D')
	dialogModal, ok := frontPage(t, app).(*tview.Modal)
	if !ok {
		t.Fatalf("front page = %T, want modal", frontPage(t, app))
	}
	dialogModal.SetFocus(0)
	pressKey(t, dialogModal, tcell.KeyEnter, 0)

	if _, err := os.Stat(filepath.Join(personalDir, "mine.lisp")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("personal source still exists after confirm: %v", err)
	}
	if _, err := app.Service.ReadLogicSource(logic.LayerPersonal, "mine.lisp"); err == nil {
		t.Fatal("ReadLogicSource still returns deleted source")
	}
	if sources.buffers.byKey[logicBufferKey(logic.LayerPersonal, "mine.lisp")] != nil {
		t.Fatal("deleted file buffer still present in buffer set")
	}
	for _, buffer := range sources.buffers.order {
		if buffer.name == "mine.lisp" {
			t.Fatal("deleted file still in buffer order list")
		}
	}
	app.sessionMu.Lock()
	for _, item := range app.Session.LogicBuffers {
		if item.Name == "mine.lisp" && item.Layer == logic.LayerPersonal.String() {
			app.sessionMu.Unlock()
			t.Fatal("session still remembers deleted buffer")
		}
	}
	app.sessionMu.Unlock()
	for _, entry := range sources.entries {
		if !entry.header && entry.file.Layer == logic.LayerPersonal && entry.file.Name == "mine.lisp" {
			t.Fatal("refreshed list still contains deleted source")
		}
	}
	if app.mode != "logic" || app.Pages.HasPage("logic-delete-confirm") {
		t.Fatalf("after delete mode/page = %q / %v", app.mode, app.Pages.HasPage("logic-delete-confirm"))
	}
	if sources.List.GetCurrentItem() < 0 || sources.entries[sources.List.GetCurrentItem()].header {
		t.Fatalf("selection after delete is not on a file: %d", sources.List.GetCurrentItem())
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "deleted mine.lisp") {
		t.Fatalf("delete status = %q", status)
	}
	if data, err := os.ReadFile(filepath.Join(personalDir, "keep.lisp")); err != nil || string(data) != "(defn keep [] 1)\n" {
		t.Fatalf("unrelated personal file touched = %q, err = %v", data, err)
	}
}

func TestLogicDeleteActiveBufferAndProjectSelection(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, _ := newTestApp(t)
			projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
			writeTUILogicFile(t, projectDir, "zeta.lisp", "(defn zeta [] 1)\n")
			sources := app.ShowLogicSources()
			index := projectIndexOf(t, sources, "zeta.lisp")
			sources.List.SetCurrentItem(index)
			viewer := sources.OpenAt(index)
			if viewer == nil || sources.active == nil || sources.active.name != "zeta.lisp" {
				t.Fatal("viewer did not activate zeta buffer")
			}
			app.Pages.SwitchToPage("logic")
			sources.List.SetCurrentItem(index)

			dialog := sources.ShowDeleteConfirm()
			if dialog == nil {
				t.Fatal("ShowDeleteConfirm returned nil for project file")
			}
			simulation := newDrawnSimulation(t, app, size.width, size.height)
			if content := strings.Join(strings.Fields(strings.NewReplacer("║", " ", "═", " ").Replace(simulationText(simulation, size.width, size.height))), " "); !strings.Contains(content, "Delete logic source zeta.lisp from the Project layer?") {
				t.Fatalf("%dx%d modal text missing:\n%s", size.width, size.height, content)
			}
			dialog.finish(true)

			if _, err := os.Stat(filepath.Join(projectDir, "zeta.lisp")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("project file still exists: %v", err)
			}
			if sources.active != nil && sources.active.name == "zeta.lisp" {
				t.Fatal("active buffer still points to deleted source")
			}
			for _, entry := range sources.entries {
				if !entry.header && entry.file.Name == "zeta.lisp" {
					t.Fatal("project list still shows deleted file")
				}
			}
		})
	}
}

func TestLogicDeleteBuiltInRejectedAndMissingSourceError(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "gone.lisp", "(defn gone [] 1)\n")
	sources := app.ShowLogicSources()

	sources.List.SetCurrentItem(1)
	if sources.entries[1].header || sources.entries[1].file.Layer != logic.LayerBuiltin {
		sources.List.SetCurrentItem(0)
		sources.keepSelectionOnFiles()
	}
	builtinIndex := sources.List.GetCurrentItem()
	builtinFile := sources.entries[builtinIndex].file
	pressKey(t, sources.Layout, tcell.KeyRune, 'D')
	if app.Pages.HasPage("logic-delete-confirm") || app.mode != "logic" {
		t.Fatalf("built-in delete opened confirmation: mode %q", app.mode)
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "Built-in sources are read-only") {
		t.Fatalf("built-in delete status = %q", status)
	}
	if _, err := app.Service.ReadLogicSource(logic.LayerBuiltin, builtinFile.Name); err != nil {
		t.Fatalf("built-in source unreadable after rejected delete: %v", err)
	}

	sources.List.SetCurrentItem(personalLogicEntryIndex(t, sources, "gone.lisp"))
	pressKey(t, sources.Layout, tcell.KeyRune, 'D')
	if !app.Pages.HasPage("logic-delete-confirm") {
		t.Fatal("personal delete confirmation not open")
	}
	if err := os.Remove(filepath.Join(personalDir, "gone.lisp")); err != nil {
		t.Fatal(err)
	}
	confirmLogicDelete(t, app)
	if app.Pages.HasPage("logic-delete-confirm") || app.mode != "logic" {
		t.Fatalf("failed delete left modal open: mode %q", app.mode)
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "Error") || !strings.Contains(status, "gone.lisp") {
		t.Fatalf("missing-source error status = %q", status)
	}
	for _, entry := range sources.entries {
		if !entry.header && entry.file.Layer == logic.LayerPersonal && entry.file.Name == "gone.lisp" {
			t.Fatal("list not refreshed after failed delete of missing file")
		}
	}
}

func confirmLogicDelete(t *testing.T, app *App) {
	t.Helper()
	modal, ok := frontPage(t, app).(*tview.Modal)
	if !ok {
		t.Fatalf("confirmation page = %T, want modal", frontPage(t, app))
	}
	modal.SetFocus(0)
	pressKey(t, modal, tcell.KeyEnter, 0)
}
