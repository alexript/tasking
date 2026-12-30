package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/storage"
)

func TestGuardUserConfigWriteInTestsBlocksRealPaths(t *testing.T) {
	if !isTestProcess() {
		t.Fatal("isTestProcess must report true under go test")
	}
	for _, dir := range []string{initialUserConfigDir, filepath.Join(initialHomeDir, ".config")} {
		target := filepath.Join(dir, "tasking", storage.ConfigFileName)
		if err := guardUserConfigWriteInTests(target); err == nil || !strings.Contains(err.Error(), "refusing to write real user configuration") {
			t.Fatalf("guardUserConfigWriteInTests(%q) = %v, want refusal", target, err)
		}
	}
	if err := guardUserConfigWriteInTests(filepath.Join(t.TempDir(), "tasking", storage.ConfigFileName)); err != nil {
		t.Fatalf("guard refused isolated temp user config: %v", err)
	}
}

func TestSaveScopeUserNeverWritesRealUserConfigInTests(t *testing.T) {
	realFile := filepath.Join(initialUserConfigDir, "tasking", storage.ConfigFileName)
	before, beforeErr := os.ReadFile(realFile)

	t.Setenv("XDG_CONFIG_HOME", initialUserConfigDir)
	if _, err := Save(ScopeUser, "", map[string]any{"theme": "light"}); err == nil || !strings.Contains(err.Error(), "refusing to write real user configuration") {
		t.Fatalf("Save(ScopeUser) to real user config dir error = %v, want refusal", err)
	}
	after, afterErr := os.ReadFile(realFile)
	if string(before) != string(after) || (beforeErr == nil) != (afterErr == nil) {
		t.Fatal("real user config file changed during guarded test")
	}

	isolated := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", isolated)
	savedPath, err := Save(ScopeUser, "", map[string]any{"theme": "dark"})
	if err != nil {
		t.Fatalf("Save(ScopeUser) to isolated XDG_CONFIG_HOME failed: %v", err)
	}
	wantPath := filepath.Join(isolated, "tasking", storage.ConfigFileName)
	if savedPath != wantPath {
		t.Fatalf("saved path = %q, want %q", savedPath, wantPath)
	}
}
