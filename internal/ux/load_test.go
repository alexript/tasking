package ux

import (
	"errors"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const validPersonaYAML = `id: newcomer
version: 1
name: New user
description: First session
experience: none
goals:
  - Create work
  - Understand navigation
`

const validScenarioYAML = `id: create-first-task
version: 1
title: Create first task
goal: Create a task through the interface
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Delivery
      state: open
      priority: 10
      created_at: 2026-01-02T03:04:05Z
    - id: story
      kind: story
      title: First release
      parent_id: epic
      state: open
      priority: 20
    - id: other-task
      kind: task
      title: Prepare environment
      parent_id: story
      state: done
      priority: 25
    - id: task
      kind: task
      title: Prepare release
      parent_id: story
      state: ready
      priority: 30
      depends_on: [other-task]
  documents:
    - id: research
      title: Research notes
      entity_id: task
      content: '# Findings'
  themes:
    - id: ocean
      content: |
        name: ocean
        label: Ocean
        accent: '#010203'
  configuration:
    user: |
      search:
        limit: 7
    project: |
      theme: light
success_criteria:
  - id: task-created
    description: The new task is visible
    control_id: main.entities
    expected: Prepare release
max_steps: 40
`

func TestLoadDefinitions(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeUXFile(t, root, "personas", "z-newcomer.yaml", validPersonaYAML)
	experienced := strings.Replace(validPersonaYAML, "id: newcomer", "id: experienced", 1)
	experienced = strings.Replace(experienced, "name: New user", "name: Experienced user", 1)
	writeUXFile(t, root, "personas", "a-experienced.yml", experienced)
	writeUXFile(t, root, "personas", "ignored.txt", "not: YAML")
	writeUXFile(t, root, "scenarios", "create.yaml", validScenarioYAML)

	personas, err := LoadPersonas(root)
	if err != nil {
		t.Fatalf("LoadPersonas(): %v", err)
	}
	if len(personas) != 2 || personas[0].ID != "experienced" || personas[1].ID != "newcomer" {
		t.Fatalf("LoadPersonas() order = %#v", personas)
	}
	if !reflect.DeepEqual(personas[1].Goals, []string{"Create work", "Understand navigation"}) {
		t.Fatalf("persona goals = %#v", personas[1].Goals)
	}
	persona, err := LoadPersona(root, "newcomer")
	if err != nil || persona.Name != "New user" {
		t.Fatalf("LoadPersona() = %#v, %v", persona, err)
	}

	scenarios, err := LoadScenarios(root)
	if err != nil {
		t.Fatalf("LoadScenarios(): %v", err)
	}
	if len(scenarios) != 1 {
		t.Fatalf("LoadScenarios() length = %d", len(scenarios))
	}
	scenario := scenarios[0]
	if scenario.ID != "create-first-task" || scenario.MaxSteps != 40 || len(scenario.Fixture.Entities) != 4 {
		t.Fatalf("scenario = %#v", scenario)
	}
	if scenario.Fixture.Entities[3].DependsOn[0] != "other-task" || scenario.SuccessCriteria[0].ControlID != "main.entities" {
		t.Fatalf("scenario references = %#v", scenario)
	}
	if created := scenario.Fixture.Entities[0].CreatedAt; created == nil || created.Format(time.RFC3339) != "2026-01-02T03:04:05Z" {
		t.Fatalf("scenario created_at = %v", created)
	}
	if len(scenario.Fixture.Documents) != 1 || scenario.Fixture.Documents[0].EntityID != "task" || scenario.Fixture.Documents[0].Content != "# Findings" {
		t.Fatalf("scenario documents = %#v", scenario.Fixture.Documents)
	}
	if len(scenario.Fixture.Themes) != 1 || !strings.Contains(scenario.Fixture.Themes[0].Content, "label: Ocean") {
		t.Fatalf("scenario themes = %#v", scenario.Fixture.Themes)
	}
	if configuration := scenario.Fixture.Configuration; configuration == nil || !strings.Contains(configuration.User, "limit: 7") || !strings.Contains(configuration.Project, "theme: light") {
		t.Fatalf("scenario configuration = %#v", configuration)
	}
	loaded, err := LoadScenario(root, scenario.ID)
	if err != nil || !reflect.DeepEqual(loaded, scenario) {
		t.Fatalf("LoadScenario() = %#v, %v", loaded, err)
	}
}

func TestLoadDefinitionsMissingDirectory(t *testing.T) {
	t.Parallel()

	personas, err := LoadPersonas(t.TempDir())
	if err != nil || len(personas) != 0 || personas == nil {
		t.Fatalf("LoadPersonas() = %#v, %v", personas, err)
	}
	scenarios, err := LoadScenarios(t.TempDir())
	if err != nil || len(scenarios) != 0 || scenarios == nil {
		t.Fatalf("LoadScenarios() = %#v, %v", scenarios, err)
	}
}

func TestLoadPersonaErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		mutate    func(string) string
		wantField string
		wantError string
	}{
		{name: "malformed YAML", mutate: func(string) string { return "id: [" }, wantField: "document", wantError: "decode YAML"},
		{name: "empty document", mutate: func(string) string { return "" }, wantField: "document", wantError: "empty YAML"},
		{name: "multiple documents", mutate: func(s string) string { return s + "---\n" + s }, wantField: "document", wantError: "multiple YAML documents"},
		{name: "unknown field", mutate: func(s string) string { return s + "unknown: value\n" }, wantField: "unknown", wantError: "unknown field"},
		{name: "duplicate field", mutate: func(s string) string { return strings.Replace(s, "id: newcomer", "id: newcomer\nid: duplicate", 1) }, wantField: "id", wantError: "duplicate field"},
		{name: "missing id", mutate: func(s string) string { return strings.Replace(s, "id: newcomer\n", "", 1) }, wantField: "id", wantError: "id is required"},
		{name: "missing name", mutate: func(s string) string { return strings.Replace(s, "name: New user\n", "", 1) }, wantField: "name", wantError: "name is required"},
		{name: "zero version", mutate: func(s string) string { return strings.Replace(s, "version: 1", "version: 0", 1) }, wantField: "version", wantError: "must be positive"},
		{name: "unsupported version", mutate: func(s string) string { return strings.Replace(s, "version: 1", "version: 99", 1) }, wantField: "version", wantError: "unsupported version"},
		{name: "wrong scalar type", mutate: func(s string) string { return strings.Replace(s, "version: 1", "version: one", 1) }, wantField: "version", wantError: "expected integer"},
		{name: "fractional version", mutate: func(s string) string { return strings.Replace(s, "version: 1", "version: 1.9", 1) }, wantField: "version", wantError: "expected integer"},
		{name: "numeric id", mutate: func(s string) string { return strings.Replace(s, "id: newcomer", "id: 123", 1) }, wantField: "id", wantError: "expected string"},
		{name: "wrong list type", mutate: func(s string) string {
			return strings.Replace(s, "goals:\n  - Create work\n  - Understand navigation", "goals: create", 1)
		}, wantField: "goals", wantError: "expected list"},
		{name: "alias", mutate: func(s string) string {
			return strings.Replace(s, "name: New user", "name: &name New user\ndescription: *name", 1)
		}, wantField: "description", wantError: "aliases are not supported"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			path := writeUXFile(t, root, "personas", "persona.yaml", tt.mutate(validPersonaYAML))
			_, err := LoadPersonas(root)
			assertLoadError(t, err, path, tt.wantField, tt.wantError)
		})
	}
}

func TestLoadScenarioErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		mutate    func(string) string
		wantField string
		wantError string
	}{
		{name: "malformed YAML", mutate: func(string) string { return "fixture: [" }, wantField: "document", wantError: "decode YAML"},
		{name: "invalid entity timestamp", mutate: func(s string) string {
			return strings.Replace(s, "created_at: 2026-01-02T03:04:05Z", "created_at: yesterday", 1)
		}, wantField: "fixture.entities[0].created_at", wantError: "expected RFC3339 timestamp"},
		{name: "unknown document entity", mutate: func(s string) string {
			return strings.Replace(s, "entity_id: task", "entity_id: missing", 1)
		}, wantField: "fixture.documents[0].entity_id", wantError: "unknown entity"},
		{name: "duplicate document id", mutate: func(s string) string {
			return strings.Replace(s, "content: '# Findings'", "content: '# Findings'\n    - id: research\n      title: Duplicate\n      entity_id: task", 1)
		}, wantField: "fixture.documents[1].id", wantError: "duplicate id"},
		{name: "unsafe theme id", mutate: func(s string) string {
			return strings.Replace(s, "id: ocean", "id: ../ocean", 1)
		}, wantField: "fixture.themes[0].id", wantError: "invalid id"},
		{name: "invalid user configuration", mutate: func(s string) string {
			return strings.Replace(s, "user: |\n      search:\n        limit: 7", "user: \"[invalid\"", 1)
		}, wantField: "fixture.configuration.user", wantError: "expected a YAML mapping"},
		{name: "multiple documents", mutate: func(s string) string { return s + "---\n" + s }, wantField: "document", wantError: "multiple YAML documents"},
		{name: "unknown root field", mutate: func(s string) string { return s + "unknown: value\n" }, wantField: "unknown", wantError: "unknown field"},
		{name: "unknown nested field", mutate: func(s string) string {
			return strings.Replace(s, "fixture:\n  version: 1", "fixture:\n  version: 1\n  unknown: value", 1)
		}, wantField: "fixture.unknown", wantError: "unknown field"},
		{name: "duplicate nested field", mutate: func(s string) string {
			return strings.Replace(s, "fixture:\n  version: 1", "fixture:\n  version: 1\n  version: 1", 1)
		}, wantField: "fixture.version", wantError: "duplicate field"},
		{name: "missing id", mutate: func(s string) string { return strings.Replace(s, "id: create-first-task\n", "", 1) }, wantField: "id", wantError: "id is required"},
		{name: "missing version", mutate: func(s string) string { return strings.Replace(s, "version: 1\ntitle:", "title:", 1) }, wantField: "version", wantError: "must be positive"},
		{name: "missing goal", mutate: func(s string) string { return strings.Replace(s, "goal: Create a task through the interface\n", "", 1) }, wantField: "goal", wantError: "goal is required"},
		{name: "missing fixture version", mutate: func(s string) string {
			return strings.Replace(s, "fixture:\n  version: 1", "fixture:\n  version: 0", 1)
		}, wantField: "fixture.version", wantError: "version must be positive"},
		{name: "missing criteria", mutate: func(s string) string { return replaceSection(s, "success_criteria:\n", "max_steps:", "") }, wantField: "success_criteria", wantError: "at least one"},
		{name: "missing criterion description", mutate: func(s string) string { return strings.Replace(s, "    description: The new task is visible\n", "", 1) }, wantField: "success_criteria[0].description", wantError: "description is required"},
		{name: "duplicate criterion id", mutate: func(s string) string {
			return strings.Replace(s, "max_steps:", "  - id: task-created\n    description: Duplicate\n    control_id: main.entities\nmax_steps:", 1)
		}, wantField: "success_criteria[1].id", wantError: "duplicate id"},
		{name: "criterion without expectations", mutate: func(s string) string {
			s = strings.Replace(s, "    control_id: main.entities\n", "", 1)
			return strings.Replace(s, "    expected: Prepare release\n", "", 1)
		}, wantField: "success_criteria[0].expectation", wantError: "expectation is required"},
		{name: "zero max steps", mutate: func(s string) string { return strings.Replace(s, "max_steps: 40", "max_steps: 0", 1) }, wantField: "max_steps", wantError: "between 1 and 1000"},
		{name: "excessive max steps", mutate: func(s string) string { return strings.Replace(s, "max_steps: 40", "max_steps: 1001", 1) }, wantField: "max_steps", wantError: "between 1 and 1000"},
		{name: "wrong max steps type", mutate: func(s string) string { return strings.Replace(s, "max_steps: 40", "max_steps: many", 1) }, wantField: "max_steps", wantError: "expected integer"},
		{name: "fractional max steps", mutate: func(s string) string { return strings.Replace(s, "max_steps: 40", "max_steps: 40.9", 1) }, wantField: "max_steps", wantError: "expected integer"},
		{name: "wrong entities type", mutate: func(s string) string {
			return replaceSection(s, "  entities:\n", "success_criteria:\n", "  entities: epic\n")
		}, wantField: "fixture.entities", wantError: "expected list"},
		{name: "duplicate entity id", mutate: func(s string) string {
			return strings.Replace(s, "id: story\n      kind: story", "id: epic\n      kind: story", 1)
		}, wantField: "fixture.entities[1].id", wantError: "duplicate id"},
		{name: "unknown parent", mutate: func(s string) string { return strings.Replace(s, "parent_id: epic", "parent_id: missing", 1) }, wantField: "fixture.entities[1].parent_id", wantError: "unknown entity"},
		{name: "missing parent", mutate: func(s string) string { return strings.Replace(s, "      parent_id: epic\n", "", 1) }, wantField: "fixture.entities[1].parent_id", wantError: "requires parent epic"},
		{name: "wrong parent kind", mutate: func(s string) string { return strings.Replace(s, "parent_id: story", "parent_id: epic", 1) }, wantField: "fixture.entities[2].parent_id", wantError: "requires parent story"},
		{name: "epic with parent", mutate: func(s string) string {
			return strings.Replace(s, "      priority: 10", "      parent_id: story\n      priority: 10", 1)
		}, wantField: "fixture.entities[0].parent_id", wantError: "epic must not have a parent"},
		{name: "dependencies on epic", mutate: func(s string) string {
			return strings.Replace(s, "      priority: 10", "      depends_on: [task]\n      priority: 10", 1)
		}, wantField: "fixture.entities[0].depends_on", wantError: "cannot have dependencies"},
		{name: "dependency targets epic", mutate: func(s string) string { return strings.Replace(s, "depends_on: [other-task]", "depends_on: [epic]", 1) }, wantField: "fixture.entities[3].depends_on", wantError: "unsupported kind epic"},
		{name: "self dependency", mutate: func(s string) string { return strings.Replace(s, "depends_on: [other-task]", "depends_on: [task]", 1) }, wantField: "fixture.entities[3].depends_on", wantError: "depend on itself"},
		{name: "unknown dependency", mutate: func(s string) string {
			return strings.Replace(s, "depends_on: [other-task]", "depends_on: [missing]", 1)
		}, wantField: "fixture.entities[3].depends_on", wantError: "unknown entity"},
		{name: "dependency cycle", mutate: func(s string) string {
			s = strings.Replace(s, "state: done", "state: ready\n      depends_on: [task]", 1)
			return s
		}, wantField: "fixture.entities[2].depends_on", wantError: "dependency cycle"},
		{name: "invalid kind", mutate: func(s string) string { return strings.Replace(s, "kind: task", "kind: document", 1) }, wantField: "fixture.entities[2].kind", wantError: "kind must be"},
		{name: "negative priority", mutate: func(s string) string { return strings.Replace(s, "priority: 10", "priority: -1", 1) }, wantField: "fixture.entities[0].priority", wantError: "priority must not be negative"},
		{name: "invalid state", mutate: func(s string) string { return strings.Replace(s, "state: open", "state: archived", 1) }, wantField: "fixture.entities[0].state", wantError: "state must be"},
		{name: "ready with unfinished dependency", mutate: func(s string) string { return strings.Replace(s, "state: done", "state: ready", 1) }, wantField: "fixture.entities[3].state", wantError: "declared ready, derived blocked"},
		{name: "open leaf", mutate: func(s string) string { return strings.Replace(s, "state: ready", "state: open", 1) }, wantField: "fixture.entities[3].state", wantError: "declared open, derived ready"},
		{name: "done container with unfinished children", mutate: func(s string) string {
			return strings.Replace(s, "state: open\n      priority: 20", "state: done\n      priority: 20", 1)
		}, wantField: "fixture.entities[1].state", wantError: "declared done, derived open"},
		{name: "blocked without dependency", mutate: func(s string) string {
			s = strings.Replace(s, "state: ready\n      priority: 30", "state: blocked\n      priority: 30", 1)
			return strings.Replace(s, "      depends_on: [other-task]\n", "", 1)
		}, wantField: "fixture.entities[3].state", wantError: "declared blocked, derived ready"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			path := writeUXFile(t, root, "scenarios", "scenario.yaml", tt.mutate(validScenarioYAML))
			_, err := LoadScenarios(root)
			assertLoadError(t, err, path, tt.wantField, tt.wantError)
		})
	}
}

func TestLoadDefinitionsRejectsDuplicateIDsAcrossFiles(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeUXFile(t, root, "personas", "first.yaml", validPersonaYAML)
	secondPath := writeUXFile(t, root, "personas", "second.yml", validPersonaYAML)
	_, err := LoadPersonas(root)
	assertLoadError(t, err, secondPath, "id", "duplicate id")
}

func TestLoadDefinitionByUnknownID(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeUXFile(t, root, "personas", "persona.yaml", validPersonaYAML)
	writeUXFile(t, root, "scenarios", "scenario.yaml", validScenarioYAML)
	_, err := LoadPersona(root, "missing")
	assertLoadError(t, err, filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.PersonasDirName), "id", "unknown persona")
	_, err = LoadScenario(root, "missing")
	assertLoadError(t, err, filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName), "id", "unknown scenario")
}

func assertLoadError(t *testing.T, err error, path, field, reason string) {
	t.Helper()

	if err == nil {
		t.Fatal("expected load error")
	}
	var loadErr *LoadError
	if !errors.As(err, &loadErr) {
		t.Fatalf("error type = %T, want *LoadError: %v", err, err)
	}
	if loadErr.Path != path || loadErr.Field != field {
		t.Fatalf("LoadError = path %q field %q, want path %q field %q", loadErr.Path, loadErr.Field, path, field)
	}
	if !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), field) || !strings.Contains(err.Error(), reason) {
		t.Fatalf("error = %q, want path, field, and reason %q", err, reason)
	}
}

func writeUXFile(t *testing.T, root, kind, name, content string) string {
	t.Helper()

	directory := filepath.Join(root, storage.ProjectDirName, storage.UXDirName, kind)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func replaceSection(content, start, end, replacement string) string {
	startIndex := strings.Index(content, start)
	endIndex := strings.Index(content, end)
	if startIndex < 0 || endIndex < 0 || endIndex < startIndex {
		return content
	}
	return content[:startIndex] + replacement + content[endIndex:]
}
