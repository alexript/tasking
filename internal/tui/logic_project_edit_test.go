package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestLogicEditorSavesProjectLayer(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn rules [] 1)\n")

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(projectIndexOf(t, screen, "rules.lisp"))
	if editor == nil {
		t.Fatal("OpenEditorAt returned nil for a project file")
	}
	newDrawnSimulation(t, app, 120, 40)
	editor.Area.Replace(0, editor.Area.GetTextLength(), "(defn rules [] 2)\n")
	if !screen.active.dirty {
		t.Fatal("project buffer not marked dirty after an edit")
	}
	editor.Save()
	if screen.active.dirty {
		t.Fatal("project buffer still dirty after save")
	}
	data, err := os.ReadFile(filepath.Join(projectDir, "rules.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "(defn rules [] 2)\n" {
		t.Fatalf("project file = %q", data)
	}
}

func TestLogicEditorSaveReloadsLogic(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(defn readinessRule [id] \"before\")\n")

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(projectIndexOf(t, screen, "rules.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	editor.Area.Replace(0, editor.Area.GetTextLength(), "(defn readinessRule [id] \"after\")\n")
	applied := make(chan struct{}, 1)
	app.queueUpdate = func(update func()) {
		update()
		select {
		case applied <- struct{}{}:
		default:
		}
	}
	editor.Save()
	select {
	case <-applied:
	case <-time.After(5 * time.Second):
		t.Fatal("save did not reload the logic layers")
	}

	value, err := app.Service.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "after" {
		t.Fatalf("hook after save = %s, %v; want after", value.StringForm(), err)
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "logic reloaded") {
		t.Fatalf("status after save = %q, want reload summary", status)
	}
}

func TestLogicEditorCtrlSAppliesPersonalRules(t *testing.T) {
	app, _ := newTestApp(t)
	sources := app.ShowLogicSources()
	form := sources.ShowCreateForm()
	form.name.SetText("personal_rules")
	if err := form.create(); err != nil {
		t.Fatalf("create personal source: %v", err)
	}
	editor := app.activeLogicEditor
	if editor == nil {
		t.Fatal("created personal source did not open the editor")
	}
	if editor.buffer.layer != logic.LayerPersonal {
		t.Fatalf("created source opened layer %q, want personal", editor.buffer.layer)
	}
	newDrawnSimulation(t, app, 120, 40)
	editor.Area.Replace(0, editor.Area.GetTextLength(), "(defn readinessRule [id] \"personal-after\")\n")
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
		t.Fatal("Ctrl+S did not reload the personal logic layers")
	}

	value, err := app.Service.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "personal-after" {
		t.Fatalf("hook after personal Ctrl+S = %s, %v; want personal-after", value.StringForm(), err)
	}
	if status := app.Status.GetText(false); !strings.Contains(status, "logic reloaded") {
		t.Fatalf("status after personal Ctrl+S = %q, want reload summary", status)
	}
}

func TestLogicEditorHighlightsLispWithTheme(t *testing.T) {
	app, _ := newTestApp(t)
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", "(and t \"ok\" 42) // note\n")
	colors := theme.Default()
	colors.Accent = tcell.GetColor("#110203")
	colors.Muted = tcell.GetColor("#040506")
	colors.Highlight = tcell.GetColor("#070809")
	colors.Styles.SecondaryTextColor = tcell.GetColor("#0a0b0c")
	colors.Styles.GraphicsColor = tcell.GetColor("#0d0e0f")
	app.ColorTheme = colors

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(projectIndexOf(t, screen, "rules.lisp"))
	simulation := newDrawnSimulation(t, app, 120, 40)
	x, y, _, _ := editor.Area.GetInnerRect()
	for name, check := range map[string]struct {
		offset int
		color  tcell.Color
	}{
		"punctuation": {0, colors.Styles.GraphicsColor},
		"keyword":     {1, colors.Accent},
		"string":      {7, colors.Highlight},
		"number":      {12, colors.Styles.SecondaryTextColor},
		"comment":     {16, colors.Muted},
	} {
		_, _, style, _ := simulation.GetContent(x+check.offset, y)
		foreground, _, _ := style.Decompose()
		if foreground != check.color {
			t.Errorf("%s foreground = %v, want %v", name, foreground, check.color)
		}
	}

	selectedBackground := tcell.GetColor("#a0a1a2")
	editor.Area.SetSelectedStyle(tcell.StyleDefault.Foreground(colors.Styles.PrimaryTextColor).Background(selectedBackground))
	editor.Area.Select(7, 11)
	simulation = newDrawnSimulation(t, app, 120, 40)
	_, _, style, _ := simulation.GetContent(x+8, y)
	foreground, background, _ := style.Decompose()
	if foreground != colors.Styles.PrimaryTextColor || background != selectedBackground {
		t.Fatalf("selected cells must keep selection style foreground/background, got foreground %v, background %v", foreground, background)
	}
}

func TestLogicEditorCloseConfirmsUnsavedChanges(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	newDrawnSimulation(t, app, 120, 40)
	editor.Area.Replace(0, editor.Area.GetTextLength(), "(defn mine [] 2)\n")
	if br := editor.GomacsBridge(); br == nil || !br.Dirty() || br.Buffer().TextContent() != "(defn mine [] 2)\n" {
		t.Fatal("gomacs bridge missing dirty edit before close confirmation")
	}

	// Esc with unsaved edits asks first; Escape on the modal keeps the
	// editor open.
	pressKey(t, editor.layout, tcell.KeyEscape, 0)
	_, front := app.Pages.GetFrontPage()
	if _, ok := front.(*tview.Modal); !ok {
		t.Fatalf("front page = %T, want the confirmation modal", front)
	}
	pressKey(t, front, tcell.KeyEscape, 0) // modal Esc = cancel
	if app.mode != "logic-editor" || screen.active == nil || !screen.active.dirty {
		t.Fatalf("cancel closed the editor or lost the dirty state: mode = %q", app.mode)
	}

	// Esc again; the modal focuses Cancel by default, so Tab moves to
	// Discard, and Enter drops the buffer and its unsaved edits.
	pressKey(t, editor.layout, tcell.KeyEscape, 0)
	_, front = app.Pages.GetFrontPage()
	pressKey(t, front, tcell.KeyTab, 0)
	pressKey(t, front, tcell.KeyEnter, 0)
	if app.mode != "logic" {
		t.Fatalf("mode after discard = %q, want logic", app.mode)
	}
	if got := len(screen.buffers.list()); got != 0 {
		t.Fatalf("buffers after discard = %d, want 0 (dropped)", got)
	}
	if got := editor.GomacsManager().Len(); got != 0 {
		t.Fatalf("gomacs manager still holds %d bridges after discard", got)
	}
	data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "(defn mine [] 1)\n" {
		t.Fatalf("discard overwrote the file: %q", data)
	}

	// Reopening reads the file from disk again.
	screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	if got := screen.editor.Area.GetText(); got != "(defn mine [] 1)\n" {
		t.Fatalf("reopened content = %q", got)
	}
	if br := screen.editor.GomacsBridge(); br == nil || br.Buffer().TextContent() != "(defn mine [] 1)\n" || br.Dirty() {
		t.Fatalf("reopened gomacs bridge not clean/synced: dirty=%v", br.Dirty())
	}
}

func TestLogicEditorCloseWithoutChangesSkipsConfirmation(t *testing.T) {
	app, _ := newTestApp(t)
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, "mine.lisp", "(defn mine [] 1)\n")

	screen := app.ShowLogicSources()
	editor := screen.OpenEditorAt(personalLogicEntryIndex(t, screen, "mine.lisp"))
	pressKey(t, editor.layout, tcell.KeyEscape, 0)
	if app.mode != "logic" {
		t.Fatalf("mode = %q, want logic (clean buffer closes without asking)", app.mode)
	}
	if got := len(screen.buffers.list()); got != 1 {
		t.Fatalf("clean buffer dropped on close: %d buffers, want 1", got)
	}
}
