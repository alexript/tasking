package ux

import (
	"bytes"
	"fmt"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type ScenarioImpact struct {
	Baselines []string
	Reports   []string
}

type ScenarioIncompatibleError struct {
	ScenarioID string
	Reasons    []string
	Impact     ScenarioImpact
}

func (e *ScenarioIncompatibleError) Error() string {
	var parts []string
	parts = append(parts, fmt.Sprintf("scenario %q requires a version increase for incompatible changes: %s", e.ScenarioID, strings.Join(e.Reasons, "; ")))
	if len(e.Impact.Baselines) > 0 {
		parts = append(parts, "affected baselines: "+strings.Join(e.Impact.Baselines, ", "))
	}
	if len(e.Impact.Reports) > 0 {
		parts = append(parts, "affected reports: "+strings.Join(e.Impact.Reports, ", "))
	}
	return strings.Join(parts, "; ")
}

func CompareScenarios(old, next Scenario) []string {
	var reasons []string
	if next.Version < old.Version {
		reasons = append(reasons, fmt.Sprintf("scenario version decreased from %d to %d", old.Version, next.Version))
	}
	if next.Fixture.Version < old.Fixture.Version {
		reasons = append(reasons, fmt.Sprintf("fixture version decreased from %d to %d", old.Fixture.Version, next.Fixture.Version))
	}
	reasons = append(reasons, compareFixtureEntities(old.Fixture.Entities, next.Fixture.Entities)...)
	reasons = append(reasons, compareSuccessCriteria(old.SuccessCriteria, next.SuccessCriteria)...)
	return reasons
}

func compareFixtureEntities(old, next []FixtureEntity) []string {
	oldByID := entitiesByID(old)
	nextByID := entitiesByID(next)
	var reasons []string
	for _, id := range sortedKeys(oldByID) {
		if _, exists := nextByID[id]; !exists {
			reasons = append(reasons, fmt.Sprintf("fixture entity %q was removed", id))
			continue
		}
		if !sameEntity(oldByID[id], nextByID[id]) {
			reasons = append(reasons, fmt.Sprintf("fixture entity %q was modified", id))
		}
	}
	return reasons
}

func entitiesByID(entities []FixtureEntity) map[string]FixtureEntity {
	result := make(map[string]FixtureEntity, len(entities))
	for _, entity := range entities {
		result[entity.ID] = entity
	}
	return result
}

func sameEntity(old, next FixtureEntity) bool {
	if old.Kind != next.Kind || old.Title != next.Title || old.Description != next.Description {
		return false
	}
	if old.ParentID != next.ParentID || old.Priority != next.Priority || old.State != next.State {
		return false
	}
	return sameStringSet(old.DependsOn, next.DependsOn)
}

func sameStringSet(old, next []string) bool {
	return strings.Join(sortedCopy(old), "\x00") == strings.Join(sortedCopy(next), "\x00")
}

func sortedCopy(values []string) []string {
	result := append([]string(nil), values...)
	sort.Strings(result)
	return result
}

func compareSuccessCriteria(old, next []SuccessCriteria) []string {
	oldByID := criteriaByID(old)
	nextByID := criteriaByID(next)
	var reasons []string
	for _, id := range sortedKeys(oldByID) {
		nextCriterion, exists := nextByID[id]
		if !exists {
			reasons = append(reasons, fmt.Sprintf("success criterion %q was removed", id))
			continue
		}
		if !sameCriterion(oldByID[id], nextCriterion) {
			reasons = append(reasons, fmt.Sprintf("success criterion %q was modified", id))
		}
	}
	return reasons
}

func sameCriterion(old, next SuccessCriteria) bool {
	if old.Description != next.Description || old.ControlID != next.ControlID || old.Expected != next.Expected {
		return false
	}
	if old.Page != next.Page || old.Focus != next.Focus || old.StateSelected != next.StateSelected {
		return false
	}
	if old.StateMinEntities != next.StateMinEntities || old.StatusLevel != next.StatusLevel || old.StatusText != next.StatusText {
		return false
	}
	return sameOptionalBool(old.Cursor, next.Cursor) && sameOptionalBool(old.StateDirty, next.StateDirty) &&
		sameOptionalBool(old.StateBusy, next.StateBusy)
}

func sameOptionalBool(old, next *bool) bool {
	if old == nil || next == nil {
		return old == next
	}
	return *old == *next
}

func criteriaByID(criteria []SuccessCriteria) map[string]SuccessCriteria {
	result := make(map[string]SuccessCriteria, len(criteria))
	for _, criterion := range criteria {
		result[criterion.ID] = criterion
	}
	return result
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func FindScenarioImpact(projectRoot, scenarioID string) (ScenarioImpact, error) {
	impact := ScenarioImpact{}
	baselineNames, err := NewBaselineStore(projectRoot).List()
	if err != nil {
		return ScenarioImpact{}, err
	}
	for _, name := range baselineNames {
		baseline, err := NewBaselineStore(projectRoot).Load(name)
		if err != nil {
			continue
		}
		if baseline.Report.ScenarioID == scenarioID {
			impact.Baselines = append(impact.Baselines, name)
		}
	}
	store := NewStore(projectRoot)
	reportIDs, err := store.List()
	if err != nil {
		return ScenarioImpact{}, err
	}
	for _, id := range reportIDs {
		report, err := store.Load(id)
		if err != nil {
			continue
		}
		if report.ScenarioID == scenarioID {
			impact.Reports = append(impact.Reports, id)
		}
	}
	return impact, nil
}

func (s *BaselineStore) List() ([]string, error) {
	directory := filepath.Join(s.projectRoot, storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName)
	return listStems(directory, ".json")
}

func (s *Store) List() ([]string, error) {
	return listStems(s.runsDirectory, ".zip")
}

func listStems(directory, extension string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", directory, err)
	}
	var stems []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != extension {
			continue
		}
		if !entry.Type().IsRegular() {
			continue
		}
		stems = append(stems, strings.TrimSuffix(entry.Name(), extension))
	}
	sort.Strings(stems)
	return stems, nil
}

var versionLinePattern = regexp.MustCompile(`^version:\s*(\d+)\s*$`)

func MigrateScenarioContent(content []byte, version int) ([]byte, error) {
	scenario, err := ParseResource[Scenario]("scenario", bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	if version <= scenario.Version {
		return nil, fmt.Errorf("target version %d is not above the current version %d", version, scenario.Version)
	}
	lines := strings.Split(string(content), "\n")
	replaced := false
	inFixture := false
	for index, line := range lines {
		trimmed := strings.TrimRight(line, " \r")
		indent := len(trimmed) - len(strings.TrimLeft(trimmed, " "))
		if indent == 0 {
			if strings.HasPrefix(trimmed, "fixture:") {
				inFixture = true
				continue
			}
			inFixture = false
			if match := versionLinePattern.FindStringSubmatch(trimmed); match != nil {
				lines[index] = fmt.Sprintf("version: %d", version)
				replaced = true
			}
			continue
		}
		if inFixture && versionLinePattern.MatchString(trimmed) {
			return nil, fmt.Errorf("fixture version must be changed separately")
		}
	}
	if !replaced {
		return nil, fmt.Errorf("cannot locate the scenario version field")
	}
	migrated := []byte(strings.Join(lines, "\n"))
	check, err := ParseResource[Scenario]("scenario", bytes.NewReader(migrated))
	if err != nil {
		return nil, fmt.Errorf("verify migrated scenario: %w", err)
	}
	if check.Version != version {
		return nil, fmt.Errorf("migrated scenario has version %d, expected %d", check.Version, version)
	}
	return migrated, nil
}
