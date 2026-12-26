package ux

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	"path"
	"reflect"
	"regexp"
	"strings"

	"github.com/alexript/tasking/internal/storage"
	"github.com/oklog/ulid/v2"
	"gopkg.in/yaml.v3"
)

type ResourceKind string

const (
	ResourcePersona  ResourceKind = "persona"
	ResourceScenario ResourceKind = "scenario"
	ResourceBaseline ResourceKind = "baseline"
	ResourceSkill    ResourceKind = "skill"
)

var resourceIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

const ArchiveRoot = storage.ProjectDirName + "/" + storage.UXDirName + "/archive"

var (
	projectUXPrefix = storage.ProjectDirName + "/" + storage.UXDirName
	personasPrefix  = projectUXPrefix + "/" + storage.PersonasDirName + "/"
	scenariosPrefix = projectUXPrefix + "/" + storage.ScenariosDirName + "/"
	baselinesPrefix = projectUXPrefix + "/" + storage.BaselinesDirName + "/"
)

func ResourceKindForPath(name string) (ResourceKind, bool) {
	slash := path.Clean(strings.TrimPrefix(strings.ReplaceAll(name, "\\", "/"), "./"))
	if strings.HasPrefix(slash, ArchiveRoot+"/") {
		restored, err := RestoreResourcePath(slash)
		if err != nil {
			return "", false
		}
		slash = restored
	}
	switch {
	case strings.HasPrefix(slash, personasPrefix):
		return ResourcePersona, true
	case strings.HasPrefix(slash, scenariosPrefix):
		return ResourceScenario, true
	case strings.HasPrefix(slash, baselinesPrefix):
		return ResourceBaseline, true
	case strings.HasPrefix(slash, ".agents/skills/"):
		return ResourceSkill, true
	}
	return "", false
}

func ArchiveResourcePath(name string) (string, error) {
	slash := path.Clean(strings.TrimPrefix(strings.ReplaceAll(name, "\\", "/"), "./"))
	switch {
	case strings.HasPrefix(slash, personasPrefix), strings.HasPrefix(slash, scenariosPrefix):
		return ArchiveRoot + strings.TrimPrefix(slash, projectUXPrefix), nil
	case strings.HasPrefix(slash, ".agents/skills/"):
		return ArchiveRoot + "/skills" + strings.TrimPrefix(slash, ".agents/skills"), nil
	case strings.HasPrefix(slash, baselinesPrefix):
		return "", fmt.Errorf("baseline %q is a generated artifact and cannot be archived", slash)
	default:
		return "", fmt.Errorf("resource %q has no supported kind", slash)
	}
}

func RestoreResourcePath(archived string) (string, error) {
	slash := path.Clean(strings.TrimPrefix(strings.ReplaceAll(archived, "\\", "/"), "./"))
	rest := strings.TrimPrefix(slash, ArchiveRoot+"/")
	if rest == slash {
		return "", fmt.Errorf("resource %q is not inside %s", archived, ArchiveRoot)
	}
	switch {
	case strings.HasPrefix(rest, storage.PersonasDirName+"/"), strings.HasPrefix(rest, storage.ScenariosDirName+"/"):
		return projectUXPrefix + "/" + rest, nil
	case strings.HasPrefix(rest, "skills/"):
		return ".agents/skills/" + strings.TrimPrefix(rest, "skills/"), nil
	default:
		return "", fmt.Errorf("archived resource %q has no restorable origin", archived)
	}
}

func ValidateResourceYAML(name string, content []byte) error {
	kind, ok := ResourceKindForPath(name)
	if !ok {
		return fmt.Errorf("resource %q has no supported kind", name)
	}
	switch kind {
	case ResourcePersona:
		persona, err := ParseResource[Persona](name, bytes.NewReader(content))
		if err != nil {
			return err
		}
		return persona.Validate()
	case ResourceScenario:
		scenario, err := ParseResource[Scenario](name, bytes.NewReader(content))
		if err != nil {
			return err
		}
		return scenario.Validate()
	case ResourceBaseline:
		return nil
	default:
		return nil
	}
}

func ParseResource[T any](name string, reader io.Reader) (T, error) {
	var zero T
	decoder := yaml.NewDecoder(reader)
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		if err == io.EOF {
			return zero, &LoadError{Path: name, Field: "document", Err: fmt.Errorf("empty YAML document")}
		}
		return zero, &LoadError{Path: name, Field: "document", Err: fmt.Errorf("decode YAML: %w", err)}
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err == nil {
		return zero, &LoadError{Path: name, Field: "document", Err: fmt.Errorf("multiple YAML documents are not supported")}
	} else if err != io.EOF {
		return zero, &LoadError{Path: name, Field: "document", Err: fmt.Errorf("decode YAML: %w", err)}
	}
	if len(document.Content) != 1 {
		return zero, &LoadError{Path: name, Field: "document", Err: fmt.Errorf("empty YAML document")}
	}
	var issues []ResourceIssue
	validateYAMLNodeIssues(name, "", document.Content[0], reflect.TypeFor[T](), &issues)
	if len(issues) > 0 {
		return zero, &LoadError{Path: name, Field: displayField(issues[0].Field), Err: fmt.Errorf("%s", issues[0].Message)}
	}
	var definition T
	if err := document.Content[0].Decode(&definition); err != nil {
		return zero, &LoadError{Path: name, Field: "document", Err: fmt.Errorf("decode YAML: %w", err)}
	}
	return definition, nil
}

func NewResourceID(prefix string) (string, error) {
	value, err := ulid.New(ulid.Now(), rand.Reader)
	if err != nil {
		return "", fmt.Errorf("generate resource id: %w", err)
	}
	id := prefix + "-" + strings.ToLower(value.String())
	if !resourceIDPattern.MatchString(id) {
		return "", fmt.Errorf("generated resource id %q is not filename safe", id)
	}
	return id, nil
}

func ResourceID(name string, content []byte) (string, error) {
	kind, ok := ResourceKindForPath(name)
	if !ok {
		return "", fmt.Errorf("resource %q has no supported kind", name)
	}
	switch kind {
	case ResourcePersona:
		persona, err := ParseResource[Persona](name, bytes.NewReader(content))
		if err != nil {
			return "", err
		}
		return persona.ID, nil
	case ResourceScenario:
		scenario, err := ParseResource[Scenario](name, bytes.NewReader(content))
		if err != nil {
			return "", err
		}
		return scenario.ID, nil
	default:
		return "", nil
	}
}

// ValidResourceID reports whether the resource id is filename safe.
func ValidResourceID(id string) bool {
	return resourceIDPattern.MatchString(id)
}

// MarshalPersona serializes the persona following the deterministic struct
// field order, omitting empty description, experience, and goals.
func MarshalPersona(persona Persona) ([]byte, error) {
	data, err := yaml.Marshal(persona)
	if err != nil {
		return nil, fmt.Errorf("encode persona: %w", err)
	}
	return data, nil
}

// MarshalScenario serializes the scenario following the deterministic struct
// field order, omitting the empty title.
func MarshalScenario(scenario Scenario) ([]byte, error) {
	data, err := yaml.Marshal(scenario)
	if err != nil {
		return nil, fmt.Errorf("encode scenario: %w", err)
	}
	return data, nil
}

func PersonaTemplate(id, name string) ([]byte, error) {
	persona := Persona{ID: id, Version: CurrentPersonaVersion, Name: name, Goals: []string{}}
	data, err := yaml.Marshal(persona)
	if err != nil {
		return nil, fmt.Errorf("encode persona template: %w", err)
	}
	return data, nil
}

func ScenarioTemplate(id, title string) ([]byte, error) {
	scenario := Scenario{
		ID: id, Version: CurrentScenarioVersion, Title: title,
		Goal: "Describe the research goal for this scenario",
		Fixture: Fixture{
			Version: CurrentFixtureVersion,
			Entities: []FixtureEntity{
				{ID: "sample-epic", Kind: "epic", Title: "Sample epic"},
			},
		},
		SuccessCriteria: []SuccessCriteria{
			{ID: "criterion-1", Description: "The sample epic is visible in the main tree", ControlID: "main.entities", Expected: "Sample epic"},
		},
		MaxSteps: 10,
	}
	data, err := yaml.Marshal(scenario)
	if err != nil {
		return nil, fmt.Errorf("encode scenario template: %w", err)
	}
	return data, nil
}

func DuplicatePersonaYAML(content []byte, taken func(string) bool) ([]byte, string, error) {
	persona, err := ParseResource[Persona]("persona", bytes.NewReader(content))
	if err != nil {
		return nil, "", err
	}
	newID, err := uniqueResourceID(persona.ID, taken)
	if err != nil {
		return nil, "", err
	}
	persona.ID = newID
	persona.Version = CurrentPersonaVersion
	persona.Name = persona.Name + " (copy)"
	data, err := yaml.Marshal(persona)
	if err != nil {
		return nil, "", fmt.Errorf("encode persona copy: %w", err)
	}
	return data, newID, nil
}

func DuplicateScenarioYAML(content []byte, taken func(string) bool) ([]byte, string, error) {
	scenario, err := ParseResource[Scenario]("scenario", bytes.NewReader(content))
	if err != nil {
		return nil, "", err
	}
	newID, err := uniqueResourceID(scenario.ID, taken)
	if err != nil {
		return nil, "", err
	}
	scenario.ID = newID
	scenario.Version = CurrentScenarioVersion
	if scenario.Title != "" {
		scenario.Title = scenario.Title + " (copy)"
	}
	data, err := yaml.Marshal(scenario)
	if err != nil {
		return nil, "", fmt.Errorf("encode scenario copy: %w", err)
	}
	return data, newID, nil
}

func uniqueResourceID(original string, taken func(string) bool) (string, error) {
	base := strings.ToLower(original)
	base = strings.Map(func(symbol rune) rune {
		switch {
		case symbol >= 'a' && symbol <= 'z', symbol >= '0' && symbol <= '9', symbol == '-', symbol == '_', symbol == '.':
			return symbol
		default:
			return '-'
		}
	}, base)
	base = strings.Trim(base, "-.")
	if base == "" {
		base = "copy"
	}
	for _, candidate := range []string{base + "-copy", base + "-copy-2", base + "-copy-3"} {
		if !taken(candidate) {
			return candidate, nil
		}
	}
	return NewResourceID(strings.TrimSuffix(base, "-copy"))
}
