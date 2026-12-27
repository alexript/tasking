package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestLogicEditorGotoLineValidatesAndJumps(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn first [] 1)\n\n(defn third [] 3)\n\n(defn fifth [] 5)\n")

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	pressKey(t, editor.layout, tcell.KeyCtrlG, 0)
	if !app.Pages.HasPage("logic-goto") {
		t.Fatal("Ctrl+G did not open the line form")
	}
	form := editor.ShowGoto()

	for _, invalid := range []string{"abc", "0", "6"} {
		form.input.SetText(invalid)
		pressKey(t, form.form, tcell.KeyEnter, 0)
		if !app.Pages.HasPage("logic-goto") {
			t.Fatalf("invalid input %q closed the form", invalid)
		}
		if !strings.Contains(app.Status.GetText(false), "Enter a line from 1 to 5") {
			t.Fatalf("invalid input %q status = %q", invalid, app.Status.GetText(false))
		}
	}

	form.input.SetText("3")
	pressKey(t, form.form, tcell.KeyEnter, 0)
	if app.mode != "logic-editor" || app.Pages.HasPage("logic-goto") {
		t.Fatalf("valid line did not close the form: mode = %q", app.mode)
	}
	newDrawnSimulation(t, app, 120, 40)
	row, _, _, _ := editor.Area.GetCursor()
	if row != 2 {
		t.Fatalf("cursor row = %d, want line 3", row)
	}

	form = editor.ShowGoto()
	form.input.SetText("5")
	pressKey(t, form.form, tcell.KeyEscape, 0)
	newDrawnSimulation(t, app, 120, 40)
	row, _, _, _ = editor.Area.GetCursor()
	if row != 2 {
		t.Fatalf("Escape moved the cursor to row %d", row)
	}
}
