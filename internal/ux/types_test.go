package ux

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDefinitionsJSONRoundTrip(t *testing.T) {
	t.Parallel()

	persona := Persona{
		ID:          "newcomer",
		Version:     CurrentPersonaVersion,
		Name:        "New user",
		Description: "First project management session",
		Experience:  "none",
		Goals:       []string{"Create work", "Understand navigation"},
	}
	assertJSONRoundTrip(t, persona)

	scenario := Scenario{
		ID:      "create-first-task",
		Version: CurrentScenarioVersion,
		Title:   "Create first task",
		Goal:    "Create a task through the interface",
		Fixture: Fixture{
			Version: CurrentFixtureVersion,
			Entities: []FixtureEntity{
				{ID: "epic", Kind: "epic", Title: "Delivery", Priority: 10, State: "open"},
				{ID: "story", Kind: "story", Title: "First release", ParentID: "epic", Priority: 20, State: "open"},
				{ID: "other-task", Kind: "task", Title: "Prepare environment", ParentID: "story", Priority: 25, State: "done"},
				{
					ID: "task", Kind: "task", Title: "Prepare release", ParentID: "story",
					Description: "Use the public interface", Priority: 30, State: "ready",
					DependsOn: []string{"other-task"},
				},
			},
		},
		SuccessCriteria: []SuccessCriteria{
			{ID: "task-created", Description: "The new task is visible", ControlID: "main.entities", Expected: "Prepare release"},
		},
		MaxSteps: 40,
	}
	assertJSONRoundTrip(t, scenario)
}

func TestReportJSONRoundTrip(t *testing.T) {
	t.Parallel()

	report := validReport()
	report.InitialSnapshot = validSnapshot("main")
	report.FinalSnapshot = validSnapshot("entity-form")
	report.ReplayOfReportID = "RPT-ORIGINAL"
	report.Steps[0].Before = validSnapshot("main")
	report.Steps[0].StateChanges = []StateChange{
		{Path: "state.selected_entity_id", Before: "TSK-1", After: "TSK-2"},
		{Path: "state.entity_count", Before: "1", After: "2"},
	}
	report.Steps[0].EvidenceIDs = []string{"snapshot-after", "snapshot-before"}
	report.Steps[0].Events = []ServiceEvent{
		{Sequence: 1, Timestamp: report.StartedAt.Add(time.Second), Operation: "open_form", EntityID: "TSK-2", Message: "opened", Success: true},
	}
	report.Steps[0].LimitReached = true
	report.Events = []ServiceEvent{
		{Sequence: 1, Timestamp: report.StartedAt, Operation: "start", Success: true},
		{Sequence: 2, Timestamp: report.FinishedAt, Operation: "finish", EntityID: "TSK-2", Message: "created", Success: true},
	}
	report.Criteria = []CriterionResult{
		{CriterionID: "task-created", Achieved: true, Actual: "Prepare release", EvidenceIDs: []string{"snapshot-after"}},
	}

	assertJSONRoundTrip(t, report)
}

func TestReportSerializationDeterministic(t *testing.T) {
	t.Parallel()

	original := validReport()
	original.Steps = append(original.Steps, Step{
		Number:      2,
		Timestamp:   time.Date(2026, 12, 17, 15, 0, 1, 0, time.UTC),
		Expectation: "The form remains visible",
		Action:      Action{Text: &TextAction{Text: "Задача"}},
		After:       validSnapshot("entity-form"),
		EvidenceIDs: []string{"snapshot-before", "snapshot-after"},
	})
	original.Findings = append(original.Findings, Finding{
		ID: "finding-2", Origin: FindingOriginAgent, Category: "wording", Severity: "low",
		ScenarioID: "create-first-task", Screen: "entity-form", Expected: "Clear label",
		Actual: "Abbreviation", Impact: "Meaning is unclear", EvidenceIDs: []string{"snapshot-after"},
	})
	original.Evidence = append(original.Evidence, Evidence{ID: "event-log", Kind: "events", Path: "events.jsonl", StepNumber: 2})
	original.Events = []ServiceEvent{
		{Sequence: 2, Timestamp: original.FinishedAt, Operation: "finish", Success: true},
		{Sequence: 1, Timestamp: original.StartedAt, Operation: "start", Success: true},
	}
	original.Criteria = []CriterionResult{
		{CriterionID: "z-last", Actual: "no", EvidenceIDs: []string{"snapshot-after", "snapshot-before"}},
		{CriterionID: "a-first", Achieved: true, Actual: "yes"},
	}

	shuffled := original
	shuffled.Steps = slices.Clone(original.Steps)
	shuffled.Findings = slices.Clone(original.Findings)
	shuffled.Evidence = slices.Clone(original.Evidence)
	shuffled.Events = slices.Clone(original.Events)
	shuffled.Criteria = slices.Clone(original.Criteria)
	slices.Reverse(shuffled.Steps)
	slices.Reverse(shuffled.Findings)
	slices.Reverse(shuffled.Evidence)
	slices.Reverse(shuffled.Events)
	slices.Reverse(shuffled.Criteria)
	shuffled.Steps[1].After = validSnapshot(original.Steps[0].After.Page)
	shuffled.Steps[1].After.Controls = slices.Clone(original.Steps[0].After.Controls)
	slices.Reverse(shuffled.Steps[1].After.Controls)
	shuffled.Steps[1].After.Bindings = slices.Clone(original.Steps[0].After.Bindings)
	slices.Reverse(shuffled.Steps[1].After.Bindings)
	shuffled.Steps[1].EvidenceIDs = slices.Clone(original.Steps[0].EvidenceIDs)
	slices.Reverse(shuffled.Steps[1].EvidenceIDs)

	first, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal(original): %v", err)
	}
	second, err := json.Marshal(shuffled)
	if err != nil {
		t.Fatalf("Marshal(shuffled): %v", err)
	}
	if string(first) != string(second) {
		t.Fatalf("serialization differs\nfirst:  %s\nsecond: %s", first, second)
	}
}

func TestScenarioValidateRequiredFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*Scenario)
		want   string
	}{
		{name: "id", mutate: func(s *Scenario) { s.ID = " " }, want: "id is required"},
		{name: "version", mutate: func(s *Scenario) { s.Version = 0 }, want: "version must be positive"},
		{name: "goal", mutate: func(s *Scenario) { s.Goal = "" }, want: "goal is required"},
		{name: "fixture", mutate: func(s *Scenario) { s.Fixture.Version = 0 }, want: "fixture: version"},
		{name: "criteria", mutate: func(s *Scenario) { s.SuccessCriteria = nil }, want: "success_criteria"},
		{name: "criterion id", mutate: func(s *Scenario) { s.SuccessCriteria[0].ID = "" }, want: "success_criteria[0]: id"},
		{name: "criterion without expectations", mutate: func(s *Scenario) { s.SuccessCriteria[0].ControlID = "" }, want: "success_criteria[0]: expectation is required"},
		{name: "criterion blank expectation", mutate: func(s *Scenario) { s.SuccessCriteria[0].ControlID = "  " }, want: "success_criteria[0]: control_id"},
		{name: "criterion status level", mutate: func(s *Scenario) { s.SuccessCriteria[0].StatusLevel = "panic" }, want: "success_criteria[0]: status_level"},
		{name: "criterion negative min entities", mutate: func(s *Scenario) { s.SuccessCriteria[0].StateMinEntities = -1 }, want: "success_criteria[0]: state_min_entities"},
		{name: "max steps zero", mutate: func(s *Scenario) { s.MaxSteps = 0 }, want: "max_steps"},
		{name: "max steps excessive", mutate: func(s *Scenario) { s.MaxSteps = 1001 }, want: "max_steps"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scenario := validScenario()
			tt.mutate(&scenario)
			if err := scenario.Validate(); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestFixtureValidateReferences(t *testing.T) {
	t.Parallel()

	fixture := validScenario().Fixture
	fixture.Entities[0].ParentID = "missing"
	if err := fixture.Validate(); err == nil || !strings.Contains(err.Error(), "entities[0].parent_id") {
		t.Fatalf("Validate() parent error = %v", err)
	}

	fixture = validWorkFixture()
	fixture.Entities[2].DependsOn = []string{"missing"}
	if err := fixture.Validate(); err == nil || !strings.Contains(err.Error(), "entities[2].depends_on: unknown entity") {
		t.Fatalf("Validate() dependency error = %v", err)
	}
}

func TestFixtureValidateDependencyCycles(t *testing.T) {
	t.Parallel()

	for _, count := range []int{2, 3} {
		t.Run(fmt.Sprintf("%d entities", count), func(t *testing.T) {
			fixture := Fixture{
				Version: CurrentFixtureVersion,
				Entities: []FixtureEntity{
					{ID: "epic", Kind: "epic", Title: "Epic", State: "open"},
					{ID: "story", Kind: "story", Title: "Story", ParentID: "epic", State: "open"},
				},
			}
			for i := 0; i < count; i++ {
				fixture.Entities = append(fixture.Entities, FixtureEntity{
					ID: fmt.Sprintf("task-%d", i), Kind: "task", Title: "Task", ParentID: "story",
					State: "ready", DependsOn: []string{fmt.Sprintf("task-%d", (i+1)%count)},
				})
			}
			if err := fixture.Validate(); err == nil || !strings.Contains(err.Error(), "dependency cycle") {
				t.Fatalf("Validate() error = %v", err)
			}
		})
	}
}

func TestStepValidateExpectationAndSingleAction(t *testing.T) {
	t.Parallel()

	step := validReport().Steps[0]
	step.Expectation = "\t"
	if err := step.Validate(); err == nil || !strings.Contains(err.Error(), "expectation") {
		t.Fatalf("Validate() expectation error = %v", err)
	}

	step = validReport().Steps[0]
	step.Action.Resize = &ResizeAction{Width: 80, Height: 24}
	if err := step.Validate(); err == nil || !strings.Contains(err.Error(), "exactly one") {
		t.Fatalf("Validate() action error = %v", err)
	}
}

func TestFindingValidateRuleMetadataAndEvidence(t *testing.T) {
	t.Parallel()

	finding := validReport().Findings[0]
	finding.RuleID = ""
	if err := finding.Validate(); err == nil || !strings.Contains(err.Error(), "rule_id") {
		t.Fatalf("Validate() rule error = %v", err)
	}

	finding = validReport().Findings[0]
	finding.EvidenceIDs = nil
	if err := finding.Validate(); err == nil || !strings.Contains(err.Error(), "evidence_ids") {
		t.Fatalf("Validate() evidence error = %v", err)
	}
}

func TestReportValidateEvidenceReferences(t *testing.T) {
	t.Parallel()

	report := validReport()
	report.Findings[0].EvidenceIDs = []string{"missing"}
	if err := report.Validate(); err == nil || !strings.Contains(err.Error(), "unknown evidence") {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestReportValidateForReplayToleratesMissingAfterSnapshots(t *testing.T) {
	t.Parallel()

	report := validReport()
	if err := report.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	stripped := report
	stripped.Steps = slices.Clone(report.Steps)
	stripped.Steps[0].After = nil
	if err := stripped.Validate(); err == nil || !strings.Contains(err.Error(), "after snapshot is required") {
		t.Fatalf("Validate() error = %v, want missing after snapshot", err)
	}
	if err := stripped.ValidateForReplay(); err != nil {
		t.Fatalf("ValidateForReplay() error = %v", err)
	}
	broken := stripped
	broken.Steps[0].Expectation = ""
	if err := broken.ValidateForReplay(); err == nil || !strings.Contains(err.Error(), "expectation is required") {
		t.Fatalf("ValidateForReplay() error = %v, want missing expectation", err)
	}
}

func TestUnsupportedVersions(t *testing.T) {
	t.Parallel()

	persona := Persona{ID: "newcomer", Version: CurrentPersonaVersion + 1, Name: "New user"}
	if err := persona.Validate(); err == nil || !strings.Contains(err.Error(), "unsupported version") {
		t.Fatalf("Persona.Validate() error = %v", err)
	}
	scenario := validScenario()
	scenario.Version++
	if err := scenario.Validate(); err != nil {
		t.Fatalf("Scenario.Validate() error = %v", err)
	}
	scenario.Version = 0
	if err := scenario.Validate(); err == nil || !strings.Contains(err.Error(), "version must be positive") {
		t.Fatalf("Scenario.Validate() error = %v", err)
	}
	fixture := validScenario().Fixture
	fixture.Version++
	if err := fixture.Validate(); err != nil {
		t.Fatalf("Fixture.Validate() error = %v", err)
	}
	fixture.Version = 0
	if err := fixture.Validate(); err == nil || !strings.Contains(err.Error(), "version must be positive") {
		t.Fatalf("Fixture.Validate() error = %v", err)
	}
	report := validReport()
	report.ReportVersion++
	if err := report.Validate(); err == nil || !strings.Contains(err.Error(), "unsupported report_version") {
		t.Fatalf("Report.Validate() error = %v", err)
	}
	report = validReport()
	report.ScenarioVersion++
	if err := report.Validate(); err != nil {
		t.Fatalf("Report.Validate() error = %v", err)
	}
	report = validReport()
	report.ScenarioVersion = 0
	if err := report.Validate(); err == nil || !strings.Contains(err.Error(), "scenario_version must be positive") {
		t.Fatalf("Report.Validate() error = %v", err)
	}
}

func TestReportValidateCriteria(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*Report)
		want   string
	}{
		{name: "empty id", mutate: func(r *Report) { r.Criteria[0].CriterionID = "" }, want: "criterion_id is required"},
		{name: "duplicate id", mutate: func(r *Report) { r.Criteria = append(r.Criteria, r.Criteria[0]) }, want: "duplicate criterion_id"},
		{name: "unknown evidence", mutate: func(r *Report) { r.Criteria[0].EvidenceIDs = []string{"missing"} }, want: "unknown evidence"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := validReport()
			tt.mutate(&report)
			if err := report.Validate(); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestReportAndEvidencePathsArePortable(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"../other", "a/b", `a\\b`, "."} {
		report := validReport()
		report.ID = id
		if err := report.Validate(); err == nil || !strings.Contains(err.Error(), "safe single path component") {
			t.Errorf("Report.Validate() id %q error = %v", id, err)
		}
	}
	for _, evidencePath := range []string{"../secret", "/tmp/screen", "screens/../screen", `screens\\screen`} {
		evidence := Evidence{ID: "screen", Kind: "snapshot", Path: evidencePath}
		if err := evidence.Validate(); err == nil || !strings.Contains(err.Error(), "clean relative path") {
			t.Errorf("Evidence.Validate() path %q error = %v", evidencePath, err)
		}
	}
}

func TestSnapshotValidateFocusAndBindings(t *testing.T) {
	t.Parallel()

	snapshot := validSnapshot("main")
	snapshot.FocusControlID = "missing"
	if err := snapshot.Validate(); err == nil || !strings.Contains(err.Error(), "unknown control") {
		t.Fatalf("Validate() focus reference error = %v", err)
	}

	snapshot = validSnapshot("main")
	snapshot.Controls[0].Focused = true
	if err := snapshot.Validate(); err == nil || !strings.Contains(err.Error(), "multiple focused") {
		t.Fatalf("Validate() multiple focus error = %v", err)
	}

	snapshot = validSnapshot("main")
	snapshot.Bindings[1].ID = snapshot.Bindings[0].ID
	if err := snapshot.Validate(); err == nil || !strings.Contains(err.Error(), "duplicate id") {
		t.Fatalf("Validate() binding error = %v", err)
	}
}

func TestCanonicalOrderingUsesTieBreakers(t *testing.T) {
	t.Parallel()

	snapshot := validSnapshot("main")
	snapshot.Bindings = []BindingSnapshot{
		{ID: "same", Key: "x", Description: "second", Enabled: true},
		{ID: "same", Key: "x", Description: "first", Enabled: false},
	}
	reversedSnapshot := *snapshot
	reversedSnapshot.Bindings = slices.Clone(snapshot.Bindings)
	slices.Reverse(reversedSnapshot.Bindings)
	assertSameJSON(t, snapshot, reversedSnapshot)

	step := validReport().Steps[0]
	step.StateChanges = []StateChange{{Path: "same", Before: "b"}, {Path: "same", Before: "a"}}
	step.Events = []ServiceEvent{
		{Sequence: 1, Timestamp: step.Timestamp, Operation: "second", Success: true},
		{Sequence: 1, Timestamp: step.Timestamp, Operation: "first", Success: true},
	}
	reversedStep := step
	reversedStep.StateChanges = slices.Clone(step.StateChanges)
	reversedStep.Events = slices.Clone(step.Events)
	slices.Reverse(reversedStep.StateChanges)
	slices.Reverse(reversedStep.Events)
	assertSameJSON(t, step, reversedStep)

	report := validReport()
	report.Criteria = []CriterionResult{
		{CriterionID: "same", Actual: "second", Achieved: true},
		{CriterionID: "same", Actual: "first"},
	}
	reversedReport := report
	reversedReport.Criteria = slices.Clone(report.Criteria)
	slices.Reverse(reversedReport.Criteria)
	assertSameJSON(t, report, reversedReport)
}

func TestActionJSONRoundTrip(t *testing.T) {
	t.Parallel()

	actions := []Action{
		{Key: &KeyAction{Key: "Tab", Modifiers: []string{"shift"}}},
		{Text: &TextAction{Text: "привет 世界"}},
		{Click: &ClickAction{ControlID: "entity-form.save", X: 10, Y: 5, Button: "left"}},
		{Resize: &ResizeAction{Width: 80, Height: 24}},
		{StorageWrite: &StorageWriteAction{Path: ".tasking/entities/external.md", Content: "not markdown"}},
		{StorageWrite: &StorageWriteAction{Path: ".tasking/documents/external.md", Content: "# External"}},
		{Restart: &RestartAction{}},
	}
	for _, action := range actions {
		if err := action.Validate(); err != nil {
			t.Errorf("Validate(%#v): %v", action, err)
		}
		assertJSONRoundTrip(t, action)
	}
}

func validWorkFixture() Fixture {
	return Fixture{
		Version: CurrentFixtureVersion,
		Entities: []FixtureEntity{
			{ID: "epic", Kind: "epic", Title: "Epic", State: "open"},
			{ID: "story", Kind: "story", Title: "Story", ParentID: "epic", State: "open"},
			{ID: "task", Kind: "task", Title: "Task", ParentID: "story", State: "ready"},
			{ID: "other-task", Kind: "task", Title: "Other task", ParentID: "story", State: "done"},
		},
	}
}

func validScenario() Scenario {
	return Scenario{
		ID:      "create-first-task",
		Version: CurrentScenarioVersion,
		Goal:    "Create a task",
		Fixture: Fixture{
			Version:  CurrentFixtureVersion,
			Entities: []FixtureEntity{{ID: "epic", Kind: "epic", Title: "Delivery"}},
		},
		SuccessCriteria: []SuccessCriteria{{ID: "created", Description: "Task is visible", ControlID: "main.entities"}},
		MaxSteps:        20,
	}
}

func validSnapshot(page string) *UXSnapshot {
	return &UXSnapshot{
		Page: page, Width: 120, Height: 40, Text: "Tasking\nmain",
		Controls: []ControlSnapshot{
			{ControlID: "main.details", Label: "Details", Value: "Task", Role: "text", Bounds: Rectangle{X: 40, Width: 80, Height: 38}, Enabled: true, Visible: true, Style: StyleSnapshot{Role: "details", Foreground: "primary", Bold: true}},
			{ControlID: "main.entities", Label: "Entities", Value: "Task", Role: "tree", Bounds: Rectangle{Width: 40, Height: 38}, Enabled: true, Visible: true, Focused: true, Style: StyleSnapshot{Role: "focus", Reverse: true}},
		},
		FocusControlID: "main.entities",
		Status:         StatusSnapshot{Text: "Ready", Level: "info"},
		Bindings: []BindingSnapshot{
			{ID: "save", Key: "Ctrl+S", Description: "Save", Enabled: true},
			{ID: "help", Key: "?", Description: "Help", Enabled: true},
		},
		Cursor: CursorSnapshot{X: 2, Y: 3, Visible: true},
		State:  AppStateSnapshot{Mode: "normal", SelectedEntityID: "TSK-1", EntityCount: 1, Dirty: true},
	}
}

func validReport() Report {
	started := time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)
	return Report{
		ID: "RPT-1", ReportVersion: CurrentReportVersion, PersonaID: "newcomer",
		ScenarioID: "create-first-task", ScenarioVersion: CurrentScenarioVersion,
		FixtureVersion: CurrentFixtureVersion, RulesVersion: CurrentRulesVersion,
		StartedAt: started, FinishedAt: started.Add(time.Minute), Summary: "Completed",
		GoalAchieved: true, EndReason: "goal_achieved",
		Steps: []Step{
			{
				Number: 1, Timestamp: started.Add(time.Second), Expectation: "The entity form opens",
				Action: Action{Key: &KeyAction{Key: "Insert", Modifiers: []string{"shift", "ctrl"}}},
				After:  validSnapshot("entity-form"), EvidenceIDs: []string{"snapshot-after", "snapshot-before"},
			},
		},
		Findings: []Finding{
			{
				ID: "finding-1", Origin: FindingOriginRule, RuleID: "input_without_label", RulesVersion: CurrentRulesVersion,
				Category: "labeling", Severity: "medium", ScenarioID: "create-first-task", Screen: "entity-form",
				ControlID: "entity-form.title", Expected: "Visible label", Actual: "No label", Impact: "Purpose is unclear",
				Suggestion: "Add a label", EvidenceIDs: []string{"snapshot-after"}, Fingerprint: "abc123",
			},
		},
		Evidence: []Evidence{
			{ID: "snapshot-before", Kind: "snapshot", Path: "screens/0000.json", Description: "Before", SHA256: "abc"},
			{ID: "snapshot-after", Kind: "snapshot", Path: "screens/0001.json", StepNumber: 1, Description: "After", SHA256: "def"},
		},
		Criteria: []CriterionResult{{CriterionID: "created", Achieved: true, Actual: "Task is visible"}},
	}
}

func assertSameJSON(t *testing.T, left, right any) {
	t.Helper()

	leftJSON, err := json.Marshal(left)
	if err != nil {
		t.Fatalf("Marshal(left): %v", err)
	}
	rightJSON, err := json.Marshal(right)
	if err != nil {
		t.Fatalf("Marshal(right): %v", err)
	}
	if string(leftJSON) != string(rightJSON) {
		t.Fatalf("serialization differs\nleft:  %s\nright: %s", leftJSON, rightJSON)
	}
}

func assertJSONRoundTrip[T any](t *testing.T, value T) {
	t.Helper()

	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("Marshal(): %v", err)
	}
	var decoded T
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("Unmarshal(): %v", err)
	}
	expected := value
	if report, ok := any(value).(Report); ok {
		expected = any(report.Canonical()).(T)
	}
	if !reflect.DeepEqual(decoded, expected) {
		t.Fatalf("round trip mismatch\ndecoded: %#v\nexpected: %#v", decoded, expected)
	}
}

func TestStorageWriteActionRejectsUnsafePaths(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"", "/tmp/entity.md", "../entity.md", ".tasking/other/entity.md", ".tasking/entities/nested/entity.md", ".tasking/entities/entity.txt", `.tasking\entities\entity.md`} {
		action := Action{StorageWrite: &StorageWriteAction{Path: value}}
		if err := action.Validate(); err == nil {
			t.Errorf("storage write path %q was accepted", value)
		}
	}
}
