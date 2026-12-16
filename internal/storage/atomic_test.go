package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestWriteFileAtomicAndNoOp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "entity.md")
	written, err := WriteFileAtomic(path, []byte("first"), nil)
	if err != nil || !written {
		t.Fatalf("written = %v, error = %v", written, err)
	}
	oldTime := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	written, err = WriteFileAtomic(path, []byte("first"), nil)
	if err != nil || written {
		t.Fatalf("no-op written = %v, error = %v", written, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(oldTime) {
		t.Fatalf("modification time changed: %v", info.ModTime())
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".tasking-") {
			t.Fatalf("temporary file remains: %s", entry.Name())
		}
	}
}

func TestWriteFileAtomicDetectsConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entity.md")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	version, err := FileVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("external"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = WriteFileAtomic(path, []byte("local"), &version)
	if !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("error = %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "external" {
		t.Fatalf("content = %q", data)
	}
}

func TestWriteEntityAtomic(t *testing.T) {
	root := t.TempDir()
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	written, err := WriteEntityAtomic(root, entity, nil)
	if err != nil || !written {
		t.Fatalf("written = %v, error = %v", written, err)
	}
	loaded, err := ReadEntityFile(EntityPath(root, entity.ID))
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != entity.ID {
		t.Fatalf("ID = %q", loaded.ID)
	}
}

func TestProjectLockExcludesCompetingWriter(t *testing.T) {
	root := t.TempDir()
	first, err := LockProject(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	_, err = LockProject(ctx, root)
	if err == nil {
		t.Fatal("competing lock succeeded")
	}
	if err := first.Unlock(); err != nil {
		t.Fatal(err)
	}
	second, err := LockProject(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.Unlock(); err != nil {
		t.Fatal(err)
	}
}
