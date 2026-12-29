package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
)

func newHintsRegistry(t *testing.T) (*ActionRegistry, *bool) {
	t.Helper()
	available := true
	registry := NewActionRegistry()
	if err := registry.Register(Action{
		ID:    ActionQuit,
		Label: l10n.Tr("tui.quit"),
		Keys:  []KeyBinding{{Key: tcell.KeyCtrlQ}},
		Run:   func() {},
		Available: func() bool {
			return available
		},
	}); err != nil {
		t.Fatal(err)
	}
	return registry, &available
}

func TestHintsCacheReusesAndInvalidates(t *testing.T) {
	registry, available := newHintsRegistry(t)
	first := registry.Hints()
	second := registry.Hints()
	if first == "" || first != second {
		t.Fatalf("hints = %q then %q", first, second)
	}
	cached, ok := registry.hints["main"]
	if !ok || cached.text != first {
		t.Fatal("hints were not cached per page")
	}

	*available = false
	hidden := registry.Hints()
	if strings.Contains(hidden, l10n.Tr("tui.quit")) {
		t.Fatalf("availability change did not refresh hints: %q", hidden)
	}
	if registry.Hints() != hidden {
		t.Fatal("repeated call after availability change is unstable")
	}

	*available = true
	if registry.Hints() != first {
		t.Fatal("restoring availability did not restore hints")
	}
}

func TestHintsCacheInvalidatedByRegistryMutations(t *testing.T) {
	registry, _ := newHintsRegistry(t)
	before := registry.Hints()
	registry.SetLabel(ActionQuit, "Leave")
	afterLabel := registry.Hints()
	if afterLabel == before {
		t.Fatal("label change did not invalidate the hint cache")
	}

	registry.SetShowIcons(true)
	afterIcons := registry.Hints()
	if afterIcons == afterLabel {
		t.Fatal("icon mode change did not invalidate the hint cache")
	}

	if err := registry.RegisterScreenBindings([]ScreenBinding{{
		ID:    "test.extra",
		Label: "Extra",
		Keys:  []KeyBinding{{Key: tcell.KeyF8}},
		Pages: []string{"main"},
		Available: func() bool {
			return true
		},
	}}); err != nil {
		t.Fatal(err)
	}
	afterBinding := registry.Hints()
	if !strings.Contains(afterBinding, "Extra") {
		t.Fatalf("screen binding missing after registration: %q", afterBinding)
	}
}

func TestHintsCachePerFrontPage(t *testing.T) {
	registry, _ := newHintsRegistry(t)
	if err := registry.RegisterScreenBindings([]ScreenBinding{{
		ID:    "test.overlay",
		Label: "Overlay key",
		Keys:  []KeyBinding{{Key: tcell.KeyF5}},
		Pages: []string{"settings"},
		Available: func() bool {
			return true
		},
	}}); err != nil {
		t.Fatal(err)
	}
	main := registry.Hints()
	overlay := registry.HintsFor("settings")
	if main == "" || overlay == "" {
		t.Fatalf("hints empty: main %q overlay %q", main, overlay)
	}
	if strings.Contains(overlay, l10n.Tr("tui.quit")) && !strings.Contains(main, l10n.Tr("tui.quit")) {
		t.Fatal("main-only action leaked into the overlay page")
	}
	if !strings.Contains(overlay, "Overlay key") {
		t.Fatalf("overlay binding missing from overlay hints: %q", overlay)
	}
	if registry.hints["main"].text != main || registry.hints["settings"].text != overlay {
		t.Fatal("per-page hints were not cached separately")
	}
}
