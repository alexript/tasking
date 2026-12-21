package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/gofrs/flock"
)

const groupsSchema = 1

type GroupStore struct {
	directory string
}

func NewGroupStore() *GroupStore {
	return &GroupStore{directory: filepath.Join(stateDirectory(), "tasking", "groups")}
}

func NewGroupStoreAt(directory string) *GroupStore {
	return &GroupStore{directory: directory}
}

func (s *GroupStore) GroupsDirectory() string {
	return s.directory
}

func (s *GroupStore) groupsSubdirectory() string {
	return filepath.Join(s.directory, "groups")
}

func (s *GroupStore) groupPath(id GroupID) (string, error) {
	if _, err := ParseGroupID(string(id)); err != nil {
		return "", err
	}
	return filepath.Join(s.groupsSubdirectory(), string(id)+".json"), nil
}

func (s *GroupStore) membershipsPath(projectRoot string) (string, error) {
	hash := ProjectHash(projectRoot)
	if err := validateProjectHash(hash); err != nil {
		return "", err
	}
	return filepath.Join(s.directory, "memberships", hash+".json"), nil
}
func (s *GroupStore) Lock() (*flock.Flock, error) {
	if err := os.MkdirAll(s.directory, 0o755); err != nil {
		return nil, fmt.Errorf("create groups directory: %w", err)
	}
	lockPath := filepath.Join(s.directory, ".lock")
	if info, err := os.Lstat(lockPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("user groups lock %s is a symlink", lockPath)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("stat user groups lock: %w", err)
	}
	lock := flock.New(lockPath)
	if err := lock.Lock(); err != nil {
		return nil, fmt.Errorf("lock user groups: %w", err)
	}
	return lock, nil
}

func (s *GroupStore) LoadGroups() ([]UserEpicGroup, error) {
	directory := s.groupsSubdirectory()
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return []UserEpicGroup{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read user groups directory: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	groups := make([]UserEpicGroup, 0, len(names))
	var damage []error
	seen := map[GroupID]string{}
	keys := map[string]GroupID{}
	for _, name := range names {
		path := filepath.Join(directory, name)
		info, err := os.Lstat(path)
		if err != nil {
			damage = append(damage, fmt.Errorf("stat user group %s: %w", name, err))
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			damage = append(damage, fmt.Errorf("user group %s is a symlink", name))
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			damage = append(damage, fmt.Errorf("read user group %s: %w", name, err))
			continue
		}
		group, err := DecodeUserEpicGroup(data)
		if err != nil {
			damage = append(damage, fmt.Errorf("user group %s: %w", name, err))
			continue
		}
		if expected, err := s.groupPath(group.ID); err != nil || expected != path {
			damage = append(damage, fmt.Errorf("user group %s: record id %q does not match file name", name, group.ID))
			continue
		}
		if previous, exists := seen[group.ID]; exists {
			damage = append(damage, fmt.Errorf("user group %s: duplicate id with %s", name, previous))
			continue
		}
		if key := GroupKey(group.Name); key != "" {
			if previous, exists := keys[key]; exists {
				damage = append(damage, fmt.Errorf("user group %s: duplicate name with %s", name, previous))
				continue
			}
			keys[key] = group.ID
		}
		seen[group.ID] = name
		groups = append(groups, group)
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Position != groups[j].Position {
			return groups[i].Position < groups[j].Position
		}
		return groups[i].ID < groups[j].ID
	})
	return groups, errors.Join(damage...)
}

func (s *GroupStore) LoadGroup(id GroupID) (UserEpicGroup, error) {
	path, err := s.groupPath(id)
	if err != nil {
		return UserEpicGroup{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return UserEpicGroup{}, fmt.Errorf("read user group %s: %w", id, err)
	}
	group, err := DecodeUserEpicGroup(data)
	if err != nil {
		return UserEpicGroup{}, fmt.Errorf("user group %s: %w", id, err)
	}
	return group, nil
}

func (s *GroupStore) SaveGroup(group UserEpicGroup, expected *StateVersion) error {
	if err := group.Validate(); err != nil {
		return fmt.Errorf("save user group %s: %w", group.ID, err)
	}
	path, err := s.groupPath(group.ID)
	if err != nil {
		return err
	}
	if expected != nil {
		current, err := StateFileVersion(path)
		if err != nil {
			return err
		}
		if current != *expected {
			return fmt.Errorf("%w: user group %s", ErrStateConflict, group.ID)
		}
	}
	data, err := json.MarshalIndent(group, "", "  ")
	if err != nil {
		return fmt.Errorf("encode user group %s: %w", group.ID, err)
	}
	data = append(data, '\n')
	return writeStateFileAtomic(path, data)
}

func (s *GroupStore) LoadMemberships(projectRoot string) ([]EpicGroupMembership, error) {
	path, err := s.membershipsPath(projectRoot)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return []EpicGroupMembership{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read user group memberships: %w", err)
	}
	var document membershipsFile
	if err := decodeStrictJSON(data, &document); err != nil {
		return nil, fmt.Errorf("decode user group memberships %s: %w", path, err)
	}
	if document.Schema != groupsSchema {
		return nil, fmt.Errorf("decode user group memberships %s: unknown schema %d", path, document.Schema)
	}
	seen := map[domainIDKey]struct{}{}
	projectHash := ProjectHash(projectRoot)
	memberships := make([]EpicGroupMembership, 0, len(document.Memberships))
	for index, membership := range document.Memberships {
		if err := membership.Validate(); err != nil {
			return nil, fmt.Errorf("decode user group memberships %s: record %d: %w", path, index, err)
		}
		if membership.ProjectHash != projectHash {
			return nil, fmt.Errorf("decode user group memberships %s: record %d belongs to project %s", path, index, membership.ProjectHash)
		}
		if membership.DeletedAt != nil {
			memberships = append(memberships, membership)
			continue
		}
		key := domainIDKey{projectHash: membership.ProjectHash, epicID: string(membership.EpicID)}
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("decode user group memberships %s: duplicate membership for %s", path, membership.EpicID)
		}
		seen[key] = struct{}{}
		memberships = append(memberships, membership)
	}
	sort.Slice(memberships, func(i, j int) bool {
		return membershipLess(memberships[i], memberships[j])
	})
	return memberships, nil
}

func (s *GroupStore) SaveMemberships(projectRoot string, memberships []EpicGroupMembership, expected *StateVersion) error {
	path, err := s.membershipsPath(projectRoot)
	if err != nil {
		return err
	}
	if expected != nil {
		current, err := StateFileVersion(path)
		if err != nil {
			return err
		}
		if current != *expected {
			return fmt.Errorf("%w: user group memberships", ErrStateConflict)
		}
	}
	records := make([]EpicGroupMembership, len(memberships))
	seen := map[domainIDKey]struct{}{}
	copy(records, memberships)
	projectHash := ProjectHash(projectRoot)
	for index, membership := range records {
		if err := membership.Validate(); err != nil {
			return fmt.Errorf("save user group memberships: record %d: %w", index, err)
		}
		if membership.ProjectHash != projectHash {
			return fmt.Errorf("save user group memberships: record %d belongs to project %s", index, membership.ProjectHash)
		}
		if membership.DeletedAt != nil {
			continue
		}
		key := domainIDKey{projectHash: membership.ProjectHash, epicID: string(membership.EpicID)}
		if _, exists := seen[key]; exists {
			return fmt.Errorf("save user group memberships: duplicate membership for %s", membership.EpicID)
		}
		seen[key] = struct{}{}
	}
	sort.Slice(records, func(i, j int) bool {
		return membershipLess(records[i], records[j])
	})
	document := membershipsFile{Schema: groupsSchema, Memberships: records}
	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return fmt.Errorf("encode user group memberships: %w", err)
	}
	data = append(data, '\n')
	return writeStateFileAtomic(path, data)
}

type membershipsFile struct {
	Schema      int                   `json:"schema"`
	Memberships []EpicGroupMembership `json:"memberships"`
}

func (s *GroupStore) GroupVersion(id GroupID) (StateVersion, error) {
	path, err := s.groupPath(id)
	if err != nil {
		return StateVersion{}, err
	}
	return StateFileVersion(path)
}

func (s *GroupStore) MembershipsVersion(projectRoot string) (StateVersion, error) {
	path, err := s.membershipsPath(projectRoot)
	if err != nil {
		return StateVersion{}, err
	}
	return StateFileVersion(path)
}

func membershipLess(left, right EpicGroupMembership) bool {
	if left.ProjectHash != right.ProjectHash {
		return left.ProjectHash < right.ProjectHash
	}
	return left.EpicID < right.EpicID
}

type domainIDKey struct {
	projectHash string
	epicID      string
}

func writeStateFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}
	if current, err := os.ReadFile(path); err == nil && string(current) == string(data) {
		return nil
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".tasking-groups-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary state file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0o644); err != nil {
		temporary.Close()
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return fmt.Errorf("write temporary state file: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return fmt.Errorf("sync temporary state file: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary state file: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	if runtime.GOOS != "windows" {
		if directory, err := os.Open(filepath.Dir(path)); err == nil {
			err = directory.Sync()
			closeErr := directory.Close()
			if err != nil {
				return fmt.Errorf("sync state directory: %w", err)
			}
			if closeErr != nil {
				return closeErr
			}
		}
	}
	return nil
}
