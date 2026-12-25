package mcpserver_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestRegressionToolsStdioEndToEnd(t *testing.T) {
	fixture := regressionProject(t)
	moduleRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), testExecutableName("tasking"))
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = moduleRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "regression-stdio-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.CommandContext(ctx, binary, "--root", fixture.entityService.Root(), "mcp")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAndWaitSession(t, session)

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	schemas := map[string]string{
		"tasking_regression_plan_create":  "cases",
		"tasking_regression_plan_list":    "include_deleted",
		"tasking_regression_plan_get":     "include_runs",
		"tasking_regression_plan_update":  "expected_version",
		"tasking_regression_plan_delete":  "expected_version",
		"tasking_regression_plan_restore": "expected_version",
		"tasking_regression_run_record":   "results",
	}
	for _, tool := range tools.Tools {
		field, wanted := schemas[tool.Name]
		if !wanted {
			continue
		}
		data, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), `"`+field+`"`) {
			t.Fatalf("schema %s = %s", tool.Name, data)
		}
		delete(schemas, tool.Name)
	}
	if len(schemas) != 0 {
		t.Fatalf("regression tools are missing: %#v", schemas)
	}

	var created mcpserver.CreateRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_create", map[string]any{
		"entity_id": string(fixture.otherTask), "title": "Stdio regression", "description": "Exercise the real protocol",
		"cases": []any{
			map[string]any{"title": "Enabled case", "steps": []any{"Run the flow"}, "expected": "Flow succeeds", "priority": 10},
			map[string]any{"title": "Disabled draft", "enabled": false},
		},
	}, &created)
	if created.Plan.ID == "" || created.CaseSummary != (mcpserver.RegressionCaseSummary{Total: 2, Enabled: 1, Disabled: 1}) || !created.Version.Exists {
		t.Fatalf("create = %#v", created)
	}
	data, err := os.ReadFile(storage.RegressionPlanPath(fixture.entityService.Root(), created.Plan.ID))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != created.Markdown {
		t.Fatalf("canonical Markdown mismatch:\nfile:\n%s\nresponse:\n%s", data, created.Markdown)
	}

	var listed mcpserver.ListRegressionPlansOutput
	callTestTool(t, session, "tasking_regression_plan_list", map[string]any{"entity_id": string(fixture.otherTask)}, &listed)
	found := false
	for _, plan := range listed.Plans {
		found = found || plan.ID == created.Plan.ID
	}
	if !found {
		t.Fatalf("created plan is missing from list: %#v", listed.Plans)
	}

	title := "Stdio regression updated"
	cases := []any{
		map[string]any{"id": string(created.Plan.Cases[0].ID), "title": "Enabled case", "steps": []any{"Run the flow"}, "expected": "Flow succeeds", "priority": 10},
		map[string]any{"id": string(created.Plan.Cases[1].ID), "title": "Disabled draft", "enabled": false},
	}
	var updated mcpserver.UpdateRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_update", map[string]any{
		"id": string(created.Plan.ID), "expected_version": created.Version, "title": title, "cases": cases,
	}, &updated)
	if !updated.Changed || updated.Plan.Title != title || updated.Plan.Cases[0].ID != created.Plan.Cases[0].ID || updated.Plan.Cases[1].ID != created.Plan.Cases[1].ID {
		t.Fatalf("update = %#v", updated)
	}

	raw := callRawTool(t, session, "tasking_regression_plan_update", map[string]any{
		"id": string(created.Plan.ID), "expected_version": created.Version, "title": "Stale title",
	})
	assertToolError(t, raw, "version_conflict", string(created.Plan.ID))
	raw = callRawTool(t, session, "tasking_regression_plan_create", map[string]any{
		"entity_id": string(fixture.otherTask), "title": "  ",
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.otherTask))

	var recorded mcpserver.RecordRegressionRunOutput
	callTestTool(t, session, "tasking_regression_run_record", map[string]any{
		"plan_id": string(created.Plan.ID), "expected_version": updated.Version,
		"started_at": "2026-12-25T10:00:00Z", "finished_at": "2026-12-25T10:01:00Z",
		"results": []any{map[string]any{"case_id": string(created.Plan.Cases[0].ID), "status": "pass", "note": "works"}},
		"summary": "Stdio run",
	}, &recorded)
	if recorded.Run.ID == "" || recorded.Run.PlanDigest != updated.Version.Digest || recorded.Run.Counts != (service.RegressionRunCounts{Pass: 1, Skipped: 1}) || recorded.Run.OverallStatus != domain.RunStatusPass {
		t.Fatalf("run = %#v", recorded.Run)
	}

	var history mcpserver.GetRegressionPlanOutput
	callTestTool(t, session, "tasking_regression_plan_get", map[string]any{"id": string(created.Plan.ID), "include_runs": true}, &history)
	if len(history.Runs) != 1 || history.Runs[0].ID != recorded.Run.ID || history.LatestRun == nil || history.Markdown != updated.Markdown {
		t.Fatalf("history = %#v", history)
	}

	var deleted mcpserver.RegressionPlanChangedOutput
	callTestTool(t, session, "tasking_regression_plan_delete", map[string]any{"id": string(created.Plan.ID), "expected_version": updated.Version}, &deleted)
	if !deleted.Changed || deleted.Plan.DeletedAt == nil {
		t.Fatalf("delete = %#v", deleted)
	}
	callTestTool(t, session, "tasking_regression_plan_list", map[string]any{"entity_id": string(fixture.otherTask)}, &listed)
	for _, plan := range listed.Plans {
		if plan.ID == created.Plan.ID {
			t.Fatal("deleted plan remains in the default list")
		}
	}
	var repeated mcpserver.RegressionPlanChangedOutput
	callTestTool(t, session, "tasking_regression_plan_delete", map[string]any{"id": string(created.Plan.ID)}, &repeated)
	if repeated.Changed {
		t.Fatalf("repeated delete = %#v", repeated)
	}
	var restored mcpserver.RegressionPlanChangedOutput
	callTestTool(t, session, "tasking_regression_plan_restore", map[string]any{"id": string(created.Plan.ID), "expected_version": deleted.Version}, &restored)
	if !restored.Changed || restored.Plan.DeletedAt != nil {
		t.Fatalf("restore = %#v", restored)
	}
	callTestTool(t, session, "tasking_regression_plan_get", map[string]any{"id": string(created.Plan.ID), "include_runs": true}, &history)
	if history.Plan.DeletedAt != nil || len(history.Runs) != 1 || history.Runs[0].ID != recorded.Run.ID {
		t.Fatalf("restored history = %#v", history)
	}
	raw = callRawTool(t, session, "tasking_regression_plan_get", map[string]any{"id": "RPL-unknown"})
	assertToolError(t, raw, "not_found", "RPL-unknown")
}
