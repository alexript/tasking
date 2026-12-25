package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/ux"
)

func TestDependencyEditorTypingViaDriverNeverTriggersShortcuts(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	_ = l10n.SetLocale("en-US")
	fixture := ux.Fixture{
		Version: ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{
			{ID: "epic", Kind: "epic", Title: "Epic", State: "open", Priority: 10},
			{ID: "story", Kind: "story", Title: "Story", ParentID: "epic", State: "open", Priority: 20},
			{ID: "work", Kind: "task", Title: "Work task", ParentID: "story", State: "blocked", Priority: 20, DependsOn: []string{"existing"}},
			{ID: "existing", Kind: "task", Title: "Existing dependency", ParentID: "story", State: "ready", Priority: 20},
			{ID: "direct", Kind: "task", Title: "Direct task", ParentID: "story", State: "ready", Priority: 20},
		},
	}
	driver, err := StartUXDriver(context.Background(), fixture, UXDriverOptions{Width: 120, Height: 40})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = driver.Close(context.Background()) })
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	down := ux.Action{Key: &ux.KeyAction{Key: "Down"}}
	performUXAction(t, driver, ctx, down)
	performUXAction(t, driver, ctx, down)
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "D"}})
	performUXAction(t, driver, ctx, down) // focus candidates
	click := func(x, y int) {
		t.Helper()
		performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{X: x, Y: y}})
	}
	click(5, 5)  // click Work task candidate: rejected self-dependency, editor stays open
	click(20, 1) // pointer back on the fuzzy search input
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "direct"}})
	snapshot := takeUXSnapshot(t, driver, ctx)
	if !strings.Contains(snapshot.Text, "Fuzzy: direct") {
		t.Fatalf("query typed incompletely; screen:\n%s", snapshot.Text)
	}
	if !strings.Contains(snapshot.Text, "Existing dependency") {
		t.Fatalf("existing dependency lost while typing; screen:\n%s", snapshot.Text)
	}
}
