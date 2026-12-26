package domain

import (
	"strings"
	"testing"
	"time"
)

func TestNewIDIsMonotonicWithinOneMillisecond(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	previous := ID("")
	for index := 0; index < 8; index++ {
		id, err := NewID(KindTask, now)
		if err != nil {
			t.Fatal(err)
		}
		if previous != "" && id <= previous {
			t.Fatalf("ID %d = %q is not greater than %q for the same timestamp", index, id, previous)
		}
		previous = id
	}
}

func TestNewEntityKinds(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.FixedZone("test", 3600))
	tests := []struct {
		kind   Kind
		parent ID
	}{
		{KindEpic, ""},
		{KindStory, "EPI-01JEXAMPLE0000000000000"},
		{KindTask, "STO-01JEXAMPLE0000000000000"},
		{KindSubtask, "TSK-01JEXAMPLE0000000000000"},
		{KindBug, "TSK-01JEXAMPLE0000000000000"},
	}
	for _, test := range tests {
		t.Run(string(test.kind), func(t *testing.T) {
			entity, err := NewEntity(test.kind, "  Title  ", test.parent, now)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(string(entity.ID), test.kind.Prefix()+"-") {
				t.Fatalf("ID = %q", entity.ID)
			}
			if entity.Title != "Title" || entity.Priority != DefaultPriority {
				t.Fatalf("unexpected entity: %#v", entity)
			}
			if entity.CreatedAt.Location() != time.UTC {
				t.Fatalf("time location = %v", entity.CreatedAt.Location())
			}
		})
	}
}

func TestValidateParent(t *testing.T) {
	epic := &Entity{ID: "EPI-1", Kind: KindEpic}
	story := &Entity{ID: "STO-1", Kind: KindStory, ParentID: epic.ID}
	task := &Entity{ID: "TSK-1", Kind: KindTask, ParentID: story.ID}
	tests := []struct {
		name    string
		child   *Entity
		parent  *Entity
		wantErr bool
	}{
		{"root epic", epic, nil, false},
		{"epic with parent", epic, epic, true},
		{"story", &Entity{ID: "STO-2", Kind: KindStory}, epic, false},
		{"task", &Entity{ID: "TSK-2", Kind: KindTask}, story, false},
		{"subtask", &Entity{ID: "SUB-1", Kind: KindSubtask}, task, false},
		{"bug", &Entity{ID: "BUG-1", Kind: KindBug}, task, false},
		{"wrong parent", &Entity{ID: "TSK-2", Kind: KindTask}, epic, true},
		{"missing parent", &Entity{ID: "STO-2", Kind: KindStory}, nil, true},
		{"self parent", task, task, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateParent(test.child, test.parent)
			if (err != nil) != test.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestRenameAndMovePreserveID(t *testing.T) {
	entity, err := NewEntity(KindTask, "Old", "STO-01JEXAMPLE0000000000000", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	id := entity.ID
	if err := entity.Rename("New"); err != nil {
		t.Fatal(err)
	}
	if err := entity.Move("STO-01JEXAMPLE0000000000001"); err != nil {
		t.Fatal(err)
	}
	if entity.ID != id {
		t.Fatalf("ID changed from %q to %q", id, entity.ID)
	}
	if entity.Title != "New" {
		t.Fatalf("title = %q", entity.Title)
	}
}

func TestEntityValidation(t *testing.T) {
	valid, err := NewEntity(KindEpic, "Epic", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		mutate func(*Entity)
	}{
		{"empty title", func(e *Entity) { e.Title = " " }},
		{"negative priority", func(e *Entity) { e.Priority = -1 }},
		{"invalid kind", func(e *Entity) { e.Kind = "unknown" }},
		{"ID kind mismatch", func(e *Entity) { e.ID = ID("TSK-" + strings.TrimPrefix(string(e.ID), "EPI-")) }},
		{"invalid ULID", func(e *Entity) { e.ID = "EPI-invalid" }},
		{"epic parent", func(e *Entity) { e.ParentID = "EPI-other" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			entity := valid.Clone()
			test.mutate(entity)
			if err := entity.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestCloneIsIndependent(t *testing.T) {
	now := time.Now()
	entity, err := NewEntity(KindTask, "Task", "STO-01JEXAMPLE0000000000000", now)
	if err != nil {
		t.Fatal(err)
	}
	entity.DependsOn = []ID{"BUG-1"}
	entity.CompletedAt = &now
	clone := entity.Clone()
	clone.DependsOn[0] = "BUG-2"
	*clone.CompletedAt = now.Add(time.Hour)
	if entity.DependsOn[0] != "BUG-1" || !entity.CompletedAt.Equal(now) {
		t.Fatal("clone shares mutable data")
	}
}

func TestEntityPriorityAllowsZeroAndLargeValues(t *testing.T) {
	for _, priority := range []int64{0, 1, int64(^uint64(0) >> 1)} {
		entity, err := NewEntity(KindTask, "Boundary", "STO-01ARZ3NDEKTSV4RRFFQ69G5FAV", time.Now())
		if err != nil {
			t.Fatal(err)
		}
		entity.Priority = priority
		if err := entity.Validate(); err != nil {
			t.Errorf("priority %d was rejected: %v", priority, err)
		}
	}
}
