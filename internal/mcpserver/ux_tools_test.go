package mcpserver_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestUXStartAndActionProtocol(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	writeUXDefinition(t, filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.PersonasDirName, "newcomer.yaml"), "id: newcomer\nversion: 1\nname: Newcomer\n")
	writeUXDefinition(t, filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName, "explore.yaml"), `id: explore
version: 1
goal: Explore the interface
max_steps: 2
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Fixture epic
success_criteria:
  - id: navigation
    description: The main tree is visible
    control_id: main.entities
  - id: unavailable
    description: An unavailable control is intentionally absent
    control_id: main.unavailable
    expected: present
`)
	fake := &testutil.FakeCommitter{}
	entityService, err := service.OpenWithCommitter(root, fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	server := mcpserver.New(entityService, "dev")
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	serverSession, err := server.MCP.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	t.Cleanup(func() { _ = server.UXSessions.Shutdown(context.Background()) })
	client := mcp.NewClient(&mcp.Implementation{Name: "ux-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if tool.Name != "tasking_ux_start" && tool.Name != "tasking_ux_action" {
			continue
		}
		data, _ := json.Marshal(tool.InputSchema)
		for _, wanted := range []string{"session_id", "key", "text", "click", "resize", "storage_write", "restart"} {
			if tool.Name == "tasking_ux_action" && !strings.Contains(string(data), `"`+wanted+`"`) {
				t.Errorf("action schema misses %s: %s", wanted, data)
			}
		}
		if tool.Name == "tasking_ux_start" {
			for _, wanted := range []string{"persona_id", "scenario_id", "width", "height", "max_steps", "idle_timeout_seconds"} {
				if !strings.Contains(string(data), `"`+wanted+`"`) {
					t.Errorf("start schema misses %s: %s", wanted, data)
				}
			}
			output, _ := json.Marshal(tool.OutputSchema)
			if !strings.Contains(string(output), `"idle_timeout_seconds"`) {
				t.Errorf("start output schema misses idle timeout: %s", output)
			}
		}
	}

	invalidTimeout := callRawTool(t, session, "tasking_ux_start", map[string]any{
		"persona_id": "newcomer", "scenario_id": "explore", "idle_timeout_seconds": -1,
	})
	assertUXError(t, invalidTimeout, "invalid_action", "")
	var started mcpserver.UXStartOutput
	callTestTool(t, session, "tasking_ux_start", map[string]any{"persona_id": "newcomer", "scenario_id": "explore", "width": 100, "height": 30}, &started)
	if started.SessionID == "" || started.Goal != "Explore the interface" || started.MaxSteps != 2 || started.IdleTimeoutSeconds != 300 || started.Snapshot.State.EntityCount != 1 {
		t.Fatalf("start = %#v", started)
	}
	second := callRawTool(t, session, "tasking_ux_start", map[string]any{"persona_id": "newcomer", "scenario_id": "explore"})
	assertUXError(t, second, "session_active", started.SessionID)

	for _, arguments := range []map[string]any{
		{"session_id": started.SessionID, "expectation": "invalid"},
		{"session_id": started.SessionID, "expectation": "invalid", "key": map[string]any{"key": "Down"}, "text": map[string]any{"text": "x"}},
	} {
		result := callRawTool(t, session, "tasking_ux_action", arguments)
		assertUXError(t, result, "invalid_action", started.SessionID)
	}

	var action mcpserver.UXActionOutput
	callTestTool(t, session, "tasking_ux_action", map[string]any{
		"session_id": started.SessionID, "expectation": "Insert opens the entity form", "key": map[string]any{"key": "Insert"},
	}, &action)
	if action.Number != 1 || action.Snapshot.Page != "entity-form" || action.LimitReached || !hasStateChange(action.StateChanges, "page") {
		t.Fatalf("first action = %#v", action)
	}
	callTestTool(t, session, "tasking_ux_action", map[string]any{
		"session_id": started.SessionID, "expectation": "Escape returns to the main screen", "key": map[string]any{"key": "Esc"},
	}, &action)
	if action.Number != 2 || action.Snapshot.Page != "main" || !action.LimitReached {
		t.Fatalf("second action = %#v", action)
	}
	limited := callRawTool(t, session, "tasking_ux_action", map[string]any{
		"session_id": started.SessionID, "expectation": "over limit", "key": map[string]any{"key": "Down"},
	})
	assertUXError(t, limited, "step_limit", started.SessionID)
	active, ok := server.UXSessions.Active()
	if !ok || len(active.Steps) != 2 || active.Steps[0].Expectation == "" || active.Steps[1].Expectation == "" {
		t.Fatalf("action log = %#v", active)
	}
	invalidObservation := callRawTool(t, session, "tasking_ux_observe", map[string]any{
		"session_id": started.SessionID, "category": "usability", "severity": "high", "expected": "", "actual": "Actual", "impact": "Impact",
	})
	assertUXError(t, invalidObservation, "invalid_action", started.SessionID)
	var finding ux.Finding
	callTestTool(t, session, "tasking_ux_observe", map[string]any{
		"session_id": started.SessionID, "category": "usability", "severity": "medium",
		"expected": "The form opens", "actual": "The form opened", "impact": "The observed behavior is confirmed",
		"control_id": "main.entities", "suggestion": "Keep the keyboard action",
	}, &finding)
	if finding.ID == "" || finding.Fingerprint == "" || finding.Screen != "main" || !hasEvidence(finding.EvidenceIDs, "screen-step-000002-after") || !hasEvidence(finding.EvidenceIDs, "action-log") {
		t.Fatalf("finding = %#v", finding)
	}
	var finished mcpserver.UXFinishOutput
	callTestTool(t, session, "tasking_ux_finish", map[string]any{
		"session_id": started.SessionID, "summary": "Completed keyboard exploration", "goal_achieved": true,
	}, &finished)
	if finished.ReportID == "" || finished.Counters.Steps != 2 || finished.Counters.Findings < 1 || finished.Counters.FailedCriteria != 1 || finished.EndReason != "finished" {
		t.Fatalf("finish = %#v", finished)
	}
	if requests := fake.Requests(); len(requests) != 0 {
		t.Fatalf("isolated UX session created source-project commits: %#v", requests)
	}
	for _, name := range []string{finished.Paths.ReportJSON, finished.Paths.ReportMarkdown, finished.Paths.StepsJSONL} {
		readReportEntry(t, finished.Paths, name)
	}
	report, err := ux.NewStore(root).Load(finished.ReportID)
	if err != nil || len(report.Findings) < 1 || len(report.Criteria) != 2 || !report.Criteria[0].Achieved || report.Criteria[1].Achieved {
		t.Fatalf("stored report = %#v, %v", report, err)
	}
	beforeRepeat := readReportEntry(t, finished.Paths, finished.Paths.ReportJSON)
	var repeated mcpserver.UXFinishOutput
	callTestTool(t, session, "tasking_ux_finish", map[string]any{
		"session_id": started.SessionID, "summary": "Completed keyboard exploration", "goal_achieved": true,
	}, &repeated)
	afterRepeat := readReportEntry(t, finished.Paths, finished.Paths.ReportJSON)
	if !bytes.Equal(beforeRepeat, afterRepeat) || repeated.ReportID != finished.ReportID {
		t.Fatalf("repeat finish changed report")
	}
	if _, active := server.UXSessions.Active(); active {
		t.Fatal("finished driver remains active")
	}
	afterFinish := callRawTool(t, session, "tasking_ux_observe", map[string]any{
		"session_id": started.SessionID, "category": "usability", "severity": "medium",
		"expected": "No action", "actual": "Finished", "impact": "No new finding",
	})
	assertUXError(t, afterFinish, "session_finished", started.SessionID)
	verified, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(verified.Entities()) != 0 {
		t.Fatal("UX research changed the source project")
	}
}

func assertUXError(t *testing.T, result *mcp.CallToolResult, code, sessionID string) {
	t.Helper()
	assertToolError(t, result, code, "")
	var structured mcpserver.ErrorOutput
	if err := json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), &structured); err != nil {
		t.Fatal(err)
	}
	if structured.SessionID != sessionID {
		t.Fatalf("session error = %#v", structured)
	}
}

func hasEvidence(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func readReportEntry(t *testing.T, paths ux.ReportPaths, name string) []byte {
	t.Helper()

	reader, err := zip.OpenReader(paths.Archive)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	for _, entry := range reader.File {
		if entry.Name != name {
			continue
		}
		stream, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(stream)
		stream.Close()
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	t.Fatalf("archive %s has no entry %s", paths.Archive, name)
	return nil
}

func hasStateChange(changes []ux.StateChange, path string) bool {
	for _, change := range changes {
		if change.Path == path {
			return true
		}
	}
	return false
}

func writeUXDefinition(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
