package acpclient

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	acp "github.com/coder/acp-go-sdk"
)

func TestEntityContextAndAgentMCPIntegration(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Context epic"})
	story, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Context story", ParentID: epic.ID})
	selected, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Selected task", Description: "Selected description", ParentID: story.ID, Priority: int64Pointer(0)})
	dependency, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Dependency task", ParentID: story.ID})
	if err := entityService.SetDependencies(context.Background(), selected.ID, []domain.ID{dependency.ID}); err != nil {
		t.Fatal(err)
	}
	if err := entityService.Complete(context.Background(), dependency.ID); err != nil {
		t.Fatal(err)
	}
	contextText, err := EntityContext(entityService, selected.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Context epic", "Context story", "Selected task", "Selected description", string(dependency.ID)} {
		if !strings.Contains(contextText, text) {
			t.Fatalf("context %q missing %q", contextText, text)
		}
	}
	fullContext, _ := EntityContext(entityService, selected.ID, true)
	if !strings.Contains(fullContext, "Full project:") {
		t.Fatal("full project context missing")
	}
	moduleRoot, _ := filepath.Abs(filepath.Join("..", ".."))
	taskingBinary := filepath.Join(t.TempDir(), testExecutableName("tasking"))
	build := exec.Command("go", "build", "-o", taskingBinary, ".")
	build.Dir = moduleRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build tasking: %v\n%s", err, output)
	}
	servers := TaskingMCPServers(taskingBinary, root)
	if len(servers) != 1 || servers[0].Stdio.Command != taskingBinary {
		t.Fatalf("servers = %#v", servers)
	}
	agentBinary := buildTestAgent(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	agent, err := StartSecure(ctx, AgentConfig{Command: agentBinary}, root, func(context.Context, PermissionRequest) (bool, error) { return true, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer agent.Close()
	session, err := agent.NewSession(ctx, root, servers)
	if err != nil {
		t.Fatal(err)
	}
	response, err := session.Prompt(ctx, "work")
	if err != nil || response.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("work response = %#v, error = %v", response, err)
	}
	if err := entityService.Reload(); err != nil {
		t.Fatal(err)
	}
	children := domain.ActiveChildren(entityService.Entities(), selected.ID)
	if len(children) != 1 || children[0].Kind != domain.KindSubtask || children[0].Title != "Agent subtask" {
		t.Fatalf("children = %#v", children)
	}
}

func int64Pointer(value int64) *int64 { return &value }
