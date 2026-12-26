package mcpserver_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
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

	epic := testutil.CallTool[mcpserver.MutationOutput](t, session, "tasking_create", map[string]any{"kind": "epic", "title": "Epic"})
	story := testutil.CallTool[mcpserver.MutationOutput](t, session, "tasking_create", map[string]any{"kind": "story", "title": "Story", "parent_id": epic.Entity.ID})
	task := testutil.CallTool[mcpserver.MutationOutput](t, session, "tasking_create", map[string]any{"kind": "task", "title": "Task", "parent_id": story.Entity.ID})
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
	assertToolError(t, invalidParent, "invalid_parent", string(epic.Entity.ID))

	validation := testutil.CallTool[mcpserver.ValidateOutput](t, session, "tasking_validate", map[string]any{})
	if !validation.Valid {
		t.Fatalf("protocol did not recover after tool errors: %#v", validation)
	}
}

func TestSearchRejectsUnknownKindsAndStates(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	for _, test := range []struct {
		name      string
		arguments map[string]any
		allowed   string
	}{
		{name: "kind", arguments: map[string]any{"pattern": "", "kinds": []string{"epc"}}, allowed: "epic, story, task, subtask, bug"},
		{name: "state", arguments: map[string]any{"pattern": "", "states": []string{"unknown"}}, allowed: "open, ready, blocked, done, deleted"},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := callRawTool(t, session, "tasking_search", test.arguments)
			assertToolError(t, result, "invalid_argument", "")
			var output mcpserver.ErrorOutput
			if err := json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), &output); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.Message, test.allowed) {
				t.Fatalf("error message = %q", output.Message)
			}
		})
	}
}

func TestInvalidProjectReturnsAllViolations(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	for _, name := range []string{"first.md", "second.md"} {
		if err := os.WriteFile(filepath.Join(root, storage.ProjectDirName, storage.EntitiesDirName, name), []byte("broken"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	session := connectTestServer(t, root)
	defer session.Close()
	title := "Rejected"
	result := callRawTool(t, session, "tasking_update", map[string]any{"id": task.ID, "title": title})
	assertToolError(t, result, "invalid_project", "")
	var output mcpserver.ErrorOutput
	if err := json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), &output); err != nil {
		t.Fatal(err)
	}
	if len(output.Violations) != 2 || output.Violations[0].Rule != "parse" || output.Violations[1].Rule != "parse" {
		t.Fatalf("project violations = %#v", output.Violations)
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
