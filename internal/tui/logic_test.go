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
