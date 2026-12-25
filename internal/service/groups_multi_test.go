package service

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
)

func multiProjectServices(t *testing.T) (*Service, *Service, string, string) {
	t.Helper()

	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	rootA := filepath.Join(t.TempDir(), "project-a")
	rootB := filepath.Join(t.TempDir(), "project-b")
	for _, root := range []string{rootA, rootB} {
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := storage.Initialize(root); err != nil {
			t.Fatal(err)
		}
	}
	serviceA, err := Open(rootA)
	if err != nil {
		t.Fatal(err)
	}
	serviceB, err := Open(rootB)
	if err != nil {
		t.Fatal(err)
	}
	return serviceA, serviceB, rootA, rootB
}

func TestUserGroupsShareGroupDefinitionsAcrossProjects(t *testing.T) {
	serviceA, serviceB, _, _ := multiProjectServices(t)

	group, err := serviceA.CreateGroup("Research", nil)
	if err != nil {
		t.Fatalf("CreateGroup(): %v", err)
	}
	listingB, err := serviceB.UserGroups()
	if err != nil || len(listingB.Groups) != 1 || listingB.Groups[0].ID != group.ID {
		t.Fatalf("UserGroups(B) = %#v, %v", listingB.Groups, err)
	}

	epicA, err := serviceA.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic A"})
	if err != nil {
		t.Fatal(err)
	}
	epicB, err := serviceB.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic B"})
	if err != nil {
		t.Fatal(err)
	}
	if err := serviceA.AssignEpic(epicA.ID, group.ID); err != nil {
		t.Fatal(err)
	}
	if err := serviceB.AssignEpic(epicB.ID, group.ID); err != nil {
		t.Fatal(err)
	}

	membershipsA, err := storeMemberships(serviceA)
	if err != nil || len(membershipsA) != 1 || membershipsA[0].EpicID != epicA.ID {
		t.Fatalf("memberships(A) = %#v, %v", membershipsA, err)
	}
	membershipsB, err := storeMemberships(serviceB)
	if err != nil || len(membershipsB) != 1 || membershipsB[0].EpicID != epicB.ID {
		t.Fatalf("memberships(B) = %#v, %v", membershipsB, err)
	}
	if membershipsA[0].ProjectHash == membershipsB[0].ProjectHash {
		t.Fatal("projects share one membership file")
	}

	if err := serviceA.RenameGroup(group.ID, "Анализ"); err != nil {
		t.Fatal(err)
	}
	listingA, err := serviceA.UserGroups()
	if err != nil || listingA.Groups[0].Name != "Анализ" {
		t.Fatalf("groups(A) after rename = %#v, %v", listingA.Groups, err)
	}
	listingB, err = serviceB.UserGroups()
	if err != nil || listingB.Groups[0].Name != "Анализ" {
		t.Fatalf("groups(B) after rename = %#v, %v", listingB.Groups, err)
	}
}

func TestUserGroupsReloadAfterExternalChange(t *testing.T) {
	serviceA, serviceB, _, _ := multiProjectServices(t)

	group, err := serviceA.CreateGroup("Research", nil)
	if err != nil {
		t.Fatal(err)
	}
	store := state.NewGroupStore()
	loaded, err := store.LoadGroup(group.ID)
	if err != nil {
		t.Fatal(err)
	}
	loaded.Name = "Внешнее имя"
	loaded.UpdatedAt = loaded.UpdatedAt.Add(time.Minute)
	if err := store.SaveGroup(loaded, nil); err != nil {
		t.Fatal(err)
	}
	listingA, err := serviceA.UserGroups()
	if err != nil || listingA.Groups[0].Name != "Внешнее имя" {
		t.Fatalf("groups(A) after external change = %#v, %v", listingA.Groups, err)
	}
	listingB, err := serviceB.UserGroups()
	if err != nil || listingB.Groups[0].Name != "Внешнее имя" {
		t.Fatalf("groups(B) after external change = %#v, %v", listingB.Groups, err)
	}
}

func TestUserGroupsRestartKeepsState(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	service, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	group, err := service.CreateGroup("Research", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.AssignEpic(epic.ID, group.ID); err != nil {
		t.Fatal(err)
	}

	restarted, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	listing, err := restarted.UserGroups()
	if err != nil || len(listing.Groups) != 1 || listing.Groups[0].ID != group.ID {
		t.Fatalf("groups after restart = %#v, %v", listing.Groups, err)
	}
	if len(listing.Memberships) != 1 || listing.Memberships[0].EpicID != epic.ID {
		t.Fatalf("memberships after restart = %#v", listing.Memberships)
	}
}

func TestUserGroupsDeletedEpicKeepsMembershipHistory(t *testing.T) {
	serviceA, _, _, _ := multiProjectServices(t)

	epic, err := serviceA.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	group, err := serviceA.CreateGroup("Research", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := serviceA.AssignEpic(epic.ID, group.ID); err != nil {
		t.Fatal(err)
	}
	if err := serviceA.Delete(t.Context(), epic.ID); err != nil {
		t.Fatal(err)
	}
	memberships, err := storeMemberships(serviceA)
	if err != nil || len(memberships) != 1 || memberships[0].DeletedAt != nil {
		t.Fatalf("memberships after epic delete = %#v, %v", memberships, err)
	}
	if err := serviceA.UnassignEpic(epic.ID); !errors.Is(err, ErrEpicDeleted) {
		t.Fatalf("unassign deleted epic error = %v", err)
	}
}

func TestUserGroupsConcurrentWritersSerialize(t *testing.T) {
	service, epicID, _ := groupsService(t)

	first, err := service.CreateGroup("First", nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateGroup("Second", nil)
	if err != nil {
		t.Fatal(err)
	}
	const writers = 6
	targets := []state.GroupID{first.ID, second.ID}
	var waitGroup sync.WaitGroup
	failures := make(chan error, writers)
	for index := 0; index < writers; index++ {
		waitGroup.Add(1)
		go func(index int) {
			defer waitGroup.Done()
			if err := service.MoveEpic(epicID, targets[index%len(targets)]); err != nil {
				failures <- err
			}
		}(index)
	}
	waitGroup.Wait()
	close(failures)
	for err := range failures {
		t.Fatalf("concurrent MoveEpic(): %v", err)
	}
	memberships, err := storeMemberships(service)
	if err != nil {
		t.Fatal(err)
	}
	active := 0
	for _, membership := range memberships {
		if membership.DeletedAt == nil {
			active++
		}
	}
	if active != 1 {
		t.Fatalf("active memberships = %d, want 1", active)
	}
}

func TestUserGroupMovesPreserveEntityMarkdown(t *testing.T) {
	service, epicID, _ := groupsService(t)
	first, err := service.CreateGroup("First", nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateGroup("Second", nil)
	if err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(service.Root(), epicID)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	version, err := service.Version(epicID)
	if err != nil {
		t.Fatal(err)
	}
	for _, operation := range []func() error{
		func() error { return service.AssignEpic(epicID, first.ID) },
		func() error { return service.MoveEpic(epicID, second.ID) },
		func() error { return service.MoveEpic(epicID, first.ID) },
		func() error { return service.UnassignEpic(epicID) },
	} {
		if err := operation(); err != nil {
			t.Fatal(err)
		}
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("group operations changed entity Markdown:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	currentVersion, err := service.Version(epicID)
	if err != nil || currentVersion != version {
		t.Fatalf("entity version changed: %#v -> %#v, %v", version, currentVersion, err)
	}
	memberships, err := storeMemberships(service)
	if err != nil || len(memberships) != 3 {
		t.Fatalf("membership history = %#v, %v", memberships, err)
	}
	for _, membership := range memberships {
		if membership.EpicID != epicID || membership.DeletedAt == nil {
			t.Fatalf("membership history after unassign = %#v", membership)
		}
	}
}

func TestUserGroupsConcurrentWritersPreserveAllEpics(t *testing.T) {
	service, firstEpic, secondEpic := groupsService(t)
	other, err := Open(service.Root())
	if err != nil {
		t.Fatal(err)
	}
	first, err := service.CreateGroup("First", nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateGroup("Second", nil)
	if err != nil {
		t.Fatal(err)
	}
	const writers = 8
	epics := []domain.ID{firstEpic, secondEpic}
	services := []*Service{service, other}
	groups := []state.GroupID{first.ID, second.ID}
	start := make(chan struct{})
	failures := make(chan error, writers)
	var waitGroup sync.WaitGroup
	for index := range writers {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			<-start
			if err := services[index%2].MoveEpic(epics[index%2], groups[(index/2)%2]); err != nil {
				failures <- err
			}
		}()
	}
	close(start)
	waitGroup.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatalf("concurrent MoveEpic(): %v", err)
		}
	}
	memberships, err := storeMemberships(service)
	if err != nil {
		t.Fatal(err)
	}
	active := map[domain.ID]int{}
	for _, membership := range memberships {
		if membership.DeletedAt == nil {
			active[membership.EpicID]++
		}
	}
	if len(active) != 2 || active[firstEpic] != 1 || active[secondEpic] != 1 {
		t.Fatalf("active memberships after concurrent writes = %#v; history = %#v", active, memberships)
	}
	loaded, err := Open(service.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 2 {
		t.Fatalf("entities after concurrent group writes = %#v", loaded.Entities())
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after concurrent group writes: %#v, %v", issues, err)
	}
}

func TestUserGroupsSkipProjectCommits(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	fake := &testutil.FakeCommitter{Result: domain.CommitResult{CommitHash: "abc", Created: true}}
	service, err := OpenWithCommitter(root, fake, nil)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	requestsAfterCreate := len(fake.Requests())
	group, err := service.CreateGroup("Research", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RenameGroup(group.ID, "Анализ"); err != nil {
		t.Fatal(err)
	}
	if err := service.AssignEpic(epic.ID, group.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.MoveEpic(epic.ID, group.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.UnassignEpic(epic.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteGroup(group.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.RestoreGroup(group.ID); err != nil {
		t.Fatal(err)
	}
	if requests := fake.Requests(); len(requests) != requestsAfterCreate {
		t.Fatalf("group operations produced commits: %v", requests)
	}
}
