package storage

import (
	"os"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestDeletionMarkerPreservesFile(t *testing.T) {
	root := t.TempDir()
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteEntityAtomic(root, entity, nil); err != nil {
		t.Fatal(err)
	}
	path := EntityPath(root, entity.ID)
	if err := SoftDeleteEntity(root, entity.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("deleted entity file is missing: %v", err)
	}
	deleted, err := ReadEntityFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.DeletedAt == nil {
		t.Fatal("deletion marker is missing")
	}
	if err := RestoreEntity(root, entity.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	restored, err := ReadEntityFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if restored.DeletedAt != nil {
		t.Fatal("deletion marker was not cleared")
	}
}
