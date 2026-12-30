package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/theme"
	"github.com/rivo/tview"
)

func TestLowContrastCustomThemeFallsBackToBuiltinsOnStartup(t *testing.T) {
	previousStyles := tview.Styles
	t.Cleanup(func() { tview.Styles = previousStyles })
	app, _ := newTestApp(t)
	themePath := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "tasking", "themes", "broken-contrast.yaml")
	if err := os.MkdirAll(filepath.Dir(themePath), 0o755); err != nil {
		t.Fatal(err)
	}
	contents := "name: broken-contrast\nlabel: Broken Contrast\nprimary-text: '#101010'\naccent: '#181818'\n"
	if err := os.WriteFile(themePath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Service.SaveConfiguration(t.Context(), config.ScopeProject, map[string]any{"theme": "broken-contrast"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NO_COLOR", "")

	reopened := New(app.Service)
	cleanupTestApp(t, reopened)
	if reopened.ColorTheme.Name != theme.Default().Name {
		t.Fatalf("fallback theme = %q, want built-in default %q", reopened.ColorTheme.Name, theme.Default().Name)
	}
	if reopened.ColorTheme.Accent != theme.Default().Accent {
		t.Fatalf("fallback accent = %v, want built-in default accent %v", reopened.ColorTheme.Accent, theme.Default().Accent)
	}
	status := reopened.Status.GetText(false)
	if !strings.Contains(status, "broken-contrast") || !strings.Contains(status, "low contrast") {
		t.Fatalf("startup status does not surface theme contrast error: %q", status)
	}
}
