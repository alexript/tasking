package mcpserver_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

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

func TestRegressionPlanCreateTool(t *testing.T) {
	fixture := regressionProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.CreateRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_create", map[string]any{
		"entity_id":   string(fixture.otherTask),
		"title":       "Checkout regression",
		"description": "Cart to order",
		"cases": []any{
			map[string]any{"title": "Add to cart", "preconditions": "Catalog shown", "steps": []any{"Open product", "Add"}, "expected": "Cart updated", "priority": 5},
			map[string]any{"title": "Disabled draft", "enabled": false},
		},
	}, &output)
	if output.Plan.ID == "" || !strings.HasPrefix(string(output.Plan.ID), "RPL-") || output.Plan.EntityID != fixture.otherTask {
		t.Fatalf("plan = %#v", output.Plan)
	}
	if output.Plan.Title != "Checkout regression" || strings.TrimRight(output.Plan.Description, "\n") != "Cart to order" || output.Plan.DeletedAt != nil {
		t.Fatalf("plan header = %#v", output.Plan)
	}
	if len(output.Plan.Cases) != 2 {
		t.Fatalf("cases = %#v", output.Plan.Cases)
	}
	first := output.Plan.Cases[0]
	if !first.Enabled || first.Priority != 5 || len(first.Steps) != 2 || first.Preconditions != "Catalog shown" || first.Expected != "Cart updated" {
		t.Fatalf("first case = %#v", first)
	}
	second := output.Plan.Cases[1]
	if second.Enabled || second.Title != "Disabled draft" || second.Priority != 0 {
		t.Fatalf("second case = %#v", second)
	}
	if output.CaseSummary.Total != 2 || output.CaseSummary.Enabled != 1 || output.CaseSummary.Disabled != 1 {
		t.Fatalf("case summary = %#v", output.CaseSummary)
	}
	if !strings.HasPrefix(output.Markdown, "---") || !strings.Contains(output.Markdown, "Checkout regression") {
		t.Fatalf("markdown = %q", output.Markdown)
	}
	if !output.Version.Exists || output.Version.Digest == "" || output.Version.Digest != output.Plan.Version.Digest {
		t.Fatalf("version = %#v", output.Version)
	}
	if output.Plan.LatestRun != nil {
		t.Fatalf("fresh plan has runs: %#v", output.Plan.LatestRun)
	}

	var fetched mcpserver.GetRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_get", map[string]any{"id": string(output.Plan.ID)}, &fetched)
	if fetched.Plan.ID != output.Plan.ID || len(fetched.Plan.Cases) != 2 {
		t.Fatalf("fetched plan = %#v", fetched.Plan)
	}
	if fetched.Markdown != output.Markdown || fetched.Version.Digest != output.Version.Digest {
		t.Fatalf("canonical markdown mismatch: %q vs %q", fetched.Markdown, output.Markdown)
	}
}

func TestRegressionPlanCreateToolErrors(t *testing.T) {
	fixture := regressionProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	raw := callRawTool(t, session, "tasking_regression_plan_create", map[string]any{
		"entity_id": "TSK-unknown", "title": "Any",
	})
	assertToolError(t, raw, "not_found", "TSK-unknown")

	epic, err := fixture.entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Not a target"})
	if err != nil {
		t.Fatal(err)
	}
	raw = callRawTool(t, session, "tasking_regression_plan_create", map[string]any{
		"entity_id": string(epic.ID), "title": "Wrong kind",
	})
	assertToolError(t, raw, "invalid_argument", string(epic.ID))

	raw = callRawTool(t, session, "tasking_regression_plan_create", map[string]any{
		"entity_id": string(fixture.task), "title": "Bad cases",
		"cases": []any{
			map[string]any{"title": "No real steps", "expected": "Something", "steps": []any{"   "}},
		},
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.task))

	raw = callRawTool(t, session, "tasking_regression_plan_create", map[string]any{
		"entity_id": string(fixture.task), "title": "   ",
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.task))

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	if plans := loaded.ListRegressionPlans(fixture.task, true); len(plans) != 2 {
		t.Fatalf("failed creates wrote plans: %d", len(plans))
	}
}

func TestRegressionPlanUpdateTool(t *testing.T) {
	fixture := regressionProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	cases := []any{
		map[string]any{"id": string(fixture.firstCases[1]), "title": "Wrong password", "steps": []any{"Open form", "Submit"}, "expected": "Error", "priority": 20},
		map[string]any{"id": string(fixture.firstCases[0]), "title": "Valid login", "preconditions": "User exists", "steps": []any{"Open form", "Submit"}, "expected": "Dashboard", "priority": 10},
	}
	var updated mcpserver.UpdateRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_update", map[string]any{
		"id": string(fixture.first), "title": "Login regression v2", "cases": cases,
	}, &updated)
	if !updated.Changed || updated.Plan.Title != "Login regression v2" {
		t.Fatalf("update output = %#v", updated)
	}
	if len(updated.Plan.Cases) != 2 || updated.Plan.Cases[0].ID != fixture.firstCases[1] || updated.Plan.Cases[1].ID != fixture.firstCases[0] {
		t.Fatalf("case order or IDs = %#v", updated.Plan.Cases)
	}
	if updated.Plan.LatestRun == nil || updated.Plan.LatestRun.Counts.Pass != 1 || updated.Plan.LatestRun.Counts.Fail != 1 {
		t.Fatalf("run history changed: %#v", updated.Plan.LatestRun)
	}
	if updated.CaseSummary.Total != 2 || updated.CaseSummary.Enabled != 2 {
		t.Fatalf("case summary = %#v", updated.CaseSummary)
	}
	if !strings.HasPrefix(updated.Markdown, "---") || !strings.Contains(updated.Markdown, "Login regression v2") {
		t.Fatalf("markdown = %q", updated.Markdown)
	}
	if updated.Plan.Version.Digest != updated.Version.Digest || !updated.Version.Exists {
		t.Fatalf("version = %#v", updated.Version)
	}

	repeat := mcpserver.UpdateRegressionPlanOutput{}
	callTestTool(t, session, "tasking_regression_plan_update", map[string]any{
		"id": string(fixture.first), "title": "Login regression v2", "cases": cases,
	}, &repeat)
	if repeat.Changed || repeat.Plan.Version.Digest != updated.Version.Digest {
		t.Fatalf("repeat update = %#v", repeat)
	}

	// a case without an ID gets a fresh case ID
	var appended mcpserver.UpdateRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_update", map[string]any{
		"id": string(fixture.first), "cases": append(cases, map[string]any{"title": "Locked out", "steps": []any{"Submit"}, "expected": "Lockout", "enabled": false}),
	}, &appended)
	if !appended.Changed || len(appended.Plan.Cases) != 3 || appended.Plan.Cases[2].ID == "" || strings.HasPrefix(string(appended.Plan.Cases[2].ID), "RLC-") == false || appended.Plan.Cases[2].Enabled {
		t.Fatalf("appended case = %#v", appended.Plan.Cases)
	}
	if appended.CaseSummary.Total != 3 || appended.CaseSummary.Disabled != 1 {
		t.Fatalf("case summary = %#v", appended.CaseSummary)
	}

	stale := appended.Version
	stale.Digest = "0000000000000000000000000000000000000000000000000000000000000000"
	raw := callRawTool(t, session, "tasking_regression_plan_update", map[string]any{
		"id": string(fixture.first), "expected_version": map[string]any{"digest": stale.Digest, "exists": stale.Exists}, "title": "Stale",
	})
	assertToolError(t, raw, "version_conflict", string(fixture.first))

	raw = callRawTool(t, session, "tasking_regression_plan_update", map[string]any{
		"id": string(fixture.deleted), "title": "Revive deleted",
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.deleted))

	raw = callRawTool(t, session, "tasking_regression_plan_update", map[string]any{
		"id": "RPL-unknown", "title": "Any",
	})
	assertToolError(t, raw, "not_found", "RPL-unknown")
}

func TestRegressionPlanDeleteRestoreTool(t *testing.T) {
	fixture := regressionProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var restored mcpserver.RegressionPlanChangedOutput
	callTestTool(t, session, "tasking_regression_plan_restore", map[string]any{"id": string(fixture.deleted)}, &restored)
	if !restored.Changed || restored.Plan.DeletedAt != nil || restored.Version.Digest == "" {
		t.Fatalf("restore output = %#v", restored)
	}
	var restoreAgain mcpserver.RegressionPlanChangedOutput
	callTestTool(t, session, "tasking_regression_plan_restore", map[string]any{"id": string(fixture.deleted)}, &restoreAgain)
	if restoreAgain.Changed {
		t.Fatalf("repeated restore = %#v", restoreAgain)
	}

	var deleted mcpserver.RegressionPlanChangedOutput
	callTestTool(t, session, "tasking_regression_plan_delete", map[string]any{"id": string(fixture.second)}, &deleted)
	if !deleted.Changed || deleted.Plan.DeletedAt == nil {
		t.Fatalf("delete output = %#v", deleted)
	}
	var deleteAgain mcpserver.RegressionPlanChangedOutput
	callTestTool(t, session, "tasking_regression_plan_delete", map[string]any{"id": string(fixture.second)}, &deleteAgain)
	if deleteAgain.Changed || deleteAgain.Plan.DeletedAt == nil {
		t.Fatalf("repeated delete = %#v", deleteAgain)
	}

	var history mcpserver.RegressionPlanChangedOutput
	callTestTool(t, session, "tasking_regression_plan_delete", map[string]any{"id": string(fixture.first)}, &history)
	if !history.Changed {
		t.Fatalf("delete first = %#v", history)
	}
	var runs mcpserver.GetRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_get", map[string]any{"id": string(fixture.first), "include_runs": true}, &runs)
	if len(runs.Runs) != 2 || runs.LatestRun == nil || runs.LatestRun.Counts.Fail != 1 {
		t.Fatalf("run history changed after delete: %#v", runs.Runs)
	}

	stale := restored.Version
	stale.Digest = "0000000000000000000000000000000000000000000000000000000000000000"
	raw := callRawTool(t, session, "tasking_regression_plan_delete", map[string]any{
		"id": string(fixture.deleted), "expected_version": map[string]any{"digest": stale.Digest, "exists": stale.Exists},
	})
	assertToolError(t, raw, "version_conflict", string(fixture.deleted))

	raw = callRawTool(t, session, "tasking_regression_plan_restore", map[string]any{"id": "RPL-unknown"})
	assertToolError(t, raw, "not_found", "RPL-unknown")
}

func TestRegressionRunRecordTool(t *testing.T) {
	fixture := regressionProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var plan mcpserver.GetRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_get", map[string]any{"id": string(fixture.second)}, &plan)
	caseID := string(plan.Plan.Cases[0].ID)

	var output mcpserver.RecordRegressionRunOutput
	callTestTool(t, session, "tasking_regression_run_record", map[string]any{
		"plan_id":     string(fixture.second),
		"started_at":  "2026-12-22T10:00:00Z",
		"finished_at": "2026-12-22T10:05:00Z",
		"results":     []any{map[string]any{"case_id": caseID, "status": "pass", "note": "cart works"}},
		"summary":     "all good",
	}, &output)
	if output.Run.ID == "" || !strings.HasPrefix(string(output.Run.ID), "RRN-") {
		t.Fatalf("run ID = %#v", output.Run)
	}
	if output.Run.PlanID != fixture.second || output.Run.EntityID != fixture.otherTask || output.Run.PlanDigest != plan.Version.Digest {
		t.Fatalf("run header = %#v", output.Run)
	}
	if output.Run.Counts.Pass != 1 || output.Run.OverallStatus != domain.RunStatusPass || strings.TrimRight(output.Run.Summary, "\n") != "all good" {
		t.Fatalf("run summary = %#v", output.Run)
	}
	if len(output.Run.Results) != 1 || output.Run.Results[0].CaseID != domain.RegressionCaseID(caseID) || output.Run.Results[0].Note != "cart works" {
		t.Fatalf("run results = %#v", output.Run.Results)
	}
	if !output.Run.StartedAt.Equal(time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)) || !output.Run.FinishedAt.Equal(time.Date(2026, 12, 22, 10, 5, 0, 0, time.UTC)) {
		t.Fatalf("run timestamps = %s, %s", output.Run.StartedAt, output.Run.FinishedAt)
	}

	var fetched mcpserver.GetRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_get", map[string]any{"id": string(fixture.second)}, &fetched)
	if fetched.LatestRun == nil || fetched.LatestRun.ID != output.Run.ID {
		t.Fatalf("latest run = %#v", fetched.LatestRun)
	}

	raw := callRawTool(t, session, "tasking_regression_run_record", map[string]any{
		"plan_id": "RPL-unknown", "results": []any{map[string]any{"case_id": caseID, "status": "pass"}},
	})
	assertToolError(t, raw, "not_found", "RPL-unknown")

	raw = callRawTool(t, session, "tasking_regression_run_record", map[string]any{
		"plan_id": string(fixture.second),
		"results": []any{
			map[string]any{"case_id": caseID, "status": "pass"},
			map[string]any{"case_id": caseID, "status": "fail"},
		},
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.second))

	raw = callRawTool(t, session, "tasking_regression_run_record", map[string]any{
		"plan_id": string(fixture.second), "results": []any{},
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.second))

	raw = callRawTool(t, session, "tasking_regression_run_record", map[string]any{
		"plan_id": string(fixture.second), "results": []any{map[string]any{"case_id": "RLC-unknown", "status": "pass"}},
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.second))

	raw = callRawTool(t, session, "tasking_regression_run_record", map[string]any{
		"plan_id": string(fixture.second), "results": []any{map[string]any{"case_id": caseID, "status": "maybe"}},
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.second))

	stale := plan.Version
	stale.Digest = "0000000000000000000000000000000000000000000000000000000000000000"
	raw = callRawTool(t, session, "tasking_regression_run_record", map[string]any{
		"plan_id":          string(fixture.second),
		"expected_version": map[string]any{"digest": stale.Digest, "exists": stale.Exists},
		"results":          []any{map[string]any{"case_id": caseID, "status": "pass"}},
	})
	assertToolError(t, raw, "version_conflict", string(fixture.second))

	raw = callRawTool(t, session, "tasking_regression_run_record", map[string]any{
		"plan_id": string(fixture.deleted), "results": []any{},
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.deleted))

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	if runs := loaded.ListRegressionRuns(fixture.second); len(runs) != 1 {
		t.Fatalf("failed calls wrote runs: %d", len(runs))
	}
}
