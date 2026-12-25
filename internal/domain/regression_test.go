package domain

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func regressionCase(id RegressionCaseID, title string, enabled bool) RegressionCase {
	return RegressionCase{
		ID:       id,
		Title:    title,
		Steps:    []string{"Open the form", "Submit the value"},
		Expected: "The value is stored",
		Priority: 10,
		Enabled:  enabled,
	}
}

func regressionPlanFixture(t *testing.T) (*RegressionPlan, *Entity) {
	t.Helper()
	entities, _ := dependencyEntities(t)
	target := entityByTitle(entities, "First")
	plan, err := NewRegressionPlan(target.ID, "Regression plan", "Check the core flow", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return plan, target
}

func TestNewRegressionPlanValid(t *testing.T) {
	plan, target := regressionPlanFixture(t)
	if len(plan.ID) == 0 || string(plan.ID)[:4] != RegressionPlanPrefix {
		t.Fatalf("plan ID = %q", plan.ID)
	}
	if plan.EntityID != target.ID {
		t.Fatalf("entity ID = %q", plan.EntityID)
	}
	if err := plan.Validate(); err != nil {
		t.Fatalf("validate = %v", err)
	}
	caseID, err := NewRegressionCaseID(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if string(caseID)[:4] != RegressionCasePrefix {
		t.Fatalf("case ID = %q", caseID)
	}
}

func TestRegressionPlanTargetKinds(t *testing.T) {
	const ulid = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	tests := []struct {
		name   string
		target ID
		valid  bool
	}{
		{name: "epic", target: "EPI-" + ulid},
		{name: "story", target: "STO-" + ulid},
		{name: "task", target: "TSK-" + ulid, valid: true},
		{name: "subtask", target: "SUB-" + ulid, valid: true},
		{name: "bug", target: "BUG-" + ulid, valid: true},
		{name: "unknown", target: "DOC-" + ulid},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewRegressionPlan(test.target, "Plan", "", time.Now())
			if test.valid && err != nil {
				t.Fatalf("valid target: %v", err)
			}
			if !test.valid && !errors.Is(err, ErrInvalidRegressionTarget) {
				t.Fatalf("invalid target error = %v", err)
			}
		})
	}
}

func TestRegressionPlanValidation(t *testing.T) {
	entities, _ := dependencyEntities(t)
	target := entityByTitle(entities, "First")
	epic := entityByTitle(entities, "Epic")
	story := entityByTitle(entities, "Story")
	now := time.Now()

	if _, err := NewRegressionPlan(epic.ID, "Plan", "", now); !errors.Is(err, ErrInvalidRegressionTarget) {
		t.Fatalf("epic target error = %v", err)
	}
	if _, err := NewRegressionPlan(story.ID, "Plan", "", now); !errors.Is(err, ErrInvalidRegressionTarget) {
		t.Fatalf("story target error = %v", err)
	}
	if _, err := NewRegressionPlan(target.ID, "  ", "", now); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("empty title error = %v", err)
	}

	plan, _ := NewRegressionPlan(target.ID, "Plan", "", now)
	if err := plan.SetCases(nil); err != nil || len(plan.Cases) != 0 {
		t.Fatalf("empty cases = %#v, %v", plan.Cases, err)
	}
	broken := plan.Clone()
	broken.ID = "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"
	if err := broken.Validate(); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("bad plan ID error = %v", err)
	}
	broken = plan.Clone()
	broken.ID = "RPL-not-a-ulid"
	if err := broken.Validate(); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("malformed plan ID error = %v", err)
	}
	broken = plan.Clone()
	broken.EntityID = "EPI-01ARZ3NDEKTSV4RRFFQ69G5FAV"
	if err := broken.Validate(); !errors.Is(err, ErrInvalidRegressionTarget) {
		t.Fatalf("bad entity kind error = %v", err)
	}

	caseID, _ := NewRegressionCaseID(now)
	plan.SetCases([]RegressionCase{regressionCase(caseID, "First case", true)})
	duplicate, _ := NewRegressionCaseID(now)
	second := regressionCase(duplicate, "Second case", true)
	if err := plan.SetCases([]RegressionCase{
		regressionCase(caseID, "First case", true), second, regressionCase(caseID, "Third case", true),
	}); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("duplicate case error = %v", err)
	}
	if len(plan.Cases) != 1 {
		t.Fatal("rejected SetCases mutated cases")
	}
}

func TestRegressionCaseValidation(t *testing.T) {
	now := time.Now()
	id, _ := NewRegressionCaseID(now)

	enabled := regressionCase(id, "Case", true)
	if err := enabled.Validate(); err != nil {
		t.Fatalf("valid case error = %v", err)
	}
	withoutTitle := enabled
	withoutTitle.Title = "   "
	if err := withoutTitle.Validate(); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("missing title error = %v", err)
	}
	withoutExpected := enabled
	withoutExpected.Expected = ""
	if err := withoutExpected.Validate(); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("missing expected error = %v", err)
	}
	withoutSteps := enabled
	withoutSteps.Steps = []string{"  ", ""}
	if err := withoutSteps.Validate(); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("missing steps error = %v", err)
	}

	draft := regressionCase(id, "", false)
	draft.Expected = ""
	draft.Steps = nil
	if err := draft.Validate(); err != nil {
		t.Fatalf("disabled draft error = %v", err)
	}

	negative := regressionCase(id, "Case", true)
	negative.Priority = -1
	if err := negative.Validate(); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("negative priority error = %v", err)
	}

	badID := regressionCase("CASE-01ARZ3NDEKTSV4RRFFQ69G5FAV", "Case", true)
	if err := badID.Validate(); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("bad case ID error = %v", err)
	}
	emptyID := enabled
	emptyID.ID = ""
	if err := emptyID.Validate(); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("empty case ID error = %v", err)
	}
}

func TestSetCasesAndReorderPreserveIDs(t *testing.T) {
	now := time.Now()
	plan, _ := regressionPlanFixture(t)
	firstID, _ := NewRegressionCaseID(now)
	secondID, _ := NewRegressionCaseID(now)
	thirdID, _ := NewRegressionCaseID(now)
	cases := []RegressionCase{
		regressionCase(firstID, "First", true),
		regressionCase(secondID, "Second", true),
		regressionCase(thirdID, "Third", false),
	}
	if err := plan.SetCases(cases); err != nil {
		t.Fatal(err)
	}
	if len(plan.Cases) != 3 || plan.Cases[0].ID != firstID || plan.Cases[2].ID != thirdID {
		t.Fatalf("cases = %#v", plan.Cases)
	}
	if err := plan.ReorderCases([]RegressionCaseID{thirdID, secondID, firstID}); err != nil {
		t.Fatal(err)
	}
	if plan.Cases[0].ID != thirdID || plan.Cases[1].ID != secondID || plan.Cases[2].ID != firstID {
		t.Fatalf("reordered cases = %#v", plan.Cases)
	}
	if err := plan.ReorderCases([]RegressionCaseID{firstID, secondID}); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("length mismatch error = %v", err)
	}
	unknown, _ := NewRegressionCaseID(now)
	if err := plan.ReorderCases([]RegressionCaseID{unknown, secondID, firstID}); !errors.Is(err, ErrRegressionCaseUnknown) {
		t.Fatalf("unknown case error = %v", err)
	}
	if err := plan.ReorderCases([]RegressionCaseID{firstID, firstID, secondID}); !errors.Is(err, ErrInvalidRegressionPlan) {
		t.Fatalf("duplicate reorder error = %v", err)
	}
	if got := []RegressionCaseID{plan.Cases[0].ID, plan.Cases[1].ID, plan.Cases[2].ID}; !reflect.DeepEqual(got, []RegressionCaseID{thirdID, secondID, firstID}) {
		t.Fatalf("rejected reorder changed IDs = %#v", got)
	}
	item, found := plan.Case(secondID)
	if !found || item.Title != "Second" {
		t.Fatalf("case lookup = %#v, %v", item, found)
	}
	if _, found := plan.Case(unknown); found {
		t.Fatal("unknown case found")
	}
}

func TestRegressionPlanClone(t *testing.T) {
	now := time.Now()
	plan, _ := regressionPlanFixture(t)
	caseID, _ := NewRegressionCaseID(now)
	if err := plan.SetCases([]RegressionCase{regressionCase(caseID, "First", true)}); err != nil {
		t.Fatal(err)
	}
	clone := plan.Clone()
	clone.Cases[0].Steps[0] = "Mutated"
	clone.Title = "Mutated"
	if plan.Cases[0].Steps[0] == "Mutated" || plan.Title == "Mutated" {
		t.Fatal("clone shares state with original")
	}
	item, _ := plan.Case(caseID)
	if !reflect.DeepEqual(item.Steps, []string{"Open the form", "Submit the value"}) {
		t.Fatalf("original steps = %#v", item.Steps)
	}
}

func TestValidateRegressionPlanTarget(t *testing.T) {
	entities, _ := dependencyEntities(t)
	target := entityByTitle(entities, "First")
	epic := entityByTitle(entities, "Epic")

	if err := ValidateRegressionPlanTarget(entities, "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"); !errors.Is(err, ErrEntityNotFound) {
		t.Fatalf("missing target error = %v", err)
	}
	if err := ValidateRegressionPlanTarget(entities, epic.ID); !errors.Is(err, ErrInvalidRegressionTarget) {
		t.Fatalf("epic target error = %v", err)
	}
	bug := entityByTitle(entities, "Bug")
	if err := ValidateRegressionPlanTarget(entities, bug.ID); err != nil {
		t.Fatalf("bug target error = %v", err)
	}
	completed := time.Now()
	target.CompletedAt = &completed
	if err := ValidateRegressionPlanTarget(entities, target.ID); err != nil {
		t.Fatalf("done target error = %v", err)
	}
	target.CompletedAt = nil
	target.SoftDelete(time.Now())
	if err := ValidateRegressionPlanTarget(entities, target.ID); !errors.Is(err, ErrInvalidRegressionTarget) {
		t.Fatalf("deleted target error = %v", err)
	}
	target.Restore(time.Now())
	if err := ValidateRegressionPlanTarget(entities, target.ID); err != nil {
		t.Fatalf("restored target error = %v", err)
	}
}

func TestRegressionPlanLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC)
	plan, _ := regressionPlanFixture(t)
	if plan.SoftDelete(now) != true {
		t.Fatal("first delete must change state")
	}
	if plan.DeletedAt == nil {
		t.Fatal("deleted_at is nil")
	}
	if plan.SoftDelete(now.Add(time.Hour)) != false {
		t.Fatal("repeated delete must be a no-op")
	}
	if plan.Restore(now.Add(time.Hour)) != true {
		t.Fatal("restore must change state")
	}
	if plan.DeletedAt != nil {
		t.Fatal("deleted_at is not cleared")
	}
	if plan.Restore(now) != false {
		t.Fatal("restore without deletion must be a no-op")
	}
	touched := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	plan.Touch(touched)
	if !plan.UpdatedAt.Equal(touched) {
		t.Fatalf("updated_at = %v", plan.UpdatedAt)
	}
}
