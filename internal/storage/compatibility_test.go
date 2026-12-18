package storage

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"gopkg.in/yaml.v3"
)

func TestEntityCapabilityHandshakeAndLegacyCompatibility(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	if err != nil {
		t.Fatal(err)
	}
	entity.Result = "Implemented"
	entity.ReopenedAt = &now
	data, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseEntity(data); err != nil {
		t.Fatal(err)
	}
	_, err = ParseEntityWithCapabilities(data, []string{CapabilityEntityResult})
	var compatibility *CompatibilityError
	if !errors.As(err, &compatibility) || !errors.Is(err, ErrStorageIncompatible) || !reflect.DeepEqual(compatibility.RequiredCapabilities, []string{CapabilityEntityReopenedAt}) {
		t.Fatalf("reopened_at compatibility = %#v, %v", compatibility, err)
	}
	_, err = ParseEntityWithCapabilities(data, nil)
	if !errors.As(err, &compatibility) || !reflect.DeepEqual(compatibility.RequiredCapabilities, []string{CapabilityEntityReopenedAt, CapabilityEntityResult}) {
		t.Fatalf("result compatibility = %#v, %v", compatibility, err)
	}
	legacy := removeFrontMatterField(removeFrontMatterField(string(data), "result"), "reopened_at")
	if _, err := ParseEntityWithCapabilities([]byte(legacy), nil); err != nil {
		t.Fatalf("legacy core entity: %v", err)
	}
	future := strings.Replace(string(data), "kind: epic", "kind: epic\nfuture_setting: true", 1)
	_, err = ParseEntity([]byte(future))
	if !errors.As(err, &compatibility) || !reflect.DeepEqual(compatibility.RequiredCapabilities, []string{"entity.field.future_setting"}) {
		t.Fatalf("future field compatibility = %#v, %v", compatibility, err)
	}
}

func TestProjectAggregatesCompatibilityWithoutParseIssueFlood(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, title := range []string{"First", "Second"} {
		entity, err := domain.NewEntity(domain.KindEpic, title, "", now)
		if err != nil {
			t.Fatal(err)
		}
		entity.Result = "Result"
		entity.ReopenedAt = &now
		if _, err := WriteEntityAtomic(root, entity, nil); err != nil {
			t.Fatal(err)
		}
	}
	project, err := LoadProjectWithCapabilities(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if project.Valid() || project.Compatibility == nil || len(project.Issues) != 0 {
		t.Fatalf("project compatibility = %#v", project)
	}
	want := []string{CapabilityEntityReopenedAt, CapabilityEntityResult}
	if !reflect.DeepEqual(project.Compatibility.RequiredCapabilities, want) {
		t.Fatalf("required capabilities = %v, want %v", project.Compatibility.RequiredCapabilities, want)
	}
}

func TestCapabilitySanitizesNullableFieldsForStrictLegacyDecoder(t *testing.T) {
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	data, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	future := strings.Replace(string(data), "kind: epic", "kind: epic\nfuture_setting: null", 1)
	if _, err := ParseEntity([]byte(future)); err != nil {
		t.Fatalf("nullable future field: %v", err)
	}
	prepared, err := prepareEntityMetadata([]byte("schema: 1\ncompleted_at: null\nreopened_at: null\nfuture_setting: null\n"), nil, SchemaVersion)
	if err != nil {
		t.Fatal(err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(prepared))
	decoder.KnownFields(true)
	var legacy struct {
		Schema      int        `yaml:"schema"`
		CompletedAt *time.Time `yaml:"completed_at"`
	}
	if err := decoder.Decode(&legacy); err != nil {
		t.Fatalf("strict legacy decoder: %v\n%s", err, prepared)
	}
}

func TestSchemaMismatchPrecedesFieldAndTypeValidation(t *testing.T) {
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	data, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(string) string{
		func(value string) string {
			return strings.Replace(value, "schema: 1", "schema: 2\nfuture_setting: true", 1)
		},
		func(value string) string {
			value = strings.Replace(value, "schema: 1", "schema: 2", 1)
			return strings.Replace(value, "priority: 9223372036854775807", "priority: invalid", 1)
		},
	} {
		_, err := ParseEntity([]byte(mutate(string(data))))
		var compatibility *CompatibilityError
		if !errors.As(err, &compatibility) || compatibility.Schema != 2 || compatibility.SupportedSchema != SchemaVersion {
			t.Fatalf("schema compatibility = %#v, %v", compatibility, err)
		}
	}
}
