package state

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

var groupTestTime = time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

func validGroup(t *testing.T) UserEpicGroup {
	t.Helper()

	id, err := NewGroupID(groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	return UserEpicGroup{ID: id, Name: "Research", Position: 3, CreatedAt: groupTestTime, UpdatedAt: groupTestTime}
}

func validMembership(t *testing.T) EpicGroupMembership {
	t.Helper()

	epicID, err := domain.NewID(domain.KindEpic, groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	group := validGroup(t)
	return EpicGroupMembership{ProjectHash: ProjectHash("/tmp/project"), EpicID: epicID, GroupID: group.ID}
}

func TestNewGroupIDAndParseRoundTrip(t *testing.T) {
	id, err := NewGroupID(groupTestTime)
	if err != nil {
		t.Fatalf("NewGroupID(): %v", err)
	}
	if !strings.HasPrefix(string(id), "GRP-") {
		t.Fatalf("NewGroupID() = %q", id)
	}
	parsed, err := ParseGroupID(string(id))
	if err != nil || parsed != id {
		t.Fatalf("ParseGroupID(%q) = %q, %v", id, parsed, err)
	}
	for _, value := range []string{"", "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV", "GRP-", "GRP-short", "GRP-01ARZ3NDEKTSV4RRFFQ69G5FA!", "grp-01ARZ3NDEKTSV4RRFFQ69G5FAV"} {
		if _, err := ParseGroupID(value); err == nil {
			t.Errorf("ParseGroupID(%q) accepted invalid id", value)
		}
	}
	first, err := NewGroupID(groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewGroupID(groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("NewGroupID() produced duplicate ids")
	}
}

func TestGroupValidate(t *testing.T) {
	group := validGroup(t)
	if err := group.Validate(); err != nil {
		t.Fatalf("Validate() valid group: %v", err)
	}

	invalidID := validGroup(t)
	invalidID.ID = "GRP-01ARZ3NDEKTSV4RRFFQ69G5FA!"
	if err := invalidID.Validate(); err == nil || !strings.Contains(err.Error(), "invalid epic group id") {
		t.Errorf("Validate() invalid id error = %v", err)
	}

	zeroCreated := validGroup(t)
	zeroCreated.CreatedAt = time.Time{}
	if err := zeroCreated.Validate(); err == nil || !strings.Contains(err.Error(), "created_at is required") {
		t.Errorf("Validate() zero created_at error = %v", err)
	}

	updatedBefore := validGroup(t)
	updatedBefore.UpdatedAt = groupTestTime.Add(-time.Second)
	if err := updatedBefore.Validate(); err == nil || !strings.Contains(err.Error(), "updated_at is before created_at") {
		t.Errorf("Validate() updated_at error = %v", err)
	}

	deletedBefore := validGroup(t)
	deletedTime := groupTestTime.Add(-time.Second)
	deletedBefore.DeletedAt = &deletedTime
	if err := deletedBefore.Validate(); err == nil || !strings.Contains(err.Error(), "deleted_at is before created_at") {
		t.Errorf("Validate() deleted_at error = %v", err)
	}

	deletedOK := validGroup(t)
	deletedOKTime := groupTestTime.Add(time.Second)
	deletedOK.DeletedAt = &deletedOKTime
	if err := deletedOK.Validate(); err != nil {
		t.Errorf("Validate() tombstoned group: %v", err)
	}
}

func TestGroupNameValidation(t *testing.T) {
	long := strings.Repeat("ж", GroupNameMaxRunes+1)
	cases := []struct {
		name  string
		valid bool
	}{
		{"Research", true},
		{"Моя группа 世界", true},
		{" leading", false},
		{"trailing ", false},
		{"", false},
		{"   ", false},
		{"line\nbreak", false},
		{"tab\tinside", false},
		{"control\x01char", false},
		{long, false},
		{strings.Repeat("ж", GroupNameMaxRunes), true},
		{string([]byte{0xff, 0xfe}), false},
	}
	for _, tt := range cases {
		group := validGroup(t)
		group.Name = tt.name
		err := group.Validate()
		if tt.valid && err != nil {
			t.Errorf("Validate() name %q: unexpected error %v", tt.name, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("Validate() name %q accepted", tt.name)
		}
		if !tt.valid && err != nil && !strings.Contains(err.Error(), "invalid epic group name") {
			t.Errorf("Validate() name %q error = %v", tt.name, err)
		}
	}
}

func TestNormalizeGroupNameAndKey(t *testing.T) {
	if got := NormalizeGroupName("  Моя\t\tгруппа  "); got != "Моя группа" {
		t.Fatalf("NormalizeGroupName() = %q", got)
	}
	if GroupKey("Моя Группа") != GroupKey("моя группа") {
		t.Fatal("GroupKey() is not case insensitive")
	}
	if GroupKey("alpha") == GroupKey("beta") {
		t.Fatal("GroupKey() collides distinct names")
	}
}

func TestProjectHash(t *testing.T) {
	hash := ProjectHash("/tmp/project")
	if len(hash) != 64 {
		t.Fatalf("ProjectHash() length = %d", len(hash))
	}
	same := ProjectHash("/tmp/project")
	other := ProjectHash("/tmp/other")
	if same != hash || other == hash {
		t.Fatal("ProjectHash() is not stable or not injective")
	}
}

func TestMembershipValidate(t *testing.T) {
	membership := validMembership(t)
	if err := membership.Validate(); err != nil {
		t.Fatalf("Validate() valid membership: %v", err)
	}

	notEntity := validMembership(t)
	notEntity.EpicID = "not-an-id"
	if err := notEntity.Validate(); err == nil || !strings.Contains(err.Error(), "not a tasking entity id") {
		t.Errorf("Validate() non-entity id error = %v", err)
	}

	taskEpic := validMembership(t)
	taskID, err := domain.NewID(domain.KindTask, groupTestTime)
	if err != nil {
		t.Fatal(err)
	}
	taskEpic.EpicID = taskID
	if err := taskEpic.Validate(); err == nil || !strings.Contains(err.Error(), "only epics can join groups") {
		t.Errorf("Validate() task id error = %v", err)
	}

	badGroup := validMembership(t)
	badGroup.GroupID = "GRP-short"
	if err := badGroup.Validate(); err == nil || !strings.Contains(err.Error(), "invalid epic group id") {
		t.Errorf("Validate() bad group id error = %v", err)
	}

	badHash := validMembership(t)
	badHash.ProjectHash = "zz"
	if err := badHash.Validate(); err == nil || !strings.Contains(err.Error(), "invalid project hash") {
		t.Errorf("Validate() bad hash error = %v", err)
	}

	deleted := validMembership(t)
	deletedAt := groupTestTime
	deleted.DeletedAt = &deletedAt
	if err := deleted.Validate(); err != nil {
		t.Errorf("Validate() tombstoned membership: %v", err)
	}
}

func TestDecodeUserEpicGroupStrict(t *testing.T) {
	group := validGroup(t)
	data, err := json.Marshal(group)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeUserEpicGroup(data)
	if err != nil || decoded != group {
		t.Fatalf("DecodeUserEpicGroup() = %#v, %v", decoded, err)
	}

	tombstoned := validGroup(t)
	deletedAt := groupTestTime.Add(time.Minute)
	tombstoned.DeletedAt = &deletedAt
	tombstoneData, err := json.Marshal(tombstoned)
	if err != nil {
		t.Fatal(err)
	}
	tombstoneDecoded, err := DecodeUserEpicGroup(tombstoneData)
	if err != nil || tombstoneDecoded.DeletedAt == nil || !tombstoneDecoded.DeletedAt.Equal(deletedAt) {
		t.Fatalf("DecodeUserEpicGroup() tombstone = %#v, %v", tombstoneDecoded, err)
	}

	unknown := append(append([]byte{}, data[:len(data)-1]...), []byte(",\"extra\":true}")...)
	if _, err := DecodeUserEpicGroup(unknown); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Errorf("DecodeUserEpicGroup() unknown field error = %v", err)
	}

	duplicate := append(append([]byte{}, data[:len(data)-1]...), []byte(",\"name\":\"Other\"}")...)
	if _, err := DecodeUserEpicGroup(duplicate); err == nil || !strings.Contains(err.Error(), "duplicate JSON object key") {
		t.Errorf("DecodeUserEpicGroup() duplicate key error = %v", err)
	}

	if _, err := DecodeUserEpicGroup(append(append([]byte{}, data...), data...)); err == nil || !strings.Contains(err.Error(), "multiple JSON values") {
		t.Errorf("DecodeUserEpicGroup() trailing data error = %v", err)
	}

	missing := validGroup(t)
	missing.Name = "   "
	missingData, err := json.Marshal(missing)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeUserEpicGroup(missingData); err == nil || !strings.Contains(err.Error(), "invalid epic group name") {
		t.Errorf("DecodeUserEpicGroup() invalid name error = %v", err)
	}
}

func TestDecodeEpicGroupMembershipStrict(t *testing.T) {
	membership := validMembership(t)
	data, err := json.Marshal(membership)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeEpicGroupMembership(data)
	if err != nil || decoded != membership {
		t.Fatalf("DecodeEpicGroupMembership() = %#v, %v", decoded, err)
	}

	unknown := append(append([]byte{}, data[:len(data)-1]...), []byte(",\"project\":\"x\"}")...)
	if _, err := DecodeEpicGroupMembership(unknown); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Errorf("DecodeEpicGroupMembership() unknown field error = %v", err)
	}

	if _, err := DecodeEpicGroupMembership([]byte(`{"project_hash":"x"}`)); err == nil {
		t.Error("DecodeEpicGroupMembership() accepted truncated record")
	}
}
