package ux

import (
	"context"
	"fmt"
)

// CriterionComparison compares a baseline criterion with the replayed result.
type CriterionComparison struct {
	CriterionID      string `json:"criterion_id"`
	BaselineAchieved bool   `json:"baseline_achieved"`
	CurrentAchieved  bool   `json:"current_achieved"`
	BaselineActual   string `json:"baseline_actual,omitempty"`
	CurrentActual    string `json:"current_actual,omitempty"`
	Same             bool   `json:"same"`
}

// ReplayOutcome carries the source report, the freshly saved replay, the
// per-criterion comparison between them, and the saved archive paths.
type ReplayOutcome struct {
	Baseline Report
	Current  Report
	Criteria []CriterionComparison
	Paths    ReportPaths
}

// ReplayReport loads a stored report, verifies the scenario, fixture, and
// rules versions against the current project definitions, and repeats the
// recorded actions in a new isolated session. The finished replay is saved as
// a new report with replay_of_report_id pointing at the source; the source
// report and its evidence stay untouched.
func ReplayReport(ctx context.Context, manager *SessionManager, projectRoot, reportID string) (ReplayOutcome, error) {
	return ReplayReportWithProgress(ctx, manager, projectRoot, reportID, nil)
}

// ReplayReportWithProgress is ReplayReport with an optional progress callback
// invoked after each replayed step, letting long-running replays report their
// advancement to a log or operator UI.
func ReplayReportWithProgress(ctx context.Context, manager *SessionManager, projectRoot, reportID string, progress func(completed, total int)) (ReplayOutcome, error) {
	store := NewStore(projectRoot)
	baseline, err := store.Load(reportID)
	if err != nil {
		return ReplayOutcome{}, err
	}
	scenario, err := LoadScenario(projectRoot, baseline.ScenarioID)
	if err != nil {
		return ReplayOutcome{}, err
	}
	if scenario.Version != baseline.ScenarioVersion {
		return ReplayOutcome{}, fmt.Errorf("incompatible scenario version %d, report uses %d", scenario.Version, baseline.ScenarioVersion)
	}
	if scenario.Fixture.Version != baseline.FixtureVersion {
		return ReplayOutcome{}, fmt.Errorf("incompatible fixture version %d, report uses %d", scenario.Fixture.Version, baseline.FixtureVersion)
	}
	if baseline.RulesVersion != CurrentRulesVersion {
		return ReplayOutcome{}, fmt.Errorf("incompatible rules version %d, current %d", baseline.RulesVersion, CurrentRulesVersion)
	}
	persona, err := LoadPersona(projectRoot, baseline.PersonaID)
	if err != nil {
		return ReplayOutcome{}, err
	}
	options := SessionOptions{Locale: baseline.Locale}
	if baseline.InitialSnapshot != nil {
		options.Width = baseline.InitialSnapshot.Width
		options.Height = baseline.InitialSnapshot.Height
	}
	if len(baseline.Steps) > scenario.MaxSteps {
		options.MaxSteps = len(baseline.Steps)
	}
	session, err := manager.Start(ctx, scenario, persona, options)
	if err != nil {
		return ReplayOutcome{}, err
	}
	for index, recorded := range baseline.Steps {
		if _, err := manager.Action(ctx, session.ID, recorded.Expectation, recorded.Action); err != nil {
			_ = manager.Shutdown(context.Background())
			return ReplayOutcome{}, fmt.Errorf("replay step %d: %w", recorded.Number, err)
		}
		if progress != nil {
			progress(index+1, len(baseline.Steps))
		}
	}
	active, _ := manager.Active()
	final := &active.Initial
	if len(active.Steps) > 0 {
		final = active.Steps[len(active.Steps)-1].After
	}
	criteria := EvaluateCriteria(scenario.SuccessCriteria, final, active.Steps)
	goalAchieved := len(criteria) > 0
	for _, criterion := range criteria {
		goalAchieved = goalAchieved && criterion.Achieved
	}
	finished, err := manager.Finish(ctx, session.ID)
	if err != nil {
		return ReplayOutcome{}, err
	}
	report := BuildReport(finished, "Replay of "+baseline.ID, goalAchieved)
	report.ReplayOfReportID = baseline.ID
	paths, err := store.Save(report)
	if err != nil {
		return ReplayOutcome{}, err
	}
	current, err := store.Load(report.ID)
	if err != nil {
		return ReplayOutcome{}, err
	}
	return ReplayOutcome{Baseline: baseline, Current: current, Criteria: CompareReplayCriteria(baseline.Criteria, current.Criteria), Paths: paths}, nil
}

// CompareReplayCriteria matches the replayed criteria against the baseline by
// criterion ID, in baseline order.
func CompareReplayCriteria(baseline, current []CriterionResult) []CriterionComparison {
	currentByID := make(map[string]CriterionResult, len(current))
	for _, criterion := range current {
		currentByID[criterion.CriterionID] = criterion
	}
	result := make([]CriterionComparison, 0, len(baseline))
	for _, criterion := range baseline {
		actual := currentByID[criterion.CriterionID]
		result = append(result, CriterionComparison{
			CriterionID: criterion.CriterionID, BaselineAchieved: criterion.Achieved, CurrentAchieved: actual.Achieved,
			BaselineActual: criterion.Actual, CurrentActual: actual.Actual, Same: criterion.Achieved == actual.Achieved,
		})
	}
	return result
}
