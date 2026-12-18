package service

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestDefaultEntityAndDocumentMessages(t *testing.T) {
	for _, operation := range []string{"create", "update", "move", "complete", "reopen", "delete", "restore"} {
		t.Run(operation, func(t *testing.T) {
			context := MessageContext{Operation: operation, Kind: "task", ID: "TSK-1", Title: "Example task"}
			message := RenderDefaultMessage(context)
			subject := "tasking: " + operation + " task TSK-1 Example task"
			if !strings.HasPrefix(message, subject+"\n\nOperation: "+operation) {
				t.Fatalf("message = %q", message)
			}
			if DefaultTemplate(operation) != subject[:len("tasking: "+operation)]+" {{.Kind}} {{.ID}} {{.Title}}" {
				t.Fatalf("template = %q", DefaultTemplate(operation))
			}
		})
	}
	dependencies := RenderDefaultMessage(MessageContext{Operation: "set_dependencies", Kind: "bug", ID: "BUG-1", Title: "Broken"})
	if !strings.HasPrefix(dependencies, "tasking: dependencies bug BUG-1 Broken\n") {
		t.Fatalf("dependencies = %q", dependencies)
	}
	for operation, action := range map[string]string{
		"document.create": "create", "document.update": "update", "document.delete": "delete", "document.restore": "restore",
	} {
		message := RenderDefaultMessage(MessageContext{Operation: operation, ID: "DOC-1", Title: "Notes"})
		if !strings.HasPrefix(message, "tasking: "+action+" document DOC-1 Notes\n") {
			t.Fatalf("%s = %q", operation, message)
		}
	}
}

func TestDefaultBatchMessageHasStructuredIDsAndPaths(t *testing.T) {
	changes := storage.ChangeSet{
		Operation: "batch",
		Entities:  []domain.ID{"TSK-2", "TSK-1"},
		Documents: []domain.DocumentID{"DOC-1"},
		Resources: []string{"priority", "related_to"},
	}
	for _, change := range []storage.ResourceChange{
		{Path: ".tasking/entities/TSK-2.md", Kind: storage.ChangeModified},
		{Path: ".tasking/entities/TSK-1.md", Kind: storage.ChangeAdded},
		{Path: ".tasking/documents/DOC-1.md", Kind: storage.ChangeRemoved},
	} {
		if err := changes.Add(change); err != nil {
			t.Fatal(err)
		}
	}
	context := MessageContextFromChangeSet(changes)
	message := RenderDefaultMessage(context)
	if !strings.HasPrefix(message, "tasking: batch 3 resources\n\n") {
		t.Fatalf("batch subject = %q", message)
	}
	for _, expected := range []string{
		"Operation: batch", "Entities:\n  - TSK-1\n  - TSK-2", "Documents:\n  - DOC-1",
		"Resources:\n  - priority\n  - related_to", "Changes: 1 added, 1 modified, 1 removed",
		"Paths:\n  - .tasking/documents/DOC-1.md\n  - .tasking/entities/TSK-1.md\n  - .tasking/entities/TSK-2.md",
	} {
		if !strings.Contains(message, expected) {
			t.Fatalf("batch message does not contain %q:\n%s", expected, message)
		}
	}
	if strings.Contains(message, "2026-") || strings.Contains(message, "created_at") || strings.Contains(message, "updated_at") {
		t.Fatalf("message contains timestamps: %s", message)
	}
}

func TestDefaultConfigAndUXMessagesExcludeValues(t *testing.T) {
	config := RenderDefaultMessage(MessageContext{
		Operation: "config", Resources: []string{"git.auto_commit.enabled"}, Paths: []string{".tasking/config.yaml"}, Count: 1,
	})
	if !strings.HasPrefix(config, "tasking: update project configuration\n") || strings.Contains(config, "true") || strings.Contains(config, "secret") {
		t.Fatalf("config message = %q", config)
	}
	ux := RenderDefaultMessage(MessageContext{Operation: "ux.save_baseline", Count: 4, Paths: []string{".tasking/ux/baselines/base.json"}})
	if !strings.HasPrefix(ux, "tasking: ux.save_baseline 4 resources\n") {
		t.Fatalf("UX message = %q", ux)
	}
}

func TestMessageSubjectSanitizesWhitespace(t *testing.T) {
	message := RenderDefaultMessage(MessageContext{Operation: "create", Kind: "task", ID: "TSK-1", Title: "First line\n  second\tline"})
	if !strings.HasPrefix(message, "tasking: create task TSK-1 First line second line\n") {
		t.Fatalf("sanitized subject = %q", message)
	}
}
