package tui

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/ux"
)

func TestUXSnapshotPagesFocusAndDeterminism(t *testing.T) {
	fixture := testUXFixture()
	fixture.Entities[0].Title = "Вселенная 🚀"
	driver, err := StartUXDriver(context.Background(), fixture, UXDriverOptions{Width: 120, Height: 40})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = driver.Close(context.Background()) })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	main := takeUXSnapshot(t, driver, ctx)
	if main.Page != "main" || main.State.Mode != "main" || main.FocusControlID != "main.entities" || !strings.Contains(main.Text, "Вселенная 🚀") {
		t.Fatalf("main snapshot = %#v", main)
	}
	if main.Status.Text == "" || len(main.Bindings) == 0 || main.State.EntityCount != 2 {
		t.Fatalf("main metadata = %#v", main)
	}
	firstJSON, _ := json.Marshal(main)
	secondJSON, _ := json.Marshal(takeUXSnapshot(t, driver, ctx))
	if string(firstJSON) != string(secondJSON) {
		t.Fatal("unchanged screen produced different snapshots")
	}

	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	form := takeUXSnapshot(t, driver, ctx)
	if form.Page != "entity-form" || !form.State.Dirty || form.FocusControlID == "" {
		t.Fatalf("form snapshot = %#v", form)
	}
	for _, binding := range form.Bindings {
		if binding.Enabled && !strings.HasPrefix(binding.ID, "form.") && !strings.HasPrefix(binding.ID, "editing.") {
			t.Fatalf("global binding %s reported enabled inside form", binding.ID)
		}
	}
	requireControls(t, form.Controls, "entity-form.kind", "entity-form.title", "entity-form.save")
	for _, control := range form.Controls {
		if strings.HasPrefix(control.ControlID, "main.") && control.Visible {
			t.Fatalf("covered control is visible: %#v", control)
		}
		if control.Style.Foreground != "" || control.Style.Background != "" {
			t.Fatalf("theme-specific style leaked into snapshot: %#v", control.Style)
		}
	}

	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Escape"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "/"}})
	if snapshot := takeUXSnapshot(t, driver, ctx); snapshot.Page != "search" {
		t.Fatalf("search page = %q", snapshot.Page)
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Escape"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "s"}})
	if snapshot := takeUXSnapshot(t, driver, ctx); snapshot.Page != "settings" {
		t.Fatalf("settings page = %q", snapshot.Page)
	}
}

func TestUXSnapshotNarrowTerminal(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Resize: &ux.ResizeAction{Width: 80, Height: 24}})
	snapshot := takeUXSnapshot(t, driver, ctx)
	if snapshot.Width != 80 || snapshot.Height != 24 || len(strings.Split(snapshot.Text, "\n")) != 24 {
		t.Fatalf("narrow snapshot dimensions = %#v", snapshot)
	}
	if snapshot.FocusControlID == "" {
		t.Fatal("narrow snapshot lost focus")
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Resize: &ux.ResizeAction{Width: 80, Height: 10}})
	form := takeUXSnapshot(t, driver, ctx)
	hidden := 0
	for _, control := range form.Controls {
		if strings.HasPrefix(control.ControlID, "entity-form.") && !control.Visible {
			hidden++
		}
	}
	if hidden == 0 {
		t.Fatal("clipped form controls were all reported visible")
	}
}

func takeUXSnapshot(t *testing.T, driver *UXDriver, ctx context.Context) ux.UXSnapshot {
	t.Helper()

	snapshot, err := driver.Snapshot(ctx)
	if err != nil {
		t.Fatalf("Snapshot(): %v", err)
	}
	return snapshot
}
