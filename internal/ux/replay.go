package ux

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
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
			// Baseline JSON embeds a slim action log without before snapshots.
			// When the full source run is still in the local store, replay from
			// it so click/tree rebinding and recorded size stay available.
			sourceID := baseline.ID
			if doc, loadErr := NewBaselineStore(projectRoot).Load(reportID); loadErr == nil && doc.SourceReportID != "" {
				sourceID = doc.SourceReportID
			}
			if full, fullErr := store.Load(sourceID); fullErr == nil &&
				full.ScenarioID == baseline.ScenarioID &&
				full.ScenarioVersion == baseline.ScenarioVersion &&
				full.FixtureVersion == baseline.FixtureVersion &&
				full.RulesVersion == baseline.RulesVersion &&
				len(full.Steps) == len(baseline.Steps) &&
				full.ValidateForReplay() == nil {
				baseline = full
			}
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
	if action.Click == nil {
		return action
	}
	click := *action.Click
	var previous, target ControlSnapshot
	if click.ControlID != "" {
		if recorded.Before == nil {
			return action
		}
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
		mapped := false
		if recorded.Before != nil {
			if found, ok := ControlAtPoint(*recorded.Before, click.X, click.Y); ok {
				previous = found
				for _, control := range current.Controls {
					if control.ControlID == previous.ControlID {
						target = control
						break
					}
				}
			}
			// Old baselines could mark occluded main panels visible on form
			// pages; never map a click through a target hidden in current.
			if previous.ControlID != "" && target.Visible {
				mapped = true
			}
		}
		if mapped {
			mappedClick := mapOffsetClick(click, previous, target)
			action.Click = &mappedClick
			return action
		}
		// Legacy coordinate clicks from baselines without Before snapshots
		// (or whose hit resolved to an occluded main panel) can land outside
		// the shifted control bounds. Anchor to the visible control named on
		// the recorded screen line when such a label token matches.
		if labelTarget, ok := labelTargetOnRecordedRow(recorded, click.X, click.Y, current); ok {
			click.X = clampCoordinate(click.X, labelTarget.Bounds.X, labelTarget.Bounds.X+labelTarget.Bounds.Width-1)
			click.Y = labelTarget.Bounds.Y
			if labelTarget.Bounds.Height > 2 {
				click.Y++
			}
			click.ControlID = ""
			action.Click = &click
		}
		return action
	}
	mappedClick := mapOffsetClick(click, previous, target)
	action.Click = &mappedClick
	return action
}

func mapOffsetClick(click ClickAction, previous, target ControlSnapshot) ClickAction {
	originalY := click.Y
	click.X = target.Bounds.X + click.X - previous.Bounds.X
	click.Y = target.Bounds.Y + click.Y - previous.Bounds.Y
	if previous.Role == "tree" {
		row := originalY - previous.Bounds.Y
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
	return click
}

func labelTargetOnRecordedRow(recorded Step, clickX, clickY int, current UXSnapshot) (ControlSnapshot, bool) {
	anchor := recorded.Before
	if anchor == nil {
		anchor = recorded.After
	}
	if anchor == nil {
		return ControlSnapshot{}, false
	}
	lines := strings.Split(anchor.Text, "\n")
	if clickY < 0 || clickY >= len(lines) {
		return ControlSnapshot{}, false
	}
	tokens := map[string]bool{}
	for _, token := range strings.FieldsFunc(comparableControlText(lines[clickY]), func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("─│┌┐└┘╭╮╰╯═║╔╗╚╝", r)
	}) {
		tokens[token] = true
	}
	if len(tokens) == 0 {
		return ControlSnapshot{}, false
	}

	best := ControlSnapshot{}
	bestFound := false
	bestHDist, bestVDist := 0, 0
	for _, control := range current.Controls {
		if !control.Visible || !control.Enabled || control.Bounds.Width <= 0 || control.Bounds.Height <= 0 {
			continue
		}
		label := strings.TrimSpace(control.Label)
		words := strings.Fields(label)
		if len(words) == 0 {
			continue
		}
		// A nerd-font icon prefix or a trailing colon must not break token match.
		matchLabel := label
		if _, ok := tokens[matchLabel]; !ok {
			matchLabel = strings.TrimSuffix(words[len(words)-1], ":")
		}
		if utf8.RuneCountInString(matchLabel) < 3 || !tokens[matchLabel] {
			continue
		}
		bounds := control.Bounds
		hDist := 0
		switch {
		case clickX < bounds.X:
			hDist = bounds.X - clickX
		case clickX >= bounds.X+bounds.Width:
			hDist = clickX - (bounds.X + bounds.Width - 1)
		}
		vDist := 0
		switch {
		case clickY < bounds.Y:
			vDist = bounds.Y - clickY
		case clickY >= bounds.Y+bounds.Height:
			vDist = clickY - (bounds.Y + bounds.Height - 1)
		}
		if !bestFound || hDist < bestHDist ||
			(hDist == bestHDist && vDist < bestVDist) ||
			(hDist == bestHDist && vDist == bestVDist && (control.ControlID < best.ControlID)) {
			best, bestFound, bestHDist, bestVDist = control, true, hDist, vDist
		}
	}
	return best, bestFound
}

func clampCoordinate(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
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
