package storage

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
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
	CreatedAt   time.Time   `yaml:"created_at"`
	UpdatedAt   time.Time   `yaml:"updated_at"`
	CompletedAt *time.Time  `yaml:"completed_at"`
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
		CreatedAt:   entity.CreatedAt.UTC(),
		UpdatedAt:   entity.UpdatedAt.UTC(),
		CompletedAt: utcTimePointer(entity.CompletedAt),
		DeletedAt:   utcTimePointer(entity.DeletedAt),
	}
	data, err := yaml.Marshal(metadata)
	if err != nil {
		return nil, fmt.Errorf("encode entity %s: %w", entity.ID, err)
	}

	var output bytes.Buffer
	output.WriteString("---\n")
	output.Write(data)
	output.WriteString("---\n")
	description := normalizeNewlines(entity.Description)
	if description != "" {
		output.WriteByte('\n')
		output.WriteString(description)
		if !strings.HasSuffix(description, "\n") {
			output.WriteByte('\n')
		}
	}
	return output.Bytes(), nil
}

func ParseEntity(data []byte) (*domain.Entity, error) {
	return parseEntity(data, SchemaVersion)
}

func parseEntity(data []byte, expectedSchema int) (*domain.Entity, error) {
	normalized := normalizeNewlines(string(data))
	if !strings.HasPrefix(normalized, "---\n") {
		return nil, errors.New("entity must start with YAML front matter")
	}
	remainder := strings.TrimPrefix(normalized, "---\n")
	separator := strings.Index(remainder, "\n---\n")
	bodyStart := 5
	if separator < 0 {
		separator = strings.Index(remainder, "\n---")
		bodyStart = 4
		if separator < 0 || separator+bodyStart != len(remainder) {
			return nil, errors.New("entity front matter is not terminated")
		}
	}
	metadataData := remainder[:separator]
	body := remainder[separator+bodyStart:]
	body = strings.TrimPrefix(body, "\n")

	decoder := yaml.NewDecoder(strings.NewReader(metadataData))
	decoder.KnownFields(true)
	var metadata frontMatter
	if err := decoder.Decode(&metadata); err != nil {
		return nil, fmt.Errorf("decode entity front matter: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("entity front matter contains multiple YAML documents")
		}
		return nil, fmt.Errorf("decode entity front matter: %w", err)
	}
	if metadata.Schema != expectedSchema {
		return nil, fmt.Errorf("unsupported entity schema %d, expected %d", metadata.Schema, expectedSchema)
	}
	if metadata.CreatedAt.IsZero() {
		return nil, errors.New("entity created_at is required")
	}
	if metadata.UpdatedAt.IsZero() {
		return nil, errors.New("entity updated_at is required")
	}

	entity := &domain.Entity{
		ID:          metadata.ID,
		Kind:        metadata.Kind,
		Title:       metadata.Title,
		Description: body,
		Priority:    metadata.Priority,
		ParentID:    metadata.ParentID,
		DependsOn:   metadata.DependsOn,
		CreatedAt:   metadata.CreatedAt.UTC(),
		UpdatedAt:   metadata.UpdatedAt.UTC(),
		CompletedAt: utcTimePointer(metadata.CompletedAt),
		DeletedAt:   utcTimePointer(metadata.DeletedAt),
	}
	if err := entity.Validate(); err != nil {
		return nil, fmt.Errorf("validate entity: %w", err)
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
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read entity %s: %w", path, err)
	}
	entity, err := ParseEntity(data)
	if err != nil {
		return nil, fmt.Errorf("parse entity %s: %w", path, err)
	}
	return entity, nil
}

func EntityPath(projectRoot string, id domain.ID) string {
	return filepath.Join(projectRoot, ".tasking", "entities", string(id)+".md")
}

func normalizeNewlines(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	return strings.ReplaceAll(value, "\r", "\n")
}

func utcTimePointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}
