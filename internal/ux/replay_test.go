package ux

import (
	"context"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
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

func TestReplayReportProgressCallbackReportsEveryStep(t *testing.T) {
	root := replayProject(t)
	source := replaySourceReport("RPT-SRC")
	if _, err := NewStore(root).Save(source); err != nil {
		t.Fatal(err)
	}
	driver := &fakeSessionDriver{}
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })
	var progress []int
	outcome, err := ReplayReportWithProgress(t.Context(), manager, root, source.ID, func(completed, total int) {
		if total != 2 {
			t.Errorf("progress total = %d, want 2", total)
		}
		progress = append(progress, completed)
	})
	if err != nil {
		t.Fatal(err)
	}
	if outcome.Current.EndReason != "finished" {
		t.Fatalf("end reason = %q", outcome.Current.EndReason)
	}
	if len(progress) != 2 || progress[0] != 1 || progress[1] != 2 {
		t.Fatalf("progress = %v, want [1 2]", progress)
	}
}

func TestReplayReportFallsBackToArchivedResources(t *testing.T) {
	root := replayProject(t)
	source := replaySourceReport("RPT-SRC")
	if _, err := NewStore(root).Save(source); err != nil {
		t.Fatal(err)
	}
	moveToArchive(t, root, "personas/newcomer.yaml")
	moveToArchive(t, root, "scenarios/create.yaml")

	driver := &fakeSessionDriver{}
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })
	outcome, err := ReplayReport(t.Context(), manager, root, source.ID)
	if err != nil {
		t.Fatalf("replay must use archived resources: %v", err)
	}
	if outcome.Current.ReplayOfReportID != source.ID {
		t.Fatalf("replay outcome = %#v", outcome.Current)
	}

	obsolete := strings.Replace(validScenarioYAML, "version: 1", "version: 2", 1)
	if err := os.WriteFile(filepath.Join(root, storage.ProjectDirName, storage.UXDirName, "archive", storage.ScenariosDirName, "create.yaml"), []byte(obsolete), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReplayReport(t.Context(), manager, root, source.ID); err == nil || !strings.Contains(err.Error(), "incompatible scenario version 2") {
		t.Fatalf("archived version guard error = %v", err)
	}
}

func moveToArchive(t *testing.T, root, name string) {
	t.Helper()
	source := filepath.Join(root, storage.ProjectDirName, storage.UXDirName, filepath.FromSlash(name))
	target := filepath.Join(root, storage.ProjectDirName, storage.UXDirName, "archive", filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(source, target); err != nil {
		t.Fatal(err)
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

type replaySnapshotDriver struct {
	fakeSessionDriver
	snapshot UXSnapshot
	received []Action
}

func (d *replaySnapshotDriver) Perform(ctx context.Context, action Action) error {
	d.received = append(d.received, action)
	return d.fakeSessionDriver.Perform(ctx, action)
}

func (d *replaySnapshotDriver) Snapshot(context.Context) (UXSnapshot, error) {
	return d.snapshot, nil
}

func TestReplayReportRebindsLegacyTreeClickByRowText(t *testing.T) {
	root := replayProject(t)
	previous := UXSnapshot{Page: "main", Width: 120, Height: 40, Controls: []ControlSnapshot{{
		ControlID: "main.entities", Role: "tree", Bounds: Rectangle{X: 0, Y: 1, Width: 120, Height: 12}, Enabled: true, Visible: true,
		Text: "tasking\n[#808080]Ungrouped[-]\n[#ffffff]Root epic[-]\n[#ffffff]Parent story[-]\n[#ffffff]Parent task[-]\n[#ffffff]Ready bug[-]\n[#ffffff]Ready subtask[-]\n[#ffffff]Standalone task[-]",
	}}}
	current := UXSnapshot{Page: "main", Width: 120, Height: 40, Controls: []ControlSnapshot{{
		ControlID: "main.entities", Role: "tree", Bounds: Rectangle{X: 0, Y: 1, Width: 120, Height: 12}, Enabled: true, Visible: true,
		Text: "tasking\n[#800080]Research renamed renamed[-]\n[#800080]Research[-]\n[#696969]Ungrouped[-]\n[#000000]Root epic[-]\n[#000000]Parent story[-]\n[#000000]Parent task[-]\n[#000000]Ready bug[-]\n[#000000]Ready subtask[-]\n[#000000]Standalone task[-]",
	}}}
	source := replaySourceReport("RPT-SRC")
	source.Steps = []Step{{
		Number: 1, Expectation: "select Standalone task", Action: Action{Click: &ClickAction{X: 15, Y: 8}}, Before: &previous, After: &current,
	}}
	if _, err := NewStore(root).Save(source); err != nil {
		t.Fatal(err)
	}
	driver := &replaySnapshotDriver{snapshot: current}
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })
	outcome, err := ReplayReport(t.Context(), manager, root, source.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(driver.received) != 1 || driver.received[0].Click == nil || driver.received[0].Click.Y != 10 {
		t.Fatalf("replayed click = %#v, want y=10 for Standalone task", driver.received)
	}
	click := outcome.Current.Steps[0].Action.Click
	if click == nil || click.ControlID != "main.entities" || click.Y != 10 {
		t.Fatalf("saved replay click = %#v, want rebound main.entities at y=10", click)
	}
}

func TestReplayReportLoadsVersionedBaselineWithoutRun(t *testing.T) {
	root := replayProject(t)
	source := replaySourceReport("RPT-SRC")
	paths, err := NewStore(root).Save(source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewBaselineStore(root).Save("portable", source.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(paths.Archive); err != nil {
		t.Fatal(err)
	}
	for _, reference := range []string{"portable", source.ID} {
		t.Run(reference, func(t *testing.T) {
			driver := &fakeSessionDriver{}
			manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })
			outcome, err := ReplayReport(t.Context(), manager, root, reference)
			if err != nil {
				t.Fatalf("replay from versioned baseline: %v", err)
			}
			if outcome.Baseline.ID != source.ID || outcome.Current.ReplayOfReportID != source.ID || outcome.Current.EndReason != "finished" {
				t.Fatalf("replay outcome = %#v", outcome)
			}
			if driver.actions.Load() != 2 {
				t.Fatalf("replayed actions = %d, want 2", driver.actions.Load())
			}
		})
	}
}
