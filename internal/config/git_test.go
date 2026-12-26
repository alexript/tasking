package config

import (
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGitAutoCommitDefaults(t *testing.T) {
	settings, err := Default().GitAutoCommit()
	if err != nil {
		t.Fatal(err)
	}
	if !settings.Enabled || settings.Author.Name != "" || settings.Author.Email != "" || settings.Committer.Name != "" || len(settings.Templates) != 0 {
		t.Fatalf("Git defaults = %#v", settings)
	}
	config := Default()
	if config.Source(GitAutoCommitEnabledKey) != "default" || config.Source("git.auto_commit.templates") != "default" {
		t.Fatalf("Git default sources = %#v", config.Sources)
	}
}

func TestGitAutoCommitLayerPriorityAndSources(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	writeConfig(t, filepath.Join(root, "system", "tasking", storage.ConfigFileName), map[string]any{
		"git": map[string]any{"auto_commit": map[string]any{
			"enabled":   false,
			"author":    map[string]any{"name": "system"},
			"templates": map[string]any{"system": "system template"},
		}},
	})
	writeConfig(t, filepath.Join(root, "user", "tasking", storage.ConfigFileName), map[string]any{
		"git": map[string]any{"auto_commit": map[string]any{
			"enabled": true,
			"author":  map[string]any{"name": "user", "email": "user@example.test"},
		}},
	})
	projectRoot := filepath.Join(root, "project")
	writeConfig(t, filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName), map[string]any{
		"git": map[string]any{"auto_commit": map[string]any{
			"author":    map[string]any{"name": "project"},
			"templates": map[string]any{"create": "project create"},
		}},
	})
	loaded, err := Load(LoadOptions{
		ProjectRoot: projectRoot,
		CLI: map[string]any{"git": map[string]any{"auto_commit": map[string]any{
			"enabled":   false,
			"committer": map[string]any{"name": "cli"},
			"templates": map[string]any{"update": "cli update"},
		}}},
		Session: map[string]any{"git": map[string]any{"auto_commit": map[string]any{
			"enabled":   true,
			"committer": map[string]any{"email": "session@example.test"},
			"templates": map[string]any{"delete": "session delete"},
		}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	settings, err := loaded.GitAutoCommit()
	if err != nil {
		t.Fatal(err)
	}
	if !settings.Enabled || loaded.Source(GitAutoCommitEnabledKey) != "session" {
		t.Fatalf("enabled = %v, source = %q", settings.Enabled, loaded.Source(GitAutoCommitEnabledKey))
	}
	if settings.Author.Name != "project" || loaded.Source("git.auto_commit.author.name") != "project" || settings.Author.Email != "user@example.test" || loaded.Source("git.auto_commit.author.email") != "user" {
		t.Fatalf("author = %#v, sources = %#v", settings.Author, loaded.Sources)
	}
	if settings.Committer.Name != "cli" || settings.Committer.Email != "session@example.test" {
		t.Fatalf("committer = %#v", settings.Committer)
	}
	wantTemplates := map[string]string{"system": "system template", "create": "project create", "update": "cli update", "delete": "session delete"}
	if !reflect.DeepEqual(settings.Templates, wantTemplates) {
		t.Fatalf("templates = %#v, want %#v", settings.Templates, wantTemplates)
	}
}

func TestGitAutoCommitSaveValidationAndSecrets(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	projectRoot := filepath.Join(root, "project")
	patch := map[string]any{"git": map[string]any{"auto_commit": map[string]any{
		"enabled":   false,
		"author":    map[string]any{"name": "Tasking", "email": "tasking@example.test"},
		"templates": map[string]any{"create": "tasking: create {{.ID}}"},
	}}}
	if _, err := Save(ScopeProject, projectRoot, patch); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(LoadOptions{ProjectRoot: projectRoot})
	if err != nil {
		t.Fatal(err)
	}
	settings, _ := loaded.GitAutoCommit()
	if settings.Enabled || settings.Author.Name != "Tasking" || settings.Templates["create"] != "tasking: create {{.ID}}" {
		t.Fatalf("saved settings = %#v", settings)
	}

	invalid := map[string]any{"git": map[string]any{"auto_commit": map[string]any{"enabled": "false"}}}
	if _, err := Save(ScopeUser, "", invalid); err == nil {
		t.Fatal("non-boolean enabled value was saved")
	}
	secret := map[string]any{"git": map[string]any{"auto_commit": map[string]any{
		"templates": map[string]any{"create": "ghp_literal"},
	}}}
	if _, err := Save(ScopeProject, projectRoot, secret); err == nil {
		t.Fatal("secret in Git template was saved")
	}
	brokenProject := filepath.Join(root, "broken")
	writeConfig(t, filepath.Join(brokenProject, storage.ProjectDirName, storage.ConfigFileName), invalid)
	if _, err := Load(LoadOptions{ProjectRoot: brokenProject}); err == nil {
		t.Fatal("invalid merged Git configuration was loaded")
	}
}

func TestProjectConfigDisableUsesPreviousAutoCommitValue(t *testing.T) {
	before := Default()
	if !ShouldAutoCommitConfigSave(before, ScopeProject) {
		t.Fatal("disabling project change would not get a final commit")
	}
	if ShouldAutoCommitConfigSave(before, ScopeUser) {
		t.Fatal("user XDG configuration was selected for a project commit")
	}
	after := Default()
	after.Values["git"] = map[string]any{"auto_commit": map[string]any{
		"enabled":   false,
		"author":    map[string]any{"name": "", "email": ""},
		"committer": map[string]any{"name": "", "email": ""},
		"templates": map[string]any{},
	}}
	if ShouldAutoCommitConfigSave(after, ScopeProject) {
		t.Fatal("auto-commit remained enabled after the disabling change")
	}
}

func TestGitAutoCommitSessionDoesNotWriteProjectFile(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	projectRoot := filepath.Join(root, "project")
	path := filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName)
	writeConfig(t, path, map[string]any{"theme": "project"})
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(LoadOptions{
		ProjectRoot: projectRoot,
		Session:     map[string]any{"git": map[string]any{"auto_commit": map[string]any{"enabled": false}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	settings, _ := loaded.GitAutoCommit()
	if settings.Enabled || loaded.Source(GitAutoCommitEnabledKey) != "session" {
		t.Fatalf("session Git settings = %#v", settings)
	}
	after, _ := os.ReadFile(path)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("session Git setting changed project config")
	}
}
