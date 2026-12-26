package storage

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestLoadProjectValid(t *testing.T) {
	root := t.TempDir()
	epic, story, task := validHierarchy(t, root)
	project, err := LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if !project.Valid() || len(project.Entities) != 3 {
		t.Fatalf("issues = %#v, entities = %d", project.Issues, len(project.Entities))
	}
	for _, id := range []domain.ID{epic.ID, story.ID, task.ID} {
		if !project.Versions[id].Exists {
			t.Fatalf("version for %s is missing", id)
		}
	}
}

func TestLoadProjectDiagnostics(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		prepare func(t *testing.T, root string)
	}{
		{"duplicate ID with mismatched filename", "invalid_filename", func(t *testing.T, root string) {
			epic, _, _ := validHierarchy(t, root)
			data, _ := MarshalEntity(epic)
			if err := os.WriteFile(filepath.Join(root, ProjectDirName, EntitiesDirName, "duplicate.md"), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"missing parent", "missing_parent", func(t *testing.T, root string) {
			story, _ := domain.NewEntity(domain.KindStory, "Story", "EPI-01JEXAMPLE0000000000000", time.Now())
			writeEntity(t, root, story)
		}},
		{"wrong parent type", "invalid_parent", func(t *testing.T, root string) {
			epic, _, _ := validHierarchy(t, root)
			task, _ := domain.NewEntity(domain.KindTask, "Wrong", epic.ID, time.Now())
			writeEntity(t, root, task)
		}},
		{"missing dependency", "missing_dependency", func(t *testing.T, root string) {
			_, _, task := validHierarchy(t, root)
			task.DependsOn = []domain.ID{"BUG-01JEXAMPLE0000000000000"}
			writeEntity(t, root, task)
		}},
		{"dependency cycle", "dependency_cycle", func(t *testing.T, root string) {
			_, story, first := validHierarchy(t, root)
			second, _ := domain.NewEntity(domain.KindTask, "Second", story.ID, time.Now())
			first.DependsOn = []domain.ID{second.ID}
			second.DependsOn = []domain.ID{first.ID}
			writeEntity(t, root, first)
			writeEntity(t, root, second)
		}},
		{"invalid YAML", "parse", func(t *testing.T, root string) {
			path := filepath.Join(root, ProjectDirName, EntitiesDirName, "broken.md")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("not markdown"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			test.prepare(t, root)
			project, err := LoadProject(root)
			if err != nil {
				t.Fatal(err)
			}
			if project.Valid() {
				t.Fatal("project unexpectedly valid")
			}
			found := false
			for _, issue := range project.Issues {
				if issue.Code == test.code {
					found = true
				}
			}
			if !found {
				t.Fatalf("issues = %#v, want code %s", project.Issues, test.code)
			}
		})
	}
}

func TestMigrateFileAtomicFailurePreservesBytes(t *testing.T) {
	root := t.TempDir()
	epic, _, _ := validHierarchy(t, root)
	path := EntityPath(root, epic.ID)
	before, _ := os.ReadFile(path)
	migrator := NewMigrator()
	if err := migrator.Register(MigrationFunc{From: 1, Func: func([]byte) ([]byte, error) {
		return nil, errors.New("migration failed")
	}}); err != nil {
		t.Fatal(err)
	}
	if err := MigrateFileAtomic(path, 2, migrator); err == nil {
		t.Fatal("expected migration failure")
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("failed migration changed entity")
	}
	if _, err := entitySchema([]byte("not yaml")); err == nil {
		t.Fatal("invalid schema document accepted")
	}
}

func TestMigrateFileAtomicValidatesResult(t *testing.T) {
	for _, test := range []struct {
		name        string
		to          int
		nilMigrator bool
		migrate     func([]byte) ([]byte, error)
	}{
		{name: "nil migrator", to: 2, nilMigrator: true},
		{name: "invalid entity", to: 2, migrate: func([]byte) ([]byte, error) { return []byte("broken"), nil }},
		{name: "wrong result schema", to: 2, migrate: func(data []byte) ([]byte, error) { return data, nil }},
		{name: "downgrade", to: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			epic, _, _ := validHierarchy(t, root)
			path := EntityPath(root, epic.ID)
			before, _ := os.ReadFile(path)
			var migrator *Migrator
			if !test.nilMigrator {
				migrator = NewMigrator()
				if test.migrate != nil {
					if err := migrator.Register(MigrationFunc{From: 1, Func: test.migrate}); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err := MigrateFileAtomic(path, test.to, migrator); err == nil {
				t.Fatal("expected migration validation error")
			}
			after, _ := os.ReadFile(path)
			if !bytes.Equal(before, after) {
				t.Fatal("invalid migration changed entity")
			}
		})
	}
}

func TestMigrateFileAtomicWritesValidatedSchema(t *testing.T) {
	root := t.TempDir()
	epic, _, _ := validHierarchy(t, root)
	path := EntityPath(root, epic.ID)
	migrator := NewMigrator()
	if err := migrator.Register(MigrationFunc{From: 1, Func: func(data []byte) ([]byte, error) {
		return bytes.ReplaceAll(data, []byte("schema: 1"), []byte("schema: 2")), nil
	}}); err != nil {
		t.Fatal(err)
	}
	if err := MigrateFileAtomic(path, 2, migrator); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if version, err := entitySchema(data); err != nil || version != 2 {
		t.Fatalf("migrated schema = %d, error = %v", version, err)
	}
}

func TestLoadProjectRejectsFilenameIDMismatch(t *testing.T) {
	root := t.TempDir()
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", time.Now())
	writeEntity(t, root, epic)
	path := EntityPath(root, epic.ID)
	mismatched := filepath.Join(filepath.Dir(path), "EPI-01JEXAMPLE0000000000000.md")
	if err := os.Rename(path, mismatched); err != nil {
		t.Fatal(err)
	}
	project, err := LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(project.Issues) != 1 || project.Issues[0].Code != "invalid_filename" || project.Issues[0].EntityID != string(epic.ID) {
		t.Fatalf("issues = %#v", project.Issues)
	}
	if project.Entities[epic.ID] != nil {
		t.Fatal("entity with mismatched filename was indexed")
	}
}

func TestLoadProjectNotInitialized(t *testing.T) {
	_, err := LoadProject(t.TempDir())
	if !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("error = %v", err)
	}
}

func TestMigrator(t *testing.T) {
	migrator := NewMigrator()
	if err := migrator.Register(MigrationFunc{From: 1, Func: func(data []byte) ([]byte, error) {
		return bytes.ReplaceAll(data, []byte("schema: 1"), []byte("schema: 2")), nil
	}}); err != nil {
		t.Fatal(err)
	}
	if err := migrator.Register(MigrationFunc{From: 1, Func: func(data []byte) ([]byte, error) { return data, nil }}); err == nil {
		t.Fatal("expected duplicate migration error")
	}
	data, err := migrator.Migrate([]byte("schema: 1"), 1, 2)
	if err != nil || string(data) != "schema: 2" {
		t.Fatalf("data = %q, error = %v", data, err)
	}
	if _, err := migrator.Migrate(data, 2, 3); err == nil || !strings.Contains(err.Error(), "not registered") {
		t.Fatalf("error = %v", err)
	}
	if _, err := migrator.Migrate(data, 2, 1); err == nil || !strings.Contains(err.Error(), "downgrade") {
		t.Fatalf("downgrade error = %v", err)
	}
	var nilMigrator *Migrator
	if _, err := nilMigrator.Migrate(data, 1, 2); err == nil {
		t.Fatal("nil migrator did not return an error")
	}
}

func validHierarchy(t *testing.T, root string) (*domain.Entity, *domain.Entity, *domain.Entity) {
	t.Helper()
	now := time.Now()
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	story, _ := domain.NewEntity(domain.KindStory, "Story", epic.ID, now)
	task, _ := domain.NewEntity(domain.KindTask, "Task", story.ID, now)
	writeEntity(t, root, epic)
	writeEntity(t, root, story)
	writeEntity(t, root, task)
	return epic, story, task
}

func writeEntity(t *testing.T, root string, entity *domain.Entity) {
	t.Helper()
	if _, err := WriteEntityAtomic(root, entity, nil); err != nil {
		t.Fatal(err)
	}
}
