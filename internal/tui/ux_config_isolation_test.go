package tui

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

func setHostileHostConfig(t *testing.T) {
	t.Helper()
	xdgConfig := t.TempDir()
	if err := os.MkdirAll(filepath.Join(xdgConfig, "tasking"), 0o755); err != nil {
		t.Fatal(err)
	}
	hostConfig := `locale: ru-RU
theme: light
nerdfont: always
scrollbars: false
default_priority:
  bug: 10
  task: 5
search:
  limit: 7
  sort: priority
  group: kind
`
	if err := os.WriteFile(filepath.Join(xdgConfig, "tasking", storage.ConfigFileName), []byte(hostConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", xdgConfig)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("NERDFONT", "1")
	t.Setenv("LANG", "ru_RU.UTF-8")
}

func requireUXDefaultConfig(t *testing.T, cfg *config.Config, wantLocale string) {
	t.Helper()
	if got := cfg.String("theme"); got != "default" {
		t.Errorf("theme = %q, want default", got)
	}
	if got := cfg.String("nerdfont"); got != "never" {
		t.Errorf("nerdfont = %q, want never", got)
	}
	if got := cfg.Bool("scrollbars"); !got {
		t.Errorf("scrollbars = false, want default true")
	}
	if got := cfg.String("locale"); got != wantLocale {
		t.Errorf("locale = %q, want %q", got, wantLocale)
	}
	for _, kind := range []string{"epic", "story", "task", "subtask", "bug"} {
		got, err := cfg.Int("default_priority." + kind)
		if err != nil || got != 20 {
			t.Errorf("default_priority.%s = %d (%v), want 20", kind, got, err)
		}
	}
	if got, err := cfg.Int("search.limit"); err != nil || got != 100 {
		t.Errorf("search.limit = %d (%v), want 100", got, err)
	}
	if got := cfg.String("search.sort"); got != "relevance" {
		t.Errorf("search.sort = %q, want relevance", got)
	}
}

func TestUXSessionConfigIgnoresHostXDGAndEnvironment(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	setHostileHostConfig(t)

	app, err := NewUXApp(context.Background(), testUXFixture(), UXAppOptions{TempParent: t.TempDir(), Locale: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	requireUXDefaultConfig(t, app.Config, "en-US")
	if app.ColorTheme.Name != "default" || app.nerdFontEnabled() {
		t.Fatalf("applied theme/icons = %q/%v, want default/false", app.ColorTheme.Name, app.nerdFontEnabled())
	}
	if got := app.symbol(domain.KindBug); got != "B" {
		t.Fatalf("bug marker = %q, want text marker B", got)
	}
	if l10n.Locale() != "en-US" {
		t.Fatalf("active locale = %q, want en-US", l10n.Locale())
	}

	settings := app.ShowSettings()
	if err := settings.ApplySession(); err != nil {
		t.Fatalf("ApplySession(): %v", err)
	}
	requireUXDefaultConfig(t, app.Config, "en-US")
	settings.Close()

	ruApp, err := NewUXApp(context.Background(), testUXFixture(), UXAppOptions{TempParent: t.TempDir(), Locale: "ru-RU"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ruApp.CloseUX() })
	requireUXDefaultConfig(t, ruApp.Config, "ru-RU")

	enApp, err := NewUXApp(context.Background(), testUXFixture(), UXAppOptions{TempParent: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = enApp.CloseUX() })
	requireUXDefaultConfig(t, enApp.Config, l10n.DefaultLocale)
}

func TestUXSessionFixtureConfigurationOverridesDeterministicBase(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	setHostileHostConfig(t)

	fixture := testUXFixture()
	fixture.Configuration = &ux.FixtureConfiguration{
		User:    "theme: dark\nnerdfont: always\ndefault_priority:\n  bug: 42\n",
		Project: "search:\n  limit: 55\n",
	}
	app, err := NewUXApp(context.Background(), fixture, UXAppOptions{TempParent: t.TempDir(), Locale: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })

	if got := app.Config.String("theme"); got != "dark" || app.ColorTheme.Name != "dark" {
		t.Fatalf("fixture theme = %q / %q, want dark", got, app.ColorTheme.Name)
	}
	if got := app.Config.String("nerdfont"); got != "always" || !app.nerdFontEnabled() {
		t.Fatalf("fixture nerdfont = %q (%v), want always/true", got, app.nerdFontEnabled())
	}
	if got, err := app.Config.Int("default_priority.bug"); err != nil || got != 42 {
		t.Fatalf("fixture default_priority.bug = %d (%v), want 42", got, err)
	}
	if got, err := app.Config.Int("default_priority.task"); err != nil || got != 20 {
		t.Fatalf("non-overridden default_priority.task = %d (%v), want base default 20", got, err)
	}
	if got, err := app.Config.Int("search.limit"); err != nil || got != 55 {
		t.Fatalf("project search.limit = %d (%v), want 55", got, err)
	}
	if app.Config.Bool("scrollbars") != true || app.Config.String("locale") != "en-US" {
		t.Fatalf("non-overridden base values leaked from host: scrollbars=%v locale=%q", app.Config.Bool("scrollbars"), app.Config.String("locale"))
	}
}
