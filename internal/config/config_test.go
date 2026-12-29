package config

import (
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestLoadIsolatedIgnoresXDGAndPreservesBase(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	if err := os.MkdirAll(filepath.Join(root, "user", "tasking"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "user", "tasking", storage.ConfigFileName), []byte("[invalid"), 0o644); err != nil {
		t.Fatal(err)
	}
	projectRoot := filepath.Join(root, "project")
	writeConfig(t, filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName), map[string]any{
		"schema_version": 1, "theme": "project", "search": map[string]any{"sort": "priority"},
	})
	base := Default()
	base.Values["theme"] = "base"
	loaded, err := LoadIsolated(base, projectRoot, map[string]any{"theme": "session"})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.String("theme") != "session" || loaded.String("search.sort") != "priority" {
		t.Fatalf("isolated values = %#v", loaded.Values)
	}
	if loaded.Source("theme") != "session" || loaded.Source("search.sort") != "project" {
		t.Fatalf("isolated sources = %#v", loaded.Sources)
	}
	if base.String("theme") != "base" {
		t.Fatal("base configuration was mutated")
	}
	if base.String("search.sort") != "relevance" {
		t.Fatal("project values leaked into base configuration")
	}
	withoutSession, err := LoadIsolated(base, projectRoot, nil)
	if err != nil || withoutSession.String("theme") != "project" {
		t.Fatalf("project-only isolated config = %q, %v", withoutSession.String("theme"), err)
	}
}

func TestLoadLayerPriorityAndSources(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	writeConfig(t, filepath.Join(root, "system", "tasking", storage.ConfigFileName), map[string]any{
		"theme": "system", "scrollbars": false,
	})
	writeConfig(t, filepath.Join(root, "user", "tasking", storage.ConfigFileName), map[string]any{
		"theme": "user", "search": map[string]any{"limit": 25},
		"default_priority": map[string]any{"task": 10},
	})
	writeConfig(t, filepath.Join(root, "project", storage.ProjectDirName, storage.ConfigFileName), map[string]any{
		"theme": "project", "search": map[string]any{"sort": "priority"},
		"default_priority": map[string]any{"bug": 30},
	})

	config, err := Load(LoadOptions{
		ProjectRoot: filepath.Join(root, "project"),
		CLI:         map[string]any{"theme": "cli"},
		Session:     map[string]any{"nerdfont": "never"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := config.String("theme"); got != "cli" {
		t.Fatalf("theme = %q", got)
	}
	if got := config.Source("theme"); got != "cli" {
		t.Fatalf("theme source = %q", got)
	}
	if got := config.String("nerdfont"); got != "never" {
		t.Fatalf("nerdfont = %q", got)
	}
	if got := config.Bool("scrollbars"); got {
		t.Fatal("scrollbars should inherit false from system")
	}
	if got := mustConfigInt(t, config, "search.limit"); got != 25 {
		t.Fatalf("search.limit = %d", got)
	}
	if got := config.String("search.sort"); got != "priority" {
		t.Fatalf("search.sort = %q", got)
	}
	if got := config.Source("search.limit"); got != "user" {
		t.Fatalf("search.limit source = %q", got)
	}
	if got := mustConfigInt(t, config, "default_priority.task"); got != 10 {
		t.Fatalf("default_priority.task = %d", got)
	}
	if got := mustConfigInt(t, config, "default_priority.bug"); got != 30 {
		t.Fatalf("default_priority.bug = %d", got)
	}
	if got := mustConfigInt(t, config, "default_priority.epic"); got != 20 {
		t.Fatalf("default_priority.epic = %d", got)
	}
	if got := config.Source("default_priority.task"); got != "user" {
		t.Fatalf("default_priority.task source = %q", got)
	}
	if got := config.Source("default_priority.bug"); got != "project" {
		t.Fatalf("default_priority.bug source = %q", got)
	}
}

func TestResetProjectOverrideRestoresInheritedValue(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	userPath := filepath.Join(root, "user", "tasking", storage.ConfigFileName)
	writeConfig(t, userPath, map[string]any{"theme": "user"})
	projectRoot := filepath.Join(root, "project")
	writeConfig(t, filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName), map[string]any{
		"theme": "project", "scrollbars": false,
	})
	if err := ResetProjectOverride(projectRoot, "theme"); err != nil {
		t.Fatal(err)
	}
	config, err := Load(LoadOptions{ProjectRoot: projectRoot})
	if err != nil {
		t.Fatal(err)
	}
	if got := config.String("theme"); got != "user" {
		t.Fatalf("theme = %q", got)
	}
	if config.Bool("scrollbars") {
		t.Fatal("unrelated project override was removed")
	}
}

func TestLoadDoesNotPersistCLIOrSession(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	projectRoot := filepath.Join(root, "project")
	path := filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName)
	writeConfig(t, path, map[string]any{"theme": "project"})
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Load(LoadOptions{
		ProjectRoot: projectRoot,
		CLI:         map[string]any{"theme": "cli"},
		Session:     map[string]any{"nerdfont": "always"},
	})
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("transient layers changed project configuration")
	}
}

func TestSaveScopes(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	if _, err := Save(ScopeUser, "", map[string]any{"theme": "saved-user"}); err != nil {
		t.Fatal(err)
	}
	projectRoot := filepath.Join(root, "project")
	if _, err := Save(ScopeProject, projectRoot, map[string]any{"search": map[string]any{"limit": 10}}); err != nil {
		t.Fatal(err)
	}
	config, err := Load(LoadOptions{ProjectRoot: projectRoot})
	if err != nil {
		t.Fatal(err)
	}
	if config.String("theme") != "saved-user" || mustConfigInt(t, config, "search.limit") != 10 {
		t.Fatalf("unexpected values: %#v", config.Values)
	}
}

func TestMergeDeletionSemantics(t *testing.T) {
	destination := map[string]any{
		"theme":  "dark",
		"agents": map[string]any{"a": map[string]any{"command": "agent-a"}, "b": map[string]any{"command": "agent-b"}},
		"keys":   map[string]any{"search": "ctrl+f"},
	}
	merge(destination, map[string]any{
		"theme": nil,
		"agents": map[string]any{
			"a": nil,
			"b": map[string]any{"command": "agent-b2"},
		},
		"keys": nil,
		"work": map[string]any{"selection_mode": nil},
	})
	if _, exists := destination["theme"]; exists {
		t.Fatalf("nil patch value did not delete the key: %#v", destination)
	}
	if _, exists := destination["keys"]; exists {
		t.Fatalf("nil nested deletion removed the wrong key: %#v", destination)
	}
	agents, ok := destination["agents"].(map[string]any)
	if !ok || len(agents) != 1 || agents["b"].(map[string]any)["command"] != "agent-b2" {
		t.Fatalf("nested merge with deletion = %#v", destination["agents"])
	}
	if _, exists := destination["work"]; exists {
		t.Fatalf("deletion-only patch created an empty map: %#v", destination["work"])
	}

	merge(agents, map[string]any{"b": nil})
	if len(agents) != 0 {
		t.Fatalf("existing map should survive as empty: %#v", agents)
	}
}

func TestSaveRemovesDeletedAgent(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	userPath := filepath.Join(root, "user", "tasking", storage.ConfigFileName)
	writeConfig(t, userPath, map[string]any{
		"theme": "dark",
		"agents": map[string]any{
			"a": map[string]any{"command": "agent-a"},
			"b": map[string]any{"command": "agent-b"},
		},
	})
	if _, err := Save(ScopeUser, "", map[string]any{"agents": map[string]any{"a": nil}}); err != nil {
		t.Fatal(err)
	}
	values := readConfigFile(t, userPath)
	agents, _ := values["agents"].(map[string]any)
	if _, exists := agents["a"]; exists {
		t.Fatalf("deleted agent survived the save: %#v", values)
	}
	if agents["b"] == nil || values["theme"] != "dark" {
		t.Fatalf("unrelated keys were rewritten: %#v", values)
	}
	if _, err := Save(ScopeUser, "", map[string]any{"agents": nil}); err != nil {
		t.Fatal(err)
	}
	values = readConfigFile(t, userPath)
	if _, exists := values["agents"]; exists {
		t.Fatalf("agents key survived the save: %#v", values)
	}
	loaded, err := Load(LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.String("theme") != "dark" {
		t.Fatalf("unrelated values were lost: %#v", loaded.Values)
	}
}

func TestApplySkipsNullLayerValues(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	projectRoot := filepath.Join(root, "project")
	writeConfig(t, filepath.Join(root, "user", "tasking", storage.ConfigFileName), map[string]any{
		"theme": "dark",
		"agents": map[string]any{
			"a": map[string]any{"command": "agent-a"},
		},
	})
	writeConfig(t, filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName), map[string]any{
		"theme":  nil,
		"agents": map[string]any{"a": nil},
	})
	loaded, err := Load(LoadOptions{ProjectRoot: projectRoot})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.String("theme") != "dark" || loaded.Source("theme") != "user" {
		t.Fatalf("null layer value removed a lower-layer value: %#v", loaded.Values)
	}
	agents, ok := loaded.Value("agents")
	if !ok {
		t.Fatal("agents key is missing from the effective configuration")
	}
	agentMap, ok := agents.(map[string]any)
	if !ok || len(agentMap) != 1 {
		t.Fatalf("null layer value removed a lower-layer agent: %#v", agents)
	}
}

func readConfigFile(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]any{}
	if err := yaml.Unmarshal(data, &values); err != nil {
		t.Fatal(err)
	}
	return values
}

func TestProjectConfigSchemaVersion(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	projectRoot := filepath.Join(root, "project")
	if _, err := Save(ScopeProject, projectRoot, map[string]any{"theme": "dark"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName)
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "schema_version: 1") {
		t.Fatalf("saved config = %s, error = %v", data, err)
	}
	for _, content := range []string{"theme: dark\n", "schema_version: 999\ntheme: dark\n"} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(LoadOptions{ProjectRoot: projectRoot}); err == nil {
			t.Fatalf("invalid project schema accepted:\n%s", content)
		}
	}
}

func TestProjectSecretValidation(t *testing.T) {
	for _, test := range []struct {
		name    string
		values  map[string]any
		allowed bool
	}{
		{name: "secret key literal", values: map[string]any{"api_token": "value"}},
		{name: "env suffix does not exempt literal", values: map[string]any{"api_token_env": "TOKEN"}},
		{name: "password literal", values: map[string]any{"password": "value"}},
		{name: "token under arbitrary key", values: map[string]any{"agents": map[string]any{"test": map[string]any{"env": map[string]any{"FOO": "ghp_literal"}}}}},
		{name: "token in list", values: map[string]any{"args": []any{"ghp_literal"}}},
		{name: "secret key dollar reference", values: map[string]any{"agents": map[string]any{"test": map[string]any{"env": map[string]any{"GITHUB_TOKEN": "$GITHUB_TOKEN"}}}}, allowed: true},
		{name: "secret key braced reference", values: map[string]any{"password": "${PASSWORD}"}, allowed: true},
		{name: "secret key env suffix reference", values: map[string]any{"api_token_env": "$API_TOKEN"}, allowed: true},
		{name: "ordinary literal", values: map[string]any{"agents": map[string]any{"test": map[string]any{"env": map[string]any{"LOG_LEVEL": "debug"}}}}, allowed: true},
		{name: "embedded reference is literal", values: map[string]any{"api_token": "prefix-$API_TOKEN"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			setConfigEnvironment(t, root)
			projectRoot := filepath.Join(root, "project")
			_, saveErr := Save(ScopeProject, projectRoot, test.values)
			if test.allowed && saveErr != nil {
				t.Fatalf("Save() error = %v", saveErr)
			}
			if !test.allowed && saveErr == nil {
				t.Fatal("Save() accepted a secret literal")
			}
			writeConfig(t, filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName), test.values)
			_, loadErr := Load(LoadOptions{ProjectRoot: projectRoot})
			if test.allowed && loadErr != nil {
				t.Fatalf("Load() error = %v", loadErr)
			}
			if !test.allowed && loadErr == nil {
				t.Fatal("Load() accepted a secret literal")
			}
		})
	}
}

func TestDefaultSystemConfigDirectories(t *testing.T) {
	t.Setenv("ProgramData", `D:\ProgramData`)
	if got, want := defaultSystemConfigDirectories("windows"), []string{`D:\ProgramData`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Windows directories = %#v, want %#v", got, want)
	}
	t.Setenv("ProgramData", "")
	if got, want := defaultSystemConfigDirectories("windows"), []string{`C:\ProgramData`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Windows default = %#v, want %#v", got, want)
	}
	if got, want := defaultSystemConfigDirectories("linux"), []string{"/etc/xdg"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Unix default = %#v, want %#v", got, want)
	}
}

func TestConfigIntRejectsInvalidValues(t *testing.T) {
	config := Default()
	config.Values["search"] = map[string]any{"limit": "banana"}
	if _, err := config.Int("search.limit"); err == nil {
		t.Fatal("non-numeric value returned no error")
	}
	config.Values["search"] = map[string]any{"limit": "20.5"}
	if _, err := config.Int("search.limit"); err == nil {
		t.Fatal("fractional value returned no error")
	}
	if _, err := config.Int("missing"); err == nil {
		t.Fatal("missing value returned no error")
	}
	config.Values["search"] = map[string]any{"limit": 20}
	if got, err := config.Int("search.limit"); err != nil || got != 20 {
		t.Fatalf("integer = %d, error = %v", got, err)
	}
}

func mustConfigInt(t *testing.T, config *Config, key string) int {
	t.Helper()
	value, err := config.Int(key)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func setConfigEnvironment(t *testing.T, root string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(root, "system"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "user"))
}

func writeConfig(t *testing.T, path string, values map[string]any) {
	t.Helper()
	if filepath.Base(filepath.Dir(path)) == storage.ProjectDirName {
		if _, exists := values["schema_version"]; !exists {
			values["schema_version"] = 1
		}
	}
	data, err := yamlMarshal(values)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWorkSelectionModeLayersAndValidation(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	writeConfig(t, filepath.Join(root, "system", "tasking", storage.ConfigFileName), map[string]any{"work": map[string]any{"selection_mode": "default"}})
	writeConfig(t, filepath.Join(root, "user", "tasking", storage.ConfigFileName), map[string]any{"work": map[string]any{"selection_mode": "bugs-first"}})
	projectRoot := filepath.Join(root, "project")
	writeConfig(t, filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName), map[string]any{"work": map[string]any{"selection_mode": "default"}})
	loaded, err := Load(LoadOptions{ProjectRoot: projectRoot})
	if err != nil {
		t.Fatal(err)
	}
	if mode, err := loaded.WorkSelectionMode(); err != nil || mode != "default" || loaded.Source("work.selection_mode") != "project" {
		t.Fatalf("project mode = %q, source = %q, error = %v", mode, loaded.Source("work.selection_mode"), err)
	}
	loaded, err = Load(LoadOptions{ProjectRoot: projectRoot, CLI: map[string]any{"work": map[string]any{"selection_mode": "bugs-first"}}, Session: map[string]any{"work": map[string]any{"selection_mode": "default"}}})
	if err != nil {
		t.Fatal(err)
	}
	if mode, _ := loaded.WorkSelectionMode(); mode != "default" || loaded.Source("work.selection_mode") != "session" {
		t.Fatalf("session mode = %q, source = %q", mode, loaded.Source("work.selection_mode"))
	}
	if _, err := Load(LoadOptions{CLI: map[string]any{"work": map[string]any{"selection_mode": "unknown"}}}); err == nil {
		t.Fatal("invalid mode accepted")
	}
	if _, err := Save(ScopeUser, "", map[string]any{"work": map[string]any{"selection_mode": "unknown"}}); err == nil {
		t.Fatal("invalid mode saved")
	}
}

func TestLoadIsolatedWithOverridesPreservesUserLayer(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, filepath.Join(root, storage.ProjectDirName, storage.ConfigFileName), map[string]any{"theme": "light"})
	base := Default()
	user := map[string]any{"theme": "dark", "search": map[string]any{"limit": 7}}
	loaded, err := LoadIsolatedWithOverrides(base, user, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.String("theme") != "light" || loaded.Source("theme") != "project" {
		t.Fatalf("project theme = %q, source = %q", loaded.String("theme"), loaded.Source("theme"))
	}
	value, err := loaded.Int("search.limit")
	if err != nil || value != 7 || loaded.Source("search.limit") != "user" {
		t.Fatalf("user search limit = %d, source = %q, error = %v", value, loaded.Source("search.limit"), err)
	}
	if base.String("theme") != "default" {
		t.Fatalf("base theme mutated to %q", base.String("theme"))
	}
}
