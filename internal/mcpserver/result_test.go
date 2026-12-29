package mcpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestResultSchemasAndCompletionProtocol(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		switch tool.Name {
		case "tasking_create", "tasking_update", "tasking_complete":
			data, _ := json.Marshal(tool.InputSchema)
			if !strings.Contains(string(data), `"result"`) {
				t.Errorf("%s input schema = %s", tool.Name, data)
			}
			data, _ = json.Marshal(tool.OutputSchema)
			if !strings.Contains(string(data), `"result"`) {
				t.Errorf("%s output schema = %s", tool.Name, data)
			}
		case "tasking_get":
			data, _ := json.Marshal(tool.OutputSchema)
			if !strings.Contains(string(data), `"result"`) {
				t.Errorf("get output schema = %s", data)
			}
		}
	}

	var epic, story, task mcpserver.MutationOutput
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "epic", "title": "Epic"}, &epic)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "story", "title": "Story", "parent_id": epic.Entity.ID}, &story)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "task", "title": "Task", "parent_id": story.Entity.ID, "result": "Created result"}, &task)
	if task.Entity.Result != "Created result" {
		t.Fatalf("created result = %q", task.Entity.Result)
	}
	var bug mcpserver.MutationOutput
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "bug", "title": "Bug", "parent_id": task.Entity.ID}, &bug)
	var read mcpserver.EntityView
	path := storage.EntityPath(root, bug.Entity.ID)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	failed := callRawTool(t, session, "tasking_complete", map[string]any{"id": bug.Entity.ID})
	assertResultError(t, failed, bug.Entity.ID)
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("failed MCP completion changed file: %v", err)
	}
	callTestTool(t, session, "tasking_get", map[string]any{"id": bug.Entity.ID}, &read)
	if read.CompletedAt != nil || read.State == domain.StateDone {
		t.Fatalf("failed MCP completion changed state = %#v", read)
	}

	callTestTool(t, session, "tasking_update", map[string]any{"id": bug.Entity.ID, "result": "Fixed through update"}, &bug)
	callTestTool(t, session, "tasking_complete", map[string]any{"id": bug.Entity.ID, "result": "Short completion result"}, &bug)
	if bug.Entity.State != domain.StateDone || bug.Entity.Result != "Fixed through update" {
		t.Fatalf("completed bug = %#v", bug.Entity)
	}
	callTestTool(t, session, "tasking_complete", map[string]any{"id": bug.Entity.ID, "result": "Another short result"}, &bug)
	if bug.Entity.Result != "Fixed through update" {
		t.Fatalf("repeated completion replaced result = %q", bug.Entity.Result)
	}
	callTestTool(t, session, "tasking_reopen", map[string]any{"id": bug.Entity.ID}, &bug)
	callTestTool(t, session, "tasking_update", map[string]any{"id": bug.Entity.ID, "result": " \n\t"}, &bug)
	failed = callRawTool(t, session, "tasking_complete", map[string]any{"id": bug.Entity.ID, "result": ""})
	assertResultError(t, failed, bug.Entity.ID)
	callTestTool(t, session, "tasking_complete", map[string]any{"id": bug.Entity.ID, "result": "Fixed again and verified"}, &bug)
	if bug.Entity.State != domain.StateDone || bug.Entity.Result != "Fixed again and verified" {
		t.Fatalf("recompleted bug = %#v", bug.Entity)
	}
	callTestTool(t, session, "tasking_complete", map[string]any{"id": task.Entity.ID, "result": "Task verified"}, &task)
	if task.Entity.State != domain.StateDone || task.Entity.Result != "Created result" {
		t.Fatalf("completed task = %#v", task.Entity)
	}
	callTestTool(t, session, "tasking_get", map[string]any{"id": task.Entity.ID}, &read)
	if read.Result != "Created result" || !strings.Contains(read.Markdown, "result: Created result") {
		t.Fatalf("read task = %#v", read)
	}
}

func assertResultError(t *testing.T, result *mcp.CallToolResult, id domain.ID) {
	t.Helper()
	assertToolError(t, result, "invalid_argument", string(id))
	var structured mcpserver.ErrorOutput
	if err := json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), &structured); err != nil {
		t.Fatal(err)
	}
	if structured.Field != "result" || len(structured.Violations) != 1 || structured.Violations[0].Field != "result" {
		t.Fatalf("result error = %#v", structured)
	}
}
