package mcpserver_test

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestUXStdioEndToEnd(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	writeUXDefinition(t, filepath.Join(root, ".tasking", "ux", "personas", "newcomer.yaml"), "id: newcomer\nversion: 1\nname: Newcomer\n")
	writeUXDefinition(t, filepath.Join(root, ".tasking", "ux", "scenarios", "create.yaml"), `id: create
version: 1
goal: Create a task using only the keyboard
max_steps: 12
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Fixture epic
    - id: story
      kind: story
      title: Fixture story
      parent_id: epic
success_criteria:
  - id: created
    description: The created task is visible
    expected: Created through MCP 世界
`)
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

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "ux-stdio-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.Command(binary, "--root", root, "mcp")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if session.InitializeResult() == nil || session.InitializeResult().ServerInfo.Name != "tasking" {
		t.Fatal("MCP initialize did not return Tasking server info")
	}
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tasking_ux_start", "tasking_ux_action", "tasking_ux_observe", "tasking_ux_finish"} {
		found := false
		for _, tool := range tools.Tools {
			found = found || tool.Name == name
		}
		if !found {
			t.Errorf("tool %s is not registered", name)
		}
	}

	var started mcpserver.UXStartOutput
	callTestTool(t, session, "tasking_ux_start", map[string]any{
		"persona_id": "newcomer", "scenario_id": "create", "width": 120, "height": 40,
	}, &started)
	if started.SessionID == "" || started.Snapshot.State.EntityCount != 2 {
		t.Fatalf("start = %#v", started)
	}
	invalid := callRawTool(t, session, "tasking_ux_action", map[string]any{"session_id": started.SessionID, "expectation": "Invalid action"})
	assertUXError(t, invalid, "invalid_action", started.SessionID)

	actions := []struct {
		expectation string
		key         string
		text        string
	}{
		{expectation: "Select the fixture story", key: "Down"},
		{expectation: "Open the create form", key: "Insert"},
		{expectation: "Focus the title", key: "Tab"},
		{expectation: "Enter a Unicode task title", text: "Created through MCP 世界"},
		{expectation: "Move to description", key: "Tab"},
		{expectation: "Move to priority", key: "Tab"},
		{expectation: "Move to parent", key: "Tab"},
		{expectation: "Move to Save", key: "Tab"},
		{expectation: "Save the new task", key: "Enter"},
	}
	var action mcpserver.UXActionOutput
	for index, item := range actions {
		arguments := map[string]any{"session_id": started.SessionID, "expectation": item.expectation}
		if item.text != "" {
			arguments["text"] = map[string]any{"text": item.text}
		} else {
			arguments["key"] = map[string]any{"key": item.key}
		}
		callTestTool(t, session, "tasking_ux_action", arguments, &action)
		if action.Number != index+1 {
			t.Fatalf("action %d number = %d", index, action.Number)
		}
	}
	if action.Snapshot.State.EntityCount != 3 || !strings.Contains(strings.ReplaceAll(action.Snapshot.Text, " ", ""), "CreatedthroughMCP世界") {
		t.Fatalf("created task snapshot = %#v", action.Snapshot)
	}
	var finding ux.Finding
	callTestTool(t, session, "tasking_ux_observe", map[string]any{
		"session_id": started.SessionID, "category": "workflow", "severity": "info",
		"expected": "Keyboard creation works", "actual": "The task was created and displayed",
		"impact": "The primary workflow is confirmed", "control_id": "main.entities",
	}, &finding)
	if finding.ID == "" || len(finding.EvidenceIDs) < 2 {
		t.Fatalf("finding = %#v", finding)
	}
	var finished mcpserver.UXFinishOutput
	callTestTool(t, session, "tasking_ux_finish", map[string]any{
		"session_id": started.SessionID, "summary": "Created a task through real stdio MCP", "goal_achieved": true,
	}, &finished)
	if finished.Counters.Steps != len(actions) || finished.Counters.Findings < 1 || finished.Counters.FailedCriteria != 0 {
		t.Fatalf("finish = %#v", finished)
	}
	report, err := ux.NewStore(root).Load(finished.ReportID)
	if err != nil || len(report.Steps) != len(actions) || report.FinalSnapshot == nil || report.FinalSnapshot.State.EntityCount != 3 {
		t.Fatalf("stored report = %#v, %v", report, err)
	}
	verified, err := service.Open(root)
	if err != nil || len(verified.Entities()) != 0 {
		t.Fatalf("source project changed: %#v, %v", verified, err)
	}
	closeAndWaitSession(t, session)

	cancelledContext, cancelClient := context.WithCancel(context.Background())
	cancelledSession, err := mcp.NewClient(&mcp.Implementation{Name: "ux-cancel-test", Version: "1"}, nil).Connect(
		cancelledContext, &mcp.CommandTransport{Command: exec.Command(binary, "--root", root, "mcp")}, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	var cancelledStart mcpserver.UXStartOutput
	callTestTool(t, cancelledSession, "tasking_ux_start", map[string]any{"persona_id": "newcomer", "scenario_id": "create"}, &cancelledStart)
	cancelClient()
	closeAndWaitSession(t, cancelledSession)

	restarted, err := mcp.NewClient(&mcp.Implementation{Name: "ux-restart-test", Version: "1"}, nil).Connect(
		context.Background(), &mcp.CommandTransport{Command: exec.Command(binary, "--root", root, "mcp")}, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	var restartedStart mcpserver.UXStartOutput
	callTestTool(t, restarted, "tasking_ux_start", map[string]any{"persona_id": "newcomer", "scenario_id": "create"}, &restartedStart)
	if restartedStart.SessionID == cancelledStart.SessionID {
		t.Fatal("cancelled session was reused")
	}
	var restartedFinish mcpserver.UXFinishOutput
	result := callRawTool(t, restarted, "tasking_ux_finish", map[string]any{"session_id": restartedStart.SessionID, "summary": "Stopped after restart", "goal_achieved": false})
	if result.IsError {
		t.Fatalf("restart finish error: %s", result.Content[0].(*mcp.TextContent).Text)
	}
	data, _ := json.Marshal(result.StructuredContent)
	if err := json.Unmarshal(data, &restartedFinish); err != nil {
		t.Fatal(err)
	}
	closeAndWaitSession(t, restarted)
}

func closeAndWaitSession(t *testing.T, session *mcp.ClientSession) {
	t.Helper()
	_ = session.Close()
	done := make(chan error, 1)
	go func() { done <- session.Wait() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("MCP process did not stop")
	}
}
