package service

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/ux"
)

// UXReferenceIssues returns the reference-integrity warnings of saving the
// persona or scenario at name with content, before anything is written. A
// rename leaves the inbound baselines and reports pointing at the old id, and
// a saved scenario version or fixture version that no longer matches the
// pinned versions makes replay and baseline comparisons incompatible.
func (s *Service) UXReferenceIssues(name string, content []byte) []ux.ResourceIssue {
	kind, ok := ux.ResourceKindForPath(name)
	if !ok || (kind != ux.ResourcePersona && kind != ux.ResourceScenario) {
		return nil
	}
	newID, newVersion, newFixture := uxResourceIdentity(name, kind, content)
	if newID == "" {
		return nil
	}
	oldID := ""
	if snapshot, err := s.ReadUXResource(name); err == nil {
		oldID, _, _ = uxResourceIdentity(name, kind, snapshot.Content)
	}
	refs, err := s.UXReferences()
	if err != nil {
		return nil
	}
	var issues []ux.ResourceIssue
	if oldID != "" && oldID != newID {
		if usages := refs.Usages(kind, oldID); len(usages) > 0 {
			issues = append(issues, ux.ResourceIssue{
				Path: name, Field: "id", Severity: ux.SeverityWarning,
				Message: fmt.Sprintf("renaming %s %q to %q leaves %s pointing at %q",
					kind, oldID, newID, uxReferenceSummary(usages), oldID),
			})
		}
	}
	if kind == ux.ResourceScenario {
		pinnedScenario, pinnedFixture := uxPinnedVersions(refs, newID)
		if newVersion > 0 && pinnedScenario != 0 && pinnedScenario != newVersion {
			issues = append(issues, ux.ResourceIssue{
				Path: name, Field: "version", Severity: ux.SeverityWarning,
				Message: fmt.Sprintf("saving scenario %q at version %d leaves references pinned on version %d incompatible",
					newID, newVersion, pinnedScenario),
			})
		}
		if newFixture > 0 && pinnedFixture != 0 && pinnedFixture != newFixture {
			issues = append(issues, ux.ResourceIssue{
				Path: name, Field: "fixture.version", Severity: ux.SeverityWarning,
				Message: fmt.Sprintf("saving scenario %q at fixture version %d leaves references pinned on fixture version %d incompatible",
					newID, newFixture, pinnedFixture),
			})
		}
	}
	return issues
}

// UXArchiveIssues returns the consequences of archiving the persona or
// scenario at name, before the resource is moved: the baselines and report
// runs keep referencing the archived copy, which stays readable.
func (s *Service) UXArchiveIssues(name string) []ux.ResourceIssue {
	kind, ok := ux.ResourceKindForPath(name)
	if !ok || (kind != ux.ResourcePersona && kind != ux.ResourceScenario) {
		return nil
	}
	if strings.HasPrefix(name, ux.ArchiveRoot+"/") {
		return nil
	}
	snapshot, err := s.ReadUXResource(name)
	if err != nil {
		return nil
	}
	id, _, _ := uxResourceIdentity(name, kind, snapshot.Content)
	if id == "" {
		return nil
	}
	refs, err := s.UXReferences()
	if err != nil {
		return nil
	}
	usages := refs.Usages(kind, id)
	if len(usages) == 0 {
		return nil
	}
	return []ux.ResourceIssue{{
		Path: name, Field: "archive", Severity: ux.SeverityWarning,
		Message: fmt.Sprintf("archiving %s %q leaves %s relying on the archived copy; restore it before new runs",
			kind, id, uxReferenceSummary(usages)),
	}}
}

func uxResourceIdentity(name string, kind ux.ResourceKind, content []byte) (id string, version, fixture int) {
	switch kind {
	case ux.ResourcePersona:
		persona, err := ux.ParseResource[ux.Persona](name, bytes.NewReader(content))
		if err != nil {
			return "", 0, 0
		}
		return persona.ID, persona.Version, 0
	case ux.ResourceScenario:
		scenario, err := ux.ParseResource[ux.Scenario](name, bytes.NewReader(content))
		if err != nil {
			return "", 0, 0
		}
		return scenario.ID, scenario.Version, scenario.Fixture.Version
	}
	return "", 0, 0
}

func uxPinnedVersions(refs *ux.References, scenarioID string) (scenarioVersion, fixtureVersion int) {
	for _, usage := range refs.Usages(ux.ResourceScenario, scenarioID) {
		if usage.Version > scenarioVersion {
			scenarioVersion = usage.Version
		}
		if usage.FixtureVersion > fixtureVersion {
			fixtureVersion = usage.FixtureVersion
		}
	}
	return scenarioVersion, fixtureVersion
}

// uxReferenceSummary lists the inbound references grouped by source: baselines
// first, then report runs, capped deterministically.
func uxReferenceSummary(usages []ux.ReferenceUsage) string {
	const limit = 4
	var baselines, reports []string
	for _, usage := range usages {
		if usage.Source == ux.ReferenceBaseline {
			baselines = append(baselines, usage.Name)
		} else {
			reports = append(reports, usage.Name)
		}
	}
	sort.Strings(baselines)
	sort.Strings(reports)
	var groups []string
	if len(baselines) > 0 {
		groups = append(groups, "baselines "+uxReferenceNames(baselines, limit))
	}
	if len(reports) > 0 {
		groups = append(groups, "reports "+uxReferenceNames(reports, limit))
	}
	return strings.Join(groups, " and ")
}

func uxReferenceNames(names []string, limit int) string {
	shown := names
	more := 0
	if len(shown) > limit {
		shown, more = names[:limit], len(names)-limit
	}
	summary := strings.Join(shown, ", ")
	if more > 0 {
		return fmt.Sprintf("%s and %d more", summary, more)
	}
	return summary
}
