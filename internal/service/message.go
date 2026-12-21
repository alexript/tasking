package service

import (
	"fmt"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/storage"
)

type MessageContext = config.MessageTemplateContext

func MessageContextFromChangeSet(changes storage.ChangeSet) MessageContext {
	context := MessageContext{
		Operation: changes.Operation,
		Count:     len(changes.Changes),
		Resources: append([]string(nil), changes.Resources...),
	}
	for _, id := range changes.Entities {
		context.EntityIDs = append(context.EntityIDs, string(id))
	}
	for _, id := range changes.Documents {
		context.DocumentIDs = append(context.DocumentIDs, string(id))
	}
	for _, change := range changes.Changes {
		context.Paths = append(context.Paths, change.Path)
	}
	sort.Strings(context.EntityIDs)
	sort.Strings(context.DocumentIDs)
	sort.Strings(context.Resources)
	sort.Strings(context.Paths)
	context.ChangeSummary = changeSummary(changes.Changes)
	if changes.Subject != nil {
		context.Kind = string(changes.Subject.Kind)
		context.ID = changes.Subject.ID
		context.Title = changes.Subject.Title
		if changes.Subject.EntityID != "" {
			context.EntityIDs = append(context.EntityIDs, string(changes.Subject.EntityID))
			sort.Strings(context.EntityIDs)
		}
		if context.Kind == "" && strings.HasPrefix(changes.Subject.ID, "DOC-") {
			context.Kind = "document"
		}
	}
	return context
}

func DefaultTemplate(operation string) string {
	switch operation {
	case "create", "update", "move", "complete", "reopen", "delete", "restore":
		return "tasking: " + operation + " {{.Kind}} {{.ID}} {{.Title}}"
	case "dependencies", "set_dependencies":
		return "tasking: dependencies {{.Kind}} {{.ID}} {{.Title}}"
	case "link_related", "unlink_related":
		return "tasking: " + operation + " {{.Kind}} {{.ID}} {{.Title}}"
	case "document.create", "document_create":
		return "tasking: create document {{.ID}} {{.Title}}"
	case "document.update", "document_update":
		return "tasking: update document {{.ID}} {{.Title}}"
	case "document.delete", "document_delete":
		return "tasking: delete document {{.ID}} {{.Title}}"
	case "document.restore", "document_restore":
		return "tasking: restore document {{.ID}} {{.Title}}"
	case "config", "configuration":
		return "tasking: update project configuration"
	default:
		return "tasking: {{.Operation}} {{.Count}} resources"
	}
}

func RenderMessage(context MessageContext, overrides map[string]string) (string, error) {
	if override, exists := overrides[context.Operation]; exists {
		subject, err := config.RenderMessageTemplate(context.Operation, override, context)
		if err != nil {
			return "", err
		}
		return subject + "\n\n" + StructuredMessageBody(context), nil
	}
	return RenderDefaultMessage(context), nil
}

type MessagePreview struct {
	Operation string
	Source    string
	Template  string
	Message   string
}

func PreviewMessage(cfg *config.Config, operation string) (MessagePreview, error) {
	settings, err := cfg.GitAutoCommit()
	if err != nil {
		return MessagePreview{}, err
	}
	text := DefaultTemplate(operation)
	source := "default"
	if override, exists := settings.Templates[operation]; exists {
		text = override
		source = cfg.Source("git.auto_commit.templates." + operation)
	}
	context := config.PreviewMessageTemplateContext(operation)
	message, err := RenderMessage(context, map[string]string{operation: text})
	if err != nil {
		return MessagePreview{}, err
	}
	return MessagePreview{Operation: operation, Source: source, Template: text, Message: message}, nil
}

func RenderDefaultMessage(context MessageContext) string {
	subject := limitDefaultSubject(defaultSubject(context))
	return subject + "\n\n" + StructuredMessageBody(context)
}

func limitDefaultSubject(subject string) string {
	runes := []rune(subject)
	if len(runes) <= config.MaxCommitSubjectLength {
		return subject
	}
	return string(runes[:config.MaxCommitSubjectLength-1]) + "…"
}

func StructuredMessageBody(context MessageContext) string {
	var body strings.Builder
	fmt.Fprintf(&body, "Operation: %s\n", context.Operation)
	writeMessageIDs(&body, "Entities", context.EntityIDs)
	writeMessageIDs(&body, "Documents", context.DocumentIDs)
	writeMessageIDs(&body, "Resources", context.Resources)
	if context.ChangeSummary != "" {
		fmt.Fprintf(&body, "Changes: %s\n", context.ChangeSummary)
	}
	body.WriteString("Paths:")
	for _, path := range context.Paths {
		body.WriteString("\n  - ")
		body.WriteString(path)
	}
	return body.String()
}

func defaultSubject(context MessageContext) string {
	operation := context.Operation
	kind := strings.Join(strings.Fields(context.Kind), " ")
	id := strings.Join(strings.Fields(context.ID), " ")
	title := strings.Join(strings.Fields(context.Title), " ")
	switch operation {
	case "create", "update", "move", "complete", "reopen", "delete", "restore":
		return fmt.Sprintf("tasking: %s %s %s %s", operation, kind, id, title)
	case "dependencies", "set_dependencies":
		return fmt.Sprintf("tasking: dependencies %s %s %s", kind, id, title)
	case "document.create", "document_create":
		return fmt.Sprintf("tasking: create document %s %s", id, title)
	case "document.update", "document_update":
		return fmt.Sprintf("tasking: update document %s %s", id, title)
	case "document.delete", "document_delete":
		return fmt.Sprintf("tasking: delete document %s %s", id, title)
	case "document.restore", "document_restore":
		return fmt.Sprintf("tasking: restore document %s %s", id, title)
	case "config", "configuration":
		return "tasking: update project configuration"
	default:
		return fmt.Sprintf("tasking: %s %d resources", operation, context.Count)
	}
}

func changeSummary(changes []storage.ResourceChange) string {
	counts := map[storage.ChangeKind]int{}
	for _, change := range changes {
		counts[change.Kind]++
	}
	parts := []string{}
	for _, kind := range []storage.ChangeKind{storage.ChangeAdded, storage.ChangeModified, storage.ChangeRemoved} {
		if counts[kind] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", counts[kind], kind))
		}
	}
	return strings.Join(parts, ", ")
}

func writeMessageIDs(body *strings.Builder, label string, ids []string) {
	if len(ids) == 0 {
		return
	}
	fmt.Fprintf(body, "%s:", label)
	for _, id := range ids {
		body.WriteString("\n  - ")
		body.WriteString(id)
	}
	body.WriteByte('\n')
}
