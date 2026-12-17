package ux

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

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
	directory := filepath.Join(projectRoot, ".tasking", "ux", "personas")
	return loadDefinitions(directory, func(persona Persona) string { return persona.ID }, func(persona Persona) error {
		return persona.Validate()
	})
}

func LoadScenarios(projectRoot string) ([]Scenario, error) {
	directory := filepath.Join(projectRoot, ".tasking", "ux", "scenarios")
	return loadDefinitions(directory, func(scenario Scenario) string { return scenario.ID }, func(scenario Scenario) error {
		return scenario.Validate()
	})
}

func LoadPersona(projectRoot, id string) (Persona, error) {
	personas, err := LoadPersonas(projectRoot)
	if err != nil {
		return Persona{}, err
	}
	for _, persona := range personas {
		if persona.ID == id {
			return persona, nil
		}
	}
	return Persona{}, &LoadError{
		Path:  filepath.Join(projectRoot, ".tasking", "ux", "personas"),
		Field: "id",
		Err:   fmt.Errorf("unknown persona %q", id),
	}
}

func LoadScenario(projectRoot, id string) (Scenario, error) {
	scenarios, err := LoadScenarios(projectRoot)
	if err != nil {
		return Scenario{}, err
	}
	for _, scenario := range scenarios {
		if scenario.ID == id {
			return scenario, nil
		}
	}
	return Scenario{}, &LoadError{
		Path:  filepath.Join(projectRoot, ".tasking", "ux", "scenarios"),
		Field: "id",
		Err:   fmt.Errorf("unknown scenario %q", id),
	}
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
	var zero T
	file, err := os.Open(path)
	if err != nil {
		return zero, &LoadError{Path: path, Err: err}
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		if errors.Is(err, io.EOF) {
			return zero, &LoadError{Path: path, Field: "document", Err: fmt.Errorf("empty YAML document")}
		}
		return zero, &LoadError{Path: path, Field: "document", Err: fmt.Errorf("decode YAML: %w", err)}
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err == nil {
		return zero, &LoadError{Path: path, Field: "document", Err: fmt.Errorf("multiple YAML documents are not supported")}
	} else if !errors.Is(err, io.EOF) {
		return zero, &LoadError{Path: path, Field: "document", Err: fmt.Errorf("decode YAML: %w", err)}
	}
	if len(document.Content) != 1 {
		return zero, &LoadError{Path: path, Field: "document", Err: fmt.Errorf("empty YAML document")}
	}

	typeOfT := reflect.TypeOf((*T)(nil)).Elem()
	if err := validateYAMLNode(path, "", document.Content[0], typeOfT); err != nil {
		return zero, err
	}
	var definition T
	if err := document.Content[0].Decode(&definition); err != nil {
		return zero, &LoadError{Path: path, Field: "document", Err: fmt.Errorf("decode YAML: %w", err)}
	}
	return definition, nil
}

func validateYAMLNode(path, field string, node *yaml.Node, target reflect.Type) error {
	if node.Kind == yaml.AliasNode {
		return &LoadError{Path: path, Field: displayField(field), Err: fmt.Errorf("YAML aliases are not supported")}
	}
	switch target.Kind() {
	case reflect.Struct:
		if node.Kind != yaml.MappingNode {
			return nodeTypeError(path, field, "object")
		}
		fields := yamlStructFields(target)
		seen := make(map[string]struct{}, len(node.Content)/2)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			value := node.Content[i+1]
			name := key.Value
			childField := joinField(field, name)
			if _, ok := seen[name]; ok {
				return &LoadError{Path: path, Field: childField, Err: fmt.Errorf("duplicate field")}
			}
			seen[name] = struct{}{}
			fieldType, ok := fields[name]
			if !ok {
				return &LoadError{Path: path, Field: childField, Err: fmt.Errorf("unknown field")}
			}
			if err := validateYAMLNode(path, childField, value, fieldType); err != nil {
				return err
			}
		}
		return nil
	case reflect.Slice:
		if node.Kind != yaml.SequenceNode {
			return nodeTypeError(path, field, "list")
		}
		for i, child := range node.Content {
			if err := validateYAMLNode(path, fmt.Sprintf("%s[%d]", field, i), child, target.Elem()); err != nil {
				return err
			}
		}
		return nil
	case reflect.String:
		return validateScalarNode(path, field, node, target, "!!str", "string")
	case reflect.Int, reflect.Int64:
		return validateScalarNode(path, field, node, target, "!!int", "integer")
	case reflect.Bool:
		return validateScalarNode(path, field, node, target, "!!bool", "boolean")
	default:
		return &LoadError{Path: path, Field: displayField(field), Err: fmt.Errorf("unsupported field type %s", target)}
	}
}

func validateScalarNode(path, field string, node *yaml.Node, target reflect.Type, expectedTag, expected string) error {
	if node.Kind != yaml.ScalarNode || node.Tag != expectedTag {
		return nodeTypeError(path, field, expected)
	}
	value := reflect.New(target)
	if err := node.Decode(value.Interface()); err != nil {
		return &LoadError{Path: path, Field: displayField(field), Err: err}
	}
	return nil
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

func nodeTypeError(path, field, expected string) error {
	return &LoadError{Path: path, Field: displayField(field), Err: fmt.Errorf("expected %s", expected)}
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
