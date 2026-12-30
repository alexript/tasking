package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/storage"
)

func TestNewTestServiceIsolatesUserConfigWrites(t *testing.T) {
	realXDGConfig := os.Getenv("XDG_CONFIG_HOME")
	realHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	realUserDir := realXDGConfig
	if realUserDir == "" {
		realUserDir = filepath.Join(realHome, ".config")
	}
	realUserConfigFile := filepath.Join(realUserDir, "tasking", storage.ConfigFileName)
	before, beforeErr := os.ReadFile(realUserConfigFile)

	svc := newTestService(t)
	isolatedXDG := os.Getenv("XDG_CONFIG_HOME")
	if isolatedXDG == "" || isolatedXDG == realXDGConfig || !strings.HasPrefix(isolatedXDG, os.Getenv("HOME")+string(filepath.Separator)) {
		t.Fatalf("newTestService did not isolate XDG_CONFIG_HOME: before=%q after=%q", realXDGConfig, isolatedXDG)
	}

	savedPath, err := svc.SaveConfiguration(context.Background(), config.ScopeUser, map[string]any{"theme": "light"})
	if err != nil {
		t.Fatalf("SaveConfiguration(ScopeUser): %v", err)
	}
	wantPrefix := filepath.Join(isolatedXDG, "tasking") + string(filepath.Separator)
	if !strings.HasPrefix(savedPath, wantPrefix) {
		t.Fatalf("user config saved to %q, want inside %s", savedPath, wantPrefix)
	}
	after, afterErr := os.ReadFile(realUserConfigFile)
	if string(before) != string(after) || (beforeErr == nil) != (afterErr == nil) {
		t.Fatal("newTestService SaveConfiguration modified the real user config file")
	}
}
