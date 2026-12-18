package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestEntityMarkdownRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 30, 0, 0, time.FixedZone("offset", 3*3600))
	completed := now.Add(time.Hour)
	reopened := now.Add(2 * time.Hour)
	entity, err := domain.NewEntity(domain.KindTask, "Implement storage", "STO-01JEXAMPLE0000000000000", now)
	if err != nil {
		t.Fatal(err)
	}
	entity.Description = "# Details\r\n\r\nPreserve **Markdown**.\r\n"
	entity.Result = "## Result\r\n\r\nImplemented and verified.\r\n"
	entity.Priority = 10
	entity.DependsOn = []domain.ID{"BUG-01JEXAMPLE0000000000000"}
	entity.CompletedAt = &completed
	entity.ReopenedAt = &reopened

	data, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("\r")) {
		t.Fatal("output contains CR")
	}
	second, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, second) {
		t.Fatal("serialization is not deterministic")
	}
	text := string(data)
	ordered := []string{"schema:", "id:", "kind:", "title:", "priority:", "parent:", "depends_on:", "result:", "created_at:", "updated_at:", "completed_at:", "reopened_at:", "deleted_at:"}
	position := -1
	for _, field := range ordered {
		next := strings.Index(text, field)
		if next <= position {
			t.Fatalf("field %s is out of order in:\n%s", field, text)
		}
		position = next
	}

	decoded, err := ParseEntity(data)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Description != "# Details\n\nPreserve **Markdown**.\n" {
		t.Fatalf("description = %q", decoded.Description)
	}
	if decoded.ID != entity.ID || decoded.Title != entity.Title || decoded.Priority != entity.Priority {
		t.Fatalf("decoded entity = %#v", decoded)
	}
	if !reflect.DeepEqual(decoded.DependsOn, entity.DependsOn) {
		t.Fatalf("dependencies = %#v", decoded.DependsOn)
	}
	if decoded.CreatedAt.Location() != time.UTC || decoded.CompletedAt.Location() != time.UTC || decoded.ReopenedAt.Location() != time.UTC {
		t.Fatal("timestamps are not UTC")
	}
	canonical, err := MarshalEntity(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, canonical) {
		t.Fatalf("round trip changed data:\n%s\n--- want ---\n%s", canonical, data)
	}
}

func TestParseEntityWithoutReopenedAt(t *testing.T) {
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	data, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	legacy := removeFrontMatterField(string(data), "reopened_at")
	decoded, err := ParseEntity([]byte(legacy))
	if err != nil || decoded.ReopenedAt != nil {
		t.Fatalf("legacy entity = %#v, %v", decoded, err)
	}
}

func TestParseEntityRejectsInvalidDocuments(t *testing.T) {
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	valid, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		mutate func(string) string
	}{
		{"missing opening", func(s string) string { return strings.TrimPrefix(s, "---\n") }},
		{"missing closing", func(s string) string { return strings.TrimSuffix(s, "---\n") }},
		{"duplicate key", func(s string) string { return strings.Replace(s, "kind: epic", "kind: epic\nkind: task", 1) }},
		{"wrong type", func(s string) string { return strings.Replace(s, "priority: 9223372036854775807", "priority: high", 1) }},
		{"unknown schema", func(s string) string { return strings.Replace(s, "schema: 1", "schema: 99", 1) }},
		{"unknown field", func(s string) string { return strings.Replace(s, "kind: epic", "kind: epic\nunknown: value", 1) }},
		{"missing created_at", func(s string) string { return removeFrontMatterField(s, "created_at") }},
		{"missing updated_at", func(s string) string { return removeFrontMatterField(s, "updated_at") }},
		{"zero created_at", func(s string) string { return setFrontMatterField(s, "created_at", "0001-01-01T00:00:00Z") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ParseEntity([]byte(test.mutate(string(valid)))); err == nil {
				t.Fatal("expected parse error")
			}
		})
	}
}

func TestLoadProjectReportsMissingTimestamps(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	data, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	path := EntityPath(root, entity.ID)
	if err := os.WriteFile(path, []byte(removeFrontMatterField(string(data), "created_at")), 0o644); err != nil {
		t.Fatal(err)
	}
	project, err := LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if project.Valid() || len(project.Issues) != 1 || project.Issues[0].Code != "parse" || project.Entities[entity.ID] != nil {
		t.Fatalf("project = %#v", project)
	}
}

func removeFrontMatterField(document, field string) string {
	lines := strings.Split(document, "\n")
	result := lines[:0]
	for _, line := range lines {
		if !strings.HasPrefix(line, field+":") {
			result = append(result, line)
		}
	}
	return strings.Join(result, "\n")
}

func setFrontMatterField(document, field, value string) string {
	lines := strings.Split(document, "\n")
	for index, line := range lines {
		if strings.HasPrefix(line, field+":") {
			lines[index] = field + ": " + value
		}
	}
	return strings.Join(lines, "\n")
}

func TestReadEntityFileAndPath(t *testing.T) {
	root := t.TempDir()
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	path := EntityPath(root, entity.ID)
	if filepath.Base(path) != string(entity.ID)+".md" {
		t.Fatalf("path = %q", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	decoded, err := ReadEntityFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.ID != entity.ID {
		t.Fatalf("ID = %q", decoded.ID)
	}
}
