package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestLogicNavigationHistoryBackForwardAndBranch(t *testing.T) {
	history := newLogicNavigationHistory(3)
	if _, ok := history.back(); ok {
		t.Fatal("empty history goes back")
	}
	if _, ok := history.forward(); ok {
		t.Fatal("empty history goes forward")
	}
	first := logicNavigationLocation{page: "logic-file", layer: logic.LayerBuiltin, file: "base.lisp", line: 1}
	second := logicNavigationLocation{page: "logic-reference", detail: "entityBlocks"}
	third := logicNavigationLocation{page: "logic-diagnostics", detail: "project"}
	if !history.record(first) || !history.record(second) || !history.record(third) {
		t.Fatal("new locations were not recorded")
	}
	if history.record(third) {
		t.Fatal("current location was recorded twice")
	}
	if got, ok := history.back(); !ok || got != second {
		t.Fatalf("back = %+v, %v; want %+v", got, ok, second)
	}
	if history.record(second) {
		t.Fatal("duplicate current location truncated forward history")
	}
	if got, ok := history.forward(); !ok || got != third {
		t.Fatalf("forward after duplicate = %+v, %v; want %+v", got, ok, third)
	}

	if _, ok := history.back(); !ok {
		t.Fatal("back before branch failed")
	}
	branch := logicNavigationLocation{page: "logic-editor", layer: logic.LayerPersonal, file: "mine.lisp", line: 4}
	if !history.record(branch) {
		t.Fatal("branch was not recorded")
	}
	if _, ok := history.forward(); ok {
		t.Fatal("new branch kept stale forward location")
	}
	if got, ok := history.back(); !ok || got != second {
		t.Fatalf("back into branch = %+v, %v; want %+v", got, ok, second)
	}
	if got, ok := history.forward(); !ok || got != branch {
		t.Fatalf("forward into branch = %+v, %v; want %+v", got, ok, branch)
	}
}

func TestLogicNavigationHistoryBoundsDepth(t *testing.T) {
	history := newLogicNavigationHistory(2)
	first := logicNavigationLocation{file: "first"}
	second := logicNavigationLocation{file: "second"}
	third := logicNavigationLocation{file: "third"}
	history.record(first)
	history.record(second)
	history.record(third)
	if len(history.locations) != 2 || history.locations[0] != second || history.locations[1] != third {
		t.Fatalf("bounded locations = %+v, want second and third", history.locations)
	}
	if got, ok := history.back(); !ok || got != second {
		t.Fatalf("back = %+v, %v; want second", got, ok)
	}
	if _, ok := history.back(); ok {
		t.Fatal("history crossed its oldest retained location")
	}
	if got, ok := history.forward(); !ok || got != third {
		t.Fatalf("forward = %+v, %v; want third", got, ok)
	}
}

func TestLogicNavigationHistoryVisitUpdatesCurrentLocation(t *testing.T) {
	history := newLogicNavigationHistory(3)
	viewer := logicNavigationLocation{page: "logic-file", file: "base.lisp", line: 1}
	reference := logicNavigationLocation{page: "logic-reference"}
	history.record(viewer)
	history.record(reference)
	if _, ok := history.back(); !ok {
		t.Fatal("back failed")
	}
	viewer.line = 2
	if !history.visit(viewer) {
		t.Fatal("changed cursor position did not update current location")
	}
	if got, ok := history.forward(); !ok || got.page != "logic-reference" {
		t.Fatalf("updated cursor truncated forward: %+v, %v", got, ok)
	}
	reference.detail = "entityBlocks"
	history.visit(reference)
	if got, ok := history.back(); !ok || got != viewer {
		t.Fatalf("back after reference update = %+v, %v; want viewer at line 2", got, ok)
	}
}

func TestLogicNavigationBackForwardAcrossScreens(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n(defn second [] 2)\n")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", strings.Repeat("// filler\n", 60)+"(defn rules [] 1)\n")
	sources := app.ShowLogicSources()
	if err := sources.openLogicLocationMode(logic.LayerPersonal, "mine.lisp", 2, true); err != nil {
		t.Fatal(err)
	}
	newDrawnSimulation(t, app, 120, 40)
	if err := sources.openLogicLocationMode(logic.LayerProject, "rules.lisp", 30, false); err != nil {
		t.Fatal(err)
	}
	newDrawnSimulation(t, app, 120, 40)
	initialViewerRow, _ := sources.viewer.view.GetScrollOffset()

	help := app.ShowHelp()
	for _, wanted := range []string{"Alt+Left", "Alt+Right"} {
		if !strings.Contains(help.GetText(false), wanted) {
			t.Fatalf("logic viewer help misses %q:\n%s", wanted, help.GetText(false))
		}
	}
	pressKey(t, help, tcell.KeyEscape, 0)
	pressKey(t, frontPage(t, app), tcell.KeyRune, 'p')
	app.activeLogicReference.Input.SetText("entityDependsPath")
	alt := func(key tcell.Key) {
		frontPage(t, app).InputHandler()(tcell.NewEventKey(key, 0, tcell.ModAlt), func(tview.Primitive) {})
	}
	alt(tcell.KeyLeft)
	if app.mode != "logic-file" || sources.active == nil || sources.active.layer != logic.LayerProject {
		t.Fatalf("Alt+Left from reference opened %q with buffer %+v, want project viewer", app.mode, sources.active)
	}
	if row, _ := sources.viewer.view.GetScrollOffset(); row != initialViewerRow {
		t.Fatalf("restored viewer row = %d, want original row %d", row, initialViewerRow)
	}
	alt(tcell.KeyLeft)
	if app.mode != "logic-editor" || sources.active == nil || sources.active.layer != logic.LayerPersonal {
		t.Fatalf("second Alt+Left opened %q with buffer %+v, want personal editor", app.mode, sources.active)
	}
	newDrawnSimulation(t, app, 120, 40)
	if row, _, _, _ := sources.editor.Area.GetCursor(); row != 1 {
		t.Fatalf("restored editor row = %d, want 1", row)
	}
	alt(tcell.KeyRight)
	if app.mode != "logic-file" {
		t.Fatalf("Alt+Right opened %q, want viewer", app.mode)
	}
	alt(tcell.KeyRight)
	if app.mode != "logic-reference" || app.activeLogicReference.Input.GetText() != "entityDependsPath" {
		t.Fatalf("forward reference = mode %q, query %q", app.mode, app.activeLogicReference.Input.GetText())
	}

	app.ShowLogicDiagnostics()
	for range 3 {
		pressKey(t, frontPage(t, app), tcell.KeyRune, 'f')
	}
	alt(tcell.KeyLeft)
	if app.mode != "logic-reference" || app.activeLogicReference.Input.GetText() != "entityDependsPath" {
		t.Fatalf("back from diagnostics = mode %q, query %q", app.mode, app.activeLogicReference.Input.GetText())
	}
	alt(tcell.KeyRight)
	if app.mode != "logic-diagnostics" || app.activeLogicDiagnostics.layer != logic.LayerProject {
		t.Fatalf("forward diagnostics = mode %q, layer %v", app.mode, app.activeLogicDiagnostics.layer)
	}
	alt(tcell.KeyRight)
	if app.mode != "logic-diagnostics" || app.activeLogicDiagnostics.layer != logic.LayerProject {
		t.Fatal("forward crossed the newest history entry")
	}
}

func TestLogicNavigationHistoryUsesDefaultLimit(t *testing.T) {
	history := newLogicNavigationHistory(0)
	if history.limit != defaultLogicNavigationLimit || history.current != -1 {
		t.Fatalf("default history = %+v", history)
	}
}
