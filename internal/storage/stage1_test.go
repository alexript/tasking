package storage_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestStageOneEndToEnd(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root+"/xdg-user")
	t.Setenv("XDG_CONFIG_DIRS", root+"/xdg-system")
	created, err := storage.Initialize(root)
	if err != nil || !created {
		t.Fatalf("created = %v, error = %v", created, err)
	}
	if _, err := config.Save(config.ScopeUser, "", map[string]any{"theme": "user"}); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Save(config.ScopeProject, root, map[string]any{"theme": "project"}); err != nil {
		t.Fatal(err)
	}

	entity, err := domain.NewEntity(domain.KindEpic, "Initial", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	entity.Description = "Initial description\n"
	if _, err := storage.WriteEntityAtomic(root, entity, nil); err != nil {
		t.Fatal(err)
	}
	project, err := storage.LoadProject(root)
	if err != nil || !project.Valid() {
		t.Fatalf("project = %#v, error = %v", project, err)
	}

	path := storage.EntityPath(root, entity.ID)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	external := strings.Replace(string(data), "title: Initial", "title: Edited externally", 1)
	external += "\nAdded by an external editor.\n"
	if err := os.WriteFile(path, []byte(external), 0o644); err != nil {
		t.Fatal(err)
	}
	project, err = storage.LoadProject(root)
	if err != nil || !project.Valid() {
		t.Fatalf("reloaded project = %#v, error = %v", project, err)
	}
	loaded := project.Entities[entity.ID]
	if loaded.Title != "Edited externally" || !strings.Contains(loaded.Description, "Added by an external editor.") {
		t.Fatalf("external edits were lost: %#v", loaded)
	}

	effective, err := config.Load(config.LoadOptions{ProjectRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	if effective.String("theme") != "project" || effective.Source("theme") != "project" {
		t.Fatalf("project override = %q from %q", effective.String("theme"), effective.Source("theme"))
	}
	effective, err = config.Load(config.LoadOptions{ProjectRoot: root, CLI: map[string]any{"theme": "cli"}})
	if err != nil {
		t.Fatal(err)
	}
	if effective.String("theme") != "cli" || effective.Source("theme") != "cli" {
		t.Fatalf("CLI override = %q from %q", effective.String("theme"), effective.Source("theme"))
	}
}
