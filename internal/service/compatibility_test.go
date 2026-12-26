package service

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/storage"
)

func TestCompatibilityBlocksWritesWithoutChangingStorage(t *testing.T) {
	base := newTestService(t)
	result := "Stored result"
	epic, err := base.Create(t.Context(), CreateInput{Kind: "epic", Title: "Epic", Result: &result})
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := OpenWithStorageCapabilities(base.Root(), nil)
	if err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(base.Root(), epic.ID)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	title := "Rejected update"
	if err := legacy.Update(t.Context(), epic.ID, UpdateInput{Title: &title}); !errors.Is(err, storage.ErrStorageIncompatible) {
		t.Fatalf("legacy update error = %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("incompatible write changed entity: %v", err)
	}
	configPath := filepath.Join(base.Root(), storage.ProjectDirName, storage.ConfigFileName)
	configBefore, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	operations := []struct {
		name string
		run  func() error
	}{
		{name: "config save", run: func() error {
			_, err := legacy.SaveConfiguration(t.Context(), config.ScopeProject, map[string]any{"theme": "dark"})
			return err
		}},
		{name: "config reset", run: func() error { return legacy.ResetConfiguration(t.Context(), "theme") }},
		{name: "UX resource", run: func() error {
			return legacy.WriteUXResources(t.Context(), []UXResourceInput{{Path: ".tasking/ux/personas/newcomer.yaml", Content: []byte("id: newcomer\n")}})
		}},
		{name: "UX baseline", run: func() error {
			_, err := legacy.SaveUXBaseline(t.Context(), "main", "RPT-INCOMPATIBLE", false)
			return err
		}},
	}
	for _, operation := range operations {
		t.Run(operation.name, func(t *testing.T) {
			if err := operation.run(); !errors.Is(err, storage.ErrStorageIncompatible) {
				t.Fatalf("%s error = %v", operation.name, err)
			}
		})
	}
	configAfter, err := os.ReadFile(configPath)
	if err != nil || !bytes.Equal(configBefore, configAfter) {
		t.Fatalf("incompatible config write changed file: %v", err)
	}
	issues, err := legacy.Validate()
	if err != nil || len(issues) != 0 || legacy.StorageCompatibility() == nil {
		t.Fatalf("legacy diagnostics = %#v, %#v, %v", issues, legacy.StorageCompatibility(), err)
	}
}
