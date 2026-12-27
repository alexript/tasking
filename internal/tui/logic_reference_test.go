package tui

import (
	"reflect"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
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
	if len(screen.primitives) != len(reference.Primitives) || len(screen.filtered) != len(reference.Primitives) {
		t.Fatalf("primitives = %d, filtered = %d, registry = %d", len(screen.primitives), len(screen.filtered), len(reference.Primitives))
	}
	for index, expected := range reference.Primitives {
		assertPrimitiveMatchesRegistry(t, screen.primitives[index], expected)
	}

	screen.Input.SetText("entityDependsPath")
	if len(screen.filtered) != 1 || screen.filtered[0].Name != "entityDependsPath" {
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
		for _, wanted := range []string{"Domain primitives", "entityDependsPath", "from string to string", "Example"} {
			if !strings.Contains(content, wanted) {
				t.Fatalf("reference at %dx%d does not contain %q:\n%s", size[0], size[1], wanted, content)
			}
		}
	}

	screen.Input.SetText("no-such-primitive")
	emptyText, _ := screen.List.GetItemText(0)
	if len(screen.filtered) != 0 || emptyText != "(no matching primitives)" {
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

func assertPrimitiveMatchesRegistry(t *testing.T, actual, expected logic.Primitive) {
	t.Helper()
	if actual.Name != expected.Name || !reflect.DeepEqual(actual.Args, expected.Args) ||
		actual.Result != expected.Result || actual.Description != expected.Description ||
		actual.Example != expected.Example || actual.ExampleResult != expected.ExampleResult ||
		actual.Signature() != expected.Signature() {
		t.Fatalf("primitive differs from registry:\nactual: %+v\nexpected: %+v", actual, expected)
	}
}
