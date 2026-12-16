package storage

import (
	"os"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestRejectedDependencyChangeDoesNotWriteFile(t *testing.T) {
	root := t.TempDir()
	epic, story, first := validHierarchy(t, root)
	second, _ := domain.NewEntity(domain.KindTask, "Second", story.ID, time.Now())
	writeEntity(t, root, second)
	if err := SetEntityDependencies(root, first.ID, []domain.ID{second.ID}, time.Now()); err != nil {
		t.Fatal(err)
	}
	path := EntityPath(root, second.ID)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetEntityDependencies(root, second.ID, []domain.ID{first.ID}, time.Now()); err == nil {
		t.Fatal("expected cycle error")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("rejected cycle changed file")
	}
	_ = epic
}
