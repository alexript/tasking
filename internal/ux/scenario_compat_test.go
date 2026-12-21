package ux

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadScenarioSupportsRaisedVersions(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	raised := strings.Replace(validScenarioYAML, "version: 1\ntitle:", "version: 7\ntitle:", 1)
	writeUXFile(t, root, "scenarios", "create.yaml", raised)
	scenarios, err := LoadScenarios(root)
	if err != nil {
		t.Fatalf("LoadScenarios: %v", err)
	}
	if len(scenarios) != 1 || scenarios[0].Version != 7 {
		t.Fatalf("scenarios = %#v", scenarios)
	}
	fixtureRaised := strings.Replace(validScenarioYAML, "id: create-first-task", "id: fixture-raised", 1)
	fixtureRaised = strings.Replace(fixtureRaised, "fixture:\n  version: 1", "fixture:\n  version: 9", 1)
	writeUXFile(t, root, "scenarios", "fixture.yaml", fixtureRaised)
	scenarios, err = LoadScenarios(root)
	if err != nil {
		t.Fatalf("LoadScenarios with raised fixture: %v", err)
	}
	if len(scenarios) != 2 {
		t.Fatalf("scenarios = %#v", scenarios)
	}
}

func TestCompareScenariosDetectsIncompatibleChanges(t *testing.T) {
	t.Parallel()

	base := validScenario()

	removedEntity := base
	removedEntity.Fixture.Entities = nil
	reasons := CompareScenarios(base, removedEntity)
	if len(reasons) != 1 || !strings.Contains(reasons[0], `fixture entity "epic" was removed`) {
		t.Fatalf("removed entity reasons = %#v", reasons)
	}

	modifiedEntity := base
	modifiedEntity.Fixture.Entities = append([]FixtureEntity(nil), modifiedEntity.Fixture.Entities...)
	modifiedEntity.Fixture.Entities[0].Title = "Changed"
	reasons = CompareScenarios(base, modifiedEntity)
	if len(reasons) != 1 || !strings.Contains(reasons[0], `fixture entity "epic" was modified`) {
		t.Fatalf("modified entity reasons = %#v", reasons)
	}

	removedCriterion := base
	removedCriterion.SuccessCriteria = nil
	reasons = CompareScenarios(base, removedCriterion)
	if len(reasons) != 1 || !strings.Contains(reasons[0], `success criterion "created" was removed`) {
		t.Fatalf("removed criterion reasons = %#v", reasons)
	}

	modifiedCriterion := base
	modifiedCriterion.SuccessCriteria = append([]SuccessCriteria(nil), modifiedCriterion.SuccessCriteria...)
	modifiedCriterion.SuccessCriteria[0].Description = "Different"
	reasons = CompareScenarios(base, modifiedCriterion)
	if len(reasons) != 1 || !strings.Contains(reasons[0], `success criterion "created" was modified`) {
		t.Fatalf("modified criterion reasons = %#v", reasons)
	}

	lowerVersion := base
	lowerVersion.Version = 0
	lowerVersion.Fixture.Version = 0
	reasons = CompareScenarios(base, lowerVersion)
	if len(reasons) != 2 {
		t.Fatalf("version reasons = %#v", reasons)
	}

	compatible := base
	compatible.Fixture.Entities = append(compatible.Fixture.Entities, FixtureEntity{ID: "task", Kind: "task", Title: "Extra"})
	compatible.SuccessCriteria = append(compatible.SuccessCriteria, SuccessCriteria{ID: "extra", Description: "Extra is visible"})
	compatible.Goal = "New goal"
	compatible.Title = "New title"
	compatible.MaxSteps = 30
	if reasons := CompareScenarios(base, compatible); len(reasons) != 0 {
		t.Fatalf("compatible change reasons = %#v", reasons)
	}

	raised := base
	raised.Version = base.Version + 1
	raised.Fixture.Entities = nil
	if reasons := CompareScenarios(base, raised); len(reasons) != 1 {
		t.Fatalf("raised version reasons = %#v", reasons)
	}
}

func TestMigrateScenarioContentBumpsVersionLine(t *testing.T) {
	t.Parallel()

	migrated, err := MigrateScenarioContent([]byte(validScenarioYAML), 3)
	if err != nil {
		t.Fatalf("MigrateScenarioContent: %v", err)
	}
	expected := strings.Replace(validScenarioYAML, "version: 1\ntitle:", "version: 3\ntitle:", 1)
	if string(migrated) != expected {
		t.Fatalf("migrated content = %q", migrated)
	}
	scenario, err := ParseResource[Scenario]("scenario", strings.NewReader(string(migrated)))
	if err != nil {
		t.Fatalf("parse migrated: %v", err)
	}
	if scenario.Version != 3 || scenario.Fixture.Version != CurrentFixtureVersion {
		t.Fatalf("versions = %d/%d", scenario.Version, scenario.Fixture.Version)
	}
}

func TestMigrateScenarioContentRejectsInvalidTargets(t *testing.T) {
	t.Parallel()

	if _, err := MigrateScenarioContent([]byte(validScenarioYAML), 1); err == nil {
		t.Fatal("expected error for non-raised version")
	}
	if _, err := MigrateScenarioContent([]byte(validScenarioYAML), 0); err == nil {
		t.Fatal("expected error for zero version")
	}
	broken := strings.Replace(validScenarioYAML, "version: 1\ntitle:", "version: one\ntitle:", 1)
	if _, err := MigrateScenarioContent([]byte(broken), 2); err == nil {
		t.Fatal("expected error for unparsable content")
	}
	noVersion := strings.Replace(validScenarioYAML, "version: 1\ntitle:", "title:", 1)
	if _, err := MigrateScenarioContent([]byte(noVersion), 2); err == nil {
		t.Fatal("expected error when the version field is missing")
	}
}

func TestFindScenarioImpactCollectsBaselinesAndReports(t *testing.T) {
	root := t.TempDir()
	projectRoot := filepath.Join(root, "project")
	stateHome := filepath.Join(root, "state")
	t.Setenv("XDG_STATE_HOME", stateHome)
	if err := os.MkdirAll(projectRoot, 0o755); err != nil {
		t.Fatal(err)
	}

	store := NewStore(projectRoot)
	report := storeTestReport()
	if _, err := store.Save(report); err != nil {
		t.Fatalf("save report: %v", err)
	}
	other := storeTestReport()
	other.ID = "RPT-2"
	other.ScenarioID = "other-scenario"
	if _, err := store.Save(other); err != nil {
		t.Fatalf("save other report: %v", err)
	}
	if _, err := NewBaselineStore(projectRoot).Save("main", report.ID, false); err != nil {
		t.Fatalf("save baseline: %v", err)
	}

	impact, err := FindScenarioImpact(projectRoot, "create-first-task")
	if err != nil {
		t.Fatalf("FindScenarioImpact: %v", err)
	}
	if len(impact.Baselines) != 1 || impact.Baselines[0] != "main" {
		t.Fatalf("baselines = %#v", impact.Baselines)
	}
	if len(impact.Reports) != 1 || impact.Reports[0] != "RPT-1" {
		t.Fatalf("reports = %#v", impact.Reports)
	}
	empty, err := FindScenarioImpact(projectRoot, "unknown-scenario")
	if err != nil {
		t.Fatalf("FindScenarioImpact: %v", err)
	}
	if len(empty.Baselines) != 0 || len(empty.Reports) != 0 {
		t.Fatalf("unexpected impact = %#v", empty)
	}
}
