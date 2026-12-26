package main

import (
	"github.com/alexript/tasking/internal/storage"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/testutil"
)

func TestRootVersionCommand(t *testing.T) {
	ambient := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", ambient)
	if err := os.MkdirAll(filepath.Join(ambient, "tasking"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ambient, "tasking", storage.ConfigFileName), []byte("schema_version: 1\nlocale: ru-RU\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.IsolateCLIEnvironment(t)
	output, err := exec.Command("go", "run", ".", "version").CombinedOutput()
	if err != nil || string(output) != "tasking dev (storage schema 1)\n" {
		t.Fatalf("root version output = %q, error = %v", output, err)
	}
}
