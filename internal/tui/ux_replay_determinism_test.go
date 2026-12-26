package tui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/alexript/tasking/internal/ux"
)

// uxBaselineFile mirrors the stored baseline document just far enough to
// extract the recorded action log and the initial screen size.
type uxBaselineFile struct {
	Report struct {
		Locale          string         `json:"locale"`
		InitialSnapshot *ux.UXSnapshot `json:"initial_snapshot"`
		Steps           []ux.Step      `json:"steps"`
	} `json:"report"`
}

func loadUXBaseline(t *testing.T, name string) uxBaselineFile {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, name+".json"))
	if err != nil {
		t.Fatalf("read baseline %q: %v", name, err)
	}
	var baseline uxBaselineFile
	if err := json.Unmarshal(data, &baseline); err != nil {
		t.Fatalf("decode baseline %q: %v", name, err)
	}
	if len(baseline.Report.Steps) == 0 {
		t.Fatalf("baseline %q has no steps", name)
	}
	return baseline
}

// runUXBaselineActions repeats the recorded action log in an isolated UX
// session and returns the finished report.
func runUXBaselineActions(t *testing.T, scenarioID, personaID string, baseline uxBaselineFile) ux.Report {
	t.Helper()
	scenario, err := ux.LoadScenario(filepath.Join("..", ".."), scenarioID)
	if err != nil {
		t.Fatalf("LoadScenario(%q): %v", scenarioID, err)
	}
	persona, err := ux.LoadPersona(filepath.Join("..", ".."), personaID)
	if err != nil {
		t.Fatalf("LoadPersona(%q): %v", personaID, err)
	}
	options := ux.SessionOptions{Locale: baseline.Report.Locale}
	if baseline.Report.InitialSnapshot != nil {
		options.Width = baseline.Report.InitialSnapshot.Width
		options.Height = baseline.Report.InitialSnapshot.Height
	}
	options.MaxSteps = len(baseline.Report.Steps) + 1
	manager := ux.NewSessionManager(func(ctx context.Context, scenario ux.Scenario, _ ux.Persona, options ux.SessionOptions) (ux.SessionDriver, error) {
		driver, err := StartUXDriver(ctx, scenario.Fixture, UXDriverOptions{Width: options.Width, Height: options.Height})
		if errors.Is(err, ErrUXSessionActive) {
			return nil, ux.ErrSessionActive
		}
		return driver, err
	})
	defer func() { _ = manager.Shutdown(context.Background()) }()
	ctx, cancel := context.WithTimeout(context.Background(), uxScenarioTimeout())
	defer cancel()
	session, err := manager.Start(ctx, scenario, persona, options)
	if err != nil {
		t.Fatalf("Start(): %v", err)
	}
	for index, step := range baseline.Report.Steps {
		if _, err := manager.Action(ctx, session.ID, step.Expectation, step.Action); err != nil {
			t.Fatalf("replay step %d: %v", index+1, err)
		}
	}
	finished, err := manager.Finish(ctx, session.ID)
	if err != nil {
		t.Fatalf("Finish(): %v", err)
	}
	return ux.BuildReport(finished, "determinism probe", false)
}

// uxStepSignature reduces a step to the parts a metric diff cares about:
// the canonical action and the sorted set of changed state paths. Values are
// excluded on purpose: they embed per-run data (temporary UX project path,
// freshly generated entity IDs) that does not affect metric determinism.
func uxStepSignature(step ux.Step) any {
	canonical := step.Canonical()
	paths := make([]string, 0, len(canonical.StateChanges))
	for _, change := range canonical.StateChanges {
		paths = append(paths, change.Path)
	}
	return struct {
		Action ux.Action
		Paths  []string
	}{Action: canonical.Action, Paths: paths}
}

func TestUXReplayIsDeterministicAcrossRuns(t *testing.T) {
	baseline := loadUXBaseline(t, "move-entity")
	first := runUXBaselineActions(t, "move-entity", "newcomer", baseline)
	second := runUXBaselineActions(t, "move-entity", "newcomer", baseline)

	if len(first.Steps) != len(second.Steps) {
		t.Fatalf("step counts differ: %d vs %d", len(first.Steps), len(second.Steps))
	}
	for index := range first.Steps {
		left, right := uxStepSignature(first.Steps[index]), uxStepSignature(second.Steps[index])
		if !reflect.DeepEqual(left, right) {
			t.Fatalf("step %d differs between replays:\nfirst:  %#v\nsecond: %#v", index+1, left, right)
		}
	}
	firstMetrics, secondMetrics := ux.ReportMetrics(first), ux.ReportMetrics(second)
	if !reflect.DeepEqual(firstMetrics, secondMetrics) {
		t.Fatalf("metrics differ between replays of one action log: first=%+v second=%+v", firstMetrics, secondMetrics)
	}
	fmt.Printf("deadlocks=%d returns=%d steps=%d\n", firstMetrics.Deadlocks, firstMetrics.Returns, firstMetrics.Steps)
}
