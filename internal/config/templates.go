package config

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"text/template"
	"unicode/utf8"
)

const MaxCommitSubjectLength = 72

type MessageTemplateContext struct {
	Operation     string
	Kind          string
	ID            string
	Title         string
	Paths         []string
	Count         int
	ChangeSummary string
	EntityIDs     []string
	DocumentIDs   []string
	Resources     []string
}

func PreviewMessageTemplateContext(operation string) MessageTemplateContext {
	kind, id, title := "task", "TSK-01JEXAMPLE0000000000000", "Example task"
	if strings.HasPrefix(operation, "document.") || strings.HasPrefix(operation, "document_") {
		kind, id, title = "document", "DOC-01JEXAMPLE0000000000000", "Example document"
	}
	return MessageTemplateContext{
		Operation: operation, Kind: kind, ID: id, Title: title,
		Paths: []string{".tasking/entities/TSK-01JEXAMPLE0000000000000.md", ".tasking/documents/DOC-01JEXAMPLE0000000000000.md"},
		Count: 2, ChangeSummary: "1 added, 1 modified", EntityIDs: []string{id}, Resources: []string{"example_key"},
	}
}

func ValidateMessageTemplate(operation, text string) error {
	_, err := RenderMessageTemplate(operation, text, PreviewMessageTemplateContext(operation))
	return err
}

func RenderMessageTemplate(operation, text string, context MessageTemplateContext) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", errors.New("commit message template must not be empty")
	}
	parsed, err := template.New("commit-message").Option("missingkey=error").Parse(text)
	if err != nil {
		return "", fmt.Errorf("parse commit message template: %w", err)
	}
	var output bytes.Buffer
	if err := parsed.Execute(&output, context); err != nil {
		return "", fmt.Errorf("render commit message template: %w", err)
	}
	message := strings.TrimSpace(output.String())
	if message == "" {
		return "", errors.New("commit message template rendered an empty message")
	}
	subject, _, _ := strings.Cut(message, "\n")
	if utf8.RuneCountInString(subject) > MaxCommitSubjectLength {
		return "", fmt.Errorf("commit message subject exceeds %d characters", MaxCommitSubjectLength)
	}
	return message, nil
}
