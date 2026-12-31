package tui

import (
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestThemesNerdFontHelpAndKeyOverrides(t *testing.T) {
	app, task := newTestApp(t)
	app.Config.Values["theme"] = "dark"
	app.Config.Values["nerdfont"] = "always"
	app.ApplyPreferences()
	if tview.Styles.PrimitiveBackgroundColor != tcell.ColorBlack {
		t.Fatalf("theme background = %v", tview.Styles.PrimitiveBackgroundColor)
	}
	if symbol := app.symbol(domain.KindEpic); symbol != "󰙅" {
		t.Fatalf("Nerd Font symbol = %q", symbol)
	}
	help := app.ShowHelp()
	if !strings.Contains(help.GetText(true), "navigation.parent") || !strings.Contains(help.GetText(true), "Current bindings") {
		t.Fatalf("help = %q", help.GetText(true))
	}
	app.Pages.RemovePage("help")

	settings := app.ShowSettings()
	settings.Scope.SetCurrentOption(0)
	selectSettingsTheme(t, settings, "light")
	settings.NerdFont.SetCurrentOption(1)
	settings.Keys.SetText("navigation.parent: [p]\n", true)
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	settings.Close()
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'p', tcell.ModNone))
	if app.Service.Tree(app.selected)[0].Entity.Kind != domain.KindStory {
		t.Fatalf("custom parent binding selected %s", app.selected)
	}
	if tview.Styles.PrimitiveBackgroundColor != tcell.ColorWhite {
		t.Fatal("saved theme was not applied")
	}
	if app.nerdFontEnabled() {
		t.Fatal("nerdfont never was not applied")
	}
	settings.Close()
	app.ApplyPreferences()
}

func TestHelpListsKeysForActions(t *testing.T) {
	app, _ := newTestApp(t)
	help := app.ShowHelp()
	defer app.Pages.RemovePage("help")
	rows := map[string]string{
		"settings.open":       " s ",
		"navigation.collapse": "-/Ctrl+Left",
	}
	found := map[string]bool{}
	for _, line := range strings.Split(help.GetText(true), "\n") {
		for id, key := range rows {
			if strings.Contains(line, id) {
				found[id] = true
				if !strings.Contains(line, key) {
					t.Fatalf("help action row %s lacks its key %q: %q", id, key, line)
				}
			}
		}
	}
	for id := range rows {
		if !found[id] {
			t.Fatalf("help has no %s row", id)
		}
	}
}

func TestConfiguredKeyConflictIsRejected(t *testing.T) {
	app, _ := newTestApp(t)
	app.Config.Values["keys"] = map[string]any{
		"navigation.parent": "p", "navigation.child": "p",
	}
	if err := app.applyConfiguredKeys(); err == nil {
		t.Fatal("duplicate configured key accepted")
	}
}

func TestSessionSaveIsDebounced(t *testing.T) {
	app, task := newTestApp(t)
	var calls atomic.Int32
	app.saveSessionState = func(string, state.Session) error {
		calls.Add(1)
		return nil
	}
	for range 20 {
		app.Select(task.ID)
	}
	app.flushSession()
	if got := calls.Load(); got != 1 {
		t.Fatalf("session writes = %d, want 1", got)
	}
}

func TestSessionFlushConcurrentWithTreeUpdates(t *testing.T) {
	app, task := newTestApp(t)
	app.saveSessionState = func(string, state.Session) error { return nil }
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 100 {
			app.sessionMu.Lock()
			app.sessionDirty = true
			app.sessionMu.Unlock()
			app.flushSession()
		}
	}()
	for range 100 {
		app.expandAncestors(task.ID)
		app.setBranchExpanded(task.ParentID, false)
		app.resizeTree(1)
	}
	<-done
}

func TestSessionSaveKeepsScheduledUpdateQueue(t *testing.T) {
	app, _ := newTestApp(t)
	scheduled := make(chan struct{}, 1)
	replaced := make(chan struct{}, 1)
	app.queueUpdate = func(func()) { scheduled <- struct{}{} }
	app.rememberSelection()
	app.queueUpdate = func(func()) { replaced <- struct{}{} }

	select {
	case <-scheduled:
	case <-replaced:
		t.Fatal("session timer used a queue replaced after scheduling")
	case <-time.After(sessionSaveDelay + time.Second):
		t.Fatal("session timer did not use the scheduled queue")
	}
}

func TestPanelResizePersistsSession(t *testing.T) {
	app, _ := newTestApp(t)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, ']', tcell.ModNone))
	if app.Session.TreeProportion != 2 {
		t.Fatalf("tree proportion = %d", app.Session.TreeProportion)
	}
	app.flushSession()
	loaded, err := state.Load(app.Service.Root())
	if err != nil || loaded.TreeProportion != 2 {
		t.Fatalf("saved session = %#v, error = %v", loaded, err)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, '[', tcell.ModNone))
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, '[', tcell.ModNone))
	if app.Session.TreeProportion != 1 {
		t.Fatalf("minimum tree proportion = %d", app.Session.TreeProportion)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, ']', tcell.ModNone))
	app.flushSession()
	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	if reopened.Session.TreeProportion != 2 {
		t.Fatalf("restored tree proportion = %d", reopened.Session.TreeProportion)
	}
}

func TestDetailsAndDependenciesHorizontalAtSupportedSizes(t *testing.T) {
	for _, test := range []struct {
		name   string
		width  int
		height int
	}{{"wide", 120, 40}, {"narrow", 80, 24}} {
		t.Run(test.name, func(t *testing.T) {
			app, _ := newTestApp(t)
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(test.width, test.height)
			app.Layout().SetRect(0, 0, test.width, test.height)
			app.Layout().Draw(screen)
			_, detailsY, detailsWidth, detailsHeight := app.Details.GetRect()
			_, dependenciesY, dependenciesWidth, dependenciesHeight := app.Dependencies.GetRect()
			if detailsY != dependenciesY || detailsHeight != dependenciesHeight {
				t.Fatalf("panels are not horizontal neighbors: Details y=%d h=%d, Dependencies y=%d h=%d", detailsY, detailsHeight, dependenciesY, dependenciesHeight)
			}
			if detailsWidth <= dependenciesWidth {
				t.Fatalf("Details width = %d, Dependencies width = %d", detailsWidth, dependenciesWidth)
			}
			if dependenciesWidth < 24 {
				t.Fatalf("Dependencies width = %d, want at least 24", dependenciesWidth)
			}
		})
	}
}

func TestDependencyProportionPersistsAcrossRuns(t *testing.T) {
	app, _ := newTestApp(t)
	app.updateSession(func(s *state.Session) { s.DependencyProportion = 2 })
	app.detailPanels.ResizeItem(app.Dependencies, 0, 2)
	app.flushSession()
	loaded, err := state.Load(app.Service.Root())
	if err != nil || loaded.DependencyProportion != 2 {
		t.Fatalf("saved session = %#v, error = %v", loaded, err)
	}
	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	if reopened.Session.DependencyProportion != 2 {
		t.Fatalf("restored dependency proportion = %d", reopened.Session.DependencyProportion)
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(120, 40)
	reopened.Layout().SetRect(0, 0, 120, 40)
	reopened.Layout().Draw(screen)
	_, _, detailsWidth, _ := reopened.Details.GetRect()
	_, _, dependenciesWidth, _ := reopened.Dependencies.GetRect()
	if detailsWidth != dependenciesWidth {
		t.Fatalf("restored widths: Details = %d, Dependencies = %d", detailsWidth, dependenciesWidth)
	}
}

func TestSessionRestoresWithoutChangingProjectMarkdown(t *testing.T) {
	app, task := newTestApp(t)
	app.Select(task.ID)
	app.updateSession(func(s *state.Session) {
		s.TreeProportion = 3
		s.DetailProportion = 4
	})
	if err := state.Save(app.Service.Root(), app.sessionSnapshot()); err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(app.Service.Root(), task.ID)
	before, _ := os.ReadFile(path)
	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	if reopened.selected != task.ID || reopened.Session.TreeProportion != 3 || reopened.Session.DetailProportion != 4 {
		t.Fatalf("restored session = %#v, selected = %s", reopened.Session, reopened.selected)
	}
	if !reopened.isExpanded(task.ID) {
		t.Fatal("expanded branch was not restored")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("session persistence changed project Markdown")
	}
}

func TestControlScreensRenderForEveryBuiltinTheme(t *testing.T) {
	for _, palette := range theme.Builtins().List() {
		for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
			t.Run(palette.Name, func(t *testing.T) {
				app, _ := newTestApp(t)
				app.Config.Values["theme"] = palette.Name
				app.ApplyPreferences()
				screen := tcell.NewSimulationScreen("UTF-8")
				if err := screen.Init(); err != nil {
					t.Fatal(err)
				}
				defer screen.Fini()
				screen.SetSize(size.width, size.height)
				app.Layout().SetRect(0, 0, size.width, size.height)
				app.Layout().Draw(screen)
				if content := simulationText(screen, size.width, size.height); !strings.Contains(content, "Task title") {
					t.Fatalf("main tree is not readable: %s", content)
				}
				form := app.ShowCreate(domain.KindEpic, "")
				screen.Clear()
				app.Layout().Draw(screen)
				if content := simulationText(screen, size.width, size.height); !strings.Contains(content, strings.TrimSpace(form.title.GetLabel())) {
					t.Fatalf("entity form is missing its title field: %s", content)
				}
				form.cancel()
				search := app.ShowSearch()
				screen.Clear()
				app.Layout().Draw(screen)
				if content := simulationText(screen, size.width, size.height); !strings.Contains(content, strings.TrimSpace(search.Query.GetLabel())) {
					t.Fatalf("search is missing its query field: %s", content)
				}
				search.Close()
				settings := app.ShowSettings()
				screen.Clear()
				app.Layout().Draw(screen)
				content := simulationText(screen, size.width, size.height)
				if !strings.Contains(content, strings.TrimSpace(settings.SearchLimit.GetLabel())) || !strings.Contains(content, settings.saveButton.GetLabel()) {
					t.Fatalf("settings controls are not visible: %s", content)
				}
				settings.Close()
			})
		}
	}
}

func TestSemanticColorsOnSimulationScreens(t *testing.T) {
	app, task := newTestApp(t)
	app.Config.Values["theme"] = "dark"
	app.ApplyPreferences()
	app.Select(task.ID)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(screen)
	screen.Show()
	requireScreenColor(t, screen, "tasking", app.ColorTheme.Accent)
	requireScreenColor(t, screen, "TSK", app.ColorTheme.KindColor("task"))
	if !strings.Contains(app.Details.GetText(false), semanticText("ready", app.ColorTheme.StateColor("ready"))) {
		t.Fatal("details do not contain the semantic state color")
	}
	requireScreenColor(t, screen, "Priority:", app.ColorTheme.Muted)
	_, selectedBackground, _ := app.nodes[task.ID].GetSelectedTextStyle().Decompose()
	if selectedBackground != app.ColorTheme.Styles.MoreContrastBackgroundColor {
		t.Fatalf("selected tree background = %v", selectedBackground)
	}

	form := app.ShowCreate(domain.KindTask, task.ParentID)
	form.Form.SetRect(0, 0, 100, 30)
	form.Form.Draw(screen)
	screen.Show()
	requireScreenColor(t, screen, "Title:", app.ColorTheme.Muted)

	search := app.ShowSearch()
	search.Layout.SetRect(0, 0, 120, 35)
	search.Layout.Draw(screen)
	screen.Show()
	for row, result := range search.rowResults {
		entity := search.flattenedResult(result).Entity
		kindCell := search.Results.GetCell(row, 0)
		kindColor := kindCell.Color
		if kindColor == tcell.ColorDefault {
			kindColor, _, _ = kindCell.Style.Decompose()
		}
		if kindColor.Hex() != app.ColorTheme.KindColor(string(entity.Kind)).Hex() {
			t.Errorf("search kind color = %v", kindColor)
		}
		state := domain.EntityState(app.Service.Entities(), entity.ID)
		stateCell := search.Results.GetCell(row, 3)
		stateColor := stateCell.Color
		if stateColor == tcell.ColorDefault {
			stateColor, _, _ = stateCell.Style.Decompose()
		}
		if stateColor.Hex() != app.ColorTheme.StateColor(string(state)).Hex() {
			t.Errorf("search state color = %v", stateColor)
		}
	}
	app.Config.Values["theme"] = "light"
	app.ApplyPreferences()
	if app.Details.GetBackgroundColor() != app.ColorTheme.Styles.PrimitiveBackgroundColor ||
		app.Dependencies.GetBackgroundColor() != app.ColorTheme.Styles.PrimitiveBackgroundColor {
		t.Fatal("runtime theme switch retained stale panel backgrounds")
	}
}

func requireScreenColor(t *testing.T, screen tcell.SimulationScreen, text string, expected tcell.Color) {
	t.Helper()

	cells, width, height := screen.GetContents()
	found := false
	for y := 0; y < height; y++ {
		runes := make([]rune, width)
		for x := 0; x < width; x++ {
			cell := cells[y*width+x]
			if len(cell.Runes) > 0 {
				runes[x] = cell.Runes[0]
			} else {
				runes[x] = ' '
			}
		}
		if index := strings.Index(string(runes), text); index >= 0 {
			found = true
			cellIndex := len([]rune(string(runes)[:index]))
			foreground, _, _ := cells[y*width+cellIndex].Style.Decompose()
			if foreground.Hex() == expected.Hex() {
				return
			}
		}
	}
	if found {
		t.Fatalf("%q was found without color %v", text, expected)
	}
	t.Fatalf("%q was not found on simulation screen", text)
}
