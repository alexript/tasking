package config

import (
	"github.com/alexript/tasking/internal/storage"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
)

func TestLocaleLayerPriorityAndNormalization(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "ru_RU.UTF-8")
	projectRoot := filepath.Join(root, "project")
	writeConfig(t, filepath.Join(root, "user", "tasking", storage.ConfigFileName), map[string]any{"locale": "fr-CA"})
	writeConfig(t, filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName), map[string]any{"locale": "de_AT"})
	loaded, err := Load(LoadOptions{ProjectRoot: projectRoot, CLI: map[string]any{"locale": "es_MX.UTF-8"}, Session: map[string]any{"locale": "ja_JP"}})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.String("locale") != "ja-JP" || loaded.Source("locale") != "session" || l10n.Locale() != "ja-JP" {
		t.Fatalf("locale = %q, source = %q, active = %q", loaded.String("locale"), loaded.Source("locale"), l10n.Locale())
	}
	loaded, err = Load(LoadOptions{ProjectRoot: projectRoot, CLI: map[string]any{"locale": "es_MX.UTF-8"}})
	if err != nil || loaded.String("locale") != "es-ES" || loaded.Source("locale") != "cli" {
		t.Fatalf("CLI locale = %#v, %v", loaded.Values, err)
	}
	loaded, err = Load(LoadOptions{ProjectRoot: projectRoot})
	if err != nil || loaded.String("locale") != "de-DE" || loaded.Source("locale") != "project" {
		t.Fatalf("project locale = %#v, %v", loaded.Values, err)
	}
	if err := ResetProjectOverride(projectRoot, "locale"); err != nil {
		t.Fatal(err)
	}
	loaded, err = Load(LoadOptions{ProjectRoot: projectRoot})
	if err != nil || loaded.String("locale") != "fr-FR" || loaded.Source("locale") != "user" {
		t.Fatalf("inherited locale = %#v, %v", loaded.Values, err)
	}
}

func TestUnsupportedExplicitLocaleFails(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	projectRoot := filepath.Join(root, "project")
	writeConfig(t, filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName), map[string]any{"locale": "not-a-locale"})
	loaded, err := Load(LoadOptions{ProjectRoot: projectRoot, CLI: map[string]any{"locale": "en-US"}})
	if err != nil || loaded.String("locale") != "en-US" {
		t.Fatalf("CLI did not override invalid project locale: %#v, %v", loaded, err)
	}
	before := l10n.Locale()
	if _, err := Load(LoadOptions{ProjectRoot: projectRoot}); err == nil || !strings.Contains(err.Error(), "not-a-locale") {
		t.Fatalf("invalid project locale error = %v", err)
	}
	if l10n.Locale() != before {
		t.Fatalf("invalid locale changed active locale to %q", l10n.Locale())
	}
}

func TestUnsupportedSystemLocaleFallsBackToEnglish(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	t.Setenv("LC_ALL", "unsupported")
	t.Setenv("LC_MESSAGES", "also-unsupported")
	t.Setenv("LANG", "xx-XX")
	loaded, err := Load(LoadOptions{})
	if err != nil || loaded.String("locale") != l10n.DefaultLocale || l10n.Locale() != l10n.DefaultLocale {
		t.Fatalf("system fallback = %#v, active = %q, error = %v", loaded, l10n.Locale(), err)
	}
}
