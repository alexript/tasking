package ux

import (
	"sort"
	"strconv"
)

// BaselineDiff describes what changes when a baseline is rebuilt from another
// report; the update flow shows it before the write is confirmed.
type BaselineDiff struct {
	Source            FieldDiff
	Scenario          FieldDiff
	Fixture           FieldDiff
	Rules             FieldDiff
	Goal              FieldDiff
	Snapshots         FieldDiff
	Criteria          []CriterionChange
	FindingsFixed     []FindingDelta
	FindingsNew       []FindingDelta
	FindingsUnchanged []FindingDelta
}

// Empty reports whether nothing would change in the baseline.
func (d BaselineDiff) Empty() bool {
	fields := []FieldDiff{d.Source, d.Scenario, d.Fixture, d.Rules, d.Goal, d.Snapshots}
	for _, field := range fields {
		if field.Changed {
			return false
		}
	}
	return len(d.Criteria) == 0 && len(d.FindingsFixed) == 0 && len(d.FindingsNew) == 0
}

// FieldDiff carries the previous and the next value of one baseline property.
type FieldDiff struct {
	Changed bool
	Old     string
	New     string
}

// CriterionChange marks a criterion whose achieved status differs between the
// stored baseline and the new report, including criteria that appear in or
// disappear from the scenario.
type CriterionChange struct {
	CriterionID string
	Old         string
	New         string
}

// FindingDelta identifies a finding by fingerprint with stable identifiers
// only, never absolute paths.
type FindingDelta struct {
	Fingerprint string
	FindingID   string
	ScenarioID  string
}

// CompareBaselines diffs a stored baseline against the baseline a report
// would produce, field by field and by stable fingerprints.
func CompareBaselines(previous, current Baseline) BaselineDiff {
	previousReport, currentReport := previous.Report, current.Report
	diff := BaselineDiff{
		Source:    fieldDiff(previous.SourceReportID, current.SourceReportID),
		Scenario:  fieldDiff(scenarioRef(previousReport), scenarioRef(currentReport)),
		Fixture:   fieldDiff(strconv.Itoa(previousReport.FixtureVersion), strconv.Itoa(currentReport.FixtureVersion)),
		Rules:     fieldDiff(strconv.Itoa(previousReport.RulesVersion), strconv.Itoa(currentReport.RulesVersion)),
		Goal:      fieldDiff(strconv.FormatBool(previousReport.GoalAchieved), strconv.FormatBool(currentReport.GoalAchieved)),
		Snapshots: fieldDiff(strconv.FormatBool(ReportHasSnapshots(previousReport)), strconv.FormatBool(ReportHasSnapshots(currentReport))),
	}
	diff.Criteria = criterionChanges(previousReport.Criteria, currentReport.Criteria)
	diff.FindingsFixed, diff.FindingsNew, diff.FindingsUnchanged = findingDeltas(previousReport.Findings, currentReport.Findings)
	return diff
}

func scenarioRef(report Report) string {
	return report.ScenarioID + "@" + strconv.Itoa(report.ScenarioVersion)
}

func fieldDiff(oldValue, newValue string) FieldDiff {
	return FieldDiff{Changed: oldValue != newValue, Old: oldValue, New: newValue}
}

// CriterionAchieved, CriterionFailed, and CriterionAbsent name the states a
// criterion can have in a baseline diff.
const (
	CriterionAchieved = "achieved"
	CriterionFailed   = "failed"
	CriterionAbsent   = "absent"
)

// ReportHasSnapshots reports whether a report still carries snapshot data,
// either the initial or final snapshot or any step snapshot.
func ReportHasSnapshots(report Report) bool {
	if report.InitialSnapshot != nil || report.FinalSnapshot != nil {
		return true
	}
	for _, step := range report.Steps {
		if step.Before != nil || step.After != nil {
			return true
		}
	}
	return false
}

func criterionState(criterion CriterionResult, present bool) string {
	if !present {
		return CriterionAbsent
	}
	if criterion.Achieved {
		return CriterionAchieved
	}
	return CriterionFailed
}

func criterionChanges(previous, current []CriterionResult) []CriterionChange {
	previousByID := make(map[string]CriterionResult, len(previous))
	for _, criterion := range previous {
		previousByID[criterion.CriterionID] = criterion
	}
	currentByID := make(map[string]CriterionResult, len(current))
	for _, criterion := range current {
		currentByID[criterion.CriterionID] = criterion
	}
	ids := make([]string, 0, len(currentByID))
	for id := range currentByID {
		ids = append(ids, id)
	}
	for id := range previousByID {
		if _, ok := currentByID[id]; !ok {
			ids = append(ids, id)
		}
	}
	sortStrings(ids)
	changes := []CriterionChange{}
	for _, id := range ids {
		oldState := criterionState(previousByID[id], present(previousByID, id))
		newState := criterionState(currentByID[id], present(currentByID, id))
		if oldState != newState {
			changes = append(changes, CriterionChange{CriterionID: id, Old: oldState, New: newState})
		}
	}
	return changes
}

func present(byID map[string]CriterionResult, id string) bool {
	_, ok := byID[id]
	return ok
}

func findingDeltas(previous, current []Finding) (fixed, added, unchanged []FindingDelta) {
	previousByFingerprint := findingIndex(previous)
	currentByFingerprint := findingIndex(current)
	for fingerprint, finding := range previousByFingerprint {
		if _, ok := currentByFingerprint[fingerprint]; !ok {
			fixed = append(fixed, findingDelta(fingerprint, finding))
		}
	}
	for fingerprint, finding := range currentByFingerprint {
		delta := findingDelta(fingerprint, finding)
		if _, ok := previousByFingerprint[fingerprint]; ok {
			unchanged = append(unchanged, delta)
			continue
		}
		added = append(added, delta)
	}
	sortFindingDeltas(fixed)
	sortFindingDeltas(added)
	sortFindingDeltas(unchanged)
	return fixed, added, unchanged
}

func findingDelta(fingerprint string, finding Finding) FindingDelta {
	return FindingDelta{Fingerprint: fingerprint, FindingID: finding.ID, ScenarioID: finding.ScenarioID}
}

func findingIndex(findings []Finding) map[string]Finding {
	index := make(map[string]Finding, len(findings))
	for _, finding := range findings {
		fingerprint := finding.Fingerprint
		if fingerprint == "" {
			fingerprint = FingerprintFinding(finding)
		}
		index[fingerprint] = finding
	}
	return index
}

func sortFindingDeltas(deltas []FindingDelta) {
	sort.Slice(deltas, func(i, j int) bool { return deltas[i].Fingerprint < deltas[j].Fingerprint })
}

func sortStrings(values []string) {
	sort.Strings(values)
}
