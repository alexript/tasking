package service

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
)

func TestLogicFileNameConflictsExplainAndPreserveFiles(t *testing.T) {
	entityService, xdg := newLogicTestService(t)
	personalDir := filepath.Join(xdg, "tasking", "logic")

	if _, err := entityService.CreateLogicSource(logic.LayerPersonal, "mine.lisp", "(defn mine [] 1)\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := entityService.CreateLogicSource(logic.LayerPersonal, "other.lisp", "(defn other [] 2)\n"); err != nil {
		t.Fatal(err)
	}

	_, err := entityService.CreateLogicSource(logic.LayerPersonal, "mine.lisp", "(defn mine [] 99)\n")
	var conflict *LogicSourceConflictError
	var resConflict *storage.ResourceConflict
	if !errors.As(err, &conflict) || !errors.Is(err, storage.ErrVersionConflict) || !errors.As(err, &resConflict) {
		t.Fatalf("create conflict type chain = %v", err)
	}
	if !strings.Contains(err.Error(), "mine.lisp") || !strings.Contains(err.Error(), "already exists") || !strings.Contains(err.Error(), "personal") {
		t.Fatalf("create conflict message = %q", err.Error())
	}

	_, err = entityService.RenameLogicSource(logic.LayerPersonal, "mine.lisp", "other.lisp")
	conflict = nil
	if !errors.As(err, &conflict) || !errors.Is(err, storage.ErrVersionConflict) || conflict.Name != "other.lisp" {
		t.Fatalf("rename conflict = %v (%T)", err, err)
	}
	if !strings.Contains(err.Error(), "other.lisp") || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("rename conflict message = %q", err.Error())
	}

	data, err := os.ReadFile(filepath.Join(personalDir, "mine.lisp"))
	if err != nil || string(data) != "(defn mine [] 1)\n" {
		t.Fatalf("mine.lisp changed on conflict: %q %v", data, err)
	}
	data, err = os.ReadFile(filepath.Join(personalDir, "other.lisp"))
	if err != nil || string(data) != "(defn other [] 2)\n" {
		t.Fatalf("other.lisp changed on conflict: %q %v", data, err)
	}

	builtin := logic.BuiltinSources()[0]
	if _, err := entityService.CopyLogicSource(logic.LayerBuiltin, logic.LayerPersonal, builtin.Name); err != nil {
		t.Fatalf("first copy: %v", err)
	}
	_, err = entityService.CopyLogicSource(logic.LayerBuiltin, logic.LayerPersonal, builtin.Name)
	conflict = nil
	if !errors.As(err, &conflict) || !errors.Is(err, storage.ErrVersionConflict) || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("copy conflict = %v", err)
	}
}

func TestLogicIntraLayerDefinitionConflictsRejected(t *testing.T) {
	entityService, _ := newLogicTestService(t)
	if _, err := entityService.CreateLogicSource(logic.LayerPersonal, "first.lisp", "(defn sharedHelper [x] x)\n"); err != nil {
		t.Fatal(err)
	}

	_, err := entityService.CreateLogicSource(logic.LayerPersonal, "second.lisp", "(defn sharedHelper [y] (+ y 1))\n")
	if err == nil || !strings.Contains(err.Error(), "sharedHelper") || !strings.Contains(err.Error(), "personal") || !strings.Contains(err.Error(), "first.lisp") {
		t.Fatalf("create definition conflict error = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(logic.DefaultPersonalDir(), "second.lisp")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("conflicting second.lisp was written: %v", statErr)
	}

	// Same definition name in another layer remains a valid cross-layer override.
	if _, err := entityService.CreateLogicSource(logic.LayerProject, "second.lisp", "(defn sharedHelper [y] (+ y 1))\n"); err != nil {
		t.Fatalf("cross-layer override wrongly rejected: %v", err)
	}

	if _, err := entityService.CreateLogicSource(logic.LayerPersonal, "origin.lisp", "(defn copyHelper [a] (+ a 1))\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := entityService.CreateLogicSource(logic.LayerProject, "project-helper.lisp", "(defn copyHelper [a] 99)\n"); err != nil {
		t.Fatal(err)
	}
	_, err = entityService.CopyLogicSource(logic.LayerPersonal, logic.LayerProject, "origin.lisp")
	if err == nil || !strings.Contains(err.Error(), "copyHelper") || !strings.Contains(err.Error(), "project-helper.lisp") {
		t.Fatalf("copy definition conflict error = %v", err)
	}
	projectDir := filepath.Join(entityService.Root(), storage.ProjectDirName, storage.LogicDirName)
	if _, statErr := os.Stat(filepath.Join(projectDir, "origin.lisp")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("conflicting copied file was written to project: %v", statErr)
	}

	// Untouched files keep exact bytes and directory holds only clean .lisp files.
	if data, readErr := os.ReadFile(filepath.Join(logic.DefaultPersonalDir(), "origin.lisp")); readErr != nil || string(data) != "(defn copyHelper [a] (+ a 1))\n" {
		t.Fatalf("origin file bytes changed: %q %v", data, readErr)
	}
	for _, dir := range []string{logic.DefaultPersonalDir(), projectDir} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".lisp") {
				t.Fatalf("non-lisp artifact left in %s: %s", dir, entry.Name())
			}
			names = append(names, entry.Name())
		}
		for i := 1; i < len(names); i++ {
			if names[i-1] > names[i] {
				t.Fatalf("os.ReadDir order not deterministic in %s: %v", dir, names)
			}
		}
	}
}
