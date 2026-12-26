package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverRoot(t *testing.T) {
	tests := []struct {
		name    string
		markers func(t *testing.T, root string)
	}{
		{
			name: "tasking has highest priority",
			markers: func(t *testing.T, root string) {
				mkdir(t, filepath.Join(root, ProjectDirName))
				mkdir(t, filepath.Join(root, ".git"))
				writeFile(t, filepath.Join(root, "go.mod"))
			},
		},
		{
			name: "vcs has priority over manifest",
			markers: func(t *testing.T, root string) {
				mkdir(t, filepath.Join(root, ".hg"))
				writeFile(t, filepath.Join(root, "nested", "go.mod"))
			},
		},
		{
			name: "git worktree file",
			markers: func(t *testing.T, root string) {
				writeFile(t, filepath.Join(root, ".git"))
			},
		},
		{
			name: "project manifest",
			markers: func(t *testing.T, root string) {
				writeFile(t, filepath.Join(root, "pyproject.toml"))
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			test.markers(t, root)
			start := filepath.Join(root, "nested", "deeper")
			mkdir(t, start)
			got, err := DiscoverRoot(start)
			if err != nil {
				t.Fatal(err)
			}
			if got != root {
				t.Fatalf("root = %q, want %q", got, root)
			}
		})
	}
}

func TestDiscoverRootUsesNearestMarkerWithinClass(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "nested")
	mkdir(t, filepath.Join(root, ".git"))
	mkdir(t, filepath.Join(nested, ".git"))
	start := filepath.Join(nested, "child")
	mkdir(t, start)
	got, err := DiscoverRoot(start)
	if err != nil {
		t.Fatal(err)
	}
	if got != nested {
		t.Fatalf("root = %q, want %q", got, nested)
	}
}

func TestDiscoverRootNotFound(t *testing.T) {
	_, err := DiscoverRoot(t.TempDir())
	if !errors.Is(err, ErrRootNotFound) {
		t.Fatalf("error = %v, want ErrRootNotFound", err)
	}
}

func TestResolveRootExplicit(t *testing.T) {
	root := t.TempDir()
	got, err := ResolveRoot(root, filepath.Join(root, "missing"))
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("root = %q, want %q", got, root)
	}
}

func TestResolveRootRejectsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	writeFile(t, path)
	if _, err := ResolveRoot(path, ""); err == nil {
		t.Fatal("expected an error")
	}
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("marker"), 0o644); err != nil {
		t.Fatal(err)
	}
}
