package mcpserver_test

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

func TestDocumentToolsProtocol(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	session := connectTestServer(t, root)
	defer session.Close()

	var created mcpserver.DocumentOutput
	callTestTool(t, session, "tasking_document_create", map[string]any{
		"entity_id": epic.ID, "title": "Research 🚀", "content": "# Findings\n\nUnicode 世界",
	}, &created)
	document := created.Document
	if document.ID == "" || document.EntityID != epic.ID || !strings.Contains(document.Markdown, "entity_id:") {
		t.Fatalf("created document = %#v", document)
	}
	callTestTool(t, session, "tasking_document_create", map[string]any{"entity_id": story.ID, "title": "Other entity"}, &mcpserver.DocumentOutput{})
	callTestTool(t, session, "tasking_document_create", map[string]any{"entity_id": epic.ID, "title": "Second"}, &mcpserver.DocumentOutput{})
	var list mcpserver.DocumentListOutput
	callTestTool(t, session, "tasking_document_list", map[string]any{"entity_id": epic.ID}, &list)
	if len(list.Documents) != 2 || list.Documents[0].EntityID != epic.ID || list.Documents[1].EntityID != epic.ID {
		t.Fatalf("document list = %#v", list)
	}
	var read mcpserver.DocumentView
	callTestTool(t, session, "tasking_document_get", map[string]any{"id": document.ID}, &read)
	if read.Content != "# Findings\n\nUnicode 世界\n" {
		t.Fatalf("read content = %q", read.Content)
	}
	title := "Updated research"
	content := "Updated **Markdown**"
	callTestTool(t, session, "tasking_document_update", map[string]any{"id": document.ID, "title": title, "content": content}, &created)
	if created.Document.Title != title || created.Document.Content != content+"\n" {
		t.Fatalf("updated document = %#v", created.Document)
	}
	callTestTool(t, session, "tasking_document_delete", map[string]any{"id": document.ID}, &created)
	if created.Document.DeletedAt == nil {
		t.Fatal("document was not soft-deleted")
	}
	callTestTool(t, session, "tasking_document_list", map[string]any{"entity_id": epic.ID}, &list)
	if len(list.Documents) != 1 || list.Documents[0].Title != "Second" {
		t.Fatalf("list after delete = %#v", list)
	}
	callTestTool(t, session, "tasking_document_get", map[string]any{"id": document.ID}, &read)
	if read.DeletedAt == nil {
		t.Fatal("deleted document cannot be read")
	}
	missing := callRawTool(t, session, "tasking_document_get", map[string]any{"id": "DOC-01ARZ3NDEKTSV4RRFFQ69G5FAT"})
	assertToolError(t, missing, "not_found", "")
	if _, err := storage.ReadDocumentFile(storage.DocumentPath(root, document.ID)); err != nil {
		t.Fatal(err)
	}
}
