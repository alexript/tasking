package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func groupStore(t *testing.T) (*GroupStore, string) {
	t.Helper()

	directory := filepath.Join(t.TempDir(), "state", "tasking", "groups")
	return NewGroupStoreAt(directory), directory
}

func savedGroup(t *testing.T, store *GroupStore, name string, position int64) UserEpicGroup {
	t.Helper()

	id, err := NewGroupID(groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	group := UserEpicGroup{ID: id, Name: name, Position: position, CreatedAt: groupTestTime, UpdatedAt: groupTestTime}
	if err := store.SaveGroup(group, nil); err != nil {
		t.Fatal(err)
	}
	return group
}

func savedMembership(t *testing.T, store *GroupStore, projectRoot string, groupID GroupID, epic domain.ID) EpicGroupMembership {
	t.Helper()

	membership := EpicGroupMembership{ProjectHash: ProjectHash(projectRoot), EpicID: epic, GroupID: groupID}
	if err := store.SaveMemberships(projectRoot, []EpicGroupMembership{membership}, nil); err != nil {
		t.Fatal(err)
	}
	return membership
}

func TestGroupStoreRoundTrip(t *testing.T) {
	store, directory := groupStore(t)
	first := savedGroup(t, store, "Research", 10)
	second := savedGroup(t, store, "Alpha", 5)

	groups, err := store.LoadGroups()
	if err != nil {
		t.Fatalf("LoadGroups(): %v", err)
	}
	if len(groups) != 2 || groups[0].ID != second.ID || groups[1].ID != first.ID {
		t.Fatalf("LoadGroups() = %#v", groups)
	}

	loaded, err := store.LoadGroup(first.ID)
	if err != nil || loaded != first {
		t.Fatalf("LoadGroup(%s) = %#v, %v", first.ID, loaded, err)
	}
	if _, err := store.LoadGroup("GRP-00000000000000000000000000"); err == nil {
		t.Fatal("LoadGroup() accepted unknown id")
	}

	if _, err := os.Stat(filepath.Join(directory, "groups", string(first.ID)+".json")); err != nil {
		t.Fatalf("group file: %v", err)
	}
}

func TestGroupStoreDeterministicSerialization(t *testing.T) {
	group := UserEpicGroup{}
	id, err := NewGroupID(groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	group.ID = id
	group.Name = "Общая группа"
	group.Position = 2
	group.CreatedAt = groupTestTime
	group.UpdatedAt = groupTestTime
	group.DeletedAt = &groupTestTime

	firstStore, firstDirectory := groupStore(t)
	secondStore, secondDirectory := groupStore(t)
	for _, store := range []*GroupStore{firstStore, secondStore} {
		if err := store.SaveGroup(group, nil); err != nil {
			t.Fatal(err)
		}
	}
	firstData, err := os.ReadFile(filepath.Join(firstDirectory, "groups", string(id)+".json"))
	if err != nil {
		t.Fatal(err)
	}
	secondData, err := os.ReadFile(filepath.Join(secondDirectory, "groups", string(id)+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(firstData) != string(secondData) {
		t.Fatalf("group files differ:\n%s\n%s", firstData, secondData)
	}
	decoded, err := DecodeUserEpicGroup(firstData)
	if err != nil || !reflect.DeepEqual(decoded, group) {
		t.Fatalf("DecodeUserEpicGroup() = %#v, %v", decoded, err)
	}
}

func TestGroupStoreSaveIsNoOpForSameContent(t *testing.T) {
	store, directory := groupStore(t)
	group := savedGroup(t, store, "Research", 1)
	path := filepath.Join(directory, "groups", string(group.ID)+".json")
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	if err := store.SaveGroup(group, nil); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ModTime().Equal(before.ModTime()) {
		t.Fatal("SaveGroup() rewrote identical content")
	}
	if err := assertNoGroupTempFiles(directory); err != nil {
		t.Fatal(err)
	}
}

func TestGroupStoreRejectsInvalidGroup(t *testing.T) {
	store, _ := groupStore(t)
	group := validGroup(t)
	group.Name = " spaced "
	if err := store.SaveGroup(group, nil); err == nil || !strings.Contains(err.Error(), "invalid epic group name") {
		t.Fatalf("SaveGroup() error = %v", err)
	}
	group.Name = "ok"
	group.ID = "../evil"
	if err := store.SaveGroup(group, nil); err == nil || !strings.Contains(err.Error(), "invalid epic group id") {
		t.Fatalf("SaveGroup() traversal error = %v", err)
	}
}

func TestGroupStoreKeepsValidGroupsWithDamagedFiles(t *testing.T) {
	store, directory := groupStore(t)
	saved := savedGroup(t, store, "Research", 1)
	corruptPath := filepath.Join(directory, "groups", "GRP-01ARZ3NDEKTSV4RRFFQ69G5FAV.json")
	if err := os.WriteFile(corruptPath, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	groups, err := store.LoadGroups()
	if err == nil || !strings.Contains(err.Error(), "GRP-01ARZ3NDEKTSV4RRFFQ69G5FAV.json") {
		t.Fatalf("LoadGroups() error = %v", err)
	}
	if len(groups) != 1 || groups[0].ID != saved.ID {
		t.Fatalf("LoadGroups() lost valid groups: %#v", groups)
	}

	mismatch := savedGroup(t, store, "Other", 2)
	mismatchPath := filepath.Join(directory, "groups", string(mismatch.ID)+".json")
	data, err := os.ReadFile(mismatchPath)
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]any
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	record["id"] = "GRP-01ARZ3NDEKTSV4RRFFQ69G5FAV"
	mismatchData, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mismatchPath, mismatchData, 0o644); err != nil {
		t.Fatal(err)
	}
	groups, err = store.LoadGroups()
	if err == nil || !strings.Contains(err.Error(), "does not match file name") {
		t.Fatalf("LoadGroups() mismatch error = %v", err)
	}
	if len(groups) != 1 || groups[0].ID != saved.ID {
		t.Fatalf("LoadGroups() = %#v", groups)
	}
}

func TestGroupStoreReportsDuplicateNames(t *testing.T) {
	store, _ := groupStore(t)
	first := savedGroup(t, store, "Research", 1)
	second := savedGroup(t, store, "RESEARCH", 2)
	groups, err := store.LoadGroups()
	if err == nil || !strings.Contains(err.Error(), "duplicate name") {
		t.Fatalf("LoadGroups() error = %v", err)
	}
	if len(groups) != 1 || (groups[0].ID != first.ID && groups[0].ID != second.ID) {
		t.Fatalf("LoadGroups() = %#v, want exactly one of the duplicate pair", groups)
	}
}

func TestGroupStoreIgnoresForeignFiles(t *testing.T) {
	store, directory := groupStore(t)
	savedGroup(t, store, "Research", 1)
	if err := os.WriteFile(filepath.Join(directory, "groups", "README.txt"), []byte("notes"), 0o644); err != nil {
		t.Fatal(err)
	}
	groups, err := store.LoadGroups()
	if err != nil {
		t.Fatalf("LoadGroups() error = %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("LoadGroups() = %#v", groups)
	}
}

func TestGroupStoreSkipsSymlinkedGroupFiles(t *testing.T) {
	store, directory := groupStore(t)
	savedGroup(t, store, "Research", 1)
	external := filepath.Join(t.TempDir(), "external.json")
	if err := os.WriteFile(external, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, filepath.Join(directory, "groups", "GRP-01ARZ3NDEKTSV4RRFFQ69G5FAV.json")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	groups, err := store.LoadGroups()
	if err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("LoadGroups() error = %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("LoadGroups() = %#v", groups)
	}
}

func TestGroupStorePreservesTombstones(t *testing.T) {
	store, _ := groupStore(t)
	group := savedGroup(t, store, "Research", 1)
	deletedAt := groupTestTime.Add(time.Minute)
	group.DeletedAt = &deletedAt
	group.UpdatedAt = deletedAt
	if err := store.SaveGroup(group, nil); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadGroup(group.ID)
	if err != nil || loaded.DeletedAt == nil || !loaded.DeletedAt.Equal(deletedAt) {
		t.Fatalf("LoadGroup() = %#v, %v", loaded, err)
	}
	groups, err := store.LoadGroups()
	if err != nil || len(groups) != 1 || groups[0].DeletedAt == nil {
		t.Fatalf("LoadGroups() = %#v, %v", groups, err)
	}
}

func TestGroupStoreMembershipsPerProject(t *testing.T) {
	store, directory := groupStore(t)
	group := savedGroup(t, store, "Research", 1)
	projectA := "/tmp/project-a"
	projectB := "/tmp/project-b"
	epicA, err := domain.NewID(domain.KindEpic, groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	epicB, err := domain.NewID(domain.KindEpic, groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	membership := savedMembership(t, store, projectA, group.ID, epicA)
	savedMembership(t, store, projectB, group.ID, epicB)

	membershipsA, err := store.LoadMemberships(projectA)
	if err != nil || len(membershipsA) != 1 || membershipsA[0] != membership {
		t.Fatalf("LoadMemberships(A) = %#v, %v", membershipsA, err)
	}
	membershipsB, err := store.LoadMemberships(projectB)
	if err != nil || len(membershipsB) != 1 || membershipsB[0].EpicID != epicB {
		t.Fatalf("LoadMemberships(B) = %#v, %v", membershipsB, err)
	}
	if _, err := os.Stat(filepath.Join(directory, "memberships", ProjectHash(projectA)+".json")); err != nil {
		t.Fatalf("memberships file: %v", err)
	}
}

func TestGroupStoreMembershipOrderAndValidation(t *testing.T) {
	store, _ := groupStore(t)
	group := savedGroup(t, store, "Research", 1)
	project := "/tmp/project"
	epics := make([]domain.ID, 0, 3)
	memberships := make([]EpicGroupMembership, 0, 3)
	for index := 0; index < 3; index++ {
		epic, err := domain.NewID(domain.KindEpic, groupTestTime)
		if err != nil {
			t.Fatal(err)
		}
		epics = append(epics, epic)
		memberships = append(memberships, EpicGroupMembership{ProjectHash: ProjectHash(project), EpicID: epic, GroupID: group.ID})
	}
	if err := store.SaveMemberships(project, memberships, nil); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadMemberships(project)
	if err != nil {
		t.Fatal(err)
	}
	for index := 1; index < len(loaded); index++ {
		if loaded[index-1].EpicID >= loaded[index].EpicID {
			t.Fatalf("memberships are not sorted: %#v", loaded)
		}
	}

	duplicate := append([]EpicGroupMembership{}, loaded...)
	duplicate[1] = duplicate[0]
	if err := store.SaveMemberships(project, duplicate, nil); err == nil || !strings.Contains(err.Error(), "duplicate membership") {
		t.Fatalf("SaveMemberships() duplicate error = %v", err)
	}

	foreign := loaded[0]
	foreign.ProjectHash = ProjectHash("/other")
	if err := store.SaveMemberships(project, []EpicGroupMembership{foreign}, nil); err == nil || !strings.Contains(err.Error(), "belongs to project") {
		t.Fatalf("SaveMemberships() foreign hash error = %v", err)
	}

	taskID, err := domain.NewID(domain.KindTask, groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	nonEpic := EpicGroupMembership{ProjectHash: ProjectHash(project), EpicID: taskID, GroupID: group.ID}
	if err := store.SaveMemberships(project, []EpicGroupMembership{nonEpic}, nil); err == nil || !strings.Contains(err.Error(), "only epics") {
		t.Fatalf("SaveMemberships() non-epic error = %v", err)
	}
}

func TestGroupStoreMembershipTombstonesAndCorruptFiles(t *testing.T) {
	store, directory := groupStore(t)
	group := savedGroup(t, store, "Research", 1)
	project := "/tmp/project"
	epic, err := domain.NewID(domain.KindEpic, groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	deletedAt := groupTestTime
	membership := EpicGroupMembership{ProjectHash: ProjectHash(project), EpicID: epic, GroupID: group.ID, DeletedAt: &deletedAt}
	if err := store.SaveMemberships(project, []EpicGroupMembership{membership}, nil); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.LoadMemberships(project)
	if err != nil || len(loaded) != 1 || loaded[0].DeletedAt == nil {
		t.Fatalf("LoadMemberships() = %#v, %v", loaded, err)
	}

	path := filepath.Join(directory, "memberships", ProjectHash(project)+".json")
	if err := os.WriteFile(path, []byte(`{"schema":1,"memberships":[{bad}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LoadMemberships(project); err == nil || !strings.Contains(err.Error(), "decode user group memberships") {
		t.Fatalf("LoadMemberships() corrupt error = %v", err)
	}

	if err := os.WriteFile(path, []byte(`{"schema":9,"memberships":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LoadMemberships(project); err == nil || !strings.Contains(err.Error(), "unknown schema") {
		t.Fatalf("LoadMemberships() schema error = %v", err)
	}
}

func TestGroupStoreEmptyMemberships(t *testing.T) {
	store, _ := groupStore(t)
	project := "/tmp/project"
	memberships, err := store.LoadMemberships(project)
	if err != nil || len(memberships) != 0 {
		t.Fatalf("LoadMemberships() = %#v, %v", memberships, err)
	}
	if err := store.SaveMemberships(project, nil, nil); err != nil {
		t.Fatalf("SaveMemberships(nil): %v", err)
	}
	memberships, err = store.LoadMemberships(project)
	if err != nil || len(memberships) != 0 {
		t.Fatalf("LoadMemberships() after save = %#v, %v", memberships, err)
	}
}

func TestGroupStoreVersionCAS(t *testing.T) {
	store, _ := groupStore(t)
	group := savedGroup(t, store, "Research", 1)

	version, err := store.GroupVersion(group.ID)
	if err != nil {
		t.Fatal(err)
	}
	group.Name = "Renamed"
	if err := store.SaveGroup(group, &version); err != nil {
		t.Fatalf("SaveGroup(expected): %v", err)
	}
	stale := version
	if err := store.SaveGroup(group, &stale); err == nil || !errors.Is(err, ErrStateConflict) {
		t.Fatalf("stale SaveGroup() error = %v", err)
	}

	project := "/tmp/project"
	epic, err := domain.NewID(domain.KindEpic, groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveMemberships(project, nil, nil); err != nil {
		t.Fatal(err)
	}
	membershipsVersion, err := store.MembershipsVersion(project)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveMemberships(project, []EpicGroupMembership{{ProjectHash: ProjectHash(project), EpicID: epic, GroupID: group.ID}}, &membershipsVersion); err != nil {
		t.Fatalf("SaveMemberships(expected): %v", err)
	}
	if err := store.SaveMemberships(project, nil, &membershipsVersion); err == nil || !errors.Is(err, ErrStateConflict) {
		t.Fatalf("stale SaveMemberships() error = %v", err)
	}
}

func TestGroupStoreConcurrentWrites(t *testing.T) {
	store, directory := groupStore(t)
	project := "/tmp/project"
	group := savedGroup(t, store, "Research", 1)
	const writers = 8
	var mutex sync.Mutex
	ids := make([]domain.ID, 0, writers)
	var preparation sync.WaitGroup
	for i := 0; i < writers; i++ {
		preparation.Add(1)
		go func() {
			defer preparation.Done()
			id, err := domain.NewID(domain.KindEpic, groupTestTime)
			mutex.Lock()
			ids = append(ids, id)
			mutex.Unlock()
			if err != nil {
				t.Error(err)
			}
		}()
	}
	preparation.Wait()

	var failures sync.WaitGroup
	for _, epic := range ids {
		epic := epic
		failures.Add(1)
		go func() {
			defer failures.Done()
			lock, err := store.Lock()
			if err != nil {
				t.Error(err)
				return
			}
			memberships, err := store.LoadMemberships(project)
			if err != nil {
				lock.Unlock()
				t.Error(err)
				return
			}
			memberships = append(memberships, EpicGroupMembership{ProjectHash: ProjectHash(project), EpicID: epic, GroupID: group.ID})
			if err := store.SaveMemberships(project, memberships, nil); err != nil {
				lock.Unlock()
				t.Error(err)
				return
			}
			lock.Unlock()
		}()
	}
	failures.Wait()
	if err := assertNoGroupTempFiles(directory); err != nil {
		t.Fatal(err)
	}
	memberships, err := store.LoadMemberships(project)
	if err != nil {
		t.Fatal(err)
	}
	if len(memberships) != writers {
		t.Fatalf("memberships = %d, want %d", len(memberships), writers)
	}
	for index := 1; index < len(memberships); index++ {
		if memberships[index-1].EpicID >= memberships[index].EpicID {
			t.Fatal("memberships are not sorted after concurrent writes")
		}
	}
}

func assertNoGroupTempFiles(directory string) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return err
	}
	var left []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".tasking-groups-") && strings.HasSuffix(entry.Name(), ".tmp") {
			left = append(left, entry.Name())
		}
	}
	subentries, err := os.ReadDir(filepath.Join(directory, "groups"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, entry := range subentries {
		if strings.HasPrefix(entry.Name(), ".tasking-groups-") && strings.HasSuffix(entry.Name(), ".tmp") {
			left = append(left, "groups/"+entry.Name())
		}
	}
	if len(left) > 0 {
		return fmt.Errorf("temporary files remain: %v", left)
	}
	return nil
}
