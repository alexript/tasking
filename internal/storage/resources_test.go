package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteManagedResourceBatchPreflightsVersionsAndRecoversAllChanges(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "managed", "first.txt")
	second := filepath.Join(root, "managed", "second.txt")
	initial, err := WriteManagedResourceBatch(root, []ManagedResourceWrite{
		{Path: first, Content: []byte("first")}, {Path: second, Content: []byte("second")},
	})
	if err != nil || len(initial) != 2 {
		t.Fatalf("initial batch = %#v, %v", initial, err)
	}
	firstVersion, _ := FileVersion(first)
	secondVersion, _ := FileVersion(second)
	if err := os.WriteFile(second, []byte("external"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = WriteManagedResourceBatch(root, []ManagedResourceWrite{
		{Path: first, Content: []byte("updated first"), ExpectedVersion: &firstVersion},
		{Path: second, Content: []byte("updated second"), ExpectedVersion: &secondVersion},
	})
	if !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("batch conflict = %v", err)
	}
	content, _ := os.ReadFile(first)
	if string(content) != "first" {
		t.Fatalf("first resource changed during preflight failure: %q", content)
	}

	if err := os.WriteFile(first, []byte("updated first"), 0o644); err != nil {
		t.Fatal(err)
	}
	recovered, err := WriteManagedResourceBatch(root, []ManagedResourceWrite{
		{Path: first, Content: []byte("updated first")},
		{Path: second, Content: []byte("updated second")},
	})
	if err != nil || len(recovered) != 2 {
		t.Fatalf("recovered batch = %#v, %v", recovered, err)
	}
	noop, err := WriteManagedResourceBatch(root, []ManagedResourceWrite{
		{Path: first, Content: []byte("updated first")},
		{Path: second, Content: []byte("updated second")},
	})
	if err != nil || len(noop) != 0 {
		t.Fatalf("no-op batch = %#v, %v", noop, err)
	}
}

func TestWriteManagedResourceBatchRejectsSymlinksBeforeWriting(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	unmanaged := filepath.Join(root, "unmanaged")
	if err := os.MkdirAll(unmanaged, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "managed"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{outside, unmanaged} {
		link := filepath.Join(root, "managed", "link-"+filepath.Base(target))
		if err := os.Symlink(target, link); err != nil {
			t.Skipf("symlinks are unavailable: %v", err)
		}
	}
	first := filepath.Join(root, "managed", "first.txt")
	_, err := WriteManagedResourceBatch(root, []ManagedResourceWrite{
		{Path: first, Content: []byte("must not be written")},
		{Path: filepath.Join(root, "managed", "link-"+filepath.Base(outside), "escaped.txt"), Content: []byte("escape")},
	})
	if err == nil {
		t.Fatal("escaping symlink was accepted")
	}
	if _, err := os.Stat(first); !os.IsNotExist(err) {
		t.Fatalf("first resource was written before path preflight completed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outside, "escaped.txt")); !os.IsNotExist(err) {
		t.Fatalf("external resource was written: %v", err)
	}
	if _, err := WriteManagedResourceBatch(root, []ManagedResourceWrite{{
		Path: filepath.Join(root, "managed", "link-unmanaged", "bypass.txt"), Content: []byte("bypass"),
	}}); err == nil {
		t.Fatal("internal managed-root bypass was accepted")
	}
	if _, err := os.Stat(filepath.Join(unmanaged, "bypass.txt")); !os.IsNotExist(err) {
		t.Fatalf("unmanaged project resource was written: %v", err)
	}

	target := filepath.Join(outside, "target.txt")
	if err := os.WriteFile(target, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "managed", "file-link.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteManagedResourceBatch(root, []ManagedResourceWrite{{Path: link, Content: []byte("replacement")}}); err == nil {
		t.Fatal("symlinked resource file was accepted")
	}
	content, _ := os.ReadFile(target)
	if string(content) != "original" {
		t.Fatalf("symlink target changed: %q", content)
	}
}

func TestWriteManagedResourceBatchAllowsSymlinkedProjectRoot(t *testing.T) {
	root := t.TempDir()
	alias := filepath.Join(t.TempDir(), "project")
	if err := os.Symlink(root, alias); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	path := filepath.Join(alias, "managed", "resource.txt")
	changes, err := WriteManagedResourceBatch(alias, []ManagedResourceWrite{{Path: path, Content: []byte("content")}})
	if err != nil || len(changes) != 1 || changes[0].Path != "managed/resource.txt" {
		t.Fatalf("symlinked project root batch = %#v, %v", changes, err)
	}
	content, err := os.ReadFile(filepath.Join(root, "managed", "resource.txt"))
	if err != nil || string(content) != "content" {
		t.Fatalf("resource through project root alias = %q, %v", content, err)
	}
}

func TestWriteManagedResourceBatchCollectsAllVersionConflicts(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "managed", "first.txt")
	second := filepath.Join(root, "managed", "second.txt")
	if _, err := WriteManagedResourceBatch(root, []ManagedResourceWrite{
		{Path: first, Content: []byte("first")}, {Path: second, Content: []byte("second")},
	}); err != nil {
		t.Fatal(err)
	}
	firstVersion, _ := FileVersion(first)
	secondVersion, _ := FileVersion(second)
	if err := os.WriteFile(first, []byte("external first"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("external second"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := WriteManagedResourceBatch(root, []ManagedResourceWrite{
		{Path: first, Content: []byte("local first"), ExpectedVersion: &firstVersion},
		{Path: second, Content: []byte("local second"), ExpectedVersion: &secondVersion},
	})
	if !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("batch conflict = %v", err)
	}
	var conflicts *ResourceConflicts
	if !errors.As(err, &conflicts) || len(conflicts.Conflicts) != 2 {
		t.Fatalf("conflicts error = %T (%v)", err, err)
	}
	external := []string{"external first", "external second"}
	for index, conflict := range conflicts.Conflicts {
		if conflict.External.Digest == "" || !conflict.External.Exists {
			t.Fatalf("conflict %d external version = %#v", index, conflict.External)
		}
		if string(conflict.Content) != external[index] {
			t.Fatalf("conflict %d content = %q, want %q", index, conflict.Content, external[index])
		}
	}
}
