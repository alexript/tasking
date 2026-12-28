package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestLogicDiagnosticsFiltersAndReloads(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, personalDir, "personal-broken.lisp", "(defn personalBroken [])\n")
	writeTUILogicFile(t, projectDir, "project-broken.lisp", "(defn projectBroken [])\n")
	writeTUILogicFile(t, projectDir, "runtime.lisp", "(defn failing [] (missingPrimitive))\n")
	app.Service.ReloadLogic()
	if _, err := app.Service.CallLogicHook("failing"); err == nil {
		t.Fatal("failing hook returned no error")
	}

	sources := app.ShowLogicSources()
	pressKey(t, sources.Layout, tcell.KeyRune, 'd')
	screen := app.activeLogicDiagnostics
	if screen == nil {
		t.Fatal("d did not open logic diagnostics")
	}
	if app.mode != "logic-diagnostics" || len(screen.diagnostics) != 3 {
		t.Fatalf("mode = %q, diagnostics = %#v", app.mode, screen.diagnostics)
	}

	simulation := newDrawnSimulation(t, app, 160, 35)
	content := simulationText(simulation, 160, 35)
	for _, wanted := range []string{"Logic diagnostics", "Severity", "Category", "personal-broken.lisp", "project-broken.lisp", "failing", "runtime"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("logic diagnostics does not contain %q:\n%s", wanted, content)
		}
	}

	pressKey(t, screen.Layout, tcell.KeyRune, 'f')
	if got := screen.Table.GetCell(1, 0).Text; got != "(no logic diagnostics)" {
		t.Fatalf("built-in filter = %q, want empty", got)
	}
	pressKey(t, screen.Layout, tcell.KeyRune, 'f')
	if got := screen.Table.GetCell(1, 3).Text; got != "personal-broken.lisp" {
		t.Fatalf("personal filter subject = %q", got)
	}
	if got := screen.Table.GetCell(2, 0).Text; got != "" {
		t.Fatalf("personal filter has an extra row: %q", got)
	}
	pressKey(t, screen.Layout, tcell.KeyRune, 'f')
	if got := screen.Table.GetCell(1, 3).Text; got != "project-broken.lisp" {
		t.Fatalf("project filter subject = %q", got)
	}
	if got := screen.Table.GetCell(2, 0).Text; got != "" {
		t.Fatalf("project filter leaked runtime diagnostics: %q", got)
	}
	pressKey(t, screen.Layout, tcell.KeyRune, 'f')
	if got := screen.Table.GetCell(3, 1).Text; got != "runtime" {
		t.Fatalf("runtime row after wrapping the filter = %q", got)
	}

	writeTUILogicFile(t, personalDir, "personal-broken.lisp", "(defn personalBroken [] 1)\n")
	writeTUILogicFile(t, projectDir, "project-broken.lisp", "(defn projectBroken [] 2)\n")
	done := make(chan struct{})
	app.queueUpdate = func(update func()) {
		update()
		close(done)
	}
	pressKey(t, screen.Layout, tcell.KeyRune, 'r')
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("logic diagnostics reload did not finish")
	}
	if len(screen.diagnostics) != 0 || screen.Table.GetCell(1, 0).Text != "(no logic diagnostics)" {
		t.Fatalf("diagnostics after repair = %#v", screen.diagnostics)
	}

	pressKey(t, screen.Layout, tcell.KeyEscape, 0)
	if app.mode != "logic" || app.activeLogicDiagnostics != nil {
		t.Fatalf("after close: mode = %q, screen = %v", app.mode, app.activeLogicDiagnostics)
	}
}

func TestLogicDiagnosticsOpenSelectedSource(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, personalDir, "personal-broken.lisp", "(defn personalBroken [])\n")
	writeTUILogicFile(t, projectDir, "project-broken.lisp", "(defn projectBroken [])\n")

	sources := app.ShowLogicSources()
	screen := app.ShowLogicDiagnostics()
	screen.Table.Select(1, 0)
	pressKey(t, screen.Layout, tcell.KeyEnter, 0)
	if app.mode != "logic-editor" || sources.active == nil || sources.active.name != "personal-broken.lisp" {
		t.Fatalf("personal diagnostic opened mode %q, buffer %+v; want personal editor", app.mode, sources.active)
	}

	screen = app.ShowLogicDiagnostics()
	screen.Table.Select(2, 0)
	pressKey(t, screen.Layout, tcell.KeyEnter, 0)
	if app.mode != "logic-file" || sources.active == nil || sources.active.name != "project-broken.lisp" {
		t.Fatalf("project diagnostic opened mode %q, buffer %+v; want project viewer", app.mode, sources.active)
	}
}

func TestLogicDiagnosticsRendersWarning(t *testing.T) {
	app, _ := newTestApp(t)
	app.ShowLogicSources()
	screen := app.ShowLogicDiagnostics()
	screen.diagnostics = []service.LogicDiagnostic{{
		Severity: service.LogicDiagnosticWarning, Category: service.LogicDiagnosticRuntime,
		Definition: "readinessRule", Position: "__main:7", Message: "deprecated primitive",
	}}
	screen.render()
	got := screen.Table.GetCell(1, 0)
	foreground, _, _ := got.Style.Decompose()
	if got.Text != "warning" || foreground != app.ColorTheme.Highlight {
		t.Fatalf("warning cell = %q, color %v", got.Text, foreground)
	}
	if got := screen.Table.GetCell(1, 3).Text; got != "readinessRule" {
		t.Fatalf("warning subject = %q", got)
	}
}
