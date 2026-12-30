package tui

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/ux"
)

func TestRegressionPlanNewcomerOriginalRouteReplayRepeats(t *testing.T) {
	data, err := os.ReadFile("testdata/regression_plan_newcomer_legacy_report.json")
	if err != nil {
		t.Fatal(err)
	}
	var source ux.Report
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if err := source.Validate(); err != nil {
		t.Fatalf("fixture report invalid: %v", err)
	}

	iso := t.TempDir()
	for _, dir := range []string{"state", "config", "config-system", "home"} {
		if err := os.MkdirAll(filepath.Join(iso, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("XDG_STATE_HOME", filepath.Join(iso, "state"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(iso, "config"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(iso, "config-system"))
	t.Setenv("HOME", filepath.Join(iso, "home"))

	projectRoot := filepath.Join(iso, "project")
	for _, rel := range []string{
		filepath.Join("scenarios", "regression-plan-newcomer.yaml"),
		filepath.Join("personas", "newcomer.yaml"),
	} {
		content, err := os.ReadFile(filepath.Join("..", "..", ".tasking", "ux", rel))
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(projectRoot, ".tasking", "ux", rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ux.NewStore(projectRoot).Save(source); err != nil {
		t.Fatal(err)
	}
	if _, err := ux.NewBaselineStore(projectRoot).Save("regression-plan-newcomer", source.ID, false); err != nil {
		t.Fatal(err)
	}

	manager := ux.NewSessionManager(func(ctx context.Context, scenario ux.Scenario, _ ux.Persona, options ux.SessionOptions) (ux.SessionDriver, error) {
		return StartUXDriver(ctx, scenario.Fixture, UXDriverOptions{Width: options.Width, Height: options.Height})
	})
	defer func() { _ = manager.Shutdown(context.Background()) }()

	runs := []string{"regression-plan-newcomer", "regression-plan-newcomer", source.ID}
	for index, reference := range runs {
		outcome, err := ux.ReplayReport(t.Context(), manager, projectRoot, reference)
		if err != nil {
			t.Fatalf("run %d (%s) replay failed: %v", index+1, reference, err)
		}
		if !outcome.Current.GoalAchieved {
			t.Errorf("run %d (%s) goal not achieved; criteria = %+v", index+1, reference, outcome.Criteria)
		}
		for _, comp := range outcome.Criteria {
			if !comp.CurrentAchieved || !comp.Same {
				t.Errorf("run %d criterion %s current=%v same=%v baselineActual=%q currentActual=%q",
					index+1, comp.CriterionID, comp.CurrentAchieved, comp.Same, comp.BaselineActual, comp.CurrentActual)
			}
		}
		if len(outcome.Current.Steps) != len(source.Steps) {
			t.Fatalf("run %d step count = %d, want %d", index+1, len(outcome.Current.Steps), len(source.Steps))
		}
		for i, step := range outcome.Current.Steps {
			wantPage := ""
			if source.Steps[i].After != nil {
				wantPage = source.Steps[i].After.Page
			}
			gotPage := ""
			if step.After != nil {
				gotPage = step.After.Page
			}
			if gotPage != wantPage {
				t.Errorf("run %d step %d page = %q, want original route page %q", index+1, i+1, gotPage, wantPage)
			}
		}
	}
}
