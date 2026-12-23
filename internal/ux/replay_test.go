package ux

import (
	"context"
	"strings"
	"testing"
)

func replayProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeUXFile(t, root, "personas", "newcomer.yaml", validPersonaYAML)
	writeUXFile(t, root, "scenarios", "create.yaml", validScenarioYAML)
	return root
}

func replaySourceReport(id string) Report {
	report := diffReport(id, "create-first-task", 1, 1, 1, false)
	report.PersonaID = "newcomer"
	report.Criteria = []CriterionResult{{CriterionID: "task-created", Achieved: false}}
	report.Steps = []Step{
		{Number: 1, Expectation: "open the create form", Action: Action{Key: &KeyAction{Key: "Enter"}}, After: &UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "one"}},
		{Number: 2, Expectation: "confirm", Action: Action{Key: &KeyAction{Key: "Enter"}}, After: &UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "two"}},
	}
	return report
}

func TestReplayReportRunsRecordedActionsAndSavesReplay(t *testing.T) {
	root := replayProject(t)
	source := replaySourceReport("RPT-SRC")
	if _, err := NewStore(root).Save(source); err != nil {
		t.Fatal(err)
	}

	driver := &fakeSessionDriver{}
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })
	outcome, err := ReplayReport(t.Context(), manager, root, source.ID)
	if err != nil {
		t.Fatal(err)
	}
	if driver.actions.Load() != 2 || driver.closed.Load() != 1 {
		t.Fatalf("driver actions = %d closed = %d", driver.actions.Load(), driver.closed.Load())
	}
	if !strings.HasPrefix(outcome.Current.ID, "RPT-") || outcome.Current.ReplayOfReportID != source.ID {
		t.Fatalf("current report = %#v", outcome.Current)
	}
	if outcome.Baseline.ID != source.ID || len(outcome.Current.Steps) != 2 || outcome.Current.EndReason != "finished" {
		t.Fatalf("replay outcome = %#v", outcome)
	}
	if len(outcome.Criteria) != 1 || outcome.Criteria[0].CriterionID != "task-created" || !outcome.Criteria[0].Same {
		t.Fatalf("criteria = %+v", outcome.Criteria)
	}
	if outcome.Current.GoalAchieved {
		t.Fatalf("fake driver cannot satisfy the criteria: %#v", outcome.Current)
	}
	if _, err := NewStore(root).Load(outcome.Current.ID); err != nil {
		t.Fatalf("replay report not saved: %v", err)
	}
	saved, err := NewStore(root).Load(source.ID)
	if err != nil || saved.ReplayOfReportID != "" {
		t.Fatalf("source report changed: %#v, %v", saved, err)
	}
}

func TestReplayReportRejectsIncompatibleVersions(t *testing.T) {
	root := replayProject(t)
	source := replaySourceReport("RPT-SRC")
	if _, err := NewStore(root).Save(source); err != nil {
		t.Fatal(err)
	}

	driver := &fakeSessionDriver{}
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })

	scenarioYAML := strings.Replace(validScenarioYAML, "version: 1", "version: 2", 1)
	writeUXFile(t, root, "scenarios", "create.yaml", scenarioYAML)
	if _, err := ReplayReport(t.Context(), manager, root, source.ID); err == nil || !strings.Contains(err.Error(), "incompatible scenario version 2, report uses 1") {
		t.Fatalf("scenario mismatch error = %v", err)
	}

	fixtureYAML := strings.Replace(validScenarioYAML, "  version: 1", "  version: 2", 1)
	writeUXFile(t, root, "scenarios", "create.yaml", fixtureYAML)
	if _, err := ReplayReport(t.Context(), manager, root, source.ID); err == nil || !strings.Contains(err.Error(), "incompatible fixture version 2, report uses 1") {
		t.Fatalf("fixture mismatch error = %v", err)
	}

	writeUXFile(t, root, "scenarios", "create.yaml", validScenarioYAML)

	if driver.actions.Load() != 0 {
		t.Fatalf("incompatible replays started a session: %d actions", driver.actions.Load())
	}
}
