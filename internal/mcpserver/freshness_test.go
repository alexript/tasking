package mcpserver_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStdioReadAfterWriteAcrossProcesses(t *testing.T) {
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
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	connect := func(name string) *mcp.ClientSession {
		client := mcp.NewClient(&mcp.Implementation{Name: name, Version: "1"}, nil)
		session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.Command(binary, "--root", root, "mcp")}, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { closeAndWaitSession(t, session) })
		return session
	}
	writer := connect("freshness-writer")
	reader := connect("freshness-reader")

	var epic mcpserver.MutationOutput
	callTestTool(t, writer, "tasking_create", map[string]any{"kind": "epic", "title": "Before refresh"}, &epic)
	if !epic.Entity.Version.Exists || epic.Entity.Version.Digest == "" {
		t.Fatalf("create version = %#v", epic.Entity.Version)
	}
	var loaded mcpserver.EntityView
	callTestTool(t, reader, "tasking_get", map[string]any{"id": epic.Entity.ID}, &loaded)
	if loaded.Title != "Before refresh" || loaded.Version != epic.Entity.Version {
		t.Fatalf("created entity = %#v", loaded)
	}
	staleVersion := loaded.Version
	callTestTool(t, writer, "tasking_update", map[string]any{"id": epic.Entity.ID, "title": "After refresh"}, &epic)
	if epic.Entity.Version == staleVersion {
		t.Fatal("update did not change version")
	}
	callTestTool(t, reader, "tasking_get", map[string]any{"id": epic.Entity.ID}, &loaded)
	if loaded.Title != "After refresh" || loaded.Version != epic.Entity.Version {
		t.Fatalf("updated entity = %#v", loaded)
	}
	resource, err := reader.ReadResource(ctx, &mcp.ReadResourceParams{URI: "tasking://entities/" + string(epic.Entity.ID)})
	if err != nil || len(resource.Contents) != 1 || !strings.Contains(resource.Contents[0].Text, "After refresh") {
		t.Fatalf("fresh resource = %#v, error = %v", resource, err)
	}
	var search mcpserver.SearchOutput
	callTestTool(t, reader, "tasking_search", map[string]any{"pattern": "After refresh"}, &search)
	if len(search.Results) != 1 || search.Results[0].Entity.ID != epic.Entity.ID {
		t.Fatalf("fresh search = %#v", search.Results)
	}
	conflict := callRawTool(t, reader, "tasking_update", map[string]any{
		"id": epic.Entity.ID, "title": "Stale overwrite",
		"expected_version": map[string]any{"digest": staleVersion.Digest, "exists": staleVersion.Exists},
	})
	assertToolError(t, conflict, "version_conflict", string(epic.Entity.ID))

	var story mcpserver.MutationOutput
	callTestTool(t, writer, "tasking_create", map[string]any{"kind": "story", "title": "Story", "parent_id": epic.Entity.ID}, &story)
	var task mcpserver.MutationOutput
	callTestTool(t, writer, "tasking_create", map[string]any{"kind": "task", "title": "Fresh task", "parent_id": story.Entity.ID}, &task)
	var tree mcpserver.TreeOutput
	callTestTool(t, reader, "tasking_tree", map[string]any{}, &tree)
	if len(tree.Nodes) != 1 || tree.Nodes[0].Entity.ID != epic.Entity.ID || len(tree.Nodes[0].Children) != 1 || len(tree.Nodes[0].Children[0].Children) != 1 || tree.Nodes[0].Children[0].Children[0].Entity.ID != task.Entity.ID {
		t.Fatalf("fresh tree = %#v", tree.Nodes)
	}
	var ready mcpserver.ReadyOutput
	callTestTool(t, reader, "tasking_ready", map[string]any{}, &ready)
	if len(ready.Entities) != 1 || ready.Entities[0].ID != task.Entity.ID {
		t.Fatalf("fresh ready = %#v", ready.Entities)
	}
	var picked mcpserver.PickWorkOutput
	callTestTool(t, reader, "tasking_pick_work", map[string]any{}, &picked)
	if picked.Selected == nil || picked.Selected.ID != task.Entity.ID {
		t.Fatalf("fresh pick = %#v", picked.Selected)
	}
	callTestTool(t, reader, "tasking_get", map[string]any{"id": task.Entity.ID}, &loaded)
	currentVersion := loaded.Version
	callTestTool(t, reader, "tasking_update", map[string]any{
		"id": task.Entity.ID, "title": "CAS success", "expected_version": currentVersion,
	}, &task)
	if task.Entity.Title != "CAS success" || task.Entity.Version == currentVersion {
		t.Fatalf("CAS mutation = %#v", task.Entity)
	}
	diskVersion, err := storage.FileVersion(storage.EntityPath(root, task.Entity.ID))
	if err != nil || diskVersion != task.Entity.Version {
		t.Fatalf("disk version = %#v, response = %#v, error = %v", diskVersion, task.Entity.Version, err)
	}
}
