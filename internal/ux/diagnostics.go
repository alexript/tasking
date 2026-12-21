package ux

import (
	"bytes"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type ResourceIssue struct {
	Path    string
	Field   string
	Message string
	Line    int
}

func (i ResourceIssue) String() string {
	if i.Field == "" {
		return i.Message
	}
	return i.Field + ": " + i.Message
}

func ValidateResourceIssues(name string, content []byte) ([]ResourceIssue, error) {
	kind, ok := ResourceKindForPath(name)
	if !ok {
		return nil, fmt.Errorf("resource %q has no supported kind", name)
	}
	switch kind {
	case ResourcePersona:
		return validateResourceIssues[Persona](name, content, func(definition Persona) error {
			return definition.Validate()
		})
	case ResourceScenario:
		return validateResourceIssues[Scenario](name, content, func(definition Scenario) error {
			return definition.Validate()
		})
	default:
		return nil, nil
	}
}

func validateResourceIssues[T any](name string, content []byte, validate func(T) error) ([]ResourceIssue, error) {
	var document yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	if err := decoder.Decode(&document); err != nil {
		return []ResourceIssue{{Path: name, Field: "document", Message: fmt.Sprintf("decode YAML: %v", err)}}, nil
	}
	if len(document.Content) != 1 {
		return []ResourceIssue{{Path: name, Field: "document", Message: "empty YAML document"}}, nil
	}
	var issues []ResourceIssue
	validateYAMLNodeIssues(name, "", document.Content[0], reflect.TypeFor[T](), &issues)
	var definition T
	decodeErr := document.Content[0].Decode(&definition)
	switch {
	case decodeErr == nil:
		if err := validate(definition); err != nil {
			issues = append(issues, ResourceIssue{Path: name, Field: validationField(err), Message: err.Error()})
		}
	case len(issues) == 0:
		issues = append(issues, ResourceIssue{Path: name, Field: "document", Message: fmt.Sprintf("decode YAML: %v", decodeErr)})
	}
	locateResourceIssues(document.Content[0], issues)
	return issues, nil
}

func locateResourceIssues(root *yaml.Node, issues []ResourceIssue) {
	for index := range issues {
		issues[index].Line = locateFieldLine(root, issues[index].Field)
	}
}

func locateFieldLine(root *yaml.Node, field string) int {
	if root == nil || field == "" || field == "document" {
		return 0
	}
	node := root
	for _, segment := range strings.Split(field, ".") {
		name := segment
		index := -1
		if bracket := strings.Index(segment, "["); bracket >= 0 {
			name = segment[:bracket]
			parsed, err := strconv.Atoi(strings.TrimSuffix(segment[bracket+1:], "]"))
			if err != nil {
				return 0
			}
			index = parsed
		}
		if node.Kind != yaml.MappingNode {
			return 0
		}
		var child *yaml.Node
		for position := 0; position < len(node.Content); position += 2 {
			if node.Content[position].Value != name {
				continue
			}
			child = node.Content[position+1]
			if index < 0 {
				break
			}
		}
		if child == nil {
			return node.Line
		}
		if index >= 0 {
			if child.Kind != yaml.SequenceNode || index >= len(child.Content) {
				return child.Line
			}
			child = child.Content[index]
		}
		node = child
	}
	return node.Line
}
