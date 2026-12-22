package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func regressionPlanFixture(t *testing.T) *domain.RegressionPlan {
	t.Helper()
	now := time.Date(2026, 12, 21, 7, 0, 0, 0, time.UTC)
	plan, err := domain.NewRegressionPlan("TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV", "Login regression", "Verify the login flow end to end.", now)
	if err != nil {
		t.Fatal(err)
	}
	first, err := domain.NewRegressionCaseID(now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := domain.NewRegressionCaseID(now.Add(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	disabled, err := domain.NewRegressionCaseID(now.Add(2 * time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	cases := []domain.RegressionCase{
		{ID: first, Title: "Open login page", Preconditions: "Server is running", Steps: []string{"Open /login", "Enter credentials"}, Expected: "Login succeeds", Priority: 10, Enabled: true},
		{ID: second, Title: "Wrong password", Steps: []string{"Enter wrong password"}, Expected: "Error is shown", Priority: 20, Enabled: true},
		{ID: disabled, Title: "Draft case", Priority: 30, Enabled: false},
	}
	if err := plan.SetCases(cases); err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestRegressionPlanRoundTrip(t *testing.T) {
	plan := regressionPlanFixture(t)
	data, err := MarshalRegressionPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	again, err := MarshalRegressionPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, again) {
		t.Fatal("serialization is not deterministic")
	}
	text := string(data)
	if !strings.Contains(text, "entity_id: TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV") || !strings.Contains(text, "Verify the login flow end to end.") {
		t.Fatalf("unexpected document:\n%s", text)
	}
	decoded, err := ParseRegressionPlan(data)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.ID != plan.ID || decoded.Title != plan.Title || decoded.EntityID != plan.EntityID {
		t.Fatalf("decoded plan = %#v", decoded)
	}
	if decoded.Description != "Verify the login flow end to end.\n" {
		t.Fatalf("description = %q", decoded.Description)
	}
	if !reflect.DeepEqual(decoded.Cases, plan.Cases) {
		t.Fatalf("cases = %#v", decoded.Cases)
	}
}

func TestParseRegressionPlanStrict(t *testing.T) {
	plan := regressionPlanFixture(t)
	data, err := MarshalRegressionPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseRegressionPlan([]byte(strings.Replace(string(data), "title: Login regression", "unknown_field: x\ntitle: Login regression", 1))); err == nil {
		t.Fatal("unknown field accepted")
	}
	if _, err := ParseRegressionPlan([]byte(strings.Replace(string(data), "schema: 1", "schema: 2", 1))); err == nil {
		t.Fatal("wrong schema accepted")
	}
	if _, err := ParseRegressionPlan([]byte(strings.Replace(string(data), "created_at:", "created_at_x:", 1))); err == nil {
		t.Fatal("missing created_at accepted")
	}
	if _, err := ParseRegressionPlan([]byte(strings.Replace(string(data), "priority: 10", "priority: 10\npriority: 10", 1))); err == nil {
		t.Fatal("duplicate case field accepted")
	}
	if _, err := ParseRegressionPlan(nil); err == nil {
		t.Fatal("empty input accepted")
	}
}

func TestRegressionRunRoundTrip(t *testing.T) {
	plan := regressionPlanFixture(t)
	now := time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC)
	results := []domain.RegressionCaseResult{
		{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass, Note: "Works as expected"},
		{CaseID: plan.Cases[1].ID, Status: domain.RunStatusFail, Note: "Error message missing"},
		{CaseID: plan.Cases[2].ID, Status: domain.RunStatusSkipped},
	}
	run, err := domain.NewRegressionRun(plan.ID, plan.EntityID, "digest-1", results, "## Summary\n\nOne failure.", now)
	if err != nil {
		t.Fatal(err)
	}
	data, err := MarshalRegressionRun(run)
	if err != nil {
		t.Fatal(err)
	}
	again, err := MarshalRegressionRun(run)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, again) {
		t.Fatal("serialization is not deterministic")
	}
	decoded, err := ParseRegressionRun(data)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.ID != run.ID || decoded.PlanID != plan.ID || decoded.PlanDigest != "digest-1" || !decoded.StartedAt.Equal(run.StartedAt) || !decoded.FinishedAt.Equal(run.FinishedAt) {
		t.Fatalf("decoded run = %#v", decoded)
	}
	if decoded.Summary != "## Summary\n\nOne failure.\n" {
		t.Fatalf("summary = %q", decoded.Summary)
	}
	if !reflect.DeepEqual(decoded.Results, run.Results) {
		t.Fatalf("results = %#v", decoded.Results)
	}
	if _, err := ParseRegressionRun([]byte(strings.Replace(string(data), "status: pass", "status: passed", 1))); err == nil {
		t.Fatal("invalid status accepted")
	}
	if _, err := ParseRegressionRun([]byte(strings.Replace(string(data), "plan_digest: digest-1", "plan_digest: \"\"", 1))); err == nil {
		t.Fatal("empty digest accepted")
	}
}

func TestLoadProjectWithRegressions(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	_, _, task := validHierarchy(t, root)
	plan := regressionPlanFixture(t)
	plan.EntityID = task.ID
	if _, err := WriteRegressionPlanAtomic(root, plan, nil); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC)
	run, err := domain.NewRegressionRun(plan.ID, task.ID, "digest-1", []domain.RegressionCaseResult{
		{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass},
	}, "All good", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteRegressionRunAtomic(root, run, nil); err != nil {
		t.Fatal(err)
	}
	project, err := LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if !project.Valid() {
		t.Fatalf("issues = %#v", project.Issues)
	}
	if project.Plans[plan.ID] == nil || project.Runs[run.ID] == nil {
		t.Fatal("regressions are not loaded")
	}
	if !project.PlanVersions[plan.ID].Exists || !project.RunVersions[run.ID].Exists {
		t.Fatal("versions are missing")
	}
	if !reflect.DeepEqual(project.PlansByEntity[task.ID], []domain.RegressionPlanID{plan.ID}) {
		t.Fatalf("plans by entity = %#v", project.PlansByEntity[task.ID])
	}
	if !reflect.DeepEqual(project.RunsByPlan[plan.ID], []domain.RegressionRunID{run.ID}) {
		t.Fatalf("runs by plan = %#v", project.RunsByPlan[plan.ID])
	}

	broken := filepath.Join(root, ".tasking", "regressions", "plans", "broken.md")
	if err := os.WriteFile(broken, []byte("not markdown"), 0o644); err != nil {
		t.Fatal(err)
	}
	project, err = LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if project.Valid() {
		t.Fatal("project with broken regression file is valid")
	}
	found := false
	for _, issue := range project.Issues {
		if issue.Code == "parse" && strings.Contains(issue.Path, "regressions") {
			found = true
		}
	}
	if !found {
		t.Fatalf("issues = %#v", project.Issues)
	}
}

func TestWriteRegressionPlanAtomicIdempotent(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	plan := regressionPlanFixture(t)
	change, written, err := WriteRegressionPlanResourceAtomic(root, plan, nil)
	if err != nil || !written || change.Kind != ChangeAdded {
		t.Fatalf("written = %v, kind = %s, error = %v", written, change.Kind, err)
	}
	version, err := FileVersion(RegressionPlanPath(root, plan.ID))
	if err != nil {
		t.Fatal(err)
	}
	_, written, err = WriteRegressionPlanResourceAtomic(root, plan, &version)
	if err != nil || written {
		t.Fatalf("idempotent write written = %v, error = %v", written, err)
	}
	stale := version
	stale.Digest = "deadbeef"
	if _, _, err := WriteRegressionPlanResourceAtomic(root, plan, &stale); err == nil {
		t.Fatal("stale version accepted")
	}
}

func TestChangeSetRegressionIDs(t *testing.T) {
	changes := ChangeSet{RegressionPlans: []domain.RegressionPlanID{"RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV"}, RegressionRuns: []domain.RegressionRunID{"RRN-01ARZ3NDEKTSV4RRFFQ69G5FAV"}}
	clone := changes.Clone()
	clone.RegressionPlans[0] = "other"
	if changes.RegressionPlans[0] != "RPL-01ARZ3NDEKTSV4RRFFQ69G5FAV" {
		t.Fatal("clone shares regression plan IDs")
	}
	if len(clone.RegressionRuns) != 1 || clone.RegressionRuns[0] != "RRN-01ARZ3NDEKTSV4RRFFQ69G5FAV" {
		t.Fatalf("clone runs = %#v", clone.RegressionRuns)
	}
}
