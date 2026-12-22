package ux

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// ScenarioFields carries the editable top-level fields of a scenario form.
type ScenarioFields struct {
	Version  int
	Title    string
	Goal     string
	MaxSteps int
}

var scenarioFieldPattern = regexp.MustCompile(`^(version|title|goal|max_steps):(?:\s*(.*))?$`)

// UpdateScenarioFields rewrites only the top-level version, title, goal, and
// max_steps values of scenario YAML content; every other line, including the
// fixture and success criteria blocks, is preserved byte-for-byte.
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
	for index, line := range lines {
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
