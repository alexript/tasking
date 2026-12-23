package storage

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestDocumentMarkdownRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.FixedZone("offset", 3*3600))
	document, err := domain.NewDocument("Исследование 🚀", "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV", now)
	if err != nil {
		t.Fatal(err)
	}
	document.Content = "# Спецификация\n\nТекст **Markdown** 世界.\n\n" + strings.Repeat("long line\n", 10000)
	data, err := MarshalDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	second, err := MarshalDocument(document)
	if err != nil || !bytes.Equal(data, second) {
		t.Fatal("document serialization is not deterministic")
	}
	text := string(data)
	ordered := []string{"schema:", "id:", "title:", "entity_id:", "created_at:", "updated_at:", "deleted_at:"}
	position := -1
	for _, field := range ordered {
		next := strings.Index(text, field)
		if next <= position {
			t.Fatalf("field %s is out of order", field)
		}
		position = next
	}
	frontMatter := strings.Split(text, "---\n")[1]
	for _, forbidden := range []string{"kind:", "state:", "priority:", "parent:", "depends_on:", "completed_at:"} {
		if strings.Contains(frontMatter, forbidden) {
			t.Fatalf("document contains entity field %q", forbidden)
		}
	}
	expected := NormalizeBodyText(document.Content)
	decoded, err := ParseDocument(data)
	if err != nil || decoded.Content != expected || decoded.EntityID != document.EntityID {
		t.Fatalf("decoded document = %#v, error = %v", decoded, err)
	}
	canonical, err := MarshalDocument(decoded)
	if err != nil || !bytes.Equal(data, canonical) {
		t.Fatal("document round trip changed data")
	}
}

func TestDocumentRejectsUnknownFieldsAndInvalidID(t *testing.T) {
	document, err := domain.NewDocument("Notes", "EPI-01ARZ3NDEKTSV4RRFFQ69G5FAT", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	data, err := MarshalDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	unknown := strings.Replace(string(data), "title: Notes", "title: Notes\nkind: task", 1)
	if _, err := ParseDocument([]byte(unknown)); err == nil {
		t.Fatal("unknown field was accepted")
	}
	document.ID = "DOC-invalid"
	if _, err := MarshalDocument(document); err == nil {
		t.Fatal("invalid ID was accepted")
	}
}

func TestWatchProjectDocumentUpdateAndRemove(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	document, err := domain.NewDocument("Watched", "EPI-01ARZ3NDEKTSV4RRFFQ69G5FAT", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteDocumentAtomic(root, document, nil); err != nil {
		t.Fatal(err)
	}
	watcher, err := WatchProject(t.Context(), root, 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watcher.Close() })
	document.Title = "External title"
	if _, err := WriteDocumentAtomic(root, document, nil); err != nil {
		t.Fatal(err)
	}
	event := awaitWatchEvent(t, watcher)
	if event.Err != nil || event.Document == nil || event.Document.Title != "External title" || !IsDocumentWatchEvent(event) {
		t.Fatalf("document event = %#v", event)
	}
	if WatchEventDocumentID(event) != document.ID {
		t.Fatalf("document event ID = %s", WatchEventDocumentID(event))
	}
	if err := os.Remove(DocumentPath(root, document.ID)); err != nil {
		t.Fatal(err)
	}
	event = awaitWatchEvent(t, watcher)
	if event.Err != nil || !event.Removed || !IsDocumentWatchEvent(event) {
		t.Fatalf("document remove event = %#v", event)
	}
}
