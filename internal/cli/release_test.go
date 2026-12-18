package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	acp "github.com/coder/acp-go-sdk"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestReleaseEndToEnd(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(xdg, "config"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(xdg, "system"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(xdg, "state"))
	root := t.TempDir()
	if output, err := exec.Command("git", "init", "--quiet", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, output)
	}
	for key, value := range map[string]string{
		"user.name":  "Tasking Release Test",
		"user.email": "tasking-release-test@example.com",
	} {
		if output, err := exec.Command("git", "-C", root, "config", key, value).CombinedOutput(); err != nil {
			t.Fatalf("git config %s: %v\n%s", key, err, output)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "init"}, &stdout, &stderr); code != 0 {
		t.Fatalf("init code = %d, stderr = %s", code, &stderr)
	}
	if _, err := config.Save(config.ScopeUser, "", map[string]any{"theme": "light"}); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Save(config.ScopeProject, root, map[string]any{"theme": "dark"}); err != nil {
		t.Fatal(err)
	}
	effective, err := config.Load(config.LoadOptions{ProjectRoot: root})
	if err != nil || effective.String("theme") != "dark" || effective.Source("theme") != "project" {
		t.Fatalf("effective config = %#v, error = %v", effective, err)
	}

	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	epic, err := entityService.Create(ctx, service.CreateInput{Kind: domain.KindEpic, Title: "Release epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(ctx, service.CreateInput{Kind: domain.KindStory, Title: "Release story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	blocker, err := entityService.Create(ctx, service.CreateInput{Kind: domain.KindTask, Title: "Prepare release", ParentID: story.ID, Priority: releasePriority(0)})
	if err != nil {
		t.Fatal(err)
	}
	bug, err := entityService.Create(ctx, service.CreateInput{Kind: domain.KindBug, Title: "Release blocker", ParentID: blocker.ID, Priority: releasePriority(0)})
	if err != nil {
		t.Fatal(err)
	}
	target, err := entityService.Create(ctx, service.CreateInput{Kind: domain.KindTask, Title: "Implement release", Description: "Ship the verified release", ParentID: story.ID, Priority: releasePriority(10)})
	if err != nil {
		t.Fatal(err)
	}
	if err := entityService.SetDependencies(ctx, target.ID, []domain.ID{blocker.ID, bug.ID}); err != nil {
		t.Fatal(err)
	}
	if state := domain.EntityState(entityService.Entities(), target.ID); state != domain.StateBlocked {
		t.Fatalf("target state = %s", state)
	}
	found := entityService.Search(service.SearchInput{Pattern: "Implement release"})
	if len(found.Results) != 1 || found.Results[0].Entity.ID != target.ID {
		t.Fatalf("fuzzy results = %#v", found.Results)
	}

	moduleRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	taskingBinary := buildReleaseBinary(t, moduleRoot, "tasking", ".")
	agentBinary := buildReleaseBinary(t, moduleRoot, "acp-test-agent", "./internal/acpclient/testdata/agent")
	protocolContext, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "release-test-client", Version: "1.0.0"}, nil)
	mcpSession, err := client.Connect(protocolContext, &mcp.CommandTransport{Command: exec.Command(taskingBinary, "--root", root, "mcp")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer mcpSession.Close()

	var picked mcpserver.PickWorkOutput
	callReleaseTool(t, mcpSession, "tasking_pick_work", map[string]any{"ancestor_id": epic.ID}, &picked)
	if picked.Selected == nil || picked.Selected.ID != bug.ID {
		t.Fatalf("initial selection = %#v", picked)
	}
	var mutation mcpserver.MutationOutput
	callReleaseTool(t, mcpSession, "tasking_complete", map[string]any{"id": bug.ID, "result": "Release blocker fixed and verified"}, &mutation)
	callReleaseTool(t, mcpSession, "tasking_pick_work", map[string]any{"ancestor_id": epic.ID}, &picked)
	if picked.Selected == nil || picked.Selected.ID != target.ID || picked.Selected.State != domain.StateReady {
		t.Fatalf("unblocked selection = %#v", picked)
	}

	callReleaseTool(t, mcpSession, "tasking_delete", map[string]any{"id": target.ID}, &mutation)
	if mutation.Entity.DeletedAt == nil {
		t.Fatal("MCP delete did not set deleted_at")
	}
	if _, err := os.Stat(storage.EntityPath(root, target.ID)); err != nil {
		t.Fatalf("soft delete removed the file: %v", err)
	}
	callReleaseTool(t, mcpSession, "tasking_restore", map[string]any{"id": target.ID}, &mutation)
	if mutation.Entity.DeletedAt != nil {
		t.Fatal("MCP restore left deleted_at set")
	}
	callReleaseTool(t, mcpSession, "tasking_update", map[string]any{
		"id": target.ID, "title": "Implement release candidate", "description": "Updated through MCP",
	}, &mutation)
	var loaded mcpserver.EntityView
	callReleaseTool(t, mcpSession, "tasking_get", map[string]any{"id": target.ID}, &loaded)
	if loaded.Title != "Implement release candidate" || strings.TrimSpace(loaded.Description) != "Updated through MCP" || !strings.Contains(loaded.Markdown, "schema: 1") {
		t.Fatalf("updated entity = %#v", loaded)
	}
	var validation mcpserver.ValidateOutput
	callReleaseTool(t, mcpSession, "tasking_validate", map[string]any{}, &validation)
	if !validation.Valid || len(validation.Issues) != 0 {
		t.Fatalf("validation = %#v", validation)
	}

	agent, err := acpclient.StartSecure(protocolContext, acpclient.AgentConfig{Command: agentBinary}, root, func(context.Context, acpclient.PermissionRequest) (bool, error) {
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer agent.Close()
	agentSession, err := agent.NewSession(protocolContext, root, acpclient.TaskingMCPServers(taskingBinary, root))
	if err != nil {
		t.Fatal(err)
	}
	response, err := agentSession.Prompt(protocolContext, "work")
	if err != nil || response.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("ACP response = %#v, error = %v", response, err)
	}
	if err := entityService.Reload(); err != nil {
		t.Fatal(err)
	}
	children := domain.ActiveChildren(entityService.Entities(), target.ID)
	if len(children) != 1 || children[0].Kind != domain.KindSubtask || children[0].Title != "Agent subtask" {
		t.Fatalf("agent children = %#v", children)
	}
	if err := agent.Close(); err != nil {
		t.Fatal(err)
	}
	if err := mcpSession.Close(); err != nil {
		t.Fatal(err)
	}

	stdout.Reset()
	stderr.Reset()
	if code := execute([]string{"--root", root, "doctor"}, &stdout, &stderr); code != 0 {
		t.Fatalf("doctor code = %d, stderr = %s", code, &stderr)
	}
	var report doctorReport
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if !report.Valid || report.Entities != 6 {
		t.Fatalf("doctor report = %#v", report)
	}
}

func buildReleaseBinary(t *testing.T, moduleRoot, name, packagePath string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(t.TempDir(), name)
	command := exec.Command("go", "build", "-o", binary, packagePath)
	command.Dir = moduleRoot
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", packagePath, err, output)
	}
	return binary
}

func callReleaseTool(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any, output any) {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		if len(result.Content) > 0 {
			if content, ok := result.Content[0].(*mcp.TextContent); ok {
				t.Fatalf("tool %s returned error: %s", name, content.Text)
			}
		}
		t.Fatalf("tool %s returned error: %#v", name, result.Content)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, output); err != nil {
		t.Fatal(err)
	}
}

func releasePriority(value int64) *int64 { return &value }
