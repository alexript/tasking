package config_test

import (
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/state"
)

func TestIsolatedConfigurationIntegration(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "user"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(root, "system"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	project := filepath.Join(root, "project")
	writeTestConfig(t, filepath.Join(root, "system", "tasking", storage.ConfigFileName), "theme: system\nscrollbars: false\n")
	writeTestConfig(t, filepath.Join(root, "user", "tasking", storage.ConfigFileName), "theme: user\nagents:\n  test:\n    command: user-agent\n    args: [user]\n")
	writeTestConfig(t, filepath.Join(project, storage.ProjectDirName, storage.ConfigFileName), "schema_version: 1\ntheme: project\nagents:\n  test:\n    command: project-agent\n    allow_read: true\n")
	loaded, err := config.Load(config.LoadOptions{
		ProjectRoot: project, CLI: map[string]any{"theme": "cli"}, Session: map[string]any{"nerdfont": "never"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.String("theme") != "cli" || loaded.Source("theme") != "cli" || loaded.Bool("scrollbars") || loaded.String("nerdfont") != "never" {
		t.Fatalf("effective config = %#v", loaded.Values)
	}
	agents, err := acpclient.AgentsFromConfig(loaded)
	if err != nil || agents["test"].Command != "project-agent" || !agents["test"].AllowRead || len(agents["test"].Args) != 1 {
		t.Fatalf("agents = %#v, error = %v", agents, err)
	}
	if err := config.ResetProjectOverride(project, "agents.test.command"); err != nil {
		t.Fatal(err)
	}
	loaded, _ = config.Load(config.LoadOptions{ProjectRoot: project})
	agents, _ = acpclient.AgentsFromConfig(loaded)
	if agents["test"].Command != "user-agent" || !agents["test"].AllowRead {
		t.Fatalf("agents after reset = %#v", agents)
	}
	session := state.DefaultSession()
	session.Selected = "TSK-test"
	if err := state.Save(project, session); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(state.Path(project), filepath.Join(root, "state")) {
		t.Fatalf("state path = %q", state.Path(project))
	}
	writeTestConfig(t, filepath.Join(project, storage.ProjectDirName, storage.ConfigFileName), "schema_version: 1\nagents:\n  test:\n    command: agent\n    api_token: forbidden\n")
	if _, err := config.Load(config.LoadOptions{ProjectRoot: project}); err == nil {
		t.Fatal("project secret accepted")
	}
}

func writeTestConfig(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
