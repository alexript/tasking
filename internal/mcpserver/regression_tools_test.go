package mcpserver_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

type regressionFixture struct {
	entityService *service.Service
	task          domain.ID
	otherTask     domain.ID
	first         domain.RegressionPlanID
	second        domain.RegressionPlanID
	deleted       domain.RegressionPlanID
	firstCases    []domain.RegressionCaseID
}

func regressionProject(t *testing.T) regressionFixture {
	t.Helper()
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Regression epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Regression story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Login flow", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	otherTask, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Signup flow", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	first, err := entityService.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Login regression", Description: "End to end login",
		Cases: []domain.RegressionCase{
			{Title: "Valid login", Preconditions: "User exists", Steps: []string{"Open form", "Submit"}, Expected: "Dashboard", Priority: 10, Enabled: true},
			{Title: "Wrong password", Steps: []string{"Open form", "Submit"}, Expected: "Error", Priority: 20, Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := entityService.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: otherTask.ID, Title: "Signup regression",
		Cases: []domain.RegressionCase{{Title: "Create account", Steps: []string{"Open form", "Submit"}, Expected: "Confirmation", Enabled: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	deleted, err := entityService.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Legacy regression",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entityService.DeleteRegressionPlan(t.Context(), deleted.ID, nil); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := entityService.RecordRegressionRun(t.Context(), first.ID, service.RecordRegressionRunInput{
			Results: []domain.RegressionCaseResult{
				{CaseID: first.Cases[0].ID, Status: domain.RunStatusPass},
				{CaseID: first.Cases[1].ID, Status: domain.RunStatusFail, Note: "dashboard missing"},
			},
			Summary: "one case fails",
		}); err != nil {
			t.Fatal(err)
		}
	}
	return regressionFixture{
		entityService: entityService, task: task.ID, otherTask: otherTask.ID,
		first: first.ID, second: second.ID, deleted: deleted.ID, firstCases: []domain.RegressionCaseID{first.Cases[0].ID, first.Cases[1].ID},
	}
}

func TestRegressionPlanListTool(t *testing.T) {
	fixture := regressionProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.ListRegressionPlansOutput
	callTestTool(t, session, "tasking_regression_plan_list", map[string]any{}, &output)
	if output.IncludeDeleted || len(output.Plans) != 2 {
		t.Fatalf("plans = %#v", output.Plans)
	}
	if output.Plans[0].ID != fixture.first || output.Plans[1].ID != fixture.second {
		t.Fatalf("plan order = %s, %s", output.Plans[0].ID, output.Plans[1].ID)
	}
	first := output.Plans[0]
	if first.EntityID != fixture.task || first.Title != "Login regression" || strings.TrimRight(first.Description, "\n") != "End to end login" {
		t.Fatalf("first plan = %#v", first)
	}
	if len(first.Cases) != 2 || first.Cases[0].ID != fixture.firstCases[0] || first.Cases[1].ID != fixture.firstCases[1] {
		t.Fatalf("cases = %#v", first.Cases)
	}
	if first.Cases[0].Title != "Valid login" || first.Cases[0].Preconditions != "User exists" || len(first.Cases[0].Steps) != 2 || first.Cases[0].Expected != "Dashboard" {
		t.Fatalf("case view = %#v", first.Cases[0])
	}
	if !first.Version.Exists || first.Version.Digest == "" {
		t.Fatalf("version = %#v", first.Version)
	}
	if first.LatestRun == nil || first.LatestRun.Counts.Pass != 1 || first.LatestRun.Counts.Fail != 1 || first.LatestRun.OverallStatus != domain.RunStatusFail {
		t.Fatalf("latest run = %#v", first.LatestRun)
	}
	if first.LatestRun.PlanID != fixture.first || first.LatestRun.EntityID != fixture.task || len(first.LatestRun.Results) != 2 {
		t.Fatalf("latest run = %#v", first.LatestRun)
	}
	if output.Plans[1].LatestRun != nil {
		t.Fatalf("second plan latest run = %#v", output.Plans[1].LatestRun)
	}

	var filtered mcpserver.ListRegressionPlansOutput
	callTestTool(t, session, "tasking_regression_plan_list", map[string]any{
		"entity_id": string(fixture.task), "include_deleted": true,
	}, &filtered)
	if len(filtered.Plans) != 2 {
		t.Fatalf("filtered plans = %#v", filtered.Plans)
	}
	if filtered.Plans[0].ID != fixture.first || filtered.Plans[1].ID != fixture.deleted {
		t.Fatalf("filtered order = %s, %s", filtered.Plans[0].ID, filtered.Plans[1].ID)
	}
	if filtered.Plans[1].DeletedAt == nil {
		t.Fatalf("deleted plan = %#v", filtered.Plans[1])
	}
	if filtered.Plans[0].LatestRun == nil {
		t.Fatal("latest run missing in filtered list")
	}

	callTestTool(t, session, "tasking_regression_plan_list", map[string]any{"entity_id": "TSK-unknown"}, &filtered)
	if len(filtered.Plans) != 0 {
		t.Fatalf("unknown parent plans = %#v", filtered.Plans)
	}

	repeat := mcpserver.ListRegressionPlansOutput{}
	callTestTool(t, session, "tasking_regression_plan_list", map[string]any{}, &repeat)
	firstJSON, err := json.Marshal(output.Plans)
	if err != nil {
		t.Fatal(err)
	}
	secondJSON, err := json.Marshal(repeat.Plans)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatalf("plan order is not stable:\n%s\n%s", firstJSON, secondJSON)
	}
}

func TestRegressionPlanGetTool(t *testing.T) {
	fixture := regressionProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.GetRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_get", map[string]any{"id": string(fixture.first)}, &output)
	if output.Plan.ID != fixture.first || output.Plan.EntityID != fixture.task || len(output.Plan.Cases) != 2 {
		t.Fatalf("plan = %#v", output.Plan)
	}
	if !strings.HasPrefix(output.Markdown, "---") || !strings.Contains(output.Markdown, "Login regression") {
		t.Fatalf("markdown = %q", output.Markdown)
	}
	if output.Version.Digest == "" || !output.Version.Exists || output.Version.Digest != output.Plan.Version.Digest {
		t.Fatalf("version = %#v", output.Version)
	}
	if output.LatestRun == nil || output.LatestRun.OverallStatus != domain.RunStatusFail {
		t.Fatalf("latest run = %#v", output.LatestRun)
	}
	if output.Runs != nil {
		t.Fatalf("runs without include_runs = %#v", output.Runs)
	}

	var history mcpserver.GetRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_get", map[string]any{
		"id": string(fixture.first), "include_runs": true,
	}, &history)
	if len(history.Runs) != 2 {
		t.Fatalf("runs = %#v", history.Runs)
	}
	if !history.Runs[0].CreatedAt.Before(history.Runs[1].CreatedAt) && history.Runs[0].ID >= history.Runs[1].ID {
		t.Fatalf("run order = %s, %s", history.Runs[0].ID, history.Runs[1].ID)
	}
	for _, run := range history.Runs {
		if run.Counts.Pass != 1 || run.Counts.Fail != 1 || run.PlanDigest != history.Version.Digest {
			t.Fatalf("run view = %#v, plan digest = %s", run, history.Version.Digest)
		}
	}
	if history.Runs[1].ID != history.LatestRun.ID {
		t.Fatalf("latest run mismatch: %s vs %s", history.LatestRun.ID, history.Runs[1].ID)
	}

	var deletedPlan mcpserver.GetRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_get", map[string]any{"id": string(fixture.deleted), "include_runs": true}, &deletedPlan)
	if deletedPlan.Plan.ID != fixture.deleted || deletedPlan.Plan.DeletedAt == nil {
		t.Fatalf("deleted plan = %#v", deletedPlan.Plan)
	}

	raw := callRawTool(t, session, "tasking_regression_plan_get", map[string]any{"id": "RPL-unknown"})
	assertToolError(t, raw, "not_found", "RPL-unknown")
}
