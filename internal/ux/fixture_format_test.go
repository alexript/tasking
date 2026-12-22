package ux

import (
	"strings"
	"testing"
)

func TestFormatFixtureEntityLabel(t *testing.T) {
	tests := []struct {
		name   string
		entity FixtureEntity
		want   string
	}{
		{"minimal", FixtureEntity{ID: "cart", Kind: "epic", Title: "Cart"}, "epic cart · Cart"},
		{
			"full",
			FixtureEntity{ID: "pay", Kind: "task", Title: "Pay", Priority: 20, State: "done", DependsOn: []string{"a", "b"}},
			"task pay · Pay · p20 · done · deps 2",
		},
		{"multiline title", FixtureEntity{ID: "x", Kind: "bug", Title: "First\nSecond"}, "bug x · First"},
		{"priority zero omitted", FixtureEntity{ID: "x", Kind: "story", Title: "Y", Priority: 0}, "story x · Y"},
	}
	for _, test := range tests {
		if got := FormatFixtureEntityLabel(test.entity); got != test.want {
			t.Fatalf("%s: label = %q, want %q", test.name, got, test.want)
		}
	}
}

func TestCopyFixtureIsDeep(t *testing.T) {
	original := Fixture{Version: 1, Entities: []FixtureEntity{
		{ID: "a", Kind: "epic", Title: "A", DependsOn: []string{"b"}},
	}}
	copied := CopyFixture(original)
	copied.Entities[0].Title = "Changed"
	copied.Entities[0].DependsOn[0] = "c"
	if original.Entities[0].Title != "A" || original.Entities[0].DependsOn[0] != "b" {
		t.Fatalf("copy mutated the original fixture: %#v", original)
	}
}

func TestCompareFixtures(t *testing.T) {
	base := Fixture{Version: 1, Entities: []FixtureEntity{
		{ID: "epic", Kind: "epic", Title: "Epic"},
		{ID: "task", Kind: "task", Title: "Task", ParentID: "epic"},
	}}

	if reasons := CompareFixtures(base, CopyFixture(base)); len(reasons) != 0 {
		t.Fatalf("identical fixtures compared incompatible: %v", reasons)
	}

	added := CopyFixture(base)
	added.Entities = append(added.Entities, FixtureEntity{ID: "extra", Kind: "story", Title: "Extra", ParentID: "epic"})
	if reasons := CompareFixtures(base, added); len(reasons) != 0 {
		t.Fatalf("additions must stay compatible: %v", reasons)
	}

	removed := CopyFixture(base)
	removed.Entities = removed.Entities[:1]
	reasons := CompareFixtures(base, removed)
	if len(reasons) != 1 || !strings.Contains(reasons[0], `"task" was removed`) {
		t.Fatalf("removal reasons = %v", reasons)
	}

	modified := CopyFixture(base)
	modified.Entities[1].Title = "Changed"
	reasons = CompareFixtures(base, modified)
	if len(reasons) != 1 || !strings.Contains(reasons[0], `"task" was modified`) {
		t.Fatalf("modification reasons = %v", reasons)
	}

	decreased := CopyFixture(base)
	decreased.Version = 0
	reasons = CompareFixtures(base, decreased)
	if len(reasons) != 1 || !strings.Contains(reasons[0], "fixture version decreased") {
		t.Fatalf("version reasons = %v", reasons)
	}

	depOrder := CopyFixture(base)
	depOrder.Entities[1].DependsOn = []string{"z", "a"}
	reordered := CopyFixture(depOrder)
	reordered.Entities[1].DependsOn = []string{"a", "z"}
	if reasons := CompareFixtures(depOrder, reordered); len(reasons) != 0 {
		t.Fatalf("dependency order is not part of compatibility: %v", reasons)
	}
}
