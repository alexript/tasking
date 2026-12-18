package domain

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/oklog/ulid/v2"
)

type DocumentID string

type Document struct {
	ID        DocumentID
	Title     string
	EntityID  ID
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

var ErrDocumentNotFound error = l10n.Message("domain.document_not_found")
var ErrInvalidDocument error = l10n.Message("domain.invalid_document")

func NewDocument(title string, entityID ID, now time.Time) (*Document, error) {
	value, err := ulid.New(ulid.Timestamp(now), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", l10n.Tr("domain.generate_id"), err)
	}
	document := &Document{ID: DocumentID("DOC-" + value.String()), Title: strings.TrimSpace(title), EntityID: entityID, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}
	if err := document.Validate(); err != nil {
		return nil, err
	}
	return document, nil
}

func (d *Document) Validate() error {
	if d == nil {
		return fmt.Errorf("%w: %s", ErrInvalidDocument, l10n.Tr("domain.nil_document"))
	}
	if !strings.HasPrefix(string(d.ID), "DOC-") {
		return fmt.Errorf("%w: %s", ErrInvalidDocument, l10n.Tr("domain.invalid_document_id", d.ID))
	}
	if _, err := ulid.Parse(strings.TrimPrefix(string(d.ID), "DOC-")); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidDocument, l10n.Tr("domain.invalid_document_id", d.ID))
	}
	if strings.TrimSpace(d.Title) == "" || d.EntityID == "" {
		return fmt.Errorf("%w: %s", ErrInvalidDocument, l10n.Tr("domain.document_fields_required"))
	}
	return nil
}

func (d *Document) Clone() *Document {
	if d == nil {
		return nil
	}
	clone := *d
	if d.DeletedAt != nil {
		value := *d.DeletedAt
		clone.DeletedAt = &value
	}
	return &clone
}
