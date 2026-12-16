package mcpserver_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStructuredToolErrorsAndProtocolIntegrity(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	missing := domain.ID("BUG-01JEXAMPLE0000000000000")
	errorResult := callRawTool(t, session, "tasking_get", map[string]any{"id": missing})
	assertToolError(t, errorResult, "not_found", string(missing))

	var epic, story, task mcpserver.MutationOutput
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "epic", "title": "Epic"}, &epic)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "story", "title": "Story", "parent_id": epic.Entity.ID}, &story)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "task", "title": "Task", "parent_id": story.Entity.ID}, &task)
	conflict := callRawTool(t, session, "tasking_update", map[string]any{
		"id": task.Entity.ID, "title": "Conflict",
		"expected_version": map[string]any{"digest": "stale", "exists": true},
	})
	assertToolError(t, conflict, "version_conflict", string(task.Entity.ID))
	cycle := callRawTool(t, session, "tasking_set_dependencies", map[string]any{
		"id": task.Entity.ID, "dependencies": []domain.ID{task.Entity.ID},
	})
	assertToolError(t, cycle, "dependency_cycle", string(task.Entity.ID))
	invalidParent := callRawTool(t, session, "tasking_create", map[string]any{
		"kind": "task", "title": "Wrong", "parent_id": epic.Entity.ID,
	})
	assertToolError(t, invalidParent, "invalid_parent", "")

	var validation mcpserver.ValidateOutput
	callTestTool(t, session, "tasking_validate", map[string]any{}, &validation)
	if !validation.Valid {
		t.Fatalf("protocol did not recover after tool errors: %#v", validation)
	}
}

func callRawTool(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any) *mcp.CallToolResult {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func assertToolError(t *testing.T, result *mcp.CallToolResult, code, entityID string) {
	t.Helper()
	if !result.IsError {
		t.Fatalf("expected tool error: %#v", result)
	}
	if result.StructuredContent != nil {
		t.Fatalf("error does not match the success output schema: %#v", result.StructuredContent)
	}
	if len(result.Content) != 1 {
		t.Fatalf("error content = %#v", result.Content)
	}
	var structured mcpserver.ErrorOutput
	if err := json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), &structured); err != nil {
		t.Fatal(err)
	}
	if structured.Code != code || structured.Message == "" || structured.EntityID != entityID || len(structured.Violations) == 0 {
		t.Fatalf("structured error = %#v", structured)
	}
	if len(result.Content) != 1 || !json.Valid([]byte(result.Content[0].(*mcp.TextContent).Text)) {
		t.Fatalf("error content is not JSON: %#v", result.Content)
	}
}
