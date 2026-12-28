package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestLogicQuickOpenFuzzyFileJump(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [] 2)\n")

	sources := app.ShowLogicSources()
	pressKey(t, sources.Layout, tcell.KeyCtrlP, 0)
	if app.mode != "logic-quick-open" {
		t.Fatalf("Ctrl+P mode = %q, want logic-quick-open", app.mode)
	}
	quick := sources.ShowLogicQuickOpen()
	if len(quick.matches) == 0 {
		t.Fatal("quick-open has no files in the empty query")
	}
	quick.Input.SetText("rules")
	if len(quick.matches) == 0 || quick.matches[0].File.Name != "rules.lisp" || quick.matches[0].File.Layer != logic.LayerProject {
		t.Fatalf("quick-open matches = %+v, want project/rules.lisp first", quick.matches)
	}
	quick.List.SetCurrentItem(0)
	pressKey(t, quick.List, tcell.KeyEnter, 0)
	if app.mode != "logic-editor" || sources.active == nil || sources.active.name != "rules.lisp" {
		t.Fatalf("quick-open jump mode = %q, buffer = %+v", app.mode, sources.active)
	}
}

func TestLogicQuickOpenNoMatchesAndEscape(t *testing.T) {
	app, _ := newTestApp(t)
	sources := app.ShowLogicSources()
	quick := sources.ShowLogicQuickOpen()
	quick.Input.SetText("no-such-file-anywhere")
	labels := listLabels(quick.List)
	if len(labels) != 1 || !strings.Contains(labels[0], "no matches") {
		t.Fatalf("no-match labels = %v", labels)
	}
	pressKey(t, quick.Layout, tcell.KeyEscape, 0)
	if app.mode != "logic" {
		t.Fatalf("mode after Escape = %q, want logic", app.mode)
	}
}
