package ux

import (
	"fmt"
	"strings"
	"unicode"
)

// BuildReport assembles the finished research report from a session: the
// pinned definitions, evidence, criteria evaluation over the final snapshot
// and step snapshots, and the rule engine findings.
func BuildReport(session Session, summary string, goalAchieved bool) Report {
	report := Report{
		ID: "RPT-" + strings.TrimPrefix(session.ID, "UXS-"), ReportVersion: CurrentReportVersion,
		PersonaID: session.PersonaID, ScenarioID: session.Scenario.ID, ScenarioVersion: session.Scenario.Version,
		FixtureVersion: session.Scenario.Fixture.Version, RulesVersion: CurrentRulesVersion,
		StartedAt: session.StartedAt, FinishedAt: session.FinishedAt, Summary: summary,
		GoalAchieved: goalAchieved, EndReason: session.EndReason, InitialSnapshot: &session.Initial,
		FinalSnapshot: session.Final, Steps: session.Steps, Findings: append([]Finding{}, session.Findings...),
		Events: []ServiceEvent{},
	}
	report.Evidence = reportEvidence(report)
	report.Criteria = EvaluateCriteria(session.Scenario.SuccessCriteria, session.Final, session.Steps)
	report.Findings = append(report.Findings, NewRuleEngine().Evaluate(report)...)
	return report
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

// CompactText removes all whitespace so criterion matching is insensitive to
// layout and wrapping.
func CompactText(text string) string {
	return strings.Map(func(char rune) rune {
		if unicode.IsSpace(char) {
			return -1
		}
		return char
	}, text)
}

// EvaluateCriterionAt reports whether the criterion holds at the snapshot and
// the actual observed value.
func EvaluateCriterionAt(criterion SuccessCriteria, snapshot UXSnapshot) (bool, string) {
	if criterion.ControlID == "" {
		actual := snapshot.Page
		achieved := criterion.Expected != "" && strings.Contains(CompactText(snapshot.Text), CompactText(criterion.Expected))
		return achieved, actual
	}
	for _, control := range snapshot.Controls {
		if control.ControlID != criterion.ControlID {
			continue
		}
		actual := control.Value
		if actual == "" {
			actual = control.Label
		}
		return control.Visible && (criterion.Expected == "" || strings.Contains(CompactText(actual), CompactText(criterion.Expected))), actual
	}
	return false, ""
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
