package service

import (
	"errors"
	"fmt"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/state"
)

var (
	ErrGroupNameTaken     = errors.New("group name already exists")
	ErrGroupUnknown       = errors.New("group is unknown")
	ErrGroupDeleted       = errors.New("group is deleted")
	ErrEpicAlreadyGrouped = errors.New("epic already belongs to another group")
	ErrEpicUnknown        = errors.New("epic is unknown")
	ErrEpicDeleted        = errors.New("epic is deleted")
)

type GroupListing struct {
	Groups      []state.UserEpicGroup
	Memberships []state.EpicGroupMembership
}

// SetGroupStore overrides the store used for epic group definitions,
// memberships, and locks. Isolated sessions pass a store rooted in their
// temporary state so user XDG groups are neither read nor modified. A nil
// store restores the default user XDG group store.
func (s *Service) SetGroupStore(store *state.GroupStore) {
	s.groupStore = store
}

func (s *Service) groupStoreOrDefault() *state.GroupStore {
	if s.groupStore != nil {
		return s.groupStore
	}
	return state.NewGroupStore()
}

func (s *Service) UserGroups() (GroupListing, error) {
	store := s.groupStoreOrDefault()
	lock, err := store.Lock()
	if err != nil {
		return GroupListing{}, err
	}
	defer lock.Unlock()
	groups, groupErr := store.LoadGroups()
	memberships, membershipErr := store.LoadMemberships(s.root)
	if groupErr != nil {
		groupErr = fmt.Errorf("user groups: %w", groupErr)
	}
	if membershipErr != nil {
		membershipErr = fmt.Errorf("user group memberships: %w", membershipErr)
	}
	return GroupListing{Groups: groups, Memberships: memberships}, errors.Join(groupErr, membershipErr)
}

func (s *Service) CreateGroup(name string, position *int64) (state.UserEpicGroup, error) {
	normalized := state.NormalizeGroupName(name)
	if err := state.ValidateGroupName(normalized); err != nil {
		return state.UserEpicGroup{}, err
	}
	store := s.groupStoreOrDefault()
	lock, err := store.Lock()
	if err != nil {
		return state.UserEpicGroup{}, err
	}
	defer lock.Unlock()
	groups, err := store.LoadGroups()
	if err != nil {
		return state.UserEpicGroup{}, fmt.Errorf("user groups: %w", err)
	}
	if key := state.GroupKey(normalized); key != "" {
		for _, group := range groups {
			if group.DeletedAt == nil && state.GroupKey(group.Name) == key {
				return state.UserEpicGroup{}, fmt.Errorf("%w: %s", ErrGroupNameTaken, group.Name)
			}
		}
	}
	desired := int64(0)
	if position != nil {
		desired = *position
	} else {
		for _, group := range groups {
			if group.DeletedAt == nil && group.Position >= desired {
				desired = group.Position + 1
			}
		}
	}
	now := s.now().UTC()
	id, err := state.NewGroupID(now)
	if err != nil {
		return state.UserEpicGroup{}, err
	}
	group := state.UserEpicGroup{ID: id, Name: normalized, Position: desired, CreatedAt: now, UpdatedAt: now}
	if err := store.SaveGroup(group, nil); err != nil {
		return state.UserEpicGroup{}, err
	}
	publishGroupEvent(state.GroupEvent{Kind: state.GroupEventCreated, ProjectHash: state.ProjectHash(s.root), GroupID: group.ID, At: now})
	return group, nil
}

func (s *Service) RenameGroup(id state.GroupID, name string) error {
	normalized := state.NormalizeGroupName(name)
	if err := state.ValidateGroupName(normalized); err != nil {
		return err
	}
	store := s.groupStoreOrDefault()
	lock, err := store.Lock()
	if err != nil {
		return err
	}
	defer lock.Unlock()
	group, err := store.LoadGroup(id)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrGroupUnknown, id)
	}
	if group.DeletedAt != nil {
		return fmt.Errorf("%w: %s", ErrGroupDeleted, id)
	}
	if state.GroupKey(group.Name) == state.GroupKey(normalized) {
		return nil
	}
	groups, err := store.LoadGroups()
	if err != nil {
		return fmt.Errorf("user groups: %w", err)
	}
	for _, other := range groups {
		if other.ID != id && other.DeletedAt == nil && state.GroupKey(other.Name) == state.GroupKey(normalized) {
			return fmt.Errorf("%w: %s", ErrGroupNameTaken, other.Name)
		}
	}
	version, err := store.GroupVersion(id)
	if err != nil {
		return err
	}
	group.Name = normalized
	group.UpdatedAt = s.now().UTC()
	if err := store.SaveGroup(group, &version); err != nil {
		return err
	}
	publishGroupEvent(state.GroupEvent{Kind: state.GroupEventRenamed, ProjectHash: state.ProjectHash(s.root), GroupID: id, At: group.UpdatedAt})
	return nil
}

func (s *Service) DeleteGroup(id state.GroupID) error {
	store := s.groupStoreOrDefault()
	lock, err := store.Lock()
	if err != nil {
		return err
	}
	defer lock.Unlock()
	group, err := store.LoadGroup(id)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrGroupUnknown, id)
	}
	if group.DeletedAt != nil {
		return nil
	}
	version, err := store.GroupVersion(id)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	group.DeletedAt = &now
	group.UpdatedAt = now
	if err := store.SaveGroup(group, &version); err != nil {
		return err
	}
	publishGroupEvent(state.GroupEvent{Kind: state.GroupEventDeleted, ProjectHash: state.ProjectHash(s.root), GroupID: id, At: now})
	return nil
}

func (s *Service) RestoreGroup(id state.GroupID) error {
	store := s.groupStoreOrDefault()
	lock, err := store.Lock()
	if err != nil {
		return err
	}
	defer lock.Unlock()
	group, err := store.LoadGroup(id)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrGroupUnknown, id)
	}
	if group.DeletedAt == nil {
		return nil
	}
	version, err := store.GroupVersion(id)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	group.DeletedAt = nil
	group.UpdatedAt = now
	if err := store.SaveGroup(group, &version); err != nil {
		return err
	}
	publishGroupEvent(state.GroupEvent{Kind: state.GroupEventRestored, ProjectHash: state.ProjectHash(s.root), GroupID: id, At: now})
	return nil
}

func (s *Service) AssignEpic(epicID domain.ID, groupID state.GroupID) error {
	return s.assignEpic(epicID, groupID, false)
}

func (s *Service) MoveEpic(epicID domain.ID, groupID state.GroupID) error {
	return s.assignEpic(epicID, groupID, true)
}

func (s *Service) UnassignEpic(epicID domain.ID) error {
	store := s.groupStoreOrDefault()
	lock, err := store.Lock()
	if err != nil {
		return err
	}
	defer lock.Unlock()
	if err := s.requireActiveEpic(epicID); err != nil {
		return err
	}
	memberships, version, err := loadMembershipsForWrite(store, s.root)
	if err != nil {
		return err
	}
	index := activeMembershipIndex(memberships, epicID)
	if index < 0 {
		return nil
	}
	now := s.now().UTC()
	memberships[index].DeletedAt = &now
	if err := store.SaveMemberships(s.root, memberships, &version); err != nil {
		return err
	}
	publishGroupEvent(state.GroupEvent{Kind: state.GroupEventUnassigned, ProjectHash: state.ProjectHash(s.root), GroupID: memberships[index].GroupID, EpicID: epicID, At: now})
	return nil
}

func (s *Service) assignEpic(epicID domain.ID, groupID state.GroupID, move bool) error {
	store := s.groupStoreOrDefault()
	lock, err := store.Lock()
	if err != nil {
		return err
	}
	defer lock.Unlock()
	if err := s.requireActiveEpic(epicID); err != nil {
		return err
	}
	group, err := store.LoadGroup(groupID)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrGroupUnknown, groupID)
	}
	if group.DeletedAt != nil {
		return fmt.Errorf("%w: %s", ErrGroupDeleted, groupID)
	}
	memberships, version, err := loadMembershipsForWrite(store, s.root)
	if err != nil {
		return err
	}
	index := activeMembershipIndex(memberships, epicID)
	if index >= 0 && memberships[index].GroupID == groupID {
		return nil
	}
	if index >= 0 && !move {
		return fmt.Errorf("%w: epic %s belongs to %s", ErrEpicAlreadyGrouped, epicID, memberships[index].GroupID)
	}
	now := s.now().UTC()
	changed := memberships
	if index >= 0 {
		previous := memberships[index]
		previous.DeletedAt = &now
		changed = append(append([]state.EpicGroupMembership{}, memberships[:index]...), previous)
		changed = append(changed, memberships[index+1:]...)
	}
	changed = append(changed, state.EpicGroupMembership{ProjectHash: state.ProjectHash(s.root), EpicID: epicID, GroupID: groupID})
	if err := store.SaveMemberships(s.root, changed, &version); err != nil {
		return err
	}
	kind := state.GroupEventAssigned
	if index >= 0 {
		kind = state.GroupEventMoved
	}
	publishGroupEvent(state.GroupEvent{Kind: kind, ProjectHash: state.ProjectHash(s.root), GroupID: groupID, EpicID: epicID, At: now})
	return nil
}

func loadMembershipsForWrite(store *state.GroupStore, root string) ([]state.EpicGroupMembership, state.StateVersion, error) {
	memberships, err := store.LoadMemberships(root)
	if err != nil {
		return nil, state.StateVersion{}, fmt.Errorf("user group memberships: %w", err)
	}
	version, err := store.MembershipsVersion(root)
	if err != nil {
		return nil, state.StateVersion{}, err
	}
	return memberships, version, nil
}

func activeMembershipIndex(memberships []state.EpicGroupMembership, epicID domain.ID) int {
	for index, membership := range memberships {
		if membership.EpicID == epicID && membership.DeletedAt == nil {
			return index
		}
	}
	return -1
}

func (s *Service) requireActiveEpic(epicID domain.ID) error {
	entities := s.Entities()
	entity, ok := entities[epicID]
	if !ok || entity == nil {
		return fmt.Errorf("%w: %s", ErrEpicUnknown, epicID)
	}
	if entity.Kind != domain.KindEpic {
		return fmt.Errorf("%w: %s is a %s", ErrEpicUnknown, epicID, entity.Kind)
	}
	if domain.EntityState(entities, epicID) == domain.StateDeleted {
		return fmt.Errorf("%w: %s", ErrEpicDeleted, epicID)
	}
	return nil
}

func publishGroupEvent(event state.GroupEvent) {
	state.PublishGroupEvent(event)
}
