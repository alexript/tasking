package tui

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

func TestUXSessionGroupStoreDoesNotLeakHostXDGGroups(t *testing.T) {
	hostState := t.TempDir()
	t.Setenv("XDG_STATE_HOME", hostState)
	hostRoot := t.TempDir()
	if _, err := storage.Initialize(hostRoot); err != nil {
		t.Fatal(err)
	}
	hostService, err := service.Open(hostRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Research renamed renamed", "Research"} {
		if _, err := hostService.CreateGroup(name, nil); err != nil {
			t.Fatalf("seed host group %q: %v", name, err)
		}
	}

	fixture := ux.Fixture{
		Version: ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{
			{ID: "epic", Kind: "epic", Title: "UX isolated group epic"},
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	driver, err := StartUXDriver(ctx, fixture, UXDriverOptions{Width: 120, Height: 40, Locale: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	uxRoot := driver.App.Service.Root()
	t.Cleanup(func() { _ = driver.Close(context.Background()) })

	listing, err := driver.App.Service.UserGroups()
	if err != nil {
		t.Fatal(err)
	}
	if len(listing.Groups) != 0 || len(listing.Memberships) != 0 {
		t.Fatalf("host groups leaked into UX session: %+v", listing)
	}
	snapshot := takeUXSnapshot(t, driver, ctx)
	if strings.Contains(snapshot.Text, "Research renamed renamed") || strings.Contains(snapshot.Text, "Research ·") {
		t.Fatalf("host group sections rendered in UX tree:\n%s", snapshot.Text)
	}
	if !strings.Contains(snapshot.Text, "UX isolated group epic") {
		t.Fatalf("fixture epic missing from UX tree:\n%s", snapshot.Text)
	}

	epicID, ok := driver.App.UXEntityID("epic")
	if !ok {
		t.Fatal("fixture epic ID missing")
	}
	created, err := driver.App.Service.CreateGroup("UX local group", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.App.Service.AssignEpic(epicID, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := driver.Perform(ctx, ux.Action{Restart: &ux.RestartAction{}}); err != nil {
		t.Fatalf("UX restart action: %v", err)
	}

	afterRestart, err := driver.App.Service.UserGroups()
	if err != nil {
		t.Fatal(err)
	}
	if len(afterRestart.Groups) != 1 || afterRestart.Groups[0].Name != "UX local group" {
		t.Fatalf("UX group lost after restart: %+v", afterRestart.Groups)
	}
	activeMemberships := 0
	for _, m := range afterRestart.Memberships {
		if m.DeletedAt == nil {
			activeMemberships++
		}
	}
	if activeMemberships != 1 {
		t.Fatalf("active memberships after restart = %d, want 1", activeMemberships)
	}

	hostGroups, err := state.NewGroupStore().LoadGroups()
	if err != nil {
		t.Fatal(err)
	}
	if len(hostGroups) != 2 {
		t.Fatalf("host default group store was modified by UX session: %+v", hostGroups)
	}
	for _, g := range hostGroups {
		if g.Name == "UX local group" {
			t.Fatal("UX-created group was written to host group store")
		}
	}

	if err := driver.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(uxRoot); !os.IsNotExist(err) {
		t.Fatalf("UX temporary root was not removed on close: %v", err)
	}
	if _, err := os.Stat(state.Path(uxRoot)); !os.IsNotExist(err) {
		t.Fatalf("UX session state file left in XDG state after close: %v", err)
	}
}
