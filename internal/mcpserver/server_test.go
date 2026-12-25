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
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStdioLifecycle(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Before external edit", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	moduleRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), testExecutableName("tasking"))
	build := exec.Command("go", "build", "-ldflags", "-X github.com/alexript/tasking/internal/buildinfo.Commit=testcommit0123456789abcdef", "-o", binary, ".")
	build.Dir = moduleRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "tasking-test-client", Version: "1.0.0"}, nil)
	transport := &mcp.CommandTransport{Command: exec.Command(binary, "--root", root, "mcp")}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	initialized := session.InitializeResult()
	if initialized.ServerInfo.Name != "tasking" || initialized.ServerInfo.Version != "dev+testcommit01" {
		t.Fatalf("server info = %#v, want version %q", initialized.ServerInfo, "dev+testcommit01")
	}
	if _, err := session.ListTools(ctx, nil); err != nil {
		t.Fatal(err)
	}
	title := "External edit visible through MCP"
	if err := entityService.Update(context.Background(), task.ID, service.UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		var loaded mcpserver.EntityView
		callTestTool(t, session, "tasking_get", map[string]any{"id": task.ID}, &loaded)
		if loaded.Title == title {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("external title = %q, want %q", loaded.Title, title)
		}
		time.Sleep(20 * time.Millisecond)
	}
	var search mcpserver.SearchOutput
	callTestTool(t, session, "tasking_search", map[string]any{"pattern": title}, &search)
	if len(search.Results) != 1 || search.Results[0].Entity.ID != task.ID {
		t.Fatalf("external search = %#v", search.Results)
	}
	resource, err := session.ReadResource(ctx, &mcp.ReadResourceParams{URI: "tasking://entities/" + string(task.ID)})
	if err != nil || len(resource.Contents) != 1 || !strings.Contains(resource.Contents[0].Text, title) {
		t.Fatalf("external resource = %#v, error = %v", resource, err)
	}
	var completed mcpserver.MutationOutput
	callTestTool(t, session, "tasking_complete", map[string]any{"id": task.ID}, &completed)
	var reopened mcpserver.MutationOutput
	callTestTool(t, session, "tasking_reopen", map[string]any{"id": task.ID}, &reopened)
	if reopened.Entity.CompletedAt != nil || reopened.Entity.ReopenedAt == nil || !strings.Contains(reopened.Entity.Markdown, "reopened_at:") {
		t.Fatalf("stdio reopened entity = %#v", reopened.Entity)
	}
	resource, err = session.ReadResource(ctx, &mcp.ReadResourceParams{URI: "tasking://entities/" + string(task.ID)})
	if err != nil || len(resource.Contents) != 1 || !strings.Contains(resource.Contents[0].Text, `"reopened_at": "`) {
		t.Fatalf("reopened resource = %#v, error = %v", resource, err)
	}
	stored, err := storage.ReadEntityFile(storage.EntityPath(root, task.ID))
	if err != nil || stored.ReopenedAt == nil || !stored.ReopenedAt.Equal(*reopened.Entity.ReopenedAt) {
		t.Fatalf("stored reopened entity = %#v, %v", stored, err)
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	if err := session.Wait(); err != nil && !strings.Contains(err.Error(), "file already closed") {
		t.Fatal(err)
	}
}
