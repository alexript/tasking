package storage

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"gopkg.in/yaml.v3"
)

const SchemaVersion = 1

type frontMatter struct {
	Schema      int         `yaml:"schema"`
	ID          domain.ID   `yaml:"id"`
	Kind        domain.Kind `yaml:"kind"`
	Title       string      `yaml:"title"`
	Priority    int64       `yaml:"priority"`
	ParentID    domain.ID   `yaml:"parent,omitempty"`
	DependsOn   []domain.ID `yaml:"depends_on,omitempty"`
	RelatedTo   []domain.ID `yaml:"related_to,omitempty"`
	Result      string      `yaml:"result,omitempty"`
	CreatedAt   time.Time   `yaml:"created_at"`
	UpdatedAt   time.Time   `yaml:"updated_at"`
	CompletedAt *time.Time  `yaml:"completed_at"`
	ReopenedAt  *time.Time  `yaml:"reopened_at"`
	DeletedAt   *time.Time  `yaml:"deleted_at"`
}

func MarshalEntity(entity *domain.Entity) ([]byte, error) {
	if err := entity.Validate(); err != nil {
		return nil, err
	}
	metadata := frontMatter{
		Schema:      SchemaVersion,
		ID:          entity.ID,
		Kind:        entity.Kind,
		Title:       entity.Title,
		Priority:    entity.Priority,
		ParentID:    entity.ParentID,
		DependsOn:   entity.DependsOn,
		RelatedTo:   normalizeRelatedTo(entity.RelatedTo),
		Result:      normalizeNewlines(entity.Result),
		CreatedAt:   entity.CreatedAt.UTC(),
		UpdatedAt:   entity.UpdatedAt.UTC(),
		CompletedAt: utcTimePointer(entity.CompletedAt),
		ReopenedAt:  utcTimePointer(entity.ReopenedAt),
		DeletedAt:   utcTimePointer(entity.DeletedAt),
	}
	data, err := yaml.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", l10n.Tr("storage.encode_entity", entity.ID), err)
	}

	var output bytes.Buffer
	output.WriteString("---\n")
	output.Write(data)
	output.WriteString("---\n")
	description := NormalizeBodyText(entity.Description)
	if description != "" {
		output.WriteByte('\n')
		output.WriteString(description)
		output.WriteByte('\n')
	}
	return output.Bytes(), nil
}

func ParseEntity(data []byte) (*domain.Entity, error) {
	return ParseEntityWithCapabilities(data, CurrentStorageCapabilities())
}

func ParseEntityWithCapabilities(data []byte, capabilities []string) (*domain.Entity, error) {
	return parseEntityCapabilities(data, SchemaVersion, capabilities)
}

func parseEntity(data []byte, expectedSchema int) (*domain.Entity, error) {
	return parseEntityCapabilities(data, expectedSchema, CurrentStorageCapabilities())
}

func parseEntityCapabilities(data []byte, expectedSchema int, capabilities []string) (*domain.Entity, error) {
	normalized := normalizeNewlines(string(data))
	if !strings.HasPrefix(normalized, "---\n") {
		return nil, l10n.Message("storage.front_matter_start")
	}
	remainder := strings.TrimPrefix(normalized, "---\n")
	separator := strings.Index(remainder, "\n---\n")
	bodyStart := 5
	if separator < 0 {
		separator = strings.Index(remainder, "\n---")
		bodyStart = 4
		if separator < 0 || separator+bodyStart != len(remainder) {
			return nil, l10n.Message("storage.front_matter_end")
		}
	}
	metadataData := remainder[:separator]
	body := remainder[separator+bodyStart:]
	body = strings.TrimPrefix(body, "\n")
	body = strings.TrimRight(body, "\n")
	prepared, err := prepareEntityMetadata([]byte(metadataData), capabilities, expectedSchema)
	if err != nil {
		return nil, err
	}
	metadataData = string(prepared)

	decoder := yaml.NewDecoder(strings.NewReader(metadataData))
	decoder.KnownFields(true)
	var metadata frontMatter
	if err := decoder.Decode(&metadata); err != nil {
		return nil, fmt.Errorf("%s: %w", l10n.Tr("storage.front_matter_decode"), err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, l10n.Message("storage.front_matter_multiple")
		}
		return nil, fmt.Errorf("%s: %w", l10n.Tr("storage.front_matter_decode"), err)
	}
	if metadata.Schema != expectedSchema {
		return nil, &CompatibilityError{
			Schema: metadata.Schema, SupportedSchema: expectedSchema,
			RequiredCapabilities: []string{}, SupportedCapabilities: normalizedCapabilities(capabilities),
		}
	}
	if metadata.CreatedAt.IsZero() {
		return nil, l10n.Message("storage.created_required")
	}
	if metadata.UpdatedAt.IsZero() {
		return nil, l10n.Message("storage.updated_required")
	}
	if err := validateRelatedTo(metadata.ID, metadata.RelatedTo); err != nil {
		return nil, err
	}

	entity := &domain.Entity{
		ID:          metadata.ID,
		Kind:        metadata.Kind,
		Title:       metadata.Title,
		Description: body,
		Priority:    metadata.Priority,
		ParentID:    metadata.ParentID,
		DependsOn:   metadata.DependsOn,
		RelatedTo:   metadata.RelatedTo,
		Result:      metadata.Result,
		CreatedAt:   metadata.CreatedAt.UTC(),
		UpdatedAt:   metadata.UpdatedAt.UTC(),
		CompletedAt: utcTimePointer(metadata.CompletedAt),
		ReopenedAt:  utcTimePointer(metadata.ReopenedAt),
		DeletedAt:   utcTimePointer(metadata.DeletedAt),
	}
	if err := entity.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", l10n.Tr("storage.validate_entity"), err)
	}
	return entity, nil
}

func ReadEntity(reader io.Reader) (*domain.Entity, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	return ParseEntity(data)
}

func ReadEntityFile(path string) (*domain.Entity, error) {
	return ReadEntityFileWithCapabilities(path, CurrentStorageCapabilities())
}

func ReadEntityFileWithCapabilities(path string, capabilities []string) (*domain.Entity, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", l10n.Tr("storage.read_entity", path), err)
	}
	return parseEntityFileData(path, data, capabilities)
}

func parseEntityFileData(path string, data []byte, capabilities []string) (*domain.Entity, error) {
	entity, err := ParseEntityWithCapabilities(data, capabilities)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", l10n.Tr("storage.parse_entity", path), err)
	}
	return entity, nil
}

func readEntityFileVersion(path string, capabilities []string) (*domain.Entity, Version, error) {
	version, data, err := ReadResourceFile(path)
	if err != nil {
		return nil, Version{}, fmt.Errorf("%s: %w", l10n.Tr("storage.read_entity", path), err)
	}
	if !version.Exists {
		return nil, Version{}, fmt.Errorf("%s: %w", l10n.Tr("storage.read_entity", path), os.ErrNotExist)
	}
	entity, err := parseEntityFileData(path, data, capabilities)
	if err != nil {
		return nil, Version{}, err
	}
	return entity, version, nil
}

func EntityPath(projectRoot string, id domain.ID) string {
	return filepath.Join(projectRoot, ProjectDirName, EntitiesDirName, string(id)+".md")
}

func normalizeNewlines(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	return strings.ReplaceAll(value, "\r", "\n")
}

func NormalizeBodyText(value string) string {
	return strings.TrimRight(normalizeNewlines(value), "\n")
}

func utcTimePointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}

func normalizeRelatedTo(ids []domain.ID) []domain.ID {
	if len(ids) == 0 {
		return nil
	}
	seen := map[domain.ID]struct{}{}
	unique := make([]domain.ID, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	slices.Sort(unique)
	return unique
}

func validateRelatedTo(id domain.ID, relatedTo []domain.ID) error {
	seen := map[domain.ID]struct{}{}
	for _, relatedID := range relatedTo {
		if _, ok := domain.IDKind(relatedID); !ok {
			return fmt.Errorf("%s", l10n.Tr("storage.related_invalid_id", relatedID))
		}
		if relatedID == id {
			return fmt.Errorf("%s", l10n.Tr("domain.related_self", id))
		}
		if _, ok := seen[relatedID]; ok {
			return fmt.Errorf("%s", l10n.Tr("storage.related_duplicate", relatedID))
		}
		seen[relatedID] = struct{}{}
	}
	return nil
}
