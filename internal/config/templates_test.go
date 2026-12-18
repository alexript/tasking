package config

import (
	"strings"
	"testing"
)

func TestMessageTemplateRenderingAndPreviewContext(t *testing.T) {
	context := PreviewMessageTemplateContext("create")
	message, err := RenderMessageTemplate("create", "tasking: {{.Operation}} {{.Kind}} {{.ID}} {{.Title}} ({{.Count}})", context)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(message, "tasking: create task") || !strings.Contains(message, "(2)") {
		t.Fatalf("rendered message = %q", message)
	}
	document := PreviewMessageTemplateContext("document.update")
	if document.Kind != "document" || !strings.HasPrefix(document.ID, "DOC-") {
		t.Fatalf("document preview = %#v", document)
	}
}

func TestMessageTemplateValidation(t *testing.T) {
	tests := []struct {
		name     string
		template string
	}{
		{name: "empty", template: " "},
		{name: "syntax", template: "{{.Operation"},
		{name: "unknown field", template: "{{.UnknownField}}"},
		{name: "empty render", template: "{{if false}}hidden{{end}}"},
		{name: "long subject", template: strings.Repeat("x", MaxCommitSubjectLength+1)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := ValidateMessageTemplate("create", test.template); err == nil {
				t.Fatal("invalid template was accepted")
			}
		})
	}
}

func TestGitTemplateValidatedBeforeSave(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	patch := map[string]any{"git": map[string]any{"auto_commit": map[string]any{
		"templates": map[string]any{"create": "{{.UnknownField}}"},
	}}}
	if _, err := Save(ScopeUser, "", patch); err == nil {
		t.Fatal("unknown template field was saved")
	}
}
