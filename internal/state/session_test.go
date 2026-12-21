package state

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSessionRoundTrip(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	project := filepath.Join(root, "project")
	session, err := Load(project)
	if err != nil || session.TreeProportion != 1 || session.DetailProportion != 2 || session.DependencyProportion != 1 {
		t.Fatalf("default session = %#v, error = %v", session, err)
	}
	session.Selected = "TSK-1"
	session.Expanded = []string{"EPI-1", "STO-1"}
	session.Collapsed = []string{"STO-2"}
	session.TreeProportion = 3
	session.DetailProportion = 4
	session.DependencyProportion = 2
	if err := Save(project, session); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(project)
	if err != nil || !reflect.DeepEqual(loaded, session) {
		t.Fatalf("loaded = %#v, want %#v, error = %v", loaded, session, err)
	}
	if _, err := os.Stat(Path(project)); err != nil {
		t.Fatal(err)
	}
}

func TestUXRunsDirectoryUsesProjectState(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	project := filepath.Join(root, "project")
	directory := ProjectDirectory(project)
	if Path(project) != directory+".yaml" {
		t.Fatalf("Path() = %q, project directory = %q", Path(project), directory)
	}
	expected := filepath.Join(directory, "ux", "runs")
	if got := UXRunsDirectory(project); got != expected {
		t.Fatalf("UXRunsDirectory() = %q, want %q", got, expected)
	}
	if UXRunsDirectory(filepath.Join(root, "other")) == expected {
		t.Fatal("different projects share a UX runs directory")
	}
}

func TestLoadRejectsInvalidSession(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	project := filepath.Join(root, "project")
	if err := os.MkdirAll(filepath.Dir(Path(project)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(Path(project), []byte("[invalid"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(project); err == nil {
		t.Fatal("invalid session accepted")
	}
}
