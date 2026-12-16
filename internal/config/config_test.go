package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadLayerPriorityAndSources(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	writeConfig(t, filepath.Join(root, "system", "tasking", "config.yaml"), map[string]any{
		"theme": "system", "scrollbars": false,
	})
	writeConfig(t, filepath.Join(root, "user", "tasking", "config.yaml"), map[string]any{
		"theme": "user", "search": map[string]any{"limit": 25},
		"default_priority": map[string]any{"task": 10},
	})
	writeConfig(t, filepath.Join(root, "project", ".tasking", "config.yaml"), map[string]any{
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
	if got := config.Int("search.limit"); got != 25 {
		t.Fatalf("search.limit = %d", got)
	}
	if got := config.String("search.sort"); got != "priority" {
		t.Fatalf("search.sort = %q", got)
	}
	if got := config.Source("search.limit"); got != "user" {
		t.Fatalf("search.limit source = %q", got)
	}
	if got := config.Int("default_priority.task"); got != 10 {
		t.Fatalf("default_priority.task = %d", got)
	}
	if got := config.Int("default_priority.bug"); got != 30 {
		t.Fatalf("default_priority.bug = %d", got)
	}
	if got := config.Int("default_priority.epic"); got != 20 {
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
	userPath := filepath.Join(root, "user", "tasking", "config.yaml")
	writeConfig(t, userPath, map[string]any{"theme": "user"})
	projectRoot := filepath.Join(root, "project")
	writeConfig(t, filepath.Join(projectRoot, ".tasking", "config.yaml"), map[string]any{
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
	path := filepath.Join(projectRoot, ".tasking", "config.yaml")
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
	if config.String("theme") != "saved-user" || config.Int("search.limit") != 10 {
		t.Fatalf("unexpected values: %#v", config.Values)
	}
}

func TestProjectSecretsAreRejected(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	projectRoot := filepath.Join(root, "project")
	writeConfig(t, filepath.Join(projectRoot, ".tasking", "config.yaml"), map[string]any{
		"agents": map[string]any{"test": map[string]any{"api_token": "value"}},
	})
	if _, err := Load(LoadOptions{ProjectRoot: projectRoot}); err == nil {
		t.Fatal("expected secret validation error")
	}
	if _, err := Save(ScopeProject, projectRoot, map[string]any{"password": "value"}); err == nil {
		t.Fatal("expected secret validation error")
	}
	if _, err := Save(ScopeProject, projectRoot, map[string]any{"api_token_env": "TOKEN"}); err != nil {
		t.Fatalf("environment reference was rejected: %v", err)
	}
}

func setConfigEnvironment(t *testing.T, root string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(root, "system"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "user"))
}

func writeConfig(t *testing.T, path string, values map[string]any) {
	t.Helper()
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
