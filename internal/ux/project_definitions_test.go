package ux_test

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/alexript/tasking/internal/tui"
	"github.com/alexript/tasking/internal/ux"
)

func TestProjectPersonasAndScenarios(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	personas, err := ux.LoadPersonas(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := personaIDs(personas), []string{"customer-relations-analyst", "engineering-manager", "experienced", "newcomer", "project-architect", "software-engineer", "ui-designer"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("persona IDs = %#v, want %#v", got, want)
	}
	scenarios, err := ux.LoadScenarios(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := scenarioIDs(scenarios), []string{"agent-entity-context", "agent-permissions", "agent-pick-work", "agent-project-selection", "agent-reconnect", "agent-stream-cancel", "change-theme", "complete-reopen-hierarchy", "create-first-task", "delete-confirm-cancel", "dependencies-edit", "dependencies-validation", "dependency-readiness", "details-markdown", "diagnostics-invalid-recovery", "diagnostics-valid", "documents-list-empty", "documents-markdown-view", "external-update-conflict", "find-and-edit-task", "grouping-experienced", "grouping-newcomer", "move-entity", "ready-work-empty-refresh", "ready-work-ranking", "regression-plan-experienced", "regression-plan-newcomer", "responsive-resize", "search-date-filters", "search-deleted-empty", "search-entity-filters", "search-fuzzy-unicode", "search-group-sort", "session-state-restart", "settings-display", "settings-keybindings", "settings-locales", "settings-sources-defaults", "trash-restore", "tree-layout-scrolling", "tree-navigation"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("scenario IDs = %#v, want %#v", got, want)
	}
	for _, persona := range personas {
		if err := persona.Validate(); err != nil || persona.Version != ux.CurrentPersonaVersion {
			t.Fatalf("persona %s = %#v, %v", persona.ID, persona, err)
		}
	}
	for _, scenario := range scenarios {
		if err := scenario.Validate(); err != nil || scenario.Version < ux.CurrentScenarioVersion || scenario.Fixture.Version != ux.CurrentFixtureVersion {
			t.Fatalf("scenario %s validation = %v", scenario.ID, err)
		}
		if len(scenario.SuccessCriteria) == 0 {
			t.Fatalf("scenario %s has no success criteria", scenario.ID)
		}
	}
}

func TestProjectScenariosRunAtSupportedSizes(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	scenarios, err := ux.LoadScenarios(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range scenarios {
		for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
			t.Run(scenario.ID, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				driver, err := tui.StartUXDriver(ctx, scenario.Fixture, tui.UXDriverOptions{Width: size.width, Height: size.height})
				if err != nil {
					t.Fatal(err)
				}
				snapshot, err := driver.Snapshot(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				if snapshot.Width != size.width || snapshot.Height != size.height {
					t.Fatalf("snapshot size = %dx%d", snapshot.Width, snapshot.Height)
				}
				wantEntities := len(scenario.Fixture.Entities)
				if snapshot.State.EntityCount != wantEntities {
					t.Fatalf("fixture entities = %d, want %d", snapshot.State.EntityCount, wantEntities)
				}
				if err := driver.Close(t.Context()); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func personaIDs(personas []ux.Persona) []string {
	ids := make([]string, len(personas))
	for index, persona := range personas {
		ids[index] = persona.ID
	}
	return ids
}

func scenarioIDs(scenarios []ux.Scenario) []string {
	ids := make([]string, len(scenarios))
	for index, scenario := range scenarios {
		ids[index] = scenario.ID
	}
	return ids
}
