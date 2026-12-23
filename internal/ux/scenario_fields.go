package ux

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// ScenarioFields carries the editable top-level fields of a scenario form.
// A non-nil Fixture replaces the whole fixture block with freshly marshaled
// YAML; nil preserves the existing block byte-for-byte. The same applies to
// a non-nil Criteria and the success_criteria block.
type ScenarioFields struct {
	Version  int
	Title    string
	Goal     string
	MaxSteps int
	Fixture  *Fixture
	Criteria *[]SuccessCriteria
}

var scenarioFieldPattern = regexp.MustCompile(`^(version|title|goal|max_steps):(?:\s*(.*))?$`)

var scenarioBlockPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*:`)

// UpdateScenarioFields rewrites only the top-level version, title, goal, and
// max_steps values of scenario YAML content; every other line is preserved
// byte-for-byte. When fields.Fixture is non-nil the fixture block is replaced
// with the marshaled fixture, and when it is nil the fixture block is
// preserved byte-for-byte. The same applies to fields.Criteria and the
// success_criteria block.
func UpdateScenarioFields(content []byte, fields ScenarioFields) ([]byte, error) {
	lines := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
	versionIndex, titleIndex, goalIndex, stepsIndex := -1, -1, -1, -1
	for index, line := range lines {
		if match := scenarioFieldPattern.FindStringSubmatch(line); match != nil {
			switch match[1] {
			case "version":
				versionIndex = index
			case "title":
				titleIndex = index
			case "goal":
				goalIndex = index
			case "max_steps":
				stepsIndex = index
			}
		}
	}
	if versionIndex < 0 || goalIndex < 0 || stepsIndex < 0 {
		return nil, fmt.Errorf("scenario YAML is missing a top-level version, goal, or max_steps field")
	}

	fixtureIndex, fixtureEnd, err := topLevelBlock(lines, "fixture", fields.Fixture != nil)
	if err != nil {
		return nil, err
	}
	criteriaIndex, criteriaEnd, err := topLevelBlock(lines, "success_criteria", fields.Criteria != nil)
	if err != nil {
		return nil, err
	}

	replacements := map[int][]string{
		versionIndex: {"version: " + strconv.Itoa(fields.Version)},
		stepsIndex:   {"max_steps: " + strconv.Itoa(fields.MaxSteps)},
	}
	if fields.Title == "" {
		if titleIndex >= 0 {
			replacements[titleIndex] = nil
		}
	} else if titleIndex >= 0 {
		replacements[titleIndex] = scenarioScalarLines("title", fields.Title)
	}
	replacements[goalIndex] = scenarioScalarLines("goal", fields.Goal)

	updated := make([]string, 0, len(lines)+4)
	for index := 0; index < len(lines); index++ {
		if fields.Fixture != nil && index == fixtureIndex {
			replacement, err := fixtureBlockLines(*fields.Fixture)
			if err != nil {
				return nil, err
			}
			updated = append(updated, replacement...)
			index = fixtureEnd - 1
			continue
		}
		if fields.Criteria != nil && index == criteriaIndex {
			replacement, err := criteriaBlockLines(*fields.Criteria)
			if err != nil {
				return nil, err
			}
			updated = append(updated, replacement...)
			index = criteriaEnd - 1
			continue
		}
		line := lines[index]
		if replacement, ok := replacements[index]; ok {
			updated = append(updated, replacement...)
			if index == versionIndex && fields.Title != "" && titleIndex < 0 {
				updated = append(updated, scenarioScalarLines("title", fields.Title)...)
			}
			continue
		}
		updated = append(updated, line)
	}
	return []byte(strings.Join(updated, "\n") + "\n"), nil
}

// topLevelBlock locates the block of a top-level key: the "key:" line and
// every following line until the next top-level key or the end of the
// document. When required is false a missing block is not an error.
func topLevelBlock(lines []string, key string, required bool) (start, end int, err error) {
	start = -1
	for index, line := range lines {
		if strings.HasPrefix(line, key+":") {
			start = index
			break
		}
	}
	if start < 0 {
		if !required {
			return -1, -1, nil
		}
		return -1, -1, fmt.Errorf("scenario YAML is missing a top-level %s block", key)
	}
	end = len(lines)
	for index := start + 1; index < len(lines); index++ {
		if scenarioBlockPattern.MatchString(lines[index]) {
			end = index
			break
		}
	}
	return start, end, nil
}

// fixtureBlockLines renders the deterministic YAML lines of a fixture block,
// starting with the top-level fixture key.
func fixtureBlockLines(fixture Fixture) ([]string, error) {
	data, err := yaml.Marshal(map[string]Fixture{"fixture": fixture})
	if err != nil {
		return nil, fmt.Errorf("encode fixture: %w", err)
	}
	text := strings.TrimRight(string(data), "\n")
	if text == "" {
		return nil, fmt.Errorf("encode fixture: empty output")
	}
	return strings.Split(text, "\n"), nil
}

// criteriaBlockLines renders the deterministic YAML lines of the
// success_criteria block, starting with the top-level key.
func criteriaBlockLines(criteria []SuccessCriteria) ([]string, error) {
	data, err := yaml.Marshal(map[string][]SuccessCriteria{"success_criteria": criteria})
	if err != nil {
		return nil, fmt.Errorf("encode success criteria: %w", err)
	}
	text := strings.TrimRight(string(data), "\n")
	if text == "" {
		return nil, fmt.Errorf("encode success criteria: empty output")
	}
	return strings.Split(text, "\n"), nil
}

// scenarioScalarLines renders one top-level key with a quoted or plain single
// line value, or a literal block for multiline values.
func scenarioScalarLines(key, value string) []string {
	if strings.Contains(value, "\n") {
		lines := strings.Split(strings.TrimRight(value, "\n"), "\n")
		rendered := make([]string, 0, len(lines)+1)
		rendered = append(rendered, key+": |-")
		for _, line := range lines {
			rendered = append(rendered, "  "+line)
		}
		return rendered
	}
	return []string{key + ": " + formatYAMLScalar(value)}
}

func formatYAMLScalar(value string) string {
	encoded, err := yaml.Marshal(value)
	if err != nil {
		return `"` + strings.ReplaceAll(value, `"`, `\"`) + `"`
	}
	return strings.TrimRight(string(encoded), "\n")
}
