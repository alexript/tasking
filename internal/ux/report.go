package ux

import (
	"fmt"
	"strings"
	"unicode"
)

func ReportIDForSession(sessionID string) string {
	return "RPT-" + strings.TrimPrefix(sessionID, "UXS-")
}

// BuildReport assembles the finished research report from a session: the
// pinned definitions, evidence, criteria evaluation over the final snapshot
// and step snapshots, rule engine findings, and goal_achieved derived from the
// evaluated criteria so interactive finish and replay agree.
func BuildReport(session Session, summary string) Report {
	report := Report{
		ID: ReportIDForSession(session.ID), ReportVersion: CurrentReportVersion,
		PersonaID: session.PersonaID, ScenarioID: session.Scenario.ID, ScenarioVersion: session.Scenario.Version,
		FixtureVersion: session.Scenario.Fixture.Version, RulesVersion: CurrentRulesVersion, Locale: session.Locale,
		StartedAt: session.StartedAt, FinishedAt: session.FinishedAt, Summary: summary,
		EndReason: session.EndReason, InitialSnapshot: &session.Initial,
		FinalSnapshot: session.Final, Steps: session.Steps, Findings: append([]Finding{}, session.Findings...),
		Events: []ServiceEvent{},
	}
	report.Evidence = reportEvidence(report)
	report.Criteria = EvaluateCriteria(session.Scenario.SuccessCriteria, session.Final, session.Steps)
	report.GoalAchieved = CriteriaGoalAchieved(report.Criteria)
	report.Findings = append(report.Findings, NewRuleEngine().Evaluate(report)...)
	return report
}

// CriteriaGoalAchieved reports whether a non-empty criteria set is fully achieved.
func CriteriaGoalAchieved(criteria []CriterionResult) bool {
	if len(criteria) == 0 {
		return false
	}
	for _, criterion := range criteria {
		if !criterion.Achieved {
			return false
		}
	}
	return true
}

func reportEvidence(report Report) []Evidence {
	evidence := []Evidence{{ID: "screen-initial", Kind: "snapshot"}, {ID: "action-log", Kind: "steps"}}
	if report.FinalSnapshot != nil {
		evidence = append(evidence, Evidence{ID: "screen-final", Kind: "snapshot"})
	}
	for _, step := range report.Steps {
		evidence = append(evidence,
			Evidence{ID: fmt.Sprintf("screen-step-%06d-before", step.Number), Kind: "snapshot", StepNumber: step.Number},
			Evidence{ID: fmt.Sprintf("screen-step-%06d-after", step.Number), Kind: "snapshot", StepNumber: step.Number},
		)
	}
	return evidence
}

// CompactText removes tview style tags and all whitespace so criterion matching
// is insensitive to inline styling, layout and wrapping.
func CompactText(text string) string {
	text = stripStyleTags(text)
	return strings.Map(func(char rune) rune {
		if unicode.IsSpace(char) {
			return -1
		}
		return char
	}, text)
}

func stripStyleTags(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	for len(text) > 0 {
		start := strings.IndexByte(text, '[')
		if start < 0 {
			out.WriteString(text)
			break
		}
		out.WriteString(text[:start])
		text = text[start:]
		end := strings.IndexByte(text, ']')
		if end < 0 {
			out.WriteString(text)
			break
		}
		body := text[1:end]
		if strings.ContainsRune(body, '[') || !isStyleTagBody(body) {
			out.WriteByte('[')
			text = text[1:]
			continue
		}
		text = text[end+1:]
	}
	return out.String()
}

func isStyleTagBody(body string) bool {
	if strings.ContainsAny(body, " \t\n\r") {
		return false
	}
	return body == "-" || strings.Contains(body, ":") || strings.HasPrefix(body, "#")
}

// EvaluateCriterionAt reports whether the criterion holds at the snapshot and
// the actual observed value.
// EvaluateCriterionAt reports whether the criterion holds at the snapshot and
// the actual observed value. Every expectation the criterion declares must
// hold; EvaluateCriteria applies the same check to the final snapshot and,
// for unmet criteria, to every transient step snapshot.
func EvaluateCriterionAt(criterion SuccessCriteria, snapshot UXSnapshot) (bool, string) {
	actual := snapshot.Page
	if criterion.ControlID != "" {
		control, found := controlAt(snapshot, criterion.ControlID)
		if !found {
			return false, ""
		}
		actual = control.Value
		if actual == "" {
			actual = control.Label
		}
		if !control.Visible {
			return false, actual
		}
		if criterion.Expected != "" && !containsCompact(actual, criterion.Expected) {
			// Container controls such as trees keep only the selection in
			// Value; match their rendered content before failing.
			if control.Text == "" || !containsCompact(control.Text, criterion.Expected) {
				return false, actual
			}
			actual = control.Text
		}
	} else if criterion.Expected != "" && !containsCompact(snapshot.Text, criterion.Expected) {
		return false, actual
	}
	if criterion.Page != "" && snapshot.Page != criterion.Page {
		return false, actual
	}
	if criterion.Focus != "" && snapshot.FocusControlID != criterion.Focus {
		return false, actual
	}
	if criterion.Cursor != nil && snapshot.Cursor.Visible != *criterion.Cursor {
		return false, actual
	}
	if criterion.StateDirty != nil && snapshot.State.Dirty != *criterion.StateDirty {
		return false, actual
	}
	if criterion.StateBusy != nil && snapshot.State.Busy != *criterion.StateBusy {
		return false, actual
	}
	if criterion.StateSelected != "" && snapshot.State.SelectedEntityID != criterion.StateSelected {
		return false, actual
	}
	if criterion.StateMinEntities > 0 && snapshot.State.EntityCount < criterion.StateMinEntities {
		return false, actual
	}
	if criterion.StatusLevel != "" && snapshot.Status.Level != criterion.StatusLevel {
		return false, actual
	}
	if criterion.StatusText != "" && !containsCompact(snapshot.Status.Text, criterion.StatusText) {
		return false, actual
	}
	return true, actual
}

func controlAt(snapshot UXSnapshot, id string) (ControlSnapshot, bool) {
	for _, control := range snapshot.Controls {
		if control.ControlID == id {
			return control, true
		}
	}
	return ControlSnapshot{}, false
}

// containsCompact reports whether the compacted expected text occurs in the
// compacted observed text, so matching stays insensitive to layout wrapping.
func containsCompact(observed, expected string) bool {
	return strings.Contains(CompactText(observed), CompactText(expected))
}

// EvaluateCriteria evaluates the criteria against the final snapshot and, for
// unmet criteria, against every step snapshot.
func EvaluateCriteria(criteria []SuccessCriteria, final *UXSnapshot, steps []Step) []CriterionResult {
	results := make([]CriterionResult, 0, len(criteria))
	for _, criterion := range criteria {
		result := CriterionResult{CriterionID: criterion.ID}
		if final != nil {
			result.Achieved, result.Actual = EvaluateCriterionAt(criterion, *final)
			result.EvidenceIDs = []string{"screen-final"}
		}
		if !result.Achieved {
			for _, step := range steps {
				for _, item := range []struct {
					snapshot *UXSnapshot
					suffix   string
				}{{step.Before, "before"}, {step.After, "after"}} {
					if item.snapshot == nil {
						continue
					}
					achieved, actual := EvaluateCriterionAt(criterion, *item.snapshot)
					if achieved {
						result.Achieved = true
						result.Actual = actual
						result.EvidenceIDs = []string{fmt.Sprintf("screen-step-%06d-%s", step.Number, item.suffix)}
						break
					}
				}
				if result.Achieved {
					break
				}
			}
		}
		results = append(results, result)
	}
	return results
}
