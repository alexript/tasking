package mcpserver_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestUXSaveBaselinePolicyOverMCP(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}

	fresh := uxCreateReport("RPT-MCP-FRESH", nil)
	fresh.GoalAchieved = true
	fresh.Criteria = []ux.CriterionResult{{CriterionID: "created", Achieved: true}}
	goalFalse := uxCreateReport("RPT-MCP-GOAL-FALSE", nil)
	goalFalse.GoalAchieved = false
	goalFalse.Criteria = []ux.CriterionResult{{CriterionID: "created", Achieved: false}}
	flagOnly := uxCreateReport("RPT-MCP-FLAG-ONLY", nil)
	flagOnly.GoalAchieved = true
	flagOnly.Criteria = []ux.CriterionResult{{CriterionID: "created", Achieved: false}}
	replay := uxCreateReport("RPT-MCP-REPLAY", nil)
	replay.GoalAchieved = true
	replay.ReplayOfReportID = fresh.ID
	for _, report := range []ux.Report{fresh, goalFalse, flagOnly, replay} {
		if _, err := ux.NewStore(root).Save(report); err != nil {
			t.Fatal(err)
		}
	}

	session := connectTestServer(t, root)
	defer session.Close()

	readErr := func(result *mcp.CallToolResult) mcpserver.ErrorOutput {
		t.Helper()
		assertToolError(t, result, "invalid_argument", "")
		var structured mcpserver.ErrorOutput
		if err := json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), &structured); err != nil {
			t.Fatal(err)
		}
		return structured
	}

	for _, report := range []ux.Report{goalFalse, flagOnly} {
		res := callRawTool(t, session, "tasking_ux_save_baseline", map[string]any{
			"report_id": report.ID, "name": "failed-baseline",
		})
		structured := readErr(res)
		if structured.ReportID != report.ID || !strings.Contains(structured.Message, "created") || structured.Action == "" {
			t.Fatalf("goal rejection structured error = %+v", structured)
		}
	}
	if _, err := os.Stat(filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, "failed-baseline.json")); !os.IsNotExist(err) {
		t.Fatalf("failed-goal baseline written: %v", err)
	}

	rejectedReplay := readErr(callRawTool(t, session, "tasking_ux_save_baseline", map[string]any{
		"report_id": replay.ID, "name": "replay-baseline",
	}))
	if rejectedReplay.ReportID != replay.ID || !strings.Contains(rejectedReplay.Action, "allow_replay_report=true") {
		t.Fatalf("replay rejection structured error = %+v", rejectedReplay)
	}

	var savedFresh mcpserver.UXSaveBaselineOutput
	callTestTool(t, session, "tasking_ux_save_baseline", map[string]any{
		"report_id": fresh.ID, "name": "fresh-baseline",
	}, &savedFresh)
	if savedFresh.SourceReportID != fresh.ID {
		t.Fatalf("fresh save output = %+v", savedFresh)
	}

	var savedReplay mcpserver.UXSaveBaselineOutput
	callTestTool(t, session, "tasking_ux_save_baseline", map[string]any{
		"report_id": replay.ID, "name": "replay-baseline", "allow_replay_report": true,
	}, &savedReplay)
	if savedReplay.SourceReportID != replay.ID {
		t.Fatalf("replay opt-in save output = %+v", savedReplay)
	}
}
