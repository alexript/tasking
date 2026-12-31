package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestLogicSourcesScreenListsAllLayers(t *testing.T) {
	app, _ := newTestApp(t)
	writeTUILogicFile(t, filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic"), "mine.lisp", "(defn mine [] 1)\n")
	writeTUILogicFile(t, filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName), "rules.lisp", "(defn rules [] 2)\n")

	screen := app.ShowLogicSources()
	builtinCount := len(logic.BuiltinSources())
	wantItems := 3 + builtinCount + 2
	if screen.List.GetItemCount() != wantItems {
		t.Fatalf("list items = %d, want %d (3 headers + %d built-in + 2 layer files)", screen.List.GetItemCount(), wantItems, builtinCount)
	}
	if screen.List.GetCurrentItem() != 1 {
		t.Fatalf("current item = %d, want 1 (first file, not the header)", screen.List.GetCurrentItem())
	}

	for _, size := range [][2]int{{120, 40}, {80, 24}} {
		simulation := newDrawnSimulation(t, app, size[0], size[1])
		content := simulationText(simulation, size[0], size[1])
		for _, wanted := range []string{"Logic sources", "Built-in", "Personal", "Project", "mine.lisp", "rules.lisp"} {
			if !strings.Contains(content, wanted) {
				t.Fatalf("logic screen at %dx%d does not contain %q:\n%s", size[0], size[1], wanted, content)
			}
		}
	}
}

func TestLogicSourcesKeyboardNavigationAndReadOnlyViewer(t *testing.T) {
	app, _ := newTestApp(t)
	writeTUILogicFile(t, filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic"), "mine.lisp", "(defn mine [] 1)\n")
	writeTUILogicFile(t, filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName), "rules.lisp", "(defn rules [] 2)\n")
	screen := app.ShowLogicSources()
	simulation := newDrawnSimulation(t, app, 120, 40)
	draw := func() {
		app.Layout().Draw(simulation)
		simulation.Show()
	}
	builtinCount := len(logic.BuiltinSources())
	personalIndex := builtinCount + 2
	projectIndex := personalIndex + 2

	for steps := 0; screen.List.GetCurrentItem() != personalIndex && steps <= personalIndex; steps++ {
		pressKey(t, screen.List, tcell.KeyDown, 0)
		draw()
	}
	if got := screen.List.GetCurrentItem(); got != personalIndex {
		t.Fatalf("selection after Down through personal header = %d, want %d", got, personalIndex)
	}
	pressKey(t, screen.List, tcell.KeyDown, 0)
	draw()
	if got := screen.List.GetCurrentItem(); got != projectIndex {
		t.Fatalf("selection after Down through project header = %d, want %d", got, projectIndex)
	}

	pressKey(t, screen.List, tcell.KeyHome, 0)
	draw()
	if got := screen.List.GetCurrentItem(); got != 1 {
		t.Fatalf("selection after Home = %d, want first built-in file at 1", got)
	}
	pressKey(t, screen.List, tcell.KeyEnter, 0)
	draw()
	if app.mode != "logic-file" || app.activeLogicFile == nil {
		t.Fatalf("Enter opened mode %q with viewer %v, want read-only logic-file", app.mode, app.activeLogicFile)
	}
	if app.activeLogicEditor != nil {
		t.Fatal("Enter on a built-in source opened the editor")
	}
	content := simulationText(simulation, 120, 40)
	if wanted := "builtin/" + logic.BuiltinSources()[0].Name; !strings.Contains(content, wanted) {
		t.Fatalf("read-only viewer does not contain %q:\n%s", wanted, content)
	}

	pressKey(t, frontPage(t, app), tcell.KeyEscape, 0)
	draw()
	if app.mode != "logic" || app.activeLogicFile != nil {
		t.Fatalf("Escape returned to mode %q with viewer %v, want sources list", app.mode, app.activeLogicFile)
	}
}

func TestLogicSourcesScreenSkipsLayerHeaders(t *testing.T) {
	app, _ := newTestApp(t)
	screen := app.ShowLogicSources()
	builtinCount := len(logic.BuiltinSources())
	projectHeader := 2 + builtinCount // personal layer is empty: headers only

	screen.List.SetCurrentItem(0)
	screen.keepSelectionOnFiles()
	if got := screen.List.GetCurrentItem(); got != 1 {
		t.Fatalf("selection on first header moved to %d, want 1", got)
	}
	screen.List.SetCurrentItem(projectHeader)
	screen.keepSelectionOnFiles()
	if got := screen.List.GetCurrentItem(); got != builtinCount {
		t.Fatalf("selection on trailing header moved to %d, want %d (last file)", got, builtinCount)
	}
}

func TestLogicSourcesScreenOpensReadOnlyViewer(t *testing.T) {
	app, _ := newTestApp(t)
	writeTUILogicFile(t, filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName), "rules.lisp", "(defn rules [] 2)\n")

	screen := app.ShowLogicSources()
	builtinCount := len(logic.BuiltinSources())
	screen.List.SetCurrentItem(2 + builtinCount + 1) // the project file
	viewer := screen.OpenSelected()
	if viewer == nil {
		t.Fatal("OpenSelected returned nil")
	}
	if !strings.Contains(viewer.GetText(true), "(defn rules [] 2)") {
		t.Fatalf("viewer text = %q", viewer.GetText(true))
	}
	title := viewer.GetTitle()
	if !strings.Contains(title, "rules.lisp") || !strings.Contains(title, "Project") {
		t.Fatalf("viewer title = %q, want layer and file name", title)
	}
	if app.mode != "logic-file" {
		t.Fatalf("mode = %q, want logic-file", app.mode)
	}
	screen.closeFile()
	if app.mode != "logic" || app.activeLogicFile != nil {
		t.Fatalf("after closeFile: mode = %q, activeLogicFile = %v", app.mode, app.activeLogicFile)
	}
	screen.Close()
	if app.mode != "main" {
		t.Fatalf("mode after Close = %q, want main", app.mode)
	}
}

func TestLogicSourcesScreenShowsEmptyLayers(t *testing.T) {
	app, _ := newTestApp(t)
	app.ShowLogicSources()
	simulation := newDrawnSimulation(t, app, 120, 40)
	content := simulationText(simulation, 120, 40)
	for _, wanted := range []string{"Built-in (", "Personal (0)", "Project (0)"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("empty layers not visible, missing %q:\n%s", wanted, content)
		}
	}
}

func newDrawnSimulation(t *testing.T, app *App, width, height int) tcell.SimulationScreen {
	t.Helper()
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(simulation.Fini)
	simulation.SetSize(width, height)
	app.Layout().SetRect(0, 0, width, height)
	app.Layout().Draw(simulation)
	simulation.Show()
	return simulation
}

func writeTUILogicFile(t *testing.T, directory, name, content string) {
	t.Helper()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func personalLogicEntryIndex(t *testing.T, screen *LogicSourcesScreen, name string) int {
	t.Helper()
	for index, entry := range screen.entries {
		if !entry.header && entry.file.Layer == logic.LayerPersonal && entry.file.Name == name {
			return index
		}
	}
	t.Fatalf("no personal entry named %q", name)
	return -1
}

func TestLogicEditorOpensAndSavesPersonalFile(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	if editor == nil {
		t.Fatal("OpenEditorAt returned nil for a personal file")
	}
	if got := editor.Area.GetText(); got != "(defn mine [] 1)\n" {
		t.Fatalf("editor text = %q", got)
	}
	if app.mode != "logic-editor" {
		t.Fatalf("mode = %q, want logic-editor", app.mode)
	}
	if br := editor.GomacsBridge(); br == nil || br.Buffer().TextContent() != "(defn mine [] 1)\n" || editor.GomacsManager().ActiveKey() != logicBufferKey(editor.buffer.layer, editor.buffer.name) {
		t.Fatalf("open bridge not synchronized: %+v", br)
	}
	editor.Area.SetText("(defn mine [] 2)\n", false)
	if !editor.GomacsBridge().Dirty() {
		t.Fatal("gomacs bridge not dirty after Area edit")
	}
	editor.Save()
	if editor.GomacsBridge().Dirty() || editor.GomacsBridge().Buffer().TextContent() != "(defn mine [] 2)\n" {
		t.Fatalf("gomacs bridge dirty/text mismatch after Save: %v", editor.GomacsBridge().Dirty())
	}
	data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "(defn mine [] 2)\n" {
		t.Fatalf("saved content = %q", data)
	}
	editor.Close()
	if app.mode != "logic" || app.activeLogicEditor != nil {
		t.Fatalf("after Close: mode = %q, activeLogicEditor = %v", app.mode, app.activeLogicEditor)
	}
}

func TestLogicEditorCtrlSPreservesExactText(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	content := "(defn mine []\n  (let [value 1]  \n\n    (+ value 2)))"
	editor.Area.SetText(content, false)
	br := editor.GomacsBridge()
	if br == nil || br.Buffer().TextContent() != content {
		t.Fatalf("gomacs model text = %q, want exact %q", br.Buffer().TextContent(), content)
	}
	pressKey(t, editor.layout, tcell.KeyCtrlS, 0)
	if br.Dirty() || br.Buffer().Dirty || editor.buffer.dirty {
		t.Fatal("bridge or model still dirty after Ctrl-S")
	}
	data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != content {
		t.Fatalf("saved content = %q, want exact editor text %q", data, content)
	}
	entries, err := os.ReadDir(personalDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".tasking-") {
			t.Fatalf("temporary file remains after save: %s", entry.Name())
		}
	}
}

func TestLogicEditorRefusesBuiltinFiles(t *testing.T) {
	app, _ := newTestApp(t)
	writeTUILogicFile(t, filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName), "rules.lisp", "(defn rules [] 3)\n")
	screen := app.ShowLogicSources()
	builtinIndex := -1
	projectIndex := -1
	for index, entry := range screen.entries {
		if entry.header {
			continue
		}
		if entry.file.Layer == logic.LayerBuiltin && builtinIndex == -1 {
			builtinIndex = index
		}
		if entry.file.Layer == logic.LayerProject {
			projectIndex = index
		}
	}
	if editor := screen.OpenEditorAt(builtinIndex); editor != nil {
		t.Fatalf("editor for built-in file = %v, want nil", editor)
	}
	if editor := screen.OpenEditorAt(projectIndex); editor == nil {
		t.Fatal("editor for a project file = nil, want the shared editor")
	}
	if screen.editor.buffer.layer != logic.LayerProject || screen.editor.buffer.name != "rules.lisp" {
		t.Fatalf("editor buffer = %s/%s, want project/rules.lisp", screen.editor.buffer.layer, screen.editor.buffer.name)
	}
}

func TestLogicEditorExternalChangeChoices(t *testing.T) {
	for _, test := range []struct {
		name         string
		button       int
		wantOnDisk   string
		wantInEditor string
		wantDirty    bool
	}{
		{name: "reload external", button: 0, wantOnDisk: "(defn external [] 0)\n", wantInEditor: "(defn external [] 0)\n", wantDirty: false},
		{name: "overwrite external", button: 1, wantOnDisk: "(defn mine [] 2)\n", wantInEditor: "(defn mine [] 2)\n", wantDirty: false},
		{name: "cancel", button: 2, wantOnDisk: "(defn external [] 0)\n", wantInEditor: "(defn mine [] 2)\n", wantDirty: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			app, _ := newTestApp(t)
			personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
			writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")
			screen := app.ShowLogicSources()
			editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
			editor.Area.SetText("(defn mine [] 2)\n", false)
			writeTUILogicFile(t, personalDir, "mine.lisp", "(defn external [] 0)\n")
			editor.Save()
			if !app.Pages.HasPage("logic-external") {
				t.Fatal("external change did not open the confirmation")
			}
			modal, ok := frontPage(t, app).(*tview.Modal)
			if !ok {
				t.Fatal("external confirmation is not a modal")
			}
			modal.SetFocus(test.button)
			pressKey(t, modal, tcell.KeyEnter, 0)

			data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != test.wantOnDisk {
				t.Fatalf("on-disk content = %q, want %q", data, test.wantOnDisk)
			}
			if got := editor.Area.GetText(); got != test.wantInEditor {
				t.Fatalf("editor content = %q, want %q", got, test.wantInEditor)
			}
			if screen.active.dirty != test.wantDirty {
				t.Fatalf("dirty = %v, want %v", screen.active.dirty, test.wantDirty)
			}
			br := editor.GomacsBridge()
			if br == nil || br.Buffer().TextContent() != test.wantInEditor {
				t.Fatalf("gomacs model content after %s = %q, want %q", test.name, br.Buffer().TextContent(), test.wantInEditor)
			}
			if br.Dirty() != test.wantDirty || br.Buffer().Dirty != test.wantDirty {
				t.Fatalf("gomacs bridge dirty after %s = %v/%v, want %v", test.name, br.Dirty(), br.Buffer().Dirty, test.wantDirty)
			}
			if app.Pages.HasPage("logic-external") {
				t.Fatal("external confirmation remained open")
			}
		})
	}
}

func TestLogicEditorSaveRejectsParseErrorAndRecovers(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	original := "(defn readinessRule [id] \"original\")\n"
	writeTUILogicFile(t, personalDir, "mine.lisp", original)

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	editor.Area.Replace(0, editor.Area.GetTextLength(), "(defn broken [x]\n")
	pressKey(t, editor.layout, tcell.KeyCtrlS, 0)

	data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != original {
		t.Fatalf("parse error changed the saved file to %q", data)
	}
	if !screen.active.dirty {
		t.Fatal("buffer is clean after the rejected save")
	}
	status := app.Status.GetText(false)
	for _, wanted := range []string{"personal", "mine.lisp", "__main:0", "parser needs more input"} {
		if !strings.Contains(status, wanted) {
			t.Fatalf("validation status %q does not contain %q", status, wanted)
		}
	}

	fixed := "(defn readinessRule [id] \"recovered\")\n"
	editor.Area.Replace(0, editor.Area.GetTextLength(), fixed)
	applied := make(chan struct{}, 1)
	app.queueUpdate = func(update func()) {
		update()
		select {
		case applied <- struct{}{}:
		default:
		}
	}
	pressKey(t, editor.layout, tcell.KeyCtrlS, 0)
	select {
	case <-applied:
	case <-time.After(5 * time.Second):
		t.Fatal("fixed source did not reload after Ctrl+S")
	}
	data, err = os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != fixed || screen.active.dirty {
		t.Fatalf("fixed save wrote %q with dirty=%v, want %q and clean buffer", data, screen.active.dirty, fixed)
	}
	value, err := app.Service.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "recovered" {
		t.Fatalf("hook after recovery = %s, %v; want recovered", value.StringForm(), err)
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "logic reloaded") {
		t.Fatalf("status after recovery = %q, want reload summary", status)
	}
}

func TestLogicCopyToPersonalFromViewer(t *testing.T) {
	app, _ := newTestApp(t)
	screen := app.ShowLogicSources()
	builtin := logic.BuiltinSources()[0]
	viewer := screen.OpenAt(1) // first built-in file
	if viewer == nil {
		t.Fatal("OpenAt returned nil")
	}
	pressKey(t, screen.viewer.flex, tcell.KeyRune, 'c')
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic", builtin.Name))
	if err != nil {
		t.Fatalf("copy not written: %v", err)
	}
	if string(data) != builtin.Content {
		t.Fatalf("copied content = %q", data)
	}
	if app.activeLogicEditor == nil {
		t.Fatal("copy did not open the editor")
	}
	editor := app.activeLogicEditor
	if got := editor.Area.GetText(); got != builtin.Content {
		t.Fatalf("editor text = %q", got)
	}
	// A second copy of the same source reports the conflict instead of overwriting.
	screen.OpenAt(1)
	pressKey(t, screen.viewer.flex, tcell.KeyRune, 'c')
	if editor.Area.GetText() != builtin.Content {
		t.Fatal("second copy changed the editor buffer")
	}
}

func TestLogicSourcesScreenReloadReportsOutcome(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [id] 1)\n")
	writeTUILogicFile(t, projectDir, "broken.lisp", "(defn broken [])\n")

	screen := app.ShowLogicSources()
	reloadAndWait(t, app, screen)

	status := app.Status.GetText(false)
	if !strings.Contains(status, "logic reloaded") || !strings.Contains(status, "errors") {
		t.Fatalf("status after reload = %q, want the reload summary", status)
	}
	if !strings.Contains(status, "1 errors") {
		t.Fatalf("status after reload = %q, want the broken file counted", status)
	}

	// The list refreshes from the same reload: both project files still
	// appear (broken files stay listed, their issue is in the journal).
	builtinCount := len(logic.BuiltinSources())
	if screen.List.GetItemCount() != 3+builtinCount+2 {
		t.Fatalf("list items after reload = %d, want %d", screen.List.GetItemCount(), 3+builtinCount+2)
	}

	// Fixing the broken file and reloading clears the error count.
	writeTUILogicFile(t, projectDir, "broken.lisp", "(defn broken [id] 2)\n")
	reloadAndWait(t, app, screen)
	if status := app.Status.GetText(false); !strings.Contains(status, "0 errors") {
		t.Fatalf("status after fix = %q, want zero errors", status)
	}
}

// reloadAndWait runs the reload off the UI loop and waits for the report to
// apply through the update queue, stubbed to execute synchronously.
func reloadAndWait(t *testing.T, app *App, screen *LogicSourcesScreen) {
	t.Helper()
	applied := make(chan struct{}, 1)
	app.queueUpdate = func(update func()) {
		update()
		select {
		case applied <- struct{}{}:
		default:
		}
	}
	pressKey(t, frontPage(t, app), tcell.KeyRune, 'r')
	select {
	case <-applied:
	case <-time.After(10 * time.Second):
		t.Fatal("logic reload did not apply")
	}
}

func TestLogicViewerScreenReloadsLayers(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [id] 1)\n")

	screen := app.ShowLogicSources()
	viewer := screen.OpenSelected()
	if viewer == nil {
		t.Fatal("OpenSelected returned nil")
	}
	if app.mode != "logic-file" {
		t.Fatalf("mode = %q, want logic-file", app.mode)
	}
	reloadAndWait(t, app, screen)
	if status := app.Status.GetText(false); !strings.Contains(status, "logic reloaded") {
		t.Fatalf("status after viewer reload = %q, want the reload summary", status)
	}
}

func TestLogicReloadAppliesThroughTheUpdateQueue(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn readinessRule [id] \"before\")\n")

	screen := app.ShowLogicSources()
	value, err := app.Service.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "before" {
		t.Fatalf("hook before external edit = %s, %v; want before", value.StringForm(), err)
	}
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn readinessRule [id] \"after\")\n")
	// The reload runs off the UI loop; the report reaches the interface
	// only through the update queue, stubbed here to record the crossing.
	// The send on applied synchronizes the memory, so a plain flag is
	// enough once the receive completes.
	queued := false
	applied := make(chan struct{}, 1)
	app.queueUpdate = func(update func()) {
		queued = true
		update()
		select {
		case applied <- struct{}{}:
		default:
		}
	}
	screen.Reload()
	select {
	case <-applied:
	case <-time.After(10 * time.Second):
		t.Fatal("logic reload did not apply through the update queue")
	}
	if !queued {
		t.Fatal("the reload report bypassed the update queue")
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "logic reloaded") {
		t.Fatalf("status = %q, want the reload summary", status)
	}
	value, err = app.Service.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "after" {
		t.Fatalf("hook after keyboard reload = %s, %v; want after", value.StringForm(), err)
	}
}
