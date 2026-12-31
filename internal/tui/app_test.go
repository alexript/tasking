package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestMainScreenRendersOnSimulationScreen(t *testing.T) {
	app, task := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(120, 40)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(screen)
	screen.Show()
	content := simulationText(screen, 120, 40)
	for _, wanted := range []string{"tasking", "Entities", "Epic title", "Task title", "Details", "Dependencies", "ready"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("screen does not contain %q:\n%s", wanted, content)
		}
	}
	app.Select(task.ID)
	if details := app.Details.GetText(true); !strings.Contains(details, "Task title") || !strings.Contains(details, string(task.ID)) {
		t.Fatalf("details = %q", details)
	}
}

func TestRefreshSelectsDeterministicRootAndRepairsStaleSelection(t *testing.T) {
	app, task := newTestApp(t)
	story, _ := app.Service.Get(task.ParentID)
	second, err := app.Service.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Second root"})
	if err != nil {
		t.Fatal(err)
	}
	want := story.ParentID
	if second.ID < want {
		want = second.ID
	}
	for range 20 {
		app.selected = "TSK-stale"
		app.sessionMu.Lock()
		app.Session.Selected = "TSK-stale"
		app.sessionMu.Unlock()
		app.Refresh()
		if app.selected != want || !strings.Contains(app.Details.GetText(true), string(want)) {
			t.Fatalf("selected = %s, details = %q, want %s", app.selected, app.Details.GetText(true), want)
		}
	}
}

func TestHeaderShowsCurrentPage(t *testing.T) {
	app, _ := newTestApp(t)
	if !strings.Contains(app.Header.GetText(true), "main") {
		t.Fatalf("initial header = %q", app.Header.GetText(true))
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(160, 10)
	app.Layout().SetRect(0, 0, 160, 10)
	app.ShowSearch()
	app.Layout().Draw(screen)
	if content := simulationText(screen, 160, 10); !strings.Contains(content, "search") {
		t.Fatalf("search header = %q", content)
	}
	app.activeSearch.Close()
	if !strings.Contains(app.Header.GetText(true), "main") {
		t.Fatalf("restored header = %q", app.Header.GetText(true))
	}
	app.ShowSettings()
	if !strings.Contains(app.Header.GetText(true), "settings") {
		t.Fatalf("settings header = %q", app.Header.GetText(true))
	}
	app.activeSettings.Close()
}

func TestNewWithOptionsAppliesCLIConfig(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "user"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(root, "system"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(root, storage.ProjectDirName, storage.ConfigFileName)
	if err := os.WriteFile(configPath, []byte("schema_version: 1\ntheme: dark\nnerdfont: always\nscrollbars: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	app := NewWithOptions(entityService, config.LoadOptions{CLI: map[string]any{
		"theme": "light", "scrollbars": false,
	}})
	cleanupTestApp(t, app)
	if app.Config.String("theme") != "light" || app.Config.Source("theme") != "cli" || app.Config.Bool("scrollbars") {
		t.Fatalf("CLI config = %#v", app.Config.Values)
	}
	if app.Config.String("nerdfont") != "always" || app.Config.Source("nerdfont") != "project" {
		t.Fatalf("project config = %#v", app.Config.Values)
	}
}

func newTestApp(t *testing.T) (*App, *domain.Entity) {
	t.Helper()
	return newTestAppWithNoColor(t, "")
}

func newTestAppWithNoColor(t *testing.T, noColor string) (*App, *domain.Entity) {
	t.Helper()
	t.Setenv("NO_COLOR", noColor)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "xdg-user"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(root, "xdg-system"))
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic title"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story title", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Task title", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	app := New(entityService)
	app.Select(task.ID)
	cleanupTestApp(t, app)
	return app, task
}

func cleanupTestApp(t *testing.T, app *App) {
	t.Helper()
	t.Cleanup(func() {
		if app.activeLogicSources != nil {
			app.activeLogicSources.waitForReload()
		}
		app.flushSession()
	})
}

func uiValue[V any](app *App, read func() V) V {
	result := make(chan V, 1)
	app.Application.QueueUpdateDraw(func() { result <- read() })
	return <-result
}

func simulationText(screen tcell.SimulationScreen, width, height int) string {
	var output strings.Builder
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			cell, _, _, _ := screen.GetContent(x, y)
			output.WriteRune(cell)
		}
		output.WriteByte('\n')
	}
	return output.String()
}
