package service

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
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

func TestCustomMessageTemplateAndPreviewSource(t *testing.T) {
	context := MessageContext{
		Operation: "create", Kind: "task", ID: "TSK-1", Title: "Custom", Count: 1,
		Paths: []string{".tasking/entities/TSK-1.md"}, ChangeSummary: "1 added",
	}
	message, err := RenderMessage(context, map[string]string{"create": "custom {{.Kind}} {{.ID}}: {{.Title}}; {{.ChangeSummary}}"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(message, "custom task TSK-1: Custom; 1 added\n\nOperation: create") {
		t.Fatalf("custom message = %q", message)
	}
	if _, err := RenderMessage(context, map[string]string{"create": "{{.Missing}}"}); err == nil {
		t.Fatal("unknown custom template field was accepted")
	}

	loaded, err := config.Load(config.LoadOptions{CLI: map[string]any{"git": map[string]any{"auto_commit": map[string]any{
		"templates": map[string]any{"create": "CLI {{.Operation}} {{.ID}}"},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	preview, err := PreviewMessage(loaded, "create")
	if err != nil {
		t.Fatal(err)
	}
	if preview.Source != "cli" || preview.Template != "CLI {{.Operation}} {{.ID}}" || !strings.HasPrefix(preview.Message, "CLI create TSK-") {
		t.Fatalf("preview = %#v", preview)
	}
	defaultPreview, err := PreviewMessage(config.Default(), "update")
	if err != nil || defaultPreview.Source != "default" || !strings.HasPrefix(defaultPreview.Message, "tasking: update task") {
		t.Fatalf("default preview = %#v, %v", defaultPreview, err)
	}
}

func TestDefaultMessageTruncatesLongSubject(t *testing.T) {
	message := RenderDefaultMessage(MessageContext{
		Operation: "update", Kind: "task", ID: "TSK-01JEXAMPLE0000000000000", Title: strings.Repeat("д", 100),
	})
	subject, _, _ := strings.Cut(message, "\n")
	if len([]rune(subject)) != config.MaxCommitSubjectLength || !strings.HasSuffix(subject, "…") {
		t.Fatalf("truncated subject = %q (%d runes)", subject, len([]rune(subject)))
	}
}
