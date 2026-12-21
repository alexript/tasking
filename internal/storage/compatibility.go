package storage

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	CapabilityEntityResult     = "entity.result"
	CapabilityEntityReopenedAt = "entity.reopened_at"
	CapabilityEntityRelatedTo  = "entity.related_to"
)

var ErrStorageIncompatible = errors.New("storage is incompatible with this Tasking process")

type CompatibilityError struct {
	Schema                int      `json:"schema"`
	SupportedSchema       int      `json:"supported_schema"`
	RequiredCapabilities  []string `json:"required_capabilities"`
	SupportedCapabilities []string `json:"supported_capabilities"`
}

func (e *CompatibilityError) Error() string {
	if len(e.RequiredCapabilities) > 0 {
		supported := strings.Join(e.SupportedCapabilities, ", ")
		if supported == "" {
			supported = "none"
		}
		return fmt.Sprintf("storage schema %d requires capabilities %s; this process supports %s", e.Schema, strings.Join(e.RequiredCapabilities, ", "), supported)
	}
	return fmt.Sprintf("storage schema %d is unsupported; this process supports schema %d", e.Schema, e.SupportedSchema)
}

func (e *CompatibilityError) Unwrap() error { return ErrStorageIncompatible }

func CurrentStorageCapabilities() []string {
	return []string{CapabilityEntityResult, CapabilityEntityReopenedAt, CapabilityEntityRelatedTo}
}

func prepareEntityMetadata(metadata []byte, supported []string, expectedSchema int) ([]byte, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(metadata, &document); err != nil || len(document.Content) == 0 {
		return metadata, nil
	}
	mapping := document.Content[0]
	if mapping.Kind != yaml.MappingNode {
		return metadata, nil
	}
	schema := expectedSchema
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		if mapping.Content[index].Value == "schema" {
			if parsed, err := strconv.Atoi(mapping.Content[index+1].Value); err == nil {
				schema = parsed
			}
		}
	}
	if schema != expectedSchema {
		return nil, &CompatibilityError{
			Schema: schema, SupportedSchema: expectedSchema, RequiredCapabilities: []string{},
			SupportedCapabilities: normalizedCapabilities(supported),
		}
	}
	requiredCapabilities := []string{}
	sanitized := make([]*yaml.Node, 0, len(mapping.Content))
	changed := false
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		key, value := mapping.Content[index], mapping.Content[index+1]
		required, known := entityFieldCapabilities[key.Value]
		if !known {
			required = "entity.field." + key.Value
		}
		unsupported := required != "" && !hasCapability(supported, required)
		if value.Tag == "!!null" && (unsupported || !known) {
			changed = true
			continue
		}
		if unsupported {
			requiredCapabilities = append(requiredCapabilities, required)
		}
		sanitized = append(sanitized, key, value)
	}
	if len(requiredCapabilities) > 0 {
		return nil, &CompatibilityError{
			Schema: schema, SupportedSchema: expectedSchema,
			RequiredCapabilities: normalizedCapabilities(requiredCapabilities), SupportedCapabilities: normalizedCapabilities(supported),
		}
	}
	if changed {
		mapping.Content = sanitized
		data, err := yaml.Marshal(&document)
		if err != nil {
			return nil, err
		}
		return data, nil
	}
	return metadata, nil
}

var entityFieldCapabilities = map[string]string{
	"schema": "", "id": "", "kind": "", "title": "", "priority": "", "parent": "", "depends_on": "",
	"created_at": "", "updated_at": "", "completed_at": "", "deleted_at": "",
	"result": CapabilityEntityResult, "reopened_at": CapabilityEntityReopenedAt,
	"related_to": CapabilityEntityRelatedTo,
}

func hasCapability(capabilities []string, required string) bool {
	for _, capability := range capabilities {
		if capability == required {
			return true
		}
	}
	return false
}

func normalizedCapabilities(capabilities []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(capabilities))
	for _, capability := range capabilities {
		if capability != "" && !seen[capability] {
			seen[capability] = true
			result = append(result, capability)
		}
	}
	sort.Strings(result)
	return result
}

func mergeCompatibility(current *CompatibilityError, required *CompatibilityError) *CompatibilityError {
	if current == nil {
		clone := *required
		clone.RequiredCapabilities = normalizedCapabilities(required.RequiredCapabilities)
		clone.SupportedCapabilities = normalizedCapabilities(required.SupportedCapabilities)
		return &clone
	}
	current.RequiredCapabilities = normalizedCapabilities(append(current.RequiredCapabilities, required.RequiredCapabilities...))
	if required.Schema > current.Schema {
		current.Schema = required.Schema
	}
	return current
}
