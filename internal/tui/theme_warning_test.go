package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

type colorlessScreen struct {
	tcell.SimulationScreen
}

func (colorlessScreen) Colors() int { return 0 }

func TestColorsDisabledScreenWarnsOnFirstDraw(t *testing.T) {
	app, _ := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.checkScreenColors(colorlessScreen{screen})
	wanted := l10n.Tr("tui.colors_disabled_terminal", app.Config.String("theme"))
	if text := app.Status.GetText(true); !strings.Contains(text, l10n.Tr("tui.warning")) || !strings.Contains(text, wanted) {
		t.Fatalf("status = %q, want warning %q", text, wanted)
	}
}

func TestColorsSupportedScreenKeepsHints(t *testing.T) {
	app, _ := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.checkScreenColors(screen)
	if !app.Status.hints {
		t.Fatalf("status = %q, want hints", app.Status.GetText(true))
	}
}

func TestColorsDisabledScreenWarnsOnce(t *testing.T) {
	app, _ := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.checkScreenColors(colorlessScreen{screen})
	app.Status.SetText("saved")
	app.checkScreenColors(colorlessScreen{screen})
	if text := app.Status.GetText(true); text != "saved" {
		t.Fatalf("status = %q, want the warning to fire once", text)
	}
}

func TestNoColorEnvironmentWarnsAtStartup(t *testing.T) {
	app, _ := newTestAppWithNoColor(t, "1")
	wanted := l10n.Tr("tui.colors_disabled_no_color", app.Config.String("theme"))
	if text := app.Status.GetText(true); !strings.Contains(text, l10n.Tr("tui.warning")) || !strings.Contains(text, wanted) {
		t.Fatalf("status = %q, want warning %q", text, wanted)
	}
}

func TestUnknownThemeReportsErrorAtStartup(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "xdg-user"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(root, "xdg-system"))
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(root, storage.ProjectDirName, storage.ConfigFileName)
	if err := os.WriteFile(configPath, []byte("schema_version: 1\ntheme: bogus-theme\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	app := New(entityService)
	cleanupTestApp(t, app)
	wanted := l10n.Tr("error.unknown_theme", "bogus-theme")
	if text := app.Status.GetText(true); !strings.Contains(text, l10n.Tr("tui.error")) || !strings.Contains(text, wanted) {
		t.Fatalf("status = %q, want error %q", text, wanted)
	}
}
