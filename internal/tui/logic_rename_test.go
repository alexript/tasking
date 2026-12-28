package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestLogicRenameFormConfirmsAndPreservesDirtyBuffer(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	original := "(defn mine [] 1)\n"
	dirty := "(defn mine [] 2)\n"
	writeTUILogicFile(t, personalDir, "mine.lisp", original)
	sources := app.ShowLogicSources()
	index := personalLogicEntryIndex(t, sources, "mine.lisp")
	editor := sources.OpenEditorAt(index)
	newDrawnSimulation(t, app, 120, 40)
	editor.Area.Replace(0, editor.Area.GetTextLength(), dirty)
	editor.Close()
	sources.List.SetCurrentItem(index)

	pressKey(t, sources.Layout, tcell.KeyRune, 'R')
	form := sources.ShowRenameForm()
	if form == nil || app.mode != "logic-rename" {
		t.Fatalf("rename form = %v, mode = %q", form, app.mode)
	}
	if form.name.GetText() != "mine.lisp" {
		t.Fatalf("initial name = %q, want mine.lisp", form.name.GetText())
	}
	form.name.SetText("renamed")
	form.submit()
	if !app.Pages.HasPage("logic-rename-confirm") {
		t.Fatal("rename did not open the confirmation")
	}
	simulation := newDrawnSimulation(t, app, 120, 40)
	content := simulationText(simulation, 120, 40)
	if !strings.Contains(content, "Rename mine.lisp to renamed.lisp") || app.mode != "logic-rename" {
		t.Fatalf("confirmation content/mode = %q / %q", content, app.mode)
	}
	if _, err := os.Stat(filepath.Join(personalDir, "renamed.lisp")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("file renamed before confirmation: %v", err)
	}
	pressKey(t, frontPage(t, app), tcell.KeyEscape, 0)
	if app.mode != "logic-rename" || !app.Pages.HasPage("logic-rename") {
		t.Fatalf("confirmation cancel left mode %q", app.mode)
	}
	pressKey(t, form.Form, tcell.KeyEscape, 0)
	if app.mode != "logic" || app.Pages.HasPage("logic-rename") {
		t.Fatalf("form cancel left mode %q", app.mode)
	}
	if data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp")); err != nil || string(data) != original {
		t.Fatalf("source after cancellation = %q, err = %v", data, err)
	}

	sources.List.SetCurrentItem(index)
	pressKey(t, sources.Layout, tcell.KeyRune, 'R')
	form = sources.ShowRenameForm()
	form.name.SetText("renamed")
	form.submit()
	modal, ok := frontPage(t, app).(*tview.Modal)
	if !ok {
		t.Fatalf("confirmation page = %T, want modal", frontPage(t, app))
	}
	modal.SetFocus(0)
	pressKey(t, modal, tcell.KeyEnter, 0)

	if _, err := os.Stat(filepath.Join(personalDir, "mine.lisp")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old source still exists: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(personalDir, "renamed.lisp")); err != nil || string(data) != original {
		t.Fatalf("renamed disk content = %q, err = %v", data, original)
	}
	buffer := sources.buffers.byKey[logicBufferKey(logic.LayerPersonal, "renamed.lisp")]
	if buffer == nil || !buffer.dirty || buffer.content != dirty || buffer.savedContent != original {
		t.Fatalf("renamed buffer = %+v, want preserved dirty edits", buffer)
	}
	if sources.buffers.byKey[logicBufferKey(logic.LayerPersonal, "mine.lisp")] != nil {
		t.Fatal("old buffer key remains after rename")
	}
	if app.mode != "logic" || sources.entries[sources.List.GetCurrentItem()].file.Name != "renamed.lisp" {
		t.Fatalf("after rename mode/index = %q/%d", app.mode, sources.List.GetCurrentItem())
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "renamed mine.lisp to renamed.lisp") {
		t.Fatalf("rename status = %q", status)
	}
}

func TestLogicRenameFormRenamesProjectFile(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "old.lisp", "(defn projectRule [] 1)\n")
	sources := app.ShowLogicSources()
	sources.List.SetCurrentItem(projectIndexOf(t, sources, "old.lisp"))

	pressKey(t, sources.Layout, tcell.KeyRune, 'R')
	form := sources.ShowRenameForm()
	form.name.SetText("new.lisp")
	form.submit()
	confirmLogicRename(t, app)

	if _, err := os.Stat(filepath.Join(projectDir, "old.lisp")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old project source still exists: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(projectDir, "new.lisp")); err != nil || string(data) != "(defn projectRule [] 1)\n" {
		t.Fatalf("project source after rename = %q, err = %v", data, err)
	}
}

func TestLogicRenameFormConflictKeepsBothFiles(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "old.lisp", "old\n")
	writeTUILogicFile(t, personalDir, "target.lisp", "target\n")
	sources := app.ShowLogicSources()
	sources.List.SetCurrentItem(personalLogicEntryIndex(t, sources, "old.lisp"))
	form := sources.ShowRenameForm()
	form.name.SetText("target.lisp")
	form.submit()
	confirmLogicRename(t, app)

	if app.mode != "logic-rename" || !app.Pages.HasPage("logic-rename") || app.Pages.HasPage("logic-rename-confirm") {
		t.Fatalf("conflict left mode/pages = %q, rename=%v confirm=%v", app.mode, app.Pages.HasPage("logic-rename"), app.Pages.HasPage("logic-rename-confirm"))
	}
	for name, want := range map[string]string{"old.lisp": "old\n", "target.lisp": "target\n"} {
		if data, err := os.ReadFile(filepath.Join(personalDir, name)); err != nil || string(data) != want {
			t.Fatalf("file %s after conflict = %q, err = %v", name, data, err)
		}
	}
}

func TestLogicRenameFormRequiresName(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "content\n")
	sources := app.ShowLogicSources()
	sources.List.SetCurrentItem(personalLogicEntryIndex(t, sources, "mine.lisp"))
	form := sources.ShowRenameForm()
	form.name.SetText("  ")
	form.submit()
	if app.Pages.HasPage("logic-rename-confirm") {
		t.Fatal("empty name opened the confirmation")
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "File name is required") {
		t.Fatalf("empty-name status = %q", status)
	}
}

func TestLogicRenameBuiltInSourceRejected(t *testing.T) {
	app, _ := newTestApp(t)
	sources := app.ShowLogicSources()
	sources.List.SetCurrentItem(1)
	pressKey(t, sources.Layout, tcell.KeyRune, 'R')
	if app.Pages.HasPage("logic-rename") || app.mode != "logic" {
		t.Fatalf("built-in rename opened mode %q", app.mode)
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "Built-in sources are read-only") {
		t.Fatalf("built-in rename status = %q", status)
	}
	if _, err := app.Service.ReadLogicSource(logic.LayerBuiltin, logic.BuiltinSources()[0].Name); err != nil {
		t.Fatalf("built-in source changed: %v", err)
	}
}

func confirmLogicRename(t *testing.T, app *App) {
	t.Helper()
	modal, ok := frontPage(t, app).(*tview.Modal)
	if !ok {
		t.Fatalf("confirmation page = %T, want modal", frontPage(t, app))
	}
	modal.SetFocus(0)
	pressKey(t, modal, tcell.KeyEnter, 0)
}
