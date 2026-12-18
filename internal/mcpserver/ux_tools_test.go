package mcpserver_test

import (
	"context"
	"encoding/json"
	"os"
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

func TestUXStartAndActionProtocol(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	writeUXDefinition(t, filepath.Join(root, ".tasking", "ux", "personas", "newcomer.yaml"), "id: newcomer\nversion: 1\nname: Newcomer\n")
	writeUXDefinition(t, filepath.Join(root, ".tasking", "ux", "scenarios", "explore.yaml"), `id: explore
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
`)
	entityService, err := service.Open(root)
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
		for _, wanted := range []string{"session_id", "key", "text", "click", "resize"} {
			if tool.Name == "tasking_ux_action" && !strings.Contains(string(data), `"`+wanted+`"`) {
				t.Errorf("action schema misses %s: %s", wanted, data)
			}
		}
		if tool.Name == "tasking_ux_start" {
			for _, wanted := range []string{"persona_id", "scenario_id", "width", "height", "max_steps"} {
				if !strings.Contains(string(data), `"`+wanted+`"`) {
					t.Errorf("start schema misses %s: %s", wanted, data)
				}
			}
		}
	}

	var started mcpserver.UXStartOutput
	callTestTool(t, session, "tasking_ux_start", map[string]any{"persona_id": "newcomer", "scenario_id": "explore", "width": 100, "height": 30}, &started)
	if started.SessionID == "" || started.Goal != "Explore the interface" || started.MaxSteps != 2 || started.Snapshot.State.EntityCount != 1 {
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
	if err := server.UXSessions.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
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
