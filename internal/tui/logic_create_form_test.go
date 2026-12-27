package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestLogicCreateFormCreatesPersonalFileWithHooksTemplate(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")

	screen := app.ShowLogicSources()
	form := screen.ShowCreateForm()
	form.name.SetText("mine")
	// layer: personal (default), template: hook stubs (index 1)
	form.template.SetCurrentOption(1)
	if err := form.create(); err != nil {
		t.Fatalf("create: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
	if err != nil {
		t.Fatalf("created file not written: %v", err)
	}
	if string(data) != logic.HookTemplate() {
		t.Fatalf("created content = %q, want the hook template", data)
	}

	// The new personal file opens in the editor.
	if app.activeLogicEditor == nil {
		t.Fatal("created personal file did not open in the editor")
	}
	if app.activeLogicEditor.buffer.name != "mine.lisp" {
		t.Fatalf("editor buffer = %q, want mine.lisp", app.activeLogicEditor.buffer.name)
	}
	if !strings.Contains(app.activeLogicEditor.Area.GetText(), "readinessRule") {
		t.Fatal("editor does not show the hook template")
	}

	// The sources list refreshed and includes the new file.
	found := false
	for _, entry := range screen.entries {
		if !entry.header && entry.file.Layer == logic.LayerPersonal && entry.file.Name == "mine.lisp" {
			found = true
		}
	}
	if !found {
		t.Fatal("sources list misses the created file")
	}
}

func TestLogicCreateFormCreatesEmptyProjectFile(t *testing.T) {
	app, _ := newTestApp(t)
	screen := app.ShowLogicSources()
	form := screen.ShowCreateForm()
	form.name.SetText("rules.lisp")
	form.layer.SetCurrentOption(1) // project
	if err := form.create(); err != nil {
		t.Fatalf("create: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName, "rules.lisp"))
	if err != nil {
		t.Fatalf("created project file not written: %v", err)
	}
	if len(data) != 0 {
		t.Fatalf("project content = %q, want empty", data)
	}
	// The new project file opens in the editor like a personal one.
	if app.mode != "logic-editor" || app.activeLogicEditor == nil {
		t.Fatalf("mode = %q, want logic-editor", app.mode)
	}
	if app.activeLogicEditor.buffer.layer != logic.LayerProject || app.activeLogicEditor.buffer.name != "rules.lisp" {
		t.Fatalf("editor buffer = %s/%s, want project/rules.lisp", app.activeLogicEditor.buffer.layer, app.activeLogicEditor.buffer.name)
	}
}

func TestLogicCreateFormRejectsEmptyNameAndKeepsForm(t *testing.T) {
	app, _ := newTestApp(t)
	screen := app.ShowLogicSources()
	form := screen.ShowCreateForm()
	if err := form.create(); err == nil {
		t.Fatal("empty name: expected an error")
	}
	// The form stays open so the error can be corrected.
	_, front := app.Pages.GetFrontPage()
	if _, ok := front.(*focusedForm); !ok {
		t.Fatalf("front page = %T, want the create form", front)
	}
}

func TestLogicCreateFormConflictReportsError(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")

	screen := app.ShowLogicSources()
	form := screen.ShowCreateForm()
	form.name.SetText("mine.lisp")
	if err := form.create(); err == nil {
		t.Fatal("create over an existing file: expected an error")
	}
	data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "(defn mine [] 1)\n" {
		t.Fatalf("existing file overwritten: %q", data)
	}
}

func TestLogicCreateFormCancelReturnsToSources(t *testing.T) {
	app, _ := newTestApp(t)
	screen := app.ShowLogicSources()
	form := screen.ShowCreateForm()
	pressKey(t, form.Form, tcell.KeyEscape, 0)
	if app.mode != "logic" {
		t.Fatalf("mode after cancel = %q, want logic", app.mode)
	}
}
