package ux

import (
	"sort"
)

// ReferenceSource tells whether a reference to a persona or scenario resource
// comes from a stored baseline or from the report history.
type ReferenceSource string

const (
	ReferenceBaseline ReferenceSource = "baseline"
	ReferenceReport   ReferenceSource = "report"
)

// ReferenceUsage is one inbound reference to a persona or scenario resource:
// a baseline pinning the resource versions, or a report run recorded against
// it. Version fields describe the report context, so persona references also
// carry the scenario version the run was recorded against.
type ReferenceUsage struct {
	Source          ReferenceSource
	Name            string
	Path            string
	ID              string
	Version         int
	ScenarioID      string
	ScenarioVersion int
	FixtureVersion  int
	RulesVersion    int
	ReportID        string
	ReplayOf        string
}

// BaselineInfo is the outbound reference view of a stored baseline: the
// resources it pins and the report it was built from.
type BaselineInfo struct {
	Name            string
	Path            string
	PersonaID       string
	ScenarioID      string
	ScenarioVersion int
	FixtureVersion  int
	RulesVersion    int
	ReportID        string
}

// ReportInfo is the outbound reference view of a report in the history: the
// resources it ran against and the report it replays.
type ReportInfo struct {
	ID              string
	PersonaID       string
	ScenarioID      string
	ScenarioVersion int
	FixtureVersion  int
	RulesVersion    int
	ReplayOf        string
}

// BaselineSource is one loaded baseline with its stable name and managed
// project-relative path, as listed by the service.
type BaselineSource struct {
	Name     string
	Path     string
	Baseline Baseline
}

// References indexes the references between UX resources: which baselines and
// report runs use a persona or scenario and with which versions, and which
// resources a baseline or report points at. All lookups return their results
// in deterministic order, independent of map iteration.
type References struct {
	usages     map[string][]ReferenceUsage
	baselines  map[string]BaselineInfo
	reports    map[string]ReportInfo
	baselineID []string
	reportID   []string
}

func referencesKey(kind ResourceKind, id string) string {
	return string(kind) + "\x00" + id
}

// BuildReferences builds the reference index from the loaded baselines and the
// listed report history. Unreadable listed reports are skipped, duplicate
// baseline names keep their first entry, and baseline references with a blank
// persona or scenario ID are ignored.
func BuildReferences(baselines []BaselineSource, reports []ListedReport) *References {
	builder := newReferenceIndexBuilder()
	builder.addBaselines(baselines)
	builder.addReports(reports)
	builder.finalize()
	return builder.index
}

// referenceIndexBuilder accumulates baselines, reports, and inbound usages
// into a References index.
type referenceIndexBuilder struct {
	index *References
}

func newReferenceIndexBuilder() *referenceIndexBuilder {
	return &referenceIndexBuilder{index: &References{
		usages:    map[string][]ReferenceUsage{},
		baselines: map[string]BaselineInfo{},
		reports:   map[string]ReportInfo{},
	}}
}

// addBaselines indexes each baseline by stable name, keeping the first entry
// for duplicate names, and records inbound usages for its persona and
// scenario.
func (b *referenceIndexBuilder) addBaselines(sources []BaselineSource) {
	for _, source := range sources {
		if source.Name == "" {
			continue
		}
		if _, ok := b.index.baselines[source.Name]; ok {
			continue
		}
		report := source.Baseline.Report
		b.index.baselines[source.Name] = BaselineInfo{
			Name:            source.Name,
			Path:            source.Path,
			PersonaID:       report.PersonaID,
			ScenarioID:      report.ScenarioID,
			ScenarioVersion: report.ScenarioVersion,
			FixtureVersion:  report.FixtureVersion,
			RulesVersion:    report.RulesVersion,
			ReportID:        source.Baseline.SourceReportID,
		}
		b.index.baselineID = append(b.index.baselineID, source.Name)
		if report.PersonaID != "" {
			b.addUsage(ResourcePersona, report.PersonaID, ReferenceUsage{
				Source: ReferenceBaseline, Name: source.Name, Path: source.Path,
				ID: report.PersonaID, Version: report.ScenarioVersion,
				ScenarioID: report.ScenarioID, ScenarioVersion: report.ScenarioVersion,
				FixtureVersion: report.FixtureVersion, RulesVersion: report.RulesVersion,
				ReportID: source.Baseline.SourceReportID,
			})
		}
		if report.ScenarioID != "" {
			b.addUsage(ResourceScenario, report.ScenarioID, ReferenceUsage{
				Source: ReferenceBaseline, Name: source.Name, Path: source.Path,
				ID: report.ScenarioID, Version: report.ScenarioVersion,
				ScenarioID: report.ScenarioID, ScenarioVersion: report.ScenarioVersion,
				FixtureVersion: report.FixtureVersion, RulesVersion: report.RulesVersion,
				ReportID: source.Baseline.SourceReportID,
			})
		}
	}
}

// addReports indexes each readable report by ID, keeping the first entry for
// duplicate IDs, and records inbound usages for its persona and scenario.
func (b *referenceIndexBuilder) addReports(reports []ListedReport) {
	for _, listed := range reports {
		if listed.Error != nil || listed.ID == "" {
			continue
		}
		if _, ok := b.index.reports[listed.ID]; ok {
			continue
		}
		report := listed.Report
		b.index.reports[listed.ID] = ReportInfo{
			ID:              listed.ID,
			PersonaID:       report.PersonaID,
			ScenarioID:      report.ScenarioID,
			ScenarioVersion: report.ScenarioVersion,
			FixtureVersion:  report.FixtureVersion,
			RulesVersion:    report.RulesVersion,
			ReplayOf:        report.ReplayOfReportID,
		}
		b.index.reportID = append(b.index.reportID, listed.ID)
		if report.PersonaID != "" {
			b.addUsage(ResourcePersona, report.PersonaID, ReferenceUsage{
				Source: ReferenceReport, Name: listed.ID,
				ID: report.PersonaID, Version: report.ScenarioVersion,
				ScenarioID: report.ScenarioID, ScenarioVersion: report.ScenarioVersion,
				FixtureVersion: report.FixtureVersion, RulesVersion: report.RulesVersion,
				ReportID: listed.ID, ReplayOf: report.ReplayOfReportID,
			})
		}
		if report.ScenarioID != "" {
			b.addUsage(ResourceScenario, report.ScenarioID, ReferenceUsage{
				Source: ReferenceReport, Name: listed.ID,
				ID: report.ScenarioID, Version: report.ScenarioVersion,
				ScenarioID: report.ScenarioID, ScenarioVersion: report.ScenarioVersion,
				FixtureVersion: report.FixtureVersion, RulesVersion: report.RulesVersion,
				ReportID: listed.ID, ReplayOf: report.ReplayOfReportID,
			})
		}
	}
}

func (b *referenceIndexBuilder) addUsage(kind ResourceKind, id string, usage ReferenceUsage) {
	key := referencesKey(kind, id)
	b.index.usages[key] = append(b.index.usages[key], usage)
}

// finalize sorts the indexed IDs and usages into the deterministic order
// exposed by the References lookups: baselines before reports, then by name.
func (b *referenceIndexBuilder) finalize() {
	sort.Strings(b.index.baselineID)
	sort.Strings(b.index.reportID)
	for key := range b.index.usages {
		usages := b.index.usages[key]
		sort.Slice(usages, func(i, j int) bool {
			left, right := usages[i], usages[j]
			if left.Source != right.Source {
				return left.Source == ReferenceBaseline
			}
			return left.Name < right.Name
		})
	}
}

// Usages returns the inbound references of the persona or scenario resource
// with the given ID: baselines first in ascending name order, then reports in
// ascending ID order. Unknown resources return an empty result.
func (refs *References) Usages(kind ResourceKind, id string) []ReferenceUsage {
	if refs == nil {
		return []ReferenceUsage{}
	}
	usages, ok := refs.usages[referencesKey(kind, id)]
	if !ok {
		return []ReferenceUsage{}
	}
	return append([]ReferenceUsage(nil), usages...)
}

// Baseline returns the outbound view of the baseline with the given stable
// name.
func (refs *References) Baseline(name string) (BaselineInfo, bool) {
	if refs == nil {
		return BaselineInfo{}, false
	}
	info, ok := refs.baselines[name]
	return info, ok
}

// Report returns the outbound view of the report with the given ID.
func (refs *References) Report(id string) (ReportInfo, bool) {
	if refs == nil {
		return ReportInfo{}, false
	}
	info, ok := refs.reports[id]
	return info, ok
}

// BaselineNames returns the stable names of all indexed baselines in ascending
// order.
func (refs *References) BaselineNames() []string {
	if refs == nil {
		return []string{}
	}
	return append([]string(nil), refs.baselineID...)
}

// ReportIDs returns the IDs of all indexed readable reports in ascending
// order.
func (refs *References) ReportIDs() []string {
	if refs == nil {
		return []string{}
	}
	return append([]string(nil), refs.reportID...)
}

// BaselinesUsingReport returns the stable names of the baselines whose source
// report is the given report ID, in ascending order.
func (refs *References) BaselinesUsingReport(reportID string) []string {
	if refs == nil {
		return []string{}
	}
	var names []string
	for _, id := range refs.baselineID {
		if refs.baselines[id].ReportID == reportID {
			names = append(names, id)
		}
	}
	return names
}

// ReplaysOfReport returns the IDs of the reports that replay the given report,
// in ascending order.
func (refs *References) ReplaysOfReport(reportID string) []string {
	if refs == nil {
		return []string{}
	}
	var ids []string
	for _, id := range refs.reportID {
		if refs.reports[id].ReplayOf == reportID {
			ids = append(ids, id)
		}
	}
	return ids
}
