package tui

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestLogicReferenceUsesRegistryAndFilters(t *testing.T) {
	app, _ := newTestApp(t)
	sources := app.ShowLogicSources()
	pressKey(t, sources.Layout, tcell.KeyRune, 'p')
	screen := app.activeLogicReference
	if screen == nil {
		t.Fatal("p did not open the primitive reference")
	}
	if app.mode != "logic-reference" {
		t.Fatalf("mode = %q, want logic-reference", app.mode)
	}

	reference := logic.HostReference()
	if app.Service.LogicReference().Markdown() != reference.Markdown() {
		t.Fatal("service reference differs from the host registry")
	}
	if len(screen.primitives) != len(reference.Primitives) || len(screen.filtered) != len(reference.Primitives)+len(reference.Hooks) {
		t.Fatalf("primitives = %d, filtered = %d, registry = %d primitives and %d hooks", len(screen.primitives), len(screen.filtered), len(reference.Primitives), len(reference.Hooks))
	}
	for index, expected := range reference.Primitives {
		assertPrimitiveMatchesRegistry(t, screen.primitives[index], expected)
	}

	screen.Input.SetText("entityDependsPath")
	if len(screen.filtered) != 1 || screen.filtered[0].name != "entityDependsPath" {
		t.Fatalf("filtered primitives = %+v, want entityDependsPath", screen.filtered)
	}
	details := screen.Details.GetText(false)
	for _, wanted := range []string{
		"(entityDependsPath from string to string) -> bool",
		"reachable", `(entityDependsPath "TSK-1" "TSK-2")`, "true",
	} {
		if !strings.Contains(details, wanted) {
			t.Fatalf("primitive details do not contain %q:\n%s", wanted, details)
		}
	}
	for _, size := range [][2]int{{120, 40}, {80, 24}} {
		simulation := newDrawnSimulation(t, app, size[0], size[1])
		content := simulationText(simulation, size[0], size[1])
		for _, wanted := range []string{"Domain reference", "entityDependsPath", "from string to string", "Example"} {
			if !strings.Contains(content, wanted) {
				t.Fatalf("reference at %dx%d does not contain %q:\n%s", size[0], size[1], wanted, content)
			}
		}
	}

	screen.Input.SetText("no-such-primitive")
	emptyText, _ := screen.List.GetItemText(0)
	if len(screen.filtered) != 0 || emptyText != "(no matching entries)" {
		t.Fatalf("empty filter result = %+v, item %q", screen.filtered, emptyText)
	}
	if screen.Details.GetText(false) != "" {
		t.Fatal("empty filter kept stale primitive details")
	}
	pressKey(t, screen.Layout, tcell.KeyEscape, 0)
	if app.mode != "logic" || app.activeLogicReference != nil {
		t.Fatalf("after close: mode = %q, screen = %v", app.mode, app.activeLogicReference)
	}
}

func TestLogicReferenceShowsHookContractAndActiveOrigin(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn readinessRule [id] \"open\")\n")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "// project override\n(defn readinessRule [id] \"ready\")\n")

	app.ShowLogicSources()
	screen := app.ShowLogicReference()
	screen.Input.SetText("readinessRule")
	if len(screen.filtered) != 1 || screen.filtered[0].hook == nil {
		t.Fatalf("hook filter = %+v, want readinessRule only", screen.filtered)
	}
	entry := screen.filtered[0]
	if !entry.hasOrigin || entry.origin.Layer != logic.LayerProject || entry.origin.File != "rules.lisp" || entry.origin.Line != 2 {
		t.Fatalf("active hook origin = %+v, want project/rules.lisp:2", entry.origin)
	}
	details := screen.Details.GetText(false)
	for _, wanted := range []string{
		"(readinessRule id string) -> string", "Mode: replace", "open, ready, blocked, done, deleted",
		"Active definition: project/rules.lisp:2", "readiness policy", "Any other result is an error",
	} {
		if !strings.Contains(details, wanted) {
			t.Fatalf("hook details do not contain %q:\n%s", wanted, details)
		}
	}
	simulation := newDrawnSimulation(t, app, 120, 40)
	content := simulationText(simulation, 120, 40)
	if !strings.Contains(content, "readinessRule") || !strings.Contains(content, "Active definition") {
		t.Fatalf("hook reference is not rendered:\n%s", content)
	}

	pressKey(t, screen.List, tcell.KeyEnter, 0)
	if app.mode != "logic-editor" || app.activeLogicSources.active == nil || app.activeLogicSources.active.layer != logic.LayerProject {
		t.Fatalf("hook Enter did not open the active project definition: mode = %q", app.mode)
	}
	newDrawnSimulation(t, app, 120, 40)
	row, _, _, _ := app.activeLogicSources.editor.Area.GetCursor()
	if row != 1 {
		t.Fatalf("hook definition cursor row = %d, want project definition line 2", row)
	}
}

func TestLogicReferencePrimitiveEnterJumpsToUsage(t *testing.T) {
	app, _ := newTestApp(t)
	app.ShowLogicSources()
	screen := app.ShowLogicReference()
	screen.Input.SetText("entityDependsPath")
	first := app.Service.SearchLogicSources("entityDependsPath")[0]

	pressKey(t, screen.List, tcell.KeyEnter, 0)
	sources := app.activeLogicSources
	if app.mode != "logic-file" || sources.active == nil || sources.active.layer != first.Layer || sources.active.name != first.File {
		t.Fatalf("primitive Enter opened mode %q, buffer %+v; want %s/%s", app.mode, sources.active, first.Layer, first.File)
	}
	row, _ := sources.viewer.view.GetScrollOffset()
	if row != first.Line-1 {
		t.Fatalf("primitive usage scroll row = %d, want %d", row, first.Line-1)
	}
}

func TestLogicReferenceRoundTripFromViewerAndEditor(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [] 2)\n")
	sources := app.ShowLogicSources()

	viewer := sources.OpenAt(projectIndex(t, sources))
	newDrawnSimulation(t, app, 120, 40)
	help := app.ShowHelp()
	if !strings.Contains(help.GetText(false), "p Domain primitives") {
		t.Fatalf("viewer help does not register p for logic.reference:\n%s", help.GetText(false))
	}
	pressKey(t, help, tcell.KeyEscape, 0)
	pressKey(t, frontPage(t, app), tcell.KeyRune, 'p')
	if app.mode != "logic-reference" || app.activeLogicReference == nil {
		t.Fatalf("p from viewer opened mode %q with reference %v", app.mode, app.activeLogicReference)
	}
	pressKey(t, app.activeLogicReference.Layout, tcell.KeyEscape, 0)
	if app.mode != "logic-file" || app.activeLogicFile != viewer {
		t.Fatalf("Escape returned to mode %q with viewer %v, want original viewer", app.mode, app.activeLogicFile)
	}

	editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "mine.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	pressKey(t, frontPage(t, app), tcell.KeyRune, 'p')
	if app.mode != "logic-reference" || app.activeLogicReference == nil {
		t.Fatalf("p from editor opened mode %q with reference %v", app.mode, app.activeLogicReference)
	}
	pressKey(t, app.activeLogicReference.Layout, tcell.KeyEscape, 0)
	if app.mode != "logic-editor" || app.activeLogicEditor != editor {
		t.Fatalf("Escape returned to mode %q with editor %v, want original editor", app.mode, app.activeLogicEditor)
	}
}

func assertPrimitiveMatchesRegistry(t *testing.T, actual, expected logic.Primitive) {
	t.Helper()
	if actual.Name != expected.Name || !reflect.DeepEqual(actual.Args, expected.Args) ||
		actual.Result != expected.Result || actual.Description != expected.Description ||
		actual.Example != expected.Example || actual.ExampleResult != expected.ExampleResult ||
		actual.Signature() != expected.Signature() {
		t.Fatalf("primitive differs from registry:\nactual: %+v\nexpected: %+v", actual, expected)
	}
}
