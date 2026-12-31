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

type documentFrontMatter struct {
	Schema    int               `yaml:"schema"`
	ID        domain.DocumentID `yaml:"id"`
	Title     string            `yaml:"title"`
	EntityID  domain.ID         `yaml:"entity_id"`
	CreatedAt time.Time         `yaml:"created_at"`
	UpdatedAt time.Time         `yaml:"updated_at"`
	DeletedAt *time.Time        `yaml:"deleted_at"`
}

func (p *Project) loadDocuments() ([]Issue, error) {
	directory := filepath.Join(p.Root, ProjectDirName, DocumentsDirName)
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read documents: %w", err)
	}
	var issues []Issue
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		document, version, err := readDocumentFileVersion(path)
		if err != nil {
			issues = append(issues, Issue{Code: "parse", Path: path, Message: err.Error()})
			continue
		}
		if expected := string(document.ID) + ".md"; entry.Name() != expected {
			issues = append(issues, Issue{Code: "invalid_filename", Path: path, EntityID: string(document.EntityID), Message: fmt.Sprintf("document ID %s requires filename %s", document.ID, expected)})
			continue
		}
		if _, exists := p.Documents[document.ID]; exists {
			issues = append(issues, Issue{Code: "duplicate_id", Path: path, EntityID: string(document.EntityID), Message: fmt.Sprintf("duplicate document ID %s", document.ID)})
			continue
		}
		p.Documents[document.ID] = document
		p.DocumentVersions[document.ID] = version
	}
	return issues, nil
}

func DocumentPath(projectRoot string, id domain.DocumentID) string {
	return filepath.Join(projectRoot, ProjectDirName, DocumentsDirName, string(id)+".md")
}

func MarshalDocument(document *domain.Document) ([]byte, error) {
	if err := document.Validate(); err != nil {
		return nil, err
	}
	data, err := yaml.Marshal(documentFrontMatter{
		Schema: SchemaVersion, ID: document.ID, Title: document.Title, EntityID: document.EntityID,
		CreatedAt: document.CreatedAt.UTC(), UpdatedAt: document.UpdatedAt.UTC(), DeletedAt: utcTimePointer(document.DeletedAt),
	})
	if err != nil {
		return nil, fmt.Errorf("encode document %s: %w", document.ID, err)
	}
	var output bytes.Buffer
	output.WriteString("---\n")
	output.Write(data)
	output.WriteString("---\n")
	content := NormalizeBodyText(document.Content)
	if content != "" {
		output.WriteByte('\n')
		output.WriteString(content)
		output.WriteByte('\n')
	}
	return output.Bytes(), nil
}

func ParseDocument(data []byte) (*domain.Document, error) {
	normalized := normalizeNewlines(string(data))
	if !strings.HasPrefix(normalized, "---\n") {
		return nil, fmt.Errorf("%w: document must start with YAML front matter", domain.ErrInvalidDocument)
	}
	remainder := strings.TrimPrefix(normalized, "---\n")
	separator := strings.Index(remainder, "\n---\n")
	bodyStart := 5
	if separator < 0 {
		separator = strings.Index(remainder, "\n---")
		bodyStart = 4
		if separator < 0 || separator+bodyStart != len(remainder) {
			return nil, fmt.Errorf("%w: document front matter is not terminated", domain.ErrInvalidDocument)
		}
	}
	decoder := yaml.NewDecoder(strings.NewReader(remainder[:separator]))
	decoder.KnownFields(true)
	var metadata documentFrontMatter
	if err := decoder.Decode(&metadata); err != nil {
		return nil, fmt.Errorf("%w: decode document front matter: %v", domain.ErrInvalidDocument, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%w: document front matter must contain one YAML document", domain.ErrInvalidDocument)
	}
	if metadata.Schema != SchemaVersion {
		return nil, fmt.Errorf("%w: unsupported document schema %d", domain.ErrInvalidDocument, metadata.Schema)
	}
	if metadata.CreatedAt.IsZero() || metadata.UpdatedAt.IsZero() {
		return nil, fmt.Errorf("%w: document created_at and updated_at are required", domain.ErrInvalidDocument)
	}
	document := &domain.Document{
		ID: metadata.ID, Title: metadata.Title, EntityID: metadata.EntityID,
		Content:   strings.TrimRight(strings.TrimPrefix(remainder[separator+bodyStart:], "\n"), "\n"),
		CreatedAt: metadata.CreatedAt.UTC(), UpdatedAt: metadata.UpdatedAt.UTC(), DeletedAt: utcTimePointer(metadata.DeletedAt),
	}
	if err := document.Validate(); err != nil {
		return nil, err
	}
	return document, nil
}

func ReadDocumentFile(path string) (*domain.Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read document %s: %w", path, err)
	}
	return ParseDocument(data)
}

func readDocumentFileVersion(path string) (*domain.Document, Version, error) {
	version, data, err := ReadResourceFile(path)
	if err != nil {
		return nil, Version{}, fmt.Errorf("read document %s: %w", path, err)
	}
	if !version.Exists {
		return nil, Version{}, fmt.Errorf("read document %s: %w", path, os.ErrNotExist)
	}
	document, err := ParseDocument(data)
	if err != nil {
		return nil, Version{}, err
	}
	return document, version, nil
}

func WriteDocumentAtomic(projectRoot string, document *domain.Document, expected *Version) (bool, error) {
	_, written, err := WriteDocumentResourceAtomic(projectRoot, document, expected)
	return written, err
}

func WriteDocumentResourceAtomic(projectRoot string, document *domain.Document, expected *Version) (ResourceChange, bool, error) {
	data, err := MarshalDocument(document)
	if err != nil {
		return ResourceChange{}, false, err
	}
	return WriteResourceAtomic(projectRoot, DocumentPath(projectRoot, document.ID), data, expected)
}
