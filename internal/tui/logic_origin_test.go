package tui

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLogicViewerAnnotatesOverriddenAndAddedDefinitions(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	// readinessRule overrides the built-in rule; myPolicy is new relative
	// to the base layer.
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn readinessRule [id] \"ready\")\n(defn myPolicy [id] \"ok\")\n")

	screen := app.ShowLogicSources()
	screen.OpenAt(builtinIndexOf(t, screen, "readiness.lisp"))
	pressKey(t, screen.viewer.flex, 'o', 0)

	labels := listLabels(screen.viewer.outline.List)
	joined := strings.Join(labels, "\n")
	if !strings.Contains(joined, "readinessRule") || !strings.Contains(joined, "overridden by Personal") {
		t.Fatalf("built-in outline misses the override marker:\n%s", joined)
	}

	// The personal file: its own readinessRule wins (no marker), myPolicy
	// is marked as new relative to the base layer.
	screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	labels = listLabels(screen.editor.outline.List)
	joined = strings.Join(labels, "\n")
	if strings.Contains(joined, "overridden by") {
		t.Fatalf("personal outline must not mark its own winning definitions:\n%s", joined)
	}
	if !strings.Contains(joined, "myPolicy") || !strings.Contains(joined, "new") {
		t.Fatalf("personal outline misses the new marker:\n%s", joined)
	}
}

func TestLogicViewerTitleMarksShadowedFiles(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "readiness.lisp", "(defn readinessRule [id] \"ready\")\n")

	screen := app.ShowLogicSources()
	viewer := screen.OpenAt(builtinIndexOf(t, screen, "readiness.lisp"))
	title := viewer.GetTitle()
	if !strings.Contains(title, "shadowed by Personal") {
		t.Fatalf("viewer title = %q, want the shadow marker", title)
	}

	// The upper file itself is not shadowed.
	screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "readiness.lisp"))
	if title := screen.editor.Area.GetTitle(); strings.Contains(title, "shadowed") {
		t.Fatalf("editor title = %q, want no shadow marker for the upper file", title)
	}
}

func listLabels(list interface {
	GetItemCount() int
	GetItemText(index int) (string, string)
}) []string {
	var labels []string
	for index := 0; index < list.GetItemCount(); index++ {
		main, _ := list.GetItemText(index)
		labels = append(labels, main)
	}
	return labels
}
