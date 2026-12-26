package service

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
)

type groupEventLog struct {
	mutex  sync.Mutex
	events []state.GroupEvent
}

func (log *groupEventLog) subscribe(t *testing.T) {
	t.Helper()

	unsubscribe := state.SubscribeGroupEvents(func(event state.GroupEvent) {
		log.mutex.Lock()
		defer log.mutex.Unlock()
		log.events = append(log.events, event)
	})
	t.Cleanup(unsubscribe)
}

func (log *groupEventLog) kinds() []state.GroupEventKind {
	log.mutex.Lock()
	defer log.mutex.Unlock()
	kinds := make([]state.GroupEventKind, 0, len(log.events))
	for _, event := range log.events {
		kinds = append(kinds, event.Kind)
	}
	return kinds
}

func groupsService(t *testing.T) (*Service, domain.ID, domain.ID) {
	t.Helper()

	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	service, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	first, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "First epic"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Second epic"})
	if err != nil {
		t.Fatal(err)
	}
	return service, first.ID, second.ID
}

func TestServiceCreateGroup(t *testing.T) {
	seven := int64(7)
	log := &groupEventLog{}
	log.subscribe(t)
	service, _, _ := groupsService(t)

	first, err := service.CreateGroup("  Исследование   мира  ", nil)
	if err != nil {
		t.Fatalf("CreateGroup(): %v", err)
	}
	if first.Name != "Исследование мира" || first.Position != 0 {
		t.Fatalf("CreateGroup() = %#v", first)
	}
	second, err := service.CreateGroup("другая", nil)
	if err != nil {
		t.Fatalf("CreateGroup(): %v", err)
	}
	if second.Position != 1 {
		t.Fatalf("second position = %d", second.Position)
	}
	explicit, err := service.CreateGroup("третья", &seven)
	if err != nil || explicit.Position != 7 {
		t.Fatalf("CreateGroup(explicit) = %#v, %v", explicit, err)
	}
	if _, err := service.CreateGroup("исследование мира", nil); !errors.Is(err, ErrGroupNameTaken) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := service.CreateGroup("   ", nil); err == nil {
		t.Fatal("CreateGroup() accepted empty name")
	}
	listing, err := service.UserGroups()
	if err != nil || len(listing.Groups) != 3 || len(listing.Memberships) != 0 {
		t.Fatalf("empty groups or default memberships = %#v, %v", listing, err)
	}
	kinds := log.kinds()
	if len(kinds) != 3 || kinds[0] != state.GroupEventCreated || kinds[2] != state.GroupEventCreated {
		t.Fatalf("events = %v", kinds)
	}
}

func TestServiceRenameGroup(t *testing.T) {
	log := &groupEventLog{}
	log.subscribe(t)
	service, _, _ := groupsService(t)

	group, err := service.CreateGroup("Research", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RenameGroup(group.ID, "  Research  "); err != nil {
		t.Fatalf("no-op rename: %v", err)
	}
	if len(log.kinds()) != 1 {
		t.Fatalf("no-op rename published events: %v", log.kinds())
	}
	if err := service.RenameGroup(group.ID, "Анализ"); err != nil {
		t.Fatalf("RenameGroup(): %v", err)
	}
	listing, err := service.UserGroups()
	if err != nil || len(listing.Groups) != 1 || listing.Groups[0].Name != "Анализ" {
		t.Fatalf("UserGroups() = %#v, %v", listing, err)
	}
	other, err := service.CreateGroup("Вторая", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = other
	if err := service.RenameGroup(group.ID, "вторая"); !errors.Is(err, ErrGroupNameTaken) {
		t.Fatalf("duplicate rename error = %v", err)
	}
	if err := service.RenameGroup("GRP-00000000000000000000000000", "новая"); !errors.Is(err, ErrGroupUnknown) {
		t.Fatalf("unknown rename error = %v", err)
	}
	if err := service.DeleteGroup(group.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.RenameGroup(group.ID, "ещё раз"); !errors.Is(err, ErrGroupDeleted) {
		t.Fatalf("deleted rename error = %v", err)
	}
}

func TestServiceDeleteAndRestoreGroup(t *testing.T) {
	log := &groupEventLog{}
	log.subscribe(t)
	service, epicID, _ := groupsService(t)

	group, err := service.CreateGroup("Research", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.AssignEpic(epicID, group.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteGroup(group.ID); err != nil {
		t.Fatalf("DeleteGroup(): %v", err)
	}
	if err := service.DeleteGroup(group.ID); err != nil {
		t.Fatalf("idempotent DeleteGroup(): %v", err)
	}
	listing, err := service.UserGroups()
	if err != nil {
		t.Fatal(err)
	}
	if len(listing.Groups) != 1 || listing.Groups[0].DeletedAt == nil {
		t.Fatalf("listing after delete = %#v", listing.Groups)
	}
	active := len(log.kinds())
	if err := service.RestoreGroup(group.ID); err != nil {
		t.Fatalf("RestoreGroup(): %v", err)
	}
	if err := service.RestoreGroup(group.ID); err != nil {
		t.Fatalf("idempotent RestoreGroup(): %v", err)
	}
	listing, err = service.UserGroups()
	if err != nil || len(listing.Groups) != 1 || listing.Groups[0].DeletedAt != nil {
		t.Fatalf("listing after restore = %#v, %v", listing.Groups, err)
	}
	memberships, err := storeMemberships(service)
	if err != nil || len(memberships) != 1 || memberships[0].DeletedAt != nil {
		t.Fatalf("memberships after restore = %#v, %v", memberships, err)
	}
	kinds := log.kinds()
	if len(kinds) != active+1 || kinds[len(kinds)-1] != state.GroupEventRestored {
		t.Fatalf("events = %v", kinds)
	}
}

func storeMemberships(service *Service) ([]state.EpicGroupMembership, error) {
	listing, err := service.UserGroups()
	if err != nil {
		return nil, err
	}
	return listing.Memberships, nil
}

func TestServiceAssignMoveUnassignEpic(t *testing.T) {
	log := &groupEventLog{}
	log.subscribe(t)
	service, firstEpic, secondEpic := groupsService(t)

	first, err := service.CreateGroup("First", nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateGroup("Second", nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := service.AssignEpic("EPI-00000000000000000000000000", first.ID); !errors.Is(err, ErrEpicUnknown) {
		t.Fatalf("unknown epic error = %v", err)
	}
	taskID, err := domain.NewID(domain.KindTask, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: firstEpic})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID}); err != nil {
		t.Fatal(err)
	}
	if err := service.AssignEpic(taskID, first.ID); !errors.Is(err, ErrEpicUnknown) {
		t.Fatalf("non-epic assign error = %v", err)
	}
	if err := service.AssignEpic(firstEpic, "GRP-00000000000000000000000000"); !errors.Is(err, ErrGroupUnknown) {
		t.Fatalf("unknown group error = %v", err)
	}

	if err := service.AssignEpic(firstEpic, first.ID); err != nil {
		t.Fatalf("AssignEpic(): %v", err)
	}
	if err := service.AssignEpic(firstEpic, first.ID); err != nil {
		t.Fatalf("idempotent AssignEpic(): %v", err)
	}
	if err := service.AssignEpic(firstEpic, second.ID); !errors.Is(err, ErrEpicAlreadyGrouped) {
		t.Fatalf("reassign error = %v", err)
	}

	if err := service.MoveEpic(firstEpic, second.ID); err != nil {
		t.Fatalf("MoveEpic(): %v", err)
	}
	if err := service.MoveEpic(firstEpic, second.ID); err != nil {
		t.Fatalf("idempotent MoveEpic(): %v", err)
	}
	memberships, err := storeMemberships(service)
	if err != nil {
		t.Fatal(err)
	}
	if len(memberships) != 2 {
		t.Fatalf("memberships = %#v", memberships)
	}
	active := 0
	for _, membership := range memberships {
		if membership.DeletedAt == nil {
			active++
			if membership.GroupID != second.ID {
				t.Fatalf("active membership = %#v", membership)
			}
		}
	}
	if active != 1 {
		t.Fatalf("active memberships = %d", active)
	}

	if err := service.UnassignEpic(firstEpic); err != nil {
		t.Fatalf("UnassignEpic(): %v", err)
	}
	if err := service.UnassignEpic(firstEpic); err != nil {
		t.Fatalf("idempotent UnassignEpic(): %v", err)
	}
	memberships, err = storeMemberships(service)
	if err != nil || len(memberships) != 2 {
		t.Fatalf("memberships after unassign = %#v, %v", memberships, err)
	}

	if err := service.DeleteGroup(first.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.AssignEpic(secondEpic, first.ID); !errors.Is(err, ErrGroupDeleted) {
		t.Fatalf("assign to deleted group error = %v", err)
	}

	if err := service.Delete(t.Context(), secondEpic); err != nil {
		t.Fatal(err)
	}
	if err := service.AssignEpic(secondEpic, second.ID); !errors.Is(err, ErrEpicDeleted) {
		t.Fatalf("deleted epic assign error = %v", err)
	}
	if err := service.UnassignEpic(secondEpic); !errors.Is(err, ErrEpicDeleted) {
		t.Fatalf("deleted epic unassign error = %v", err)
	}

	kinds := log.kinds()
	want := []state.GroupEventKind{
		state.GroupEventCreated, state.GroupEventCreated,
		state.GroupEventAssigned, state.GroupEventMoved, state.GroupEventUnassigned,
		state.GroupEventDeleted,
	}
	if len(kinds) != len(want) {
		t.Fatalf("events = %v, want %v", kinds, want)
	}
	for index := range want {
		if kinds[index] != want[index] {
			t.Fatalf("events = %v, want %v", kinds, want)
		}
	}
}

func TestServiceGroupOperationsAreProjectScoped(t *testing.T) {
	service, epicID, _ := groupsService(t)

	group, err := service.CreateGroup("Research", nil)
	if err != nil {
		t.Fatal(err)
	}
	listing, err := service.UserGroups()
	if err != nil || len(listing.Memberships) != 0 {
		t.Fatalf("new epics are not ungrouped by default: %#v, %v", listing.Memberships, err)
	}
	stateDirectory := state.NewGroupStore().GroupsDirectory()
	if want := filepath.Join(os.Getenv("XDG_STATE_HOME"), "tasking", "groups"); stateDirectory != want {
		t.Fatalf("group state directory = %q, want %q", stateDirectory, want)
	}
	if _, err := os.Stat(filepath.Join(stateDirectory, "groups", string(group.ID)+".json")); err != nil {
		t.Fatalf("group is not stored in XDG state: %v", err)
	}
	if err := service.AssignEpic(epicID, group.ID); err != nil {
		t.Fatal(err)
	}
	entities := service.Entities()
	for _, entity := range entities {
		if entity.Kind == domain.KindEpic && entity.Description != "" {
			t.Fatalf("epic description changed: %q", entity.Description)
		}
	}
	if len(entities) != 2 {
		t.Fatalf("entities = %d", len(entities))
	}
	entitiesVersion, err := service.Version(epicID)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.MoveEpic(epicID, group.ID); err != nil {
		t.Fatal(err)
	}
	afterMove, err := service.Version(epicID)
	if err != nil || afterMove != entitiesVersion {
		t.Fatalf("entity version changed by group operations: %v -> %v, %v", entitiesVersion, afterMove, err)
	}
	membershipPath := filepath.Join(stateDirectory, "memberships", state.ProjectHash(service.Root())+".json")
	if _, err := os.Stat(membershipPath); err != nil {
		t.Fatalf("memberships are not stored in XDG state: %v", err)
	}
	if _, err := os.Stat(filepath.Join(service.Root(), storage.ProjectDirName, "groups")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("project contains user group state: %v", err)
	}
}
