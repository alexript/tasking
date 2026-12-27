package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/storage"
)

func TestLogicViewerHighlightsLispWithTheme(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	content := "(and t \"ok\" 42) ; note\n"
	writeTUILogicFile(t, projectDir, "rules.lisp", content)

	screen := app.ShowLogicSources()
	viewer := screen.OpenAt(projectIndex(t, screen))
	if viewer == nil {
		t.Fatal("read-only viewer did not open")
	}
	if got, want := viewer.GetText(false), highlightLisp(content, app.ColorTheme); got != want {
		t.Fatalf("viewer highlighted text = %q, want %q", got, want)
	}
	if app.activeLogicEditor != nil {
		t.Fatal("read-only viewer opened the editor")
	}
}

func TestLogicViewerReloadAppliesExternalChangesThroughQueue(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [] 1)\n")

	screen := app.ShowLogicSources()
	viewer := screen.OpenAt(projectIndex(t, screen))
	updated := "(defn rules [] 2) ; external update\n"
	writeTUILogicFile(t, projectDir, "rules.lisp", updated)
	reloadAndWait(t, app, screen)

	if screen.active.content != updated {
		t.Fatalf("active buffer after reload = %q, want %q", screen.active.content, updated)
	}
	if got, want := viewer.GetText(false), highlightLisp(updated, app.ColorTheme); got != want {
		t.Fatalf("viewer after reload = %q, want highlighted external content %q", got, want)
	}
	if strings.Contains(viewer.GetText(true), "(defn rules [] 1)") {
		t.Fatal("viewer kept the stale source after reload")
	}
}
