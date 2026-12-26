package service

import (
	"errors"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/ux"
)

const scenarioTestYAML = `id: explore
version: 1
title: Explore
goal: Explore the tree
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Delivery
success_criteria:
  - id: created
    description: Epic is visible
    control_id: main.entities
    expected: Delivery
max_steps: 40
`

func seedScenario(t *testing.T, svc *Service, content string) {
	t.Helper()
	if err := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: ".tasking/ux/scenarios/explore.yaml", Content: []byte(content)}}); err != nil {
		t.Fatal(err)
	}
}

func readScenario(t *testing.T, svc *Service) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(svc.Root(), storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName, "explore.yaml"))
	if err != nil {
		t.Fatalf("read scenario: %v", err)
	}
	return string(data)
}

func TestScenarioIncompatibleChangeRequiresVersionBump(t *testing.T) {
	base := newTestService(t)
	svc, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	seedScenario(t, svc, scenarioTestYAML)

	modified := strings.Replace(scenarioTestYAML, "title: Delivery", "title: Changed", 1)
	err = svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: ".tasking/ux/scenarios/explore.yaml", Content: []byte(modified)}})
	var incompatible *ux.ScenarioIncompatibleError
	if !errors.As(err, &incompatible) {
		t.Fatalf("error = %v", err)
	}
	if len(incompatible.Reasons) != 1 || !strings.Contains(incompatible.Reasons[0], `fixture entity "epic" was modified`) {
		t.Fatalf("reasons = %#v", incompatible.Reasons)
	}
	if readScenario(t, svc) != scenarioTestYAML {
		t.Fatal("rejected change modified the file")
	}

	raised := strings.Replace(modified, "version: 1\ntitle:", "version: 2\ntitle:", 1)
	if err := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: ".tasking/ux/scenarios/explore.yaml", Content: []byte(raised)}}); err != nil {
		t.Fatalf("write with raised version: %v", err)
	}
	if !strings.Contains(readScenario(t, svc), "version: 2\n") {
		t.Fatalf("saved scenario = %q", readScenario(t, svc))
	}
}

func TestScenarioCompatibleChangeWithoutBump(t *testing.T) {
	base := newTestService(t)
	svc, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	seedScenario(t, svc, scenarioTestYAML)

	compatible := strings.Replace(scenarioTestYAML, "success_criteria:", "    - id: extra\n      kind: story\n      title: Extra\n      parent_id: epic\nsuccess_criteria:", 1)
	compatible = strings.Replace(compatible, "max_steps: 40", "  - id: extra-visible\n    description: Extra is visible\n    control_id: main.entities\nmax_steps: 45", 1)
	if err := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: ".tasking/ux/scenarios/explore.yaml", Content: []byte(compatible)}}); err != nil {
		t.Fatalf("compatible change rejected: %v", err)
	}
	saved := readScenario(t, svc)
	if !strings.Contains(saved, "id: extra\n") || !strings.Contains(saved, "max_steps: 45") {
		t.Fatalf("saved scenario = %q", saved)
	}
	if strings.Contains(saved, "version: 2") {
		t.Fatalf("compatible change raised the version: %q", saved)
	}
}

func TestScenarioWriteRejectsUnknownFieldsAndVersions(t *testing.T) {
	base := newTestService(t)
	svc, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	seedScenario(t, svc, scenarioTestYAML)

	unknown := strings.Replace(scenarioTestYAML, "max_steps: 40", "max_steps: 40\nunknown: value", 1)
	err = svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: ".tasking/ux/scenarios/explore.yaml", Content: []byte(unknown)}})
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("error = %v", err)
	}
	if readScenario(t, svc) != scenarioTestYAML {
		t.Fatal("rejected write modified the file")
	}

	zero := strings.Replace(scenarioTestYAML, "version: 1\ntitle:", "version: 0\ntitle:", 1)
	err = svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: ".tasking/ux/scenarios/explore.yaml", Content: []byte(zero)}})
	if err == nil || !strings.Contains(err.Error(), "version must be positive") {
		t.Fatalf("error = %v", err)
	}
	if readScenario(t, svc) != scenarioTestYAML {
		t.Fatal("rejected write modified the file")
	}
}

func TestMigrateUXScenario(t *testing.T) {
	base := newTestService(t)
	svc, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	seedScenario(t, svc, scenarioTestYAML)

	migration, err := svc.MigrateUXScenario(t.Context(), ".tasking/ux/scenarios/explore.yaml", 2)
	if err != nil {
		t.Fatalf("MigrateUXScenario: %v", err)
	}
	if migration.Version != 2 || string(migration.New) != strings.Replace(scenarioTestYAML, "version: 1\ntitle:", "version: 2\ntitle:", 1) {
		t.Fatalf("migration = %#v", migration)
	}
	if readScenario(t, svc) != string(migration.New) {
		t.Fatal("migrated content was not saved")
	}
	if _, err := svc.MigrateUXScenario(t.Context(), ".tasking/ux/scenarios/explore.yaml", 2); err == nil {
		t.Fatal("expected error for non-raising migration")
	}
	if _, err := svc.MigrateUXScenario(t.Context(), ".agents/skills/ux-researcher/SKILL.md", 2); err == nil {
		t.Fatal("expected error for non-scenario resource")
	}
	if _, err := svc.MigrateUXScenario(t.Context(), ".tasking/ux/scenarios/missing.yaml", 2); err == nil {
		t.Fatal("expected error for missing scenario")
	}
}
