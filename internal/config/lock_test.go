package config

import (
	"github.com/alexript/tasking/internal/storage"
	"path/filepath"
	"testing"
	"time"
)

func TestProjectLockWaitDefault(t *testing.T) {
	cfg := Default()
	wait, err := cfg.ProjectLockWait()
	if err != nil {
		t.Fatal(err)
	}
	if wait != 5*time.Second {
		t.Fatalf("default lock wait = %v", wait)
	}
	if cfg.Source(ProjectLockWaitSecondsKey) != "default" {
		t.Fatalf("default source = %q", cfg.Source(ProjectLockWaitSecondsKey))
	}
}

func TestProjectLockWaitLayers(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	writeConfig(t, filepath.Join(root, "user", "tasking", storage.ConfigFileName), map[string]any{
		"lock": map[string]any{"project_wait_seconds": 2},
	})
	loaded, err := Load(LoadOptions{ProjectRoot: filepath.Join(root, "project"), CLI: map[string]any{
		"lock": map[string]any{"project_wait_seconds": 9},
	}})
	if err != nil {
		t.Fatal(err)
	}
	wait, err := loaded.ProjectLockWait()
	if err != nil {
		t.Fatal(err)
	}
	if wait != 9*time.Second || loaded.Source(ProjectLockWaitSecondsKey) != "cli" {
		t.Fatalf("lock wait = %v, source = %q", wait, loaded.Source(ProjectLockWaitSecondsKey))
	}
	isolated, err := LoadIsolated(Default(), "", map[string]any{"lock": map[string]any{"project_wait_seconds": 0}})
	if err != nil {
		t.Fatal(err)
	}
	wait, err = isolated.ProjectLockWait()
	if err != nil {
		t.Fatal(err)
	}
	if wait != 0 || isolated.Source(ProjectLockWaitSecondsKey) != "session" {
		t.Fatalf("session lock wait = %v, source = %q", wait, isolated.Source(ProjectLockWaitSecondsKey))
	}
}

func TestProjectLockWaitRejectsInvalidValues(t *testing.T) {
	for name, value := range map[string]any{"negative": -1, "fraction": 1.5} {
		cfg := Default()
		cfg.Values["lock"] = map[string]any{"project_wait_seconds": value}
		if _, err := cfg.ProjectLockWait(); err == nil {
			t.Errorf("%s value accepted", name)
		}
	}
}

func TestProjectLockWaitRejectedInLayers(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	writeConfig(t, filepath.Join(root, "project", storage.ProjectDirName, storage.ConfigFileName), map[string]any{
		"schema_version": 1,
		"lock":           map[string]any{"project_wait_seconds": -3},
	})
	if _, err := Load(LoadOptions{ProjectRoot: filepath.Join(root, "project")}); err == nil {
		t.Fatal("negative project lock wait accepted")
	}
	if _, err := LoadIsolated(Default(), filepath.Join(root, "project"), nil); err == nil {
		t.Fatal("negative project lock wait accepted by isolated load")
	}
}
