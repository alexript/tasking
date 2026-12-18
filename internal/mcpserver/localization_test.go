package mcpserver

import (
	"errors"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
)

func TestLocalizedErrorsPreserveMachineCodes(t *testing.T) {
	locale := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(locale) })
	if err := l10n.SetLocale("ru-RU"); err != nil {
		t.Fatal(err)
	}
	err := domain.WithEntityID("TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV", domain.ErrEntityBlocked)
	structured := classifyError(err)
	if structured.Code != "entity_blocked" || structured.EntityID != "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV" {
		t.Fatalf("structured error = %#v", structured)
	}
	if !strings.Contains(structured.Message, "незавершённые зависимости") || !errors.Is(err, domain.ErrEntityBlocked) {
		t.Fatalf("localized error = %q", structured.Message)
	}
	if structured.Violations[0].Rule != "entity_blocked" {
		t.Fatalf("violation = %#v", structured.Violations[0])
	}
}
