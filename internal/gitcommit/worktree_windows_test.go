//go:build windows

package gitcommit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscoverWorktreeWindowsJunction(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "target")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "junction")
	output, err := exec.Command("cmd", "/c", "mklink", "/J", alias, target).CombinedOutput()
	if err != nil {
		t.Fatalf("create junction: %v: %s", err, output)
	}
	assertWorktreeAlias(t, alias, target)
}

func TestFinalPathExistingDirectory(t *testing.T) {
	root := t.TempDir()
	resolved, err := finalPath(root)
	if err != nil {
		t.Fatal(err)
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(resolved, absolute) {
		t.Fatalf("final path = %q, want %q", resolved, absolute)
	}
}
