package ux

import (
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func seedArchiveResource(t *testing.T, root, kind, name, content string) string {
	t.Helper()
	directory := filepath.Join(root, storage.ProjectDirName, storage.UXDirName, "archive", kind)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadPersonaArchivedFallback(t *testing.T) {
	root := t.TempDir()
	archived := validPersonaYAML
	seedArchiveResource(t, root, "personas", "newcomer.yaml", archived)

	persona, err := LoadPersona(root, "newcomer")
	if err != nil {
		t.Fatalf("archived persona must resolve: %v", err)
	}
	if persona.Name != "New user" {
		t.Fatalf("archived persona = %+v", persona)
	}
	if personas, err := LoadPersonas(root); err != nil || len(personas) != 0 {
		t.Fatalf("LoadPersonas must list active only: %v %+v", err, personas)
	}

	if _, err := LoadPersona(root, "unknown"); err == nil || !strings.Contains(err.Error(), "unknown persona") {
		t.Fatalf("unknown persona error = %v", err)
	}
}

func TestLoadPersonaPrefersActiveOverArchived(t *testing.T) {
	root := t.TempDir()
	activeDirectory := filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.PersonasDirName)
	if err := os.MkdirAll(activeDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	active := strings.Replace(validPersonaYAML, "name: New user", "name: Active user", 1)
	if err := os.WriteFile(filepath.Join(activeDirectory, "newcomer.yaml"), []byte(active), 0o644); err != nil {
		t.Fatal(err)
	}
	seedArchiveResource(t, root, "personas", "newcomer.yaml", validPersonaYAML)

	persona, err := LoadPersona(root, "newcomer")
	if err != nil {
		t.Fatal(err)
	}
	if persona.Name != "Active user" {
		t.Fatalf("active persona must win: %+v", persona)
	}
	personas, err := LoadPersonas(root)
	if err != nil || len(personas) != 1 || personas[0].Name != "Active user" {
		t.Fatalf("LoadPersonas must list active only: %v %+v", err, personas)
	}
}

func TestLoadPersonaArchivedRejectsInvalid(t *testing.T) {
	root := t.TempDir()
	seedArchiveResource(t, root, "personas", "newcomer.yaml", "id: newcomer\nversion: 2\nname: New user\n")

	if _, err := LoadPersona(root, "newcomer"); err == nil || !strings.Contains(err.Error(), "unsupported version 2") {
		t.Fatalf("invalid archived persona must fail validation: %v", err)
	}
}

func TestLoadScenarioArchivedFallback(t *testing.T) {
	root := t.TempDir()
	seedArchiveResource(t, root, "scenarios", "create-first-task.yaml", validScenarioYAML)

	scenario, err := LoadScenario(root, "create-first-task")
	if err != nil {
		t.Fatalf("archived scenario must resolve: %v", err)
	}
	if scenario.Goal != "Create a task through the interface" {
		t.Fatalf("archived scenario = %+v", scenario)
	}
	if scenarios, err := LoadScenarios(root); err != nil || len(scenarios) != 0 {
		t.Fatalf("LoadScenarios must list active only: %v %+v", err, scenarios)
	}

	seedArchiveResource(t, root, "scenarios", "obsolete.yaml", strings.Replace(validScenarioYAML, "version: 1", "version: 0", 1))
	if _, err := LoadScenario(root, "obsolete"); err == nil || !strings.Contains(err.Error(), "version must be positive") {
		t.Fatalf("invalid archived scenario must fail validation: %v", err)
	}
}

func TestLoadScenarioReportsActiveErrors(t *testing.T) {
	root := t.TempDir()
	activeDirectory := filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName)
	if err := os.MkdirAll(activeDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(validScenarioYAML, "goal: Create a task through the interface\n", "", 1)
	if err := os.WriteFile(filepath.Join(activeDirectory, "create-first-task.yaml"), []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	seedArchiveResource(t, root, "scenarios", "create-first-task.yaml", validScenarioYAML)

	if _, err := LoadScenario(root, "create-first-task"); err == nil || !strings.Contains(err.Error(), "goal is required") {
		t.Fatalf("broken active scenario must be reported: %v", err)
	}
}
