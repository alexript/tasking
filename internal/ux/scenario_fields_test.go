package ux

import (
	"strings"
	"testing"
)

const updateScenarioSource = `id: checkout
version: 1
title: Old title
goal: Old goal
fixture:
  version: 1
  entities:
    - id: cart
      kind: epic
      title: Cart
success_criteria:
  - id: confirmed
    description: The order is confirmed
max_steps: 12
`

func TestUpdateScenarioFieldsSurgical(t *testing.T) {
	updated, err := UpdateScenarioFields([]byte(updateScenarioSource), ScenarioFields{
		Version: 2, Title: "New title", Goal: "New goal", MaxSteps: 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	text := string(updated)
	for _, wanted := range []string{"version: 2", "title: New title", "goal: New goal", "max_steps: 20"} {
		if !strings.Contains(text, wanted) {
			t.Fatalf("updated YAML misses %q:\n%s", wanted, text)
		}
	}
	if !strings.Contains(text, "  entities:\n    - id: cart\n      kind: epic\n      title: Cart\n") {
		t.Fatalf("fixture block changed:\n%s", text)
	}
	if !strings.Contains(text, "  - id: confirmed\n    description: The order is confirmed\n") {
		t.Fatalf("criteria block changed:\n%s", text)
	}
	scenario, err := ParseResource[Scenario]("checkout", strings.NewReader(text))
	if err != nil || scenario.Version != 2 || scenario.MaxSteps != 20 {
		t.Fatalf("parsed = %#v, %v", scenario, err)
	}
}

func TestUpdateScenarioFieldsTitleAddRemove(t *testing.T) {
	source := strings.Replace(updateScenarioSource, "title: Old title\n", "", 1)
	updated, err := UpdateScenarioFields([]byte(source), ScenarioFields{Version: 1, Title: "Added", Goal: "Old goal", MaxSteps: 12})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(updated), "\n")
	if lines[1] != "version: 1" || lines[2] != "title: Added" || lines[3] != "goal: Old goal" {
		t.Fatalf("title was not inserted after version:\n%s", updated)
	}

	updated, err = UpdateScenarioFields(updated, ScenarioFields{Version: 1, Title: "", Goal: "Old goal", MaxSteps: 12})
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(updated), "\n") {
		if strings.HasPrefix(line, "title:") {
			t.Fatalf("title was not removed:\n%s", updated)
		}
	}
}

func TestUpdateScenarioFieldsQuotedAndMultiline(t *testing.T) {
	updated, err := UpdateScenarioFields([]byte(updateScenarioSource), ScenarioFields{
		Version: 1, Title: "Has: colon #hash", Goal: "Line one\nLine two", MaxSteps: 12,
	})
	if err != nil {
		t.Fatal(err)
	}
	text := string(updated)
	if !strings.Contains(text, "title: 'Has: colon #hash'") {
		t.Fatalf("quoted title missing:\n%s", text)
	}
	if !strings.Contains(text, "goal: |-\n  Line one\n  Line two\n") {
		t.Fatalf("multiline goal missing:\n%s", text)
	}
	scenario, err := ParseResource[Scenario]("checkout", strings.NewReader(text))
	if err != nil || scenario.Goal != "Line one\nLine two" {
		t.Fatalf("parsed = %#v, %v", scenario, err)
	}
}

func TestUpdateScenarioFieldsMissingField(t *testing.T) {
	if _, err := UpdateScenarioFields([]byte("id: x\nfixture:\n  version: 1\n"), ScenarioFields{}); err == nil {
		t.Fatal("missing top-level fields were accepted")
	}
}

func TestUpdateScenarioFieldsPreservesFixtureByDefault(t *testing.T) {
	updated, err := UpdateScenarioFields([]byte(updateScenarioSource), ScenarioFields{
		Version: 2, Title: "New title", Goal: "New goal", MaxSteps: 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updated), "  entities:\n    - id: cart\n      kind: epic\n      title: Cart\n") {
		t.Fatalf("nil fixture rewrote the fixture block:\n%s", updated)
	}
}

func TestUpdateScenarioFieldsReplacesFixtureBlock(t *testing.T) {
	updated, err := UpdateScenarioFields([]byte(updateScenarioSource), ScenarioFields{
		Version: 2, Title: "New title", Goal: "New goal", MaxSteps: 20,
		Fixture: &Fixture{
			Version: 1,
			Entities: []FixtureEntity{
				{ID: "cart", Kind: "epic", Title: "Cart"},
				{ID: "pay", Kind: "task", Title: "Pay", ParentID: "cart", Priority: 5, DependsOn: []string{"cart"}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	text := string(updated)
	scenario, err := ParseResource[Scenario]("checkout", strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if len(scenario.Fixture.Entities) != 2 || scenario.Fixture.Entities[1].ID != "pay" ||
		scenario.Fixture.Entities[1].ParentID != "cart" || scenario.Fixture.Entities[1].Priority != 5 {
		t.Fatalf("fixture block was not replaced: %#v", scenario.Fixture)
	}
	if !strings.Contains(text, "goal: New goal\n") || !strings.Contains(text, "max_steps: 20") {
		t.Fatalf("top-level fields were lost:\n%s", text)
	}
	if !strings.Contains(text, "success_criteria:\n") || !strings.Contains(text, "The order is confirmed") {
		t.Fatalf("criteria block was damaged:\n%s", text)
	}
}

func TestUpdateScenarioFieldsMissingFixtureBlock(t *testing.T) {
	start := strings.Index(updateScenarioSource, "fixture:")
	end := strings.Index(updateScenarioSource, "success_criteria:")
	missing := updateScenarioSource[:start] + updateScenarioSource[end:]
	if _, err := UpdateScenarioFields([]byte(missing), ScenarioFields{
		Version: 1, Goal: "g", MaxSteps: 1, Fixture: &Fixture{Version: 1},
	}); err == nil || !strings.Contains(err.Error(), "fixture block") {
		t.Fatalf("missing fixture block error = %v", err)
	}
}
