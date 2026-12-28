package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
)

func TestSaveLogicSourceRejectsOversizedContentWithoutWriting(t *testing.T) {
	entityService, _ := newLogicTestService(t)
	project := filepath.Join(entityService.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "rules.lisp", "(defn original [] 1)\n")
	path := filepath.Join(project, "rules.lisp")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = entityService.SaveLogicSource(logic.LayerProject, "rules.lisp", strings.Repeat("x", int(logic.MaxSourceBytes+1)), nil)
	if err == nil || !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("oversized save error = %v, want explicit limit", err)
	}
	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(current) != string(original) {
		t.Fatalf("oversized save changed the file to %q", current)
	}
}
