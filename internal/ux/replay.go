package ux

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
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

// ReplayReport loads a stored report or versioned baseline, verifies the
// scenario, fixture, and rules versions against the current project definitions, and repeats the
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
	if err != nil && (errors.Is(err, ErrReportNotFound) || errors.Is(err, os.ErrNotExist)) {
		report, found, baselineErr := NewBaselineStore(projectRoot).LoadReport(reportID)
		if baselineErr != nil {
			return ReplayOutcome{}, baselineErr
		}
		if found {
			baseline = report
			err = nil
		}
	}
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
	} else {
		// Baselines saved before the initial snapshot was retained carry no
		// recorded size; replay them at the canonical recording size.
		options.Width = 120
		options.Height = 40
	}
	if len(baseline.Steps) > scenario.MaxSteps {
		options.MaxSteps = len(baseline.Steps)
	}
	session, err := manager.Start(ctx, scenario, persona, options)
	if err != nil {
		return ReplayOutcome{}, err
	}
	for index, recorded := range baseline.Steps {
		active, _ := manager.Active()
		current := active.Initial
		if len(active.Steps) > 0 {
			current = *active.Steps[len(active.Steps)-1].After
		}
		action := rebindRecordedAction(recorded, current)
		if _, err := manager.Action(ctx, session.ID, recorded.Expectation, action); err != nil {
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

// rebindRecordedAction maps a recorded click onto the current bounds of its
// control and returns coordinate-only click coordinates for execution so the
// driver does not collapse list/tree clicks to the control center. Clicks that
// carry a control_id without a point inside the recorded bounds keep their
// control_id so execution resolves the control's current position directly.
// The session manager re-attaches control_id to the saved step from the
// executed position.
func rebindRecordedAction(recorded Step, current UXSnapshot) Action {
	action := recorded.Action.Canonical()
	if action.Click == nil || recorded.Before == nil {
		return action
	}
	click := *action.Click
	var previous, target ControlSnapshot
	if click.ControlID != "" {
		for _, control := range recorded.Before.Controls {
			if control.ControlID == click.ControlID {
				previous = control
				break
			}
		}
		for _, control := range current.Controls {
			if control.ControlID == click.ControlID {
				target = control
				break
			}
		}
		if previous.ControlID == "" || target.ControlID == "" {
			return action
		}
		// Relative offset mapping only applies to a recorded point inside the
		// control's previous bounds. Clicks recorded by control_id alone carry
		// X=0, Y=0 (omitted in JSON); shifting from that origin would aim at a
		// bogus point near (0,0). Keep their control_id for center resolution.
		pointInside := (click.X != 0 || click.Y != 0) &&
			click.X >= previous.Bounds.X && click.X < previous.Bounds.X+previous.Bounds.Width &&
			click.Y >= previous.Bounds.Y && click.Y < previous.Bounds.Y+previous.Bounds.Height
		if !pointInside {
			return action
		}
	} else {
		found, ok := ControlAtPoint(*recorded.Before, click.X, click.Y)
		if !ok {
			return action
		}
		previous = found
		for _, control := range current.Controls {
			if control.ControlID == previous.ControlID {
				target = control
				break
			}
		}
		if target.ControlID == "" {
			return action
		}
	}
	click.X = target.Bounds.X + click.X - previous.Bounds.X
	click.Y = target.Bounds.Y + click.Y - previous.Bounds.Y
	if previous.Role == "tree" {
		row := action.Click.Y - previous.Bounds.Y
		rows := strings.Split(previous.Text, "\n")
		if row >= 0 && row < len(rows) {
			targetRow := comparableControlText(rows[row])
			for index, text := range strings.Split(target.Text, "\n") {
				if targetRow != "" && comparableControlText(text) == targetRow {
					click.Y = target.Bounds.Y + index
					break
				}
			}
		}
	}
	click.ControlID = ""
	action.Click = &click
	return action
}

func comparableControlText(text string) string {
	var result strings.Builder
	for {
		start := strings.IndexByte(text, '[')
		if start < 0 {
			result.WriteString(text)
			return strings.TrimSpace(result.String())
		}
		result.WriteString(text[:start])
		end := strings.IndexByte(text[start+1:], ']')
		if end < 0 {
			result.WriteString(text[start:])
			return strings.TrimSpace(result.String())
		}
		text = text[start+end+2:]
	}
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
