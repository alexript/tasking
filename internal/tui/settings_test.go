package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
)

func TestSettingsScopesSourcesAndReset(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root+"/user")
	t.Setenv("XDG_CONFIG_DIRS", root+"/system")
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	settings.Scope.SetCurrentOption(0)
	settings.Theme.SetText("user-theme")
	settings.SearchSort.SetText("priority")
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.String("theme") != "user-theme" || loaded.Source("theme") != "user" {
		t.Fatalf("user settings = %#v", loaded.Values)
	}

	settings.Scope.SetCurrentOption(1)
	settings.Theme.SetText("project-theme")
	settings.SearchGroup.SetText("kind")
	settings.Agents.SetText("test:\n  command: agent\n  args: [run]\n", true)
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	loaded, _ = config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if loaded.String("theme") != "project-theme" || loaded.Source("theme") != "project" || loaded.String("search.sort") != "priority" {
		t.Fatalf("project settings = %#v", loaded.Values)
	}
	if !strings.Contains(settings.Sources.GetText(true), "source: project") {
		t.Fatalf("sources = %q", settings.Sources.GetText(true))
	}
	settings.ResetKey.SetCurrentOption(0)
	if err := settings.Reset(); err != nil {
		t.Fatal(err)
	}
	loaded, _ = config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if loaded.String("theme") != "user-theme" || loaded.String("search.group") != "kind" {
		t.Fatalf("settings after reset = %#v", loaded.Values)
	}
	settings.Close()
}

func TestSettingsRejectsInvalidAgentsYAML(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root+"/user")
	t.Setenv("XDG_CONFIG_DIRS", root+"/system")
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	settings.Agents.SetText("[invalid", true)
	if err := settings.Save(); err == nil {
		t.Fatal("invalid agents YAML accepted")
	}
	settings.Close()
}
