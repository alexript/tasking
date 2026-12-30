package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func pressFormButton(form *focusedForm, index int) {
	form.GetButton(index).InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
}

func confirmModalFront(app *App, t *testing.T) {
	t.Helper()
	page, modal := app.Pages.GetFrontPage()
	if modal == nil {
		t.Fatalf("no modal page open (front %s)", page)
	}
	modal.InputHandler()(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone), func(tview.Primitive) {})
	modal.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
}

func TestLogicConflictFormsKeepInputAndDiagnosticsStayFresh(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, _ := newTestApp(t)
			simulation := tcell.NewSimulationScreen("UTF-8")
			if err := simulation.Init(); err != nil {
				t.Fatal(err)
			}
			defer simulation.Fini()
			simulation.SetSize(size.width, size.height)
			colors := app.ColorTheme

			if _, err := app.Service.CreateLogicSource(logic.LayerPersonal, "mine.lisp", "(defn mine [] 1)\n"); err != nil {
				t.Fatal(err)
			}
			if _, err := app.Service.CreateLogicSource(logic.LayerPersonal, "other.lisp", "(defn other [] 2)\n"); err != nil {
				t.Fatal(err)
			}

			sources := app.ShowLogicSources()
			createForm := sources.ShowCreateForm()
			createForm.name.SetText("mine")
			pressFormButton(createForm.Form, 0)
			if app.frontPage() != "logic-create" {
				t.Fatalf("create form closed on name conflict: front page %s", app.frontPage())
			}
			if status := app.Status.GetText(false); !strings.Contains(status, "already exists") || !strings.Contains(status, "personal") {
				t.Fatalf("create conflict status text = %q", status)
			}
			personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
			if data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp")); err != nil || string(data) != "(defn mine [] 1)\n" {
				t.Fatalf("mine.lisp overwritten on conflict: %q %v", data, err)
			}
			for draw := 0; draw < 2; draw++ {
				simulation.Clear()
				createForm.Form.SetRect(0, 0, size.width, size.height)
				createForm.Form.Draw(simulation)
				simulation.Show()
				requireLabelColor(t, simulation, createForm.Form, createForm.name, colors.Error)
			}
			createForm.cancel()

			// Intra-layer duplicate definition via TUI file copy ('c' in viewer) is rejected with explanation.
			if _, err := app.Service.CreateLogicSource(logic.LayerPersonal, "existing-base.lisp", "(defn logicMin [a b] a)\n"); err != nil {
				t.Fatal(err)
			}
			sources.Refresh()
			sources.selectLogicFile(logic.LayerBuiltin, "base.lisp")
			sources.OpenEntry(sources.List.GetCurrentItem())
			if sources.viewer == nil {
				t.Fatal("builtin base.lisp did not open in viewer")
			}
			sources.copyViewerSource()
			if status := app.Status.GetText(false); !strings.Contains(status, "logicMin") || !strings.Contains(status, "already exists") || !strings.Contains(status, "personal") {
				t.Fatalf("copy definition conflict status text = %q", status)
			}
			if _, err := os.Stat(filepath.Join(personalDir, "base.lisp")); !os.IsNotExist(err) {
				t.Fatalf("conflicting copied base.lisp was written to personal: %v", err)
			}
			if data, err := os.ReadFile(filepath.Join(personalDir, "existing-base.lisp")); err != nil || string(data) != "(defn logicMin [a b] a)\n" {
				t.Fatalf("existing-base.lisp changed after copy conflict: %q %v", data, err)
			}
			simulation.Clear()
			sources.Layout.SetRect(0, 0, size.width, size.height)
			app.Layout().SetRect(0, 0, size.width, size.height)
			app.Layout().Draw(simulation)
			simulation.Show()

			// Rename to an existing personal name via form -> modal confirmation.
			sources.Refresh()
			sources.selectLogicFile(logic.LayerPersonal, "mine.lisp")
			renameForm := sources.ShowRenameForm()
			if renameForm == nil {
				t.Fatal("rename form did not open for mine.lisp")
			}
			renameForm.name.SetText("other")
			renameForm.submit()
			if app.frontPage() != "logic-rename-confirm" {
				t.Fatalf("rename confirmation modal did not open: %s", app.frontPage())
			}
			confirmModalFront(app, t)
			if app.frontPage() != "logic-rename" {
				t.Fatalf("rename form did not stay open after conflict: %s", app.frontPage())
			}
			if status := app.Status.GetText(false); !strings.Contains(status, "other.lisp") || !strings.Contains(status, "already exists") {
				t.Fatalf("rename conflict status text = %q", status)
			}
			for draw := 0; draw < 2; draw++ {
				simulation.Clear()
				renameForm.Form.SetRect(0, 0, size.width, size.height)
				renameForm.Form.Draw(simulation)
				simulation.Show()
				requireLabelColor(t, simulation, renameForm.Form, renameForm.name, colors.Error)
			}
			for _, file := range []struct{ name, want string }{{"mine.lisp", "(defn mine [] 1)\n"}, {"other.lisp", "(defn other [] 2)\n"}} {
				if data, err := os.ReadFile(filepath.Join(personalDir, file.name)); err != nil || string(data) != file.want {
					t.Fatalf("%s changed after rename conflict: %q %v", file.name, data, err)
				}
			}
			renameForm.cancel()
		})
	}
}

func TestLogicDiagnosticsTrackRenamedAndDeletedBrokenSources(t *testing.T) {
	app, _ := newTestApp(t)
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)

	projectDir := filepath.Join(app.Service.Root(), ".tasking", "logic")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	badPath := filepath.Join(projectDir, "broken-op.lisp")
	if err := os.WriteFile(badPath, []byte("(defn broken [x]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	app.Service.ReloadLogic()

	diag := app.ShowLogicDiagnostics()
	simulation.Clear()
	diag.Layout.SetRect(0, 0, 120, 40)
	diag.Layout.Draw(simulation)
	simulation.Show()
	text := simulationText(simulation, 120, 40)
	if !strings.Contains(text, "broken-op.lisp") {
		t.Fatalf("diagnostics screen does not show broken-op.lisp error:\n%s", text)
	}
	diag.Close()

	// Rename the broken source through the TUI modal flow.
	sources := app.ShowLogicSources()
	sources.selectLogicFile(logic.LayerProject, "broken-op.lisp")
	renameForm := sources.ShowRenameForm()
	if renameForm == nil {
		t.Fatal("rename form did not open for project broken file")
	}
	renameForm.name.SetText("renamed-broken.lisp")
	renameForm.submit()
	confirmModalFront(app, t)
	if _, err := os.Stat(filepath.Join(projectDir, "renamed-broken.lisp")); err != nil {
		t.Fatalf("renamed broken file missing on disk: %v", err)
	}
	if _, err := os.Stat(badPath); !os.IsNotExist(err) {
		t.Fatalf("old broken file still on disk: %v", err)
	}

	diag = app.ShowLogicDiagnostics()
	simulation.Clear()
	diag.Layout.SetRect(0, 0, 120, 40)
	diag.Layout.Draw(simulation)
	simulation.Show()
	text = simulationText(simulation, 120, 40)
	if !strings.Contains(text, "renamed-broken.lisp") || strings.Contains(text, "broken-op.lisp") {
		t.Fatalf("diagnostics after rename mismatch:\n%s", text)
	}
	diag.Close()

	// Delete the broken source via D confirmation modal and verify diagnostics clear it.
	sources.Refresh()
	sources.selectLogicFile(logic.LayerProject, "renamed-broken.lisp")
	dialog := sources.ShowDeleteConfirm()
	if dialog == nil {
		t.Fatal("delete confirmation did not open")
	}
	dialog.Modal.InputHandler()(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone), func(tview.Primitive) {})
	dialog.Modal.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
	if _, err := os.Stat(filepath.Join(projectDir, "renamed-broken.lisp")); !os.IsNotExist(err) {
		t.Fatalf("deleted file still on disk: %v", err)
	}

	diag = app.ShowLogicDiagnostics()
	simulation.Clear()
	diag.Layout.SetRect(0, 0, 120, 40)
	diag.Layout.Draw(simulation)
	simulation.Show()
	text = simulationText(simulation, 120, 40)
	if strings.Contains(text, "renamed-broken.lisp") || strings.Contains(text, "broken-op.lisp") {
		t.Fatalf("deleted broken file still listed in diagnostics:\n%s", text)
	}
	for _, entry := range app.Service.LogicDiagnostics() {
		if entry.Category == service.LogicDiagnosticLoad && strings.Contains(entry.File, "broken") {
			t.Fatalf("service journal still holds broken source entry: %+v", entry)
		}
	}
}
