package mcpserver_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStdioCreateReopensCompletedTaskChain(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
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
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "reopen-stdio-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.Command(binary, "--root", root, "mcp")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	described := false
	for _, tool := range tools.Tools {
		if tool.Name == "tasking_create" {
			described = strings.Contains(tool.Description, "reopens that task together with its completed story and epic")
		}
	}
	if !described {
		t.Fatal("tasking_create over stdio does not document the auto-reopen rule")
	}

	var epic, story, task, subtask mcpserver.MutationOutput
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "epic", "title": "Stdio epic"}, &epic)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "story", "title": "Stdio story", "parent_id": epic.Entity.ID}, &story)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "task", "title": "Stdio task", "parent_id": story.Entity.ID}, &task)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "subtask", "title": "Stdio subtask", "parent_id": task.Entity.ID}, &subtask)
	callTestTool(t, session, "tasking_complete", map[string]any{"id": subtask.Entity.ID, "result": "Finished"}, &subtask)

	var done mcpserver.EntityView
	callTestTool(t, session, "tasking_get", map[string]any{"id": task.Entity.ID}, &done)
	if done.State != domain.StateDone {
		t.Fatalf("task state before follow-up = %s", done.State)
	}

	var created mcpserver.CreateOutput
	callTestTool(t, session, "tasking_create", map[string]any{
		"kind": "bug", "title": "Stdio follow-up bug", "parent_id": task.Entity.ID,
	}, &created)
	if created.Entity.Kind != domain.KindBug {
		t.Fatalf("created entity = %#v", created.Entity)
	}
	expected := []domain.ID{task.Entity.ID, story.Entity.ID, epic.Entity.ID}
	if len(created.Reopened) != len(expected) {
		t.Fatalf("reopened = %#v, want %v", created.Reopened, expected)
	}
	for index, id := range expected {
		view := created.Reopened[index]
		if view.ID != id || view.State != domain.StateOpen || view.CompletedAt != nil || view.ReopenedAt == nil {
			t.Fatalf("reopened[%d] = %#v, want open %s", index, view, id)
		}
		var reread mcpserver.EntityView
		callTestTool(t, session, "tasking_get", map[string]any{"id": id}, &reread)
		if reread.State != domain.StateOpen || reread.ReopenedAt == nil {
			t.Fatalf("re-read %s = %#v", id, reread)
		}
	}
}
