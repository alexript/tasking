package service

import (
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/state"
)

func TestServiceGroupStoreOverrideIsolatesAndRestoresDefault(t *testing.T) {
	host := newTestService(t)
	createdHost, err := host.CreateGroup("Host group", nil)
	if err != nil {
		t.Fatal(err)
	}

	isolatedDir := filepath.Join(t.TempDir(), "groups")
	overrideStore := state.NewGroupStoreAt(isolatedDir)
	host.SetGroupStore(overrideStore)

	listing, err := host.UserGroups()
	if err != nil {
		t.Fatal(err)
	}
	if len(listing.Groups) != 0 {
		t.Fatalf("overridden store leaked default groups: %+v", listing.Groups)
	}
	isolatedGroup, err := host.CreateGroup("Isolated group", nil)
	if err != nil {
		t.Fatal(err)
	}
	if overrideStore.GroupsDirectory() != isolatedDir {
		t.Fatalf("store directory = %q, want %q", overrideStore.GroupsDirectory(), isolatedDir)
	}

	host.SetGroupStore(nil)
	listing, err = host.UserGroups()
	if err != nil {
		t.Fatal(err)
	}
	if len(listing.Groups) != 1 || listing.Groups[0].ID != createdHost.ID {
		t.Fatalf("nil store did not restore default host store: %+v", listing.Groups)
	}
	for _, g := range listing.Groups {
		if g.ID == isolatedGroup.ID {
			t.Fatal("isolated group leaked into default store")
		}
	}
}
