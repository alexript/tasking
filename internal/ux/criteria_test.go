package ux

import (
	"strings"
	"testing"
)

func criteriaSnapshot(page string, visible bool) UXSnapshot {
	return UXSnapshot{
		Page: page, Width: 120, Height: 40, Text: page + " content",
		Controls: []ControlSnapshot{
			{ControlID: "main.entities", Label: "Entities", Value: "", Role: "tree", Visible: visible},
			{ControlID: "main.details", Label: "Details", Value: "Cart", Role: "text", Visible: true},
		},
		FocusControlID: "main.entities",
		Status:         StatusSnapshot{Text: "Error: bad priority", Level: StatusLevelError},
		Cursor:         CursorSnapshot{X: 1, Y: 1, Visible: visible},
		State:          AppStateSnapshot{Mode: page, SelectedEntityID: "TSK-1", EntityCount: 2, Dirty: true, Busy: false},
	}
}

// treeTextSnapshot is a main snapshot whose tree control carries the rendered
// node lines in Text while Value holds only the selected entity ID.
func treeTextSnapshot(nodeText string) UXSnapshot {
	snapshot := criteriaSnapshot("main", true)
	for i := range snapshot.Controls {
		if snapshot.Controls[i].ControlID == "main.entities" {
			snapshot.Controls[i].Value = "BUG-SEL"
			snapshot.Controls[i].Text = "Epic\nStory\n" + nodeText
		}
	}
	return snapshot
}

func TestEvaluateCriterionAtMatchers(t *testing.T) {
	t.Parallel()

	snapshot := criteriaSnapshot("main", true)
	tests := []struct {
		name      string
		criterion SuccessCriteria
		snapshot  UXSnapshot
		want      bool
	}{
		{name: "control visible", criterion: SuccessCriteria{ControlID: "main.entities"}, want: true},
		{name: "control hidden", criterion: SuccessCriteria{ControlID: "main.entities"}, snapshot: criteriaSnapshot("main", false), want: false},
		{name: "unknown control", criterion: SuccessCriteria{ControlID: "missing"}, want: false},
		{name: "control label expected", criterion: SuccessCriteria{ControlID: "main.details", Expected: "Cart"}, want: true},
		{name: "control value mismatch", criterion: SuccessCriteria{ControlID: "main.details", Expected: "Missing"}, want: false},
		{name: "page text", criterion: SuccessCriteria{Expected: "main content"}, want: true},
		{name: "page text mismatch", criterion: SuccessCriteria{Expected: "absent text"}, want: false},
		{name: "page equal", criterion: SuccessCriteria{Page: "main"}, want: true},
		{name: "page mismatch", criterion: SuccessCriteria{Page: "search"}, want: false},
		{name: "focus equal", criterion: SuccessCriteria{Focus: "main.entities"}, want: true},
		{name: "focus mismatch", criterion: SuccessCriteria{Focus: "main.details"}, want: false},
		{name: "cursor visible", criterion: SuccessCriteria{Cursor: OptionalBool(true)}, want: true},
		{name: "cursor hidden", criterion: SuccessCriteria{Cursor: OptionalBool(false)}, want: false},
		{name: "state dirty", criterion: SuccessCriteria{StateDirty: OptionalBool(true)}, want: true},
		{name: "state clean", criterion: SuccessCriteria{StateDirty: OptionalBool(false)}, want: false},
		{name: "state busy", criterion: SuccessCriteria{StateBusy: OptionalBool(true)}, want: false},
		{name: "state idle", criterion: SuccessCriteria{StateBusy: OptionalBool(false)}, want: true},
		{name: "state selected", criterion: SuccessCriteria{StateSelected: "TSK-1"}, want: true},
		{name: "state selected mismatch", criterion: SuccessCriteria{StateSelected: "TSK-2"}, want: false},
		{name: "state min entities", criterion: SuccessCriteria{StateMinEntities: 2}, want: true},
		{name: "state min entities unmet", criterion: SuccessCriteria{StateMinEntities: 3}, want: false},
		{name: "status error", criterion: SuccessCriteria{StatusLevel: StatusLevelError}, want: true},
		{name: "status info", criterion: SuccessCriteria{StatusLevel: StatusLevelInfo}, want: false},
		{name: "status text", criterion: SuccessCriteria{StatusText: "bad priority"}, want: true},
		{name: "status text mismatch", criterion: SuccessCriteria{StatusText: "saved"}, want: false},
		{name: "tree control expected matches rendered text", criterion: SuccessCriteria{ControlID: "main.entities", Expected: "Movable task"}, snapshot: treeTextSnapshot("Movable task"), want: true},
		{name: "tree control expected absent from rendered text", criterion: SuccessCriteria{ControlID: "main.entities", Expected: "Movable task"}, want: false},
		{name: "combined matchers hold", criterion: SuccessCriteria{Page: "main", Focus: "main.entities", Cursor: OptionalBool(true), StateMinEntities: 1, StatusLevel: StatusLevelError}, want: true},
		{name: "combined matchers fail", criterion: SuccessCriteria{Page: "main", Focus: "main.entities", StateMinEntities: 5}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := snapshot
			if tt.snapshot.Page != "" {
				target = tt.snapshot
			}
			achieved, _ := EvaluateCriterionAt(tt.criterion, target)
			if achieved != tt.want {
				t.Fatalf("EvaluateCriterionAt() = %v, want %v", achieved, tt.want)
			}
		})
	}
}

func TestEvaluateCriteriaTransientSnapshot(t *testing.T) {
	t.Parallel()

	criterion := SuccessCriteria{ID: "error-shown", Description: "An error is shown", StatusLevel: StatusLevelError}
	final := criteriaSnapshot("main", true)
	final.Status = StatusSnapshot{Text: "Ready", Level: StatusLevelInfo}
	transient := criteriaSnapshot("entity-form", true)
	steps := []Step{{Number: 1, Before: &final, After: &transient}}

	results := EvaluateCriteria([]SuccessCriteria{criterion}, &final, steps)
	if len(results) != 1 || !results[0].Achieved {
		t.Fatalf("results = %#v", results)
	}
	if results[0].EvidenceIDs[0] != "screen-step-000001-after" {
		t.Fatalf("evidence = %#v", results[0].EvidenceIDs)
	}
}

func TestSuccessCriteriaObservability(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		criterion SuccessCriteria
		observed  bool
	}{
		{name: "description only", criterion: SuccessCriteria{ID: "c1", Description: "Works"}, observed: false},
		{name: "blank control", criterion: SuccessCriteria{ID: "c1", Description: "Works", ControlID: "  "}, observed: false},
		{name: "control", criterion: SuccessCriteria{ID: "c1", Description: "Works", ControlID: "main.entities"}, observed: true},
		{name: "expected", criterion: SuccessCriteria{ID: "c1", Description: "Works", Expected: "Ready"}, observed: true},
		{name: "page", criterion: SuccessCriteria{ID: "c1", Description: "Works", Page: "main"}, observed: true},
		{name: "focus", criterion: SuccessCriteria{ID: "c1", Description: "Works", Focus: "main.entities"}, observed: true},
		{name: "cursor false", criterion: SuccessCriteria{ID: "c1", Description: "Works", Cursor: OptionalBool(false)}, observed: true},
		{name: "state dirty", criterion: SuccessCriteria{ID: "c1", Description: "Works", StateDirty: OptionalBool(false)}, observed: true},
		{name: "state busy", criterion: SuccessCriteria{ID: "c1", Description: "Works", StateBusy: OptionalBool(true)}, observed: true},
		{name: "state selected", criterion: SuccessCriteria{ID: "c1", Description: "Works", StateSelected: "TSK-1"}, observed: true},
		{name: "min entities zero", criterion: SuccessCriteria{ID: "c1", Description: "Works", StateMinEntities: 0}, observed: false},
		{name: "min entities positive", criterion: SuccessCriteria{ID: "c1", Description: "Works", StateMinEntities: 1}, observed: true},
		{name: "status level", criterion: SuccessCriteria{ID: "c1", Description: "Works", StatusLevel: StatusLevelError}, observed: true},
		{name: "status text", criterion: SuccessCriteria{ID: "c1", Description: "Works", StatusText: "Error:"}, observed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.criterion.Validate()
			if tt.observed && err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
			if !tt.observed && err == nil {
				t.Fatal("Validate() = nil, want expectation error")
			}
			if got := tt.criterion.Observable(); got != tt.observed {
				t.Fatalf("Observable() = %v, want %v", got, tt.observed)
			}
		})
	}
}

func TestSuccessCriteriaValidateRejectsInvalidMatchers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		criterion SuccessCriteria
		want      string
	}{
		{name: "blank expected", criterion: SuccessCriteria{ID: "c1", Description: "Works", Expected: " "}, want: "expected cannot be blank"},
		{name: "blank page", criterion: SuccessCriteria{ID: "c1", Description: "Works", Page: " "}, want: "page cannot be blank"},
		{name: "blank focus", criterion: SuccessCriteria{ID: "c1", Description: "Works", Focus: " "}, want: "focus cannot be blank"},
		{name: "blank selected", criterion: SuccessCriteria{ID: "c1", Description: "Works", StateSelected: " "}, want: "state_selected cannot be blank"},
		{name: "blank status text", criterion: SuccessCriteria{ID: "c1", Description: "Works", StatusText: " "}, want: "status_contains cannot be blank"},
		{name: "unknown status level", criterion: SuccessCriteria{ID: "c1", Description: "Works", StatusLevel: "panic"}, want: `status_level must be "info" or "error"`},
		{name: "negative min entities", criterion: SuccessCriteria{ID: "c1", Description: "Works", StateMinEntities: -1}, want: "state_min_entities must be a positive count"},
		{name: "missing id", criterion: SuccessCriteria{Description: "Works", ControlID: "main.entities"}, want: "id is required"},
		{name: "missing description", criterion: SuccessCriteria{ID: "c1", ControlID: "main.entities"}, want: "description is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.criterion.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() = %v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestCopyCriteriaIsDeep(t *testing.T) {
	t.Parallel()

	original := []SuccessCriteria{{ID: "c1", Description: "Works", Cursor: OptionalBool(true), StateDirty: OptionalBool(false)}}
	copied := CopyCriteria(original)
	*copied[0].Cursor = false
	*copied[0].StateDirty = true
	if !*original[0].Cursor || *original[0].StateDirty {
		t.Fatalf("copy aliased the original: %#v", original)
	}
}

func TestCompareCriteriaFields(t *testing.T) {
	t.Parallel()

	base := SuccessCriteria{ID: "c1", Description: "Works", ControlID: "main.entities"}
	tests := []struct {
		name   string
		mutate func(*SuccessCriteria)
	}{
		{name: "description", mutate: func(c *SuccessCriteria) { c.Description = "Different" }},
		{name: "control", mutate: func(c *SuccessCriteria) { c.ControlID = "main.details" }},
		{name: "expected", mutate: func(c *SuccessCriteria) { c.Expected = "Other" }},
		{name: "page", mutate: func(c *SuccessCriteria) { c.Page = "search" }},
		{name: "focus", mutate: func(c *SuccessCriteria) { c.Focus = "main.details" }},
		{name: "cursor", mutate: func(c *SuccessCriteria) { c.Cursor = OptionalBool(true) }},
		{name: "state dirty", mutate: func(c *SuccessCriteria) { c.StateDirty = OptionalBool(true) }},
		{name: "state busy", mutate: func(c *SuccessCriteria) { c.StateBusy = OptionalBool(true) }},
		{name: "state selected", mutate: func(c *SuccessCriteria) { c.StateSelected = "TSK-2" }},
		{name: "min entities", mutate: func(c *SuccessCriteria) { c.StateMinEntities = 3 }},
		{name: "status level", mutate: func(c *SuccessCriteria) { c.StatusLevel = StatusLevelError }},
		{name: "status text", mutate: func(c *SuccessCriteria) { c.StatusText = "Error:" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := base
			tt.mutate(&next)
			reasons := CompareCriteria([]SuccessCriteria{base}, []SuccessCriteria{next})
			if len(reasons) != 1 || !strings.Contains(reasons[0], "was modified") {
				t.Fatalf("reasons = %#v", reasons)
			}
		})
	}
	removals := CompareCriteria([]SuccessCriteria{base}, nil)
	if len(removals) != 1 || !strings.Contains(removals[0], "was removed") {
		t.Fatalf("removal reasons = %#v", removals)
	}
	if reasons := CompareCriteria([]SuccessCriteria{base}, []SuccessCriteria{base, {ID: "c2", Description: "Extra", Expected: "OK"}}); len(reasons) != 0 {
		t.Fatalf("adding a criterion is incompatible: %#v", reasons)
	}
}

func TestFormatCriteriaLabel(t *testing.T) {
	t.Parallel()

	label := FormatCriteriaLabel(SuccessCriteria{
		ID: "created", Description: "The created task\nis visible", ControlID: "main.entities",
		Expected: "Created task", Page: "main", Cursor: OptionalBool(true), StateMinEntities: 2, StatusText: "Error:",
	})
	for _, wanted := range []string{"created", "The created task", "control main.entities", `expected "Created task"`, "page main", "cursor visible", "entities >= 2", `status "Error:"`} {
		if !strings.Contains(label, wanted) {
			t.Fatalf("label %q misses %q", label, wanted)
		}
	}
	plain := FormatCriteriaLabel(SuccessCriteria{ID: "c1", Description: "Works", Expected: "OK"})
	if !strings.Contains(plain, `expected "OK"`) || strings.Contains(plain, "control") {
		t.Fatalf("plain label = %q", plain)
	}
}

func TestUpdateScenarioFieldsReplacesCriteriaBlock(t *testing.T) {
	t.Parallel()

	source := "id: checkout\nversion: 1\ngoal: Buy\nfixture:\n  version: 1\n  entities:\n    - id: cart\n      kind: epic\n      title: Cart\nsuccess_criteria:\n  - id: confirmed\n    description: The order is confirmed\n    expected: Order confirmed\nmax_steps: 12\n"
	updated, err := UpdateScenarioFields([]byte(source), ScenarioFields{
		Version: 2, Goal: "Buy", MaxSteps: 12,
		Criteria: &[]SuccessCriteria{
			{ID: "confirmed", Description: "The order is confirmed", ControlID: "main.entities"},
			{ID: "paid", Description: "The payment is recorded", Expected: "Paid", StatusLevel: StatusLevelInfo},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	text := string(updated)
	if !strings.Contains(text, "    - id: confirmed\n      description: The order is confirmed\n      control_id: main.entities\n") {
		t.Fatalf("criteria block was not replaced:\n%s", text)
	}
	if !strings.Contains(text, "status_level: info") || !strings.Contains(text, "- id: paid") {
		t.Fatalf("new criterion is missing:\n%s", text)
	}
	if !strings.Contains(text, "  entities:\n    - id: cart\n      kind: epic\n      title: Cart\n") {
		t.Fatalf("fixture block was damaged:\n%s", text)
	}
	if !strings.Contains(text, "goal: Buy\n") || !strings.Contains(text, "max_steps: 12\n") {
		t.Fatalf("top-level fields were lost:\n%s", text)
	}
}

func TestUpdateScenarioFieldsPreservesCriteriaByDefault(t *testing.T) {
	t.Parallel()

	source := "id: checkout\nversion: 1\ngoal: Buy\nfixture:\n  version: 1\n  entities: []\nsuccess_criteria:\n  - id: confirmed\n    description: The order is confirmed\n    expected: Order confirmed\nmax_steps: 12\n"
	updated, err := UpdateScenarioFields([]byte(source), ScenarioFields{Version: 2, Goal: "Buy", MaxSteps: 12})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(updated); !strings.Contains(got, "  - id: confirmed\n    description: The order is confirmed\n    expected: Order confirmed\n") {
		t.Fatalf("nil criteria rewrote the criteria block:\n%s", got)
	}
}

func TestUpdateScenarioFieldsMissingCriteriaBlock(t *testing.T) {
	t.Parallel()

	source := "id: checkout\nversion: 1\ngoal: Buy\nfixture:\n  version: 1\n  entities: []\nmax_steps: 12\n"
	if _, err := UpdateScenarioFields([]byte(source), ScenarioFields{
		Version: 1, Goal: "Buy", MaxSteps: 12,
		Criteria: &[]SuccessCriteria{{ID: "c1", Description: "Works", Expected: "OK"}},
	}); err == nil || !strings.Contains(err.Error(), "success_criteria block") {
		t.Fatalf("missing criteria block error = %v", err)
	}
}

func TestScenarioTemplateCriteriaAreValid(t *testing.T) {
	t.Parallel()

	content, err := ScenarioTemplate("sample-scenario", "Sample")
	if err != nil {
		t.Fatal(err)
	}
	scenario, err := ParseResource[Scenario]("scenario", strings.NewReader(string(content)))
	if err != nil {
		t.Fatal(err)
	}
	if err := scenario.Validate(); err != nil {
		t.Fatalf("template scenario is invalid: %v", err)
	}
	if len(scenario.SuccessCriteria) != 1 || scenario.SuccessCriteria[0].ControlID != "main.entities" {
		t.Fatalf("template criteria = %#v", scenario.SuccessCriteria)
	}
}
