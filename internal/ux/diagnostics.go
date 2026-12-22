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
	Path     string
	Field    string
	Message  string
	Line     int
	Severity string
}

const (
	SeverityError   = "error"
	SeverityWarning = "warning"
)

func (i ResourceIssue) Blocking() bool {
	return i.Severity != SeverityWarning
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
		issues, err := validateResourceIssues[Persona](name, content, func(definition Persona) error {
			return definition.Validate()
		})
		if err != nil {
			return nil, err
		}
		appendSecretIssues(name, content, &issues)
		return issues, nil
	case ResourceScenario:
		issues, err := validateResourceIssues[Scenario](name, content, func(definition Scenario) error {
			return definition.Validate()
		})
		if err != nil {
			return nil, err
		}
		appendSecretIssues(name, content, &issues)
		return issues, nil
	case ResourceSkill:
		return validateSkillIssues(name, content), nil
	default:
		return nil, nil
	}
}

func validateSkillIssues(name string, content []byte) []ResourceIssue {
	var issues []ResourceIssue
	isSkillDocument := strings.HasSuffix(name, "SKILL.md")
	if isSkillDocument && len(content) == 0 {
		issues = append(issues, ResourceIssue{Path: name, Field: "document", Message: "skill instructions are empty", Severity: SeverityError})
	}
	if ResourceFileType(content) == FileTypeBinary {
		issues = append(issues, ResourceIssue{Path: name, Field: "document", Message: "binary content cannot be edited as text", Severity: SeverityError})
	}
	if isSkillDocument && len(content) > 0 {
		issues = append(issues, skillFrontMatterIssues(name, content)...)
	}
	appendSecretIssues(name, content, &issues)
	return issues
}

func skillFrontMatterIssues(name string, content []byte) []ResourceIssue {
	skill, err := ParseSkill(content)
	if err != nil {
		return []ResourceIssue{{Path: name, Field: "front_matter", Message: err.Error(), Severity: SeverityError}}
	}
	if !skill.HasFrontMatter {
		return []ResourceIssue{{Path: name, Field: "front_matter", Message: "front matter is missing; add name and description so the skill loader can identify the skill", Severity: SeverityWarning}}
	}
	var issues []ResourceIssue
	if strings.TrimSpace(skill.Name) == "" {
		issues = append(issues, ResourceIssue{Path: name, Field: "front_matter.name", Message: "front matter name is empty", Severity: SeverityWarning})
	}
	if strings.TrimSpace(skill.Description) == "" {
		issues = append(issues, ResourceIssue{Path: name, Field: "front_matter.description", Message: "front matter description is empty", Severity: SeverityWarning})
	}
	return issues
}

func appendSecretIssues(name string, content []byte, issues *[]ResourceIssue) {
	for _, finding := range DetectSecrets(content) {
		*issues = append(*issues, ResourceIssue{
			Path: name, Field: "content", Line: finding.Line, Severity: SeverityWarning,
			Message: "possible secret: " + finding.Kind,
		})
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
