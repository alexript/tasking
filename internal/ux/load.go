package ux

import (
	"errors"
	"fmt"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type LoadError struct {
	Path  string
	Field string
	Err   error
}

func (e *LoadError) Error() string {
	if e.Field == "" {
		return fmt.Sprintf("%s: %v", e.Path, e.Err)
	}
	return fmt.Sprintf("%s: %s: %v", e.Path, e.Field, e.Err)
}

func (e *LoadError) Unwrap() error {
	return e.Err
}

func LoadPersonas(projectRoot string) ([]Persona, error) {
	return loadPersonasIn(personasDirectory(projectRoot))
}

func LoadScenarios(projectRoot string) ([]Scenario, error) {
	return loadScenariosIn(scenariosDirectory(projectRoot))
}

// LoadPersona resolves a persona by ID, preferring the active resources and
// falling back to the archived copy so baselines and replays keep working
// after the active resource is archived. The archived definition must pass the
// same validation as an active one; LoadPersonas keeps listing active
// resources only.
func LoadPersona(projectRoot, id string) (Persona, error) {
	persona, found, err := findPersonaIn(personasDirectory(projectRoot), id)
	if err != nil {
		return Persona{}, err
	}
	if found {
		return persona, nil
	}
	archived, foundArchived, archiveErr := findPersonaIn(archivePersonasDirectory(projectRoot), id)
	if archiveErr != nil {
		return Persona{}, archiveErr
	}
	if foundArchived {
		return archived, nil
	}
	return Persona{}, &LoadError{
		Path:  personasDirectory(projectRoot),
		Field: "id",
		Err:   fmt.Errorf("unknown persona %q", id),
	}
}

// LoadScenario resolves a scenario by ID with the same active-first and
// archived-fallback resolution as LoadPersona.
func LoadScenario(projectRoot, id string) (Scenario, error) {
	scenario, found, err := findScenarioIn(scenariosDirectory(projectRoot), id)
	if err != nil {
		return Scenario{}, err
	}
	if found {
		return scenario, nil
	}
	archived, foundArchived, archiveErr := findScenarioIn(archiveScenariosDirectory(projectRoot), id)
	if archiveErr != nil {
		return Scenario{}, archiveErr
	}
	if foundArchived {
		return archived, nil
	}
	return Scenario{}, &LoadError{
		Path:  scenariosDirectory(projectRoot),
		Field: "id",
		Err:   fmt.Errorf("unknown scenario %q", id),
	}
}

func personasDirectory(projectRoot string) string {
	return filepath.Join(projectRoot, storage.ProjectDirName, storage.UXDirName, storage.PersonasDirName)
}

func scenariosDirectory(projectRoot string) string {
	return filepath.Join(projectRoot, storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName)
}

func archivePersonasDirectory(projectRoot string) string {
	return filepath.Join(projectRoot, filepath.FromSlash(ArchiveRoot), "personas")
}

func archiveScenariosDirectory(projectRoot string) string {
	return filepath.Join(projectRoot, filepath.FromSlash(ArchiveRoot), "scenarios")
}

func loadPersonasIn(directory string) ([]Persona, error) {
	return loadDefinitions(directory, func(persona Persona) string { return persona.ID }, func(persona Persona) error {
		return persona.Validate()
	})
}

func loadScenariosIn(directory string) ([]Scenario, error) {
	return loadDefinitions(directory, func(scenario Scenario) string { return scenario.ID }, func(scenario Scenario) error {
		return scenario.Validate()
	})
}

func findPersonaIn(directory, id string) (Persona, bool, error) {
	personas, err := loadPersonasIn(directory)
	if err != nil {
		return Persona{}, false, err
	}
	for _, persona := range personas {
		if persona.ID == id {
			return persona, true, nil
		}
	}
	return Persona{}, false, nil
}

func findScenarioIn(directory, id string) (Scenario, bool, error) {
	scenarios, err := loadScenariosIn(directory)
	if err != nil {
		return Scenario{}, false, err
	}
	for _, scenario := range scenarios {
		if scenario.ID == id {
			return scenario, true, nil
		}
	}
	return Scenario{}, false, nil
}

func loadDefinitions[T any](directory string, id func(T) string, validate func(T) error) ([]T, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []T{}, nil
		}
		return nil, &LoadError{Path: directory, Err: err}
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		extension := strings.ToLower(filepath.Ext(entry.Name()))
		if extension == ".yaml" || extension == ".yml" {
			paths = append(paths, filepath.Join(directory, entry.Name()))
		}
	}
	sort.Strings(paths)

	definitions := make([]T, 0, len(paths))
	seen := make(map[string]string, len(paths))
	for _, path := range paths {
		definition, err := loadDefinition[T](path)
		if err != nil {
			return nil, err
		}
		if err := validate(definition); err != nil {
			return nil, &LoadError{Path: path, Field: validationField(err), Err: err}
		}
		definitionID := id(definition)
		if previous, ok := seen[definitionID]; ok {
			return nil, &LoadError{
				Path:  path,
				Field: "id",
				Err:   fmt.Errorf("duplicate id %q already defined in %s", definitionID, previous),
			}
		}
		seen[definitionID] = path
		definitions = append(definitions, definition)
	}
	sort.Slice(definitions, func(i, j int) bool {
		return id(definitions[i]) < id(definitions[j])
	})
	return definitions, nil
}

func loadDefinition[T any](path string) (T, error) {
	file, err := os.Open(path)
	if err != nil {
		var zero T
		return zero, &LoadError{Path: path, Err: err}
	}
	defer file.Close()
	return ParseResource[T](path, file)
}

func validateYAMLNodeIssues(path, field string, node *yaml.Node, target reflect.Type, issues *[]ResourceIssue) {
	if node.Kind == yaml.AliasNode {
		appendResourceIssue(issues, path, displayField(field), node.Line, "YAML aliases are not supported")
		return
	}
	switch target.Kind() {
	case reflect.Struct:
		if node.Kind != yaml.MappingNode {
			appendResourceIssue(issues, path, displayField(field), node.Line, "expected object")
			return
		}
		fields := yamlStructFields(target)
		seen := make(map[string]struct{}, len(node.Content)/2)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			value := node.Content[i+1]
			name := key.Value
			childField := joinField(field, name)
			if _, ok := seen[name]; ok {
				appendResourceIssue(issues, path, childField, key.Line, "duplicate field")
				continue
			}
			seen[name] = struct{}{}
			fieldType, ok := fields[name]
			if !ok {
				appendResourceIssue(issues, path, childField, key.Line, "unknown field")
				continue
			}
			validateYAMLNodeIssues(path, childField, value, fieldType, issues)
		}
	case reflect.Slice:
		if node.Kind != yaml.SequenceNode {
			appendResourceIssue(issues, path, displayField(field), node.Line, "expected list")
			return
		}
		for i, child := range node.Content {
			validateYAMLNodeIssues(path, fmt.Sprintf("%s[%d]", field, i), child, target.Elem(), issues)
		}
	case reflect.Pointer:
		if target.Elem() == reflect.TypeFor[time.Time]() {
			validateTimestampNodeIssues(path, field, node, issues)
		} else {
			validateYAMLNodeIssues(path, field, node, target.Elem(), issues)
		}
	case reflect.String:
		validateScalarNodeIssues(path, field, node, target, "!!str", "string", issues)
	case reflect.Int, reflect.Int64:
		validateScalarNodeIssues(path, field, node, target, "!!int", "integer", issues)
	case reflect.Bool:
		validateScalarNodeIssues(path, field, node, target, "!!bool", "boolean", issues)
	default:
		appendResourceIssue(issues, path, displayField(field), node.Line, fmt.Sprintf("unsupported field type %s", target))
	}
}

func validateTimestampNodeIssues(path, field string, node *yaml.Node, issues *[]ResourceIssue) {
	if node.Kind != yaml.ScalarNode || node.Tag != "!!timestamp" {
		appendResourceIssue(issues, path, displayField(field), node.Line, "expected RFC3339 timestamp")
		return
	}
	if _, err := time.Parse(time.RFC3339, node.Value); err != nil {
		appendResourceIssue(issues, path, displayField(field), node.Line, "expected RFC3339 timestamp")
	}
}

func validateScalarNodeIssues(path, field string, node *yaml.Node, target reflect.Type, expectedTag, expected string, issues *[]ResourceIssue) {
	if node.Kind != yaml.ScalarNode || node.Tag != expectedTag {
		appendResourceIssue(issues, path, displayField(field), node.Line, fmt.Sprintf("expected %s", expected))
		return
	}
	value := reflect.New(target)
	if err := node.Decode(value.Interface()); err != nil {
		appendResourceIssue(issues, path, displayField(field), node.Line, err.Error())
	}
}

func appendResourceIssue(issues *[]ResourceIssue, path, field string, line int, message string) {
	*issues = append(*issues, ResourceIssue{Path: path, Field: field, Message: message, Line: line})
}

func yamlStructFields(target reflect.Type) map[string]reflect.Type {
	fields := make(map[string]reflect.Type, target.NumField())
	for i := 0; i < target.NumField(); i++ {
		field := target.Field(i)
		if !field.IsExported() {
			continue
		}
		name := strings.Split(field.Tag.Get("yaml"), ",")[0]
		if name == "-" {
			continue
		}
		if name == "" {
			name = strings.ToLower(field.Name)
		}
		fields[name] = field.Type
	}
	return fields
}

func displayField(field string) string {
	if field == "" {
		return "document"
	}
	return field
}

func joinField(parent, child string) string {
	if parent == "" {
		return child
	}
	return parent + "." + child
}

func validationField(err error) string {
	text := err.Error()
	prefix := ""
	if strings.HasPrefix(text, "fixture: ") {
		prefix = "fixture."
		text = strings.TrimPrefix(text, "fixture: ")
	}
	if strings.HasPrefix(text, "unsupported ") {
		fields := strings.Fields(text)
		if len(fields) > 1 {
			return prefix + fields[1]
		}
	}
	end := strings.IndexAny(text, " :")
	if end <= 0 {
		return "definition"
	}
	field := text[:end]
	if text[end] == ':' && strings.HasSuffix(field, "]") {
		detail := strings.Fields(strings.TrimSpace(text[end+1:]))
		if len(detail) > 0 {
			if detail[0] == "duplicate" && len(detail) > 1 {
				field += "." + detail[1]
			} else {
				field += "." + detail[0]
			}
		}
	}
	return prefix + field
}
