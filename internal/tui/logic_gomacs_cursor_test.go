package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func readGomacsTestDisk(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func sendGomacsTestKey(primitive tview.Primitive, key tcell.Key, ch rune, mod tcell.ModMask) {
	primitive.InputHandler()(tcell.NewEventKey(key, ch, mod), func(tview.Primitive) {})
}

func TestLogicGomacsCursorSaveAllAndConflictResolution(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	aPath := filepath.Join(personalDir, "a.lisp")
	bPath := filepath.Join(personalDir, "b.lisp")
	writeTUILogicFile(t, personalDir, "a.lisp", "(defn a [] 1)\n")
	writeTUILogicFile(t, personalDir, "b.lisp", "(defn b [] 1)\n")

	sources := app.ShowLogicSources()
	sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "a.lisp"))
	editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "b.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "a.lisp"))

	bufA := sources.buffers.byKey[logicBufferKey(logic.LayerPersonal, "a.lisp")]
	bufB := sources.buffers.byKey[logicBufferKey(logic.LayerPersonal, "b.lisp")]
	brA := editor.GomacsManager().Bridge(logicGomacsBufferKey(bufA))
	brB := editor.GomacsManager().Bridge(logicGomacsBufferKey(bufB))
	if brA == nil || brB == nil {
		t.Fatal("expected gomacs bridges for both open buffers")
	}

	textA1 := "(defn a [] 101)\n"
	brA.Buffer().SetTextContent(textA1)
	sendGomacsTestKey(editor.layout, tcell.KeyCtrlS, 0, tcell.ModNone)
	if got := readGomacsTestDisk(t, aPath); got != textA1 {
		t.Fatalf("Ctrl-S disk a.lisp = %q, want %q", got, textA1)
	}
	if bufA.dirty || brA.Dirty() || brA.Buffer().Dirty {
		t.Fatalf("dirty flags after Ctrl-S: buf=%v bridge=%v gomacs=%v", bufA.dirty, brA.Dirty(), brA.Buffer().Dirty)
	}

	textA2 := "(defn a [] 102)\n"
	textB2 := "(defn b [] 202)\n"
	brA.Buffer().SetTextContent(textA2)
	brB.Buffer().SetTextContent(textB2)
	sendGomacsTestKey(editor.layout, tcell.KeyCtrlS, 0, tcell.ModCtrl|tcell.ModShift)
	if got := readGomacsTestDisk(t, aPath); got != textA2 {
		t.Fatalf("Shift-Ctrl-S disk a.lisp = %q, want %q", got, textA2)
	}
	if got := readGomacsTestDisk(t, bPath); got != textB2 {
		t.Fatalf("Shift-Ctrl-S disk b.lisp = %q, want %q", got, textB2)
	}
	for _, br := range editor.GomacsManager().Bridges() {
		if br.Dirty() || br.Buffer().Dirty {
			t.Fatalf("bridge %q still dirty after SaveAll", br.Key())
		}
	}
	if bufA.dirty || bufB.dirty {
		t.Fatalf("logic buffers still dirty after SaveAll: a=%v b=%v", bufA.dirty, bufB.dirty)
	}

	textB3 := "(defn b [] 303)\n"
	brB.Buffer().SetTextContent(textB3)
	sendGomacsTestKey(editor.layout, tcell.KeyRune, 'S', tcell.ModCtrl|tcell.ModShift)
	if got := readGomacsTestDisk(t, bPath); got != textB3 {
		t.Fatalf("Ctrl+Shift+Rune('S') disk b.lisp = %q, want %q", got, textB3)
	}
	if bufB.dirty || brB.Dirty() {
		t.Fatal("b buffer or bridge still dirty after rune Shift-Ctrl-S")
	}

	externalA := "(defn aExternal [] 999)\n"
	localA := "(defn aLocal [] 555)\n"
	writeTUILogicFile(t, personalDir, "a.lisp", externalA)
	brA.Buffer().SetTextContent(localA)
	sendGomacsTestKey(editor.layout, tcell.KeyCtrlS, 0, tcell.ModNone)
	modal, ok := frontPage(t, app).(*tview.Modal)
	if !ok || !app.Pages.HasPage("logic-external") {
		t.Fatalf("external conflict front page = %T, want modal logic-external", frontPage(t, app))
	}
	if got := readGomacsTestDisk(t, aPath); got != externalA {
		t.Fatalf("conflicted Save changed disk before choice: %q", got)
	}
	modal.SetFocus(1)
	pressKey(t, modal, tcell.KeyEnter, 0)
	if got := readGomacsTestDisk(t, aPath); got != localA {
		t.Fatalf("overwrite choice disk = %q, want %q", got, localA)
	}
	if bufA.dirty || brA.Dirty() || brA.Buffer().TextContent() != localA {
		t.Fatalf("buffer/bridge out of sync after overwrite: dirty=%v bridgeDirty=%v text=%q", bufA.dirty, brA.Dirty(), brA.Buffer().TextContent())
	}

	externalA2 := "(defn aExternalTwo [] 888)\n"
	localA2 := "(defn aLocalTwo [] 777)\n"
	writeTUILogicFile(t, personalDir, "a.lisp", externalA2)
	brA.Buffer().SetTextContent(localA2)
	sendGomacsTestKey(editor.layout, tcell.KeyCtrlS, 0, tcell.ModNone)
	modal, ok = frontPage(t, app).(*tview.Modal)
	if !ok || !app.Pages.HasPage("logic-external") {
		t.Fatalf("second external conflict front page = %T, want modal", frontPage(t, app))
	}
	modal.SetFocus(0)
	pressKey(t, modal, tcell.KeyEnter, 0)
	if got := readGomacsTestDisk(t, aPath); got != externalA2 {
		t.Fatalf("reload choice changed disk = %q, want %q", got, externalA2)
	}
	if bufA.content != externalA2 || brA.Buffer().TextContent() != externalA2 || bufA.dirty || brA.Dirty() {
		t.Fatalf("reload choice did not restore external content cleanly: buf=%q bridge=%q dirty=%v/%v", bufA.content, brA.Buffer().TextContent(), bufA.dirty, brA.Dirty())
	}
	if app.Pages.HasPage("logic-external") {
		t.Fatal("conflict modal still open after resolution")
	}
}

func TestLogicGomacsCursorGotoOutlineDefinitionAndSearch(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn alpha [id] id)\n\n(defn useAlpha [] (alpha 1))\n")
	navContent := "(defn beta [] 1)\n\n(defn gamma []\n  (alpha 2))\n\n(defn delta [] 4)\n"
	writeTUILogicFile(t, personalDir, "nav.lisp", navContent)

	sources := app.ShowLogicSources()
	editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "nav.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	buf := editor.buffer
	br := editor.GomacsBridge()

	form := editor.ShowGoto()
	form.input.SetText("6")
	pressKey(t, form.form, tcell.KeyEnter, 0)
	newDrawnSimulation(t, app, 120, 40)
	if row, _, _, _ := editor.Area.GetCursor(); row != 5 {
		t.Fatalf("goto line 6 Area row = %d, want 5", row)
	}
	if line, col := br.Buffer().CursorPosition(); line != 5 || col != 0 {
		t.Fatalf("goto line 6 gomacs cursor = (%d,%d), want (5,0)", line, col)
	}
	if buf.view.cursorLine != 5 || buf.view.cursorColumn != 0 {
		t.Fatalf("goto line 6 view cursor = (%d,%d), want (5,0)", buf.view.cursorLine, buf.view.cursorColumn)
	}

	editor.ToggleOutline()
	if !editor.outlineOpen {
		t.Fatal("outline did not open")
	}
	deltaIndex := -1
	for i, def := range editor.outline.definitions {
		if def.Name == "delta" {
			deltaIndex = i
		}
	}
	if deltaIndex < 0 {
		t.Fatal("delta missing from outline definitions")
	}
	wantDeltaLine := editor.outline.definitions[deltaIndex].Line - 1
	editor.outline.List.SetCurrentItem(deltaIndex)
	pressKey(t, editor.outline.List, tcell.KeyEnter, 0)
	newDrawnSimulation(t, app, 120, 40)
	if row, _, _, _ := editor.Area.GetCursor(); row != wantDeltaLine {
		t.Fatalf("outline Enter Area row = %d, want %d", row, wantDeltaLine)
	}
	if line, col := br.Buffer().CursorPosition(); line != wantDeltaLine || col != 0 {
		t.Fatalf("outline Enter gomacs cursor = (%d,%d), want (%d,0)", line, col, wantDeltaLine)
	}
	pressKey(t, editor.layout, tcell.KeyEscape, 0)
	if editor.outlineOpen {
		t.Fatal("Esc on editor layout did not close outline")
	}

	alphaLine := byteOffsetOfLine(navContent, 4) + strings.Index(logicLineTextAt(navContent, 3), "alpha")
	editor.Area.Select(alphaLine, alphaLine)
	pressKey(t, editor.layout, tcell.KeyRune, 'g')
	if sources.active == nil || sources.active.layer != logic.LayerProject || sources.active.name != "rules.lisp" {
		t.Fatalf("go-to-definition opened %+v, want project/rules.lisp", sources.active)
	}
	newDrawnSimulation(t, app, 120, 40)
	if row, _, _, _ := editor.Area.GetCursor(); row != 0 {
		t.Fatalf("definition Area row = %d, want 0", row)
	}
	if line, _ := editor.GomacsBridge().Buffer().CursorPosition(); line != 0 {
		t.Fatalf("definition gomacs cursor line = %d, want 0", line)
	}

	search := sources.ShowLogicSearch()
	search.Input.SetText("alpha")
	matchIndex := -1
	wantLine := 0
	for i, match := range search.matches {
		if match.Layer == logic.LayerPersonal && match.File == "nav.lisp" {
			matchIndex = i
			wantLine = match.Line
			break
		}
	}
	if matchIndex < 0 {
		t.Fatalf("personal nav.lisp match for alpha missing in %+v", search.matches)
	}
	search.List.SetCurrentItem(matchIndex)
	pressKey(t, search.List, tcell.KeyEnter, 0)
	if app.mode != "logic-editor" || sources.active == nil || sources.active.name != "nav.lisp" {
		t.Fatalf("search jump mode=%q active=%+v, want nav.lisp editor", app.mode, sources.active)
	}
	newDrawnSimulation(t, app, 120, 40)
	if buf.view.cursorLine != wantLine-1 || buf.view.cursorColumn != 0 {
		t.Fatalf("search jump view cursor = (%d,%d), want (%d,0)", buf.view.cursorLine, buf.view.cursorColumn, wantLine-1)
	}
	if line, col := editor.GomacsBridge().Buffer().CursorPosition(); line != wantLine-1 || col != 0 {
		t.Fatalf("search jump gomacs cursor = (%d,%d), want (%d,0)", line, col, wantLine-1)
	}
	if row, _, _, _ := editor.Area.GetCursor(); row != wantLine-1 {
		t.Fatalf("search jump Area row = %d, want %d", row, wantLine-1)
	}
}

func TestLogicGomacsCursorSessionRestoreAfterRestart(t *testing.T) {
	app, _ := newTestApp(t)
	root := app.Service.Root()
	personalDir := filepath.Join(root, "xdg-user", "tasking", "logic")
	contentA := "(defn alpha []\n  ; привет alpha\n  1)\n"
	contentB := "(defn beta []\n  (betaBody 1)\n  (betaBody 2))\n"
	writeTUILogicFile(t, personalDir, "alpha.lisp", contentA)
	writeTUILogicFile(t, personalDir, "beta.lisp", contentB)

	sources := app.ShowLogicSources()
	editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "beta.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	editor.GomacsBridge().Buffer().SetCursorPosition(2, 5)
	editor.SyncFromGomacs()
	newDrawnSimulation(t, app, 120, 40)

	sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "alpha.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	wantLine := 1
	wantByteCol := strings.Index(logicLineTextAt(contentA, wantLine), "alpha")
	if wantByteCol <= 0 {
		t.Fatalf("failed to locate alpha token column in %q", logicLineTextAt(contentA, wantLine))
	}
	editor.GomacsBridge().Buffer().SetCursorPosition(wantLine, wantByteCol)
	editor.SyncFromGomacs()
	newDrawnSimulation(t, app, 120, 40)
	sources.rememberSession()
	app.flushSession()

	savedSession, err := state.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	foundAlpha, foundBeta := false, false
	for _, item := range savedSession.LogicBuffers {
		if item.Layer == "personal" && item.Name == "alpha.lisp" {
			foundAlpha = true
			if item.CursorLine != wantLine || item.CursorColumn != wantByteCol {
				t.Fatalf("saved session alpha cursor = (%d,%d), want (%d,%d)", item.CursorLine, item.CursorColumn, wantLine, wantByteCol)
			}
		}
		if item.Layer == "personal" && item.Name == "beta.lisp" {
			foundBeta = true
			if item.CursorLine != 2 || item.CursorColumn != 5 {
				t.Fatalf("saved session beta cursor = (%d,%d), want (2,5)", item.CursorLine, item.CursorColumn)
			}
		}
	}
	if !foundAlpha || !foundBeta {
		t.Fatalf("session buffers missing alpha=%v beta=%v", foundAlpha, foundBeta)
	}
	rawYAML, err := os.ReadFile(state.Path(root))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawYAML), "cursor_column:") {
		t.Fatalf("session YAML misses cursor_column:\n%s", rawYAML)
	}

	reopenedService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	restored := reopened.ShowLogicSources()
	if reopened.activeLogicEditor == nil || reopened.mode != "logic-editor" || restored.active == nil || restored.active.name != "alpha.lisp" {
		t.Fatalf("restart mode=%q active=%+v editor=%v", reopened.mode, restored.active, reopened.activeLogicEditor)
	}
	newDrawnSimulation(t, reopened, 120, 40)
	restoredEditor := reopened.activeLogicEditor
	if row, _, _, _ := restoredEditor.Area.GetCursor(); row != wantLine {
		t.Fatalf("restored Area cursor row = %d, want %d", row, wantLine)
	}
	if gotCol := restoredEditor.currentAreaByteColumn(); gotCol != wantByteCol {
		t.Fatalf("restored Area byte column = %d, want %d", gotCol, wantByteCol)
	}
	if line, col := restoredEditor.GomacsBridge().Buffer().CursorPosition(); line != wantLine || col != wantByteCol {
		t.Fatalf("restored gomacs cursor = (%d,%d), want (%d,%d)", line, col, wantLine, wantByteCol)
	}
	betaBuf := restored.buffers.byKey[logicBufferKey(logic.LayerPersonal, "beta.lisp")]
	if betaBuf == nil || betaBuf.view.cursorLine != 2 || betaBuf.view.cursorColumn != 5 {
		t.Fatalf("restored background beta buffer = %+v, want cursor (2,5)", betaBuf)
	}
}

func TestLogicEditorLongTabNamesGomacsBridgesAndSwitching(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	names := []string{
		"alpha-extremely-long-policy-name.lisp",
		"beta-extremely-long-policy-name.lisp",
		"gamma-extremely-long-policy-name.lisp",
		"delta-extremely-long-policy-name.lisp",
	}
	for i, name := range names {
		content := fmt.Sprintf("(defn rule%d-a [] 1)\n(defn rule%d-b [] %d)\n", i, i, i+10)
		writeTUILogicFile(t, projectDir, name, content)
	}

	sources := app.ShowLogicSources()
	var editor *LogicEditorScreen
	for _, name := range names {
		editor = sources.OpenEditorAt(projectIndexOf(t, sources, name))
	}
	editor = sources.OpenEditorAt(projectIndexOf(t, sources, names[0]))
	simulation := newDrawnSimulation(t, app, 80, 24)
	content := simulationText(simulation, 80, 24)
	if strings.Contains(content, "[project/"+names[3]+"]") {
		t.Fatalf("80-col tab bar rendered unabridged long tab name:\n%s", content)
	}

	wantKeys := make([]string, 0, len(names))
	for _, name := range names {
		wantKeys = append(wantKeys, logicBufferKey(logic.LayerProject, name))
	}
	mgr := editor.GomacsManager()
	if gotKeys := mgr.Keys(); strings.Join(gotKeys, "|") != strings.Join(wantKeys, "|") {
		t.Fatalf("gomacs manager keys = %v, want open order %v", gotKeys, wantKeys)
	}

	// One full Tab cycle visiting every buffer, setting a distinct cursor via gomacs.
	for i, name := range names {
		if sources.active == nil || sources.active.name != name {
			t.Fatalf("cycle step %d active buffer = %+v, want %s", i, sources.active, name)
		}
		editor.GomacsBridge().Buffer().SetCursorPosition(i%2, 1)
		editor.SyncFromGomacs()
		pressKey(t, editor.layout, tcell.KeyTab, 0)
		newDrawnSimulation(t, app, 80, 24)
	}

	// Second full Tab cycle back at names[0]: active key and cursor restored per tab.
	for i, name := range names {
		wantKey := logicBufferKey(logic.LayerProject, name)
		if mgr.ActiveKey() != wantKey || sources.active.name != name {
			t.Fatalf("verify step %d active gomacs key = %q (buffer %v), want %q", i, mgr.ActiveKey(), sources.active.name, wantKey)
		}
		if line, col := editor.GomacsBridge().Buffer().CursorPosition(); line != i%2 || col != 1 {
			t.Fatalf("tab %s gomacs cursor = (%d,%d), want (%d,1)", name, line, col, i%2)
		}
		pressKey(t, editor.layout, tcell.KeyTab, 0)
		newDrawnSimulation(t, app, 80, 24)
	}
	if mgr.ActiveKey() != wantKeys[0] {
		t.Fatalf("final wrap active gomacs key = %q, want %q", mgr.ActiveKey(), wantKeys[0])
	}
}
