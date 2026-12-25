package mcpserver_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestDecompositionStdioEndToEnd(t *testing.T) {
	fixture := complexityProject(t)
	task, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: "task", Title: "Implement decomposition queue", ParentID: fixture.story,
		Description: "- Update queue storage\n- Add queue worker\n- Verify queue documentation",
	})
	if err != nil {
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
	client := mcp.NewClient(&mcp.Implementation{Name: "decomposition-stdio-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.CommandContext(ctx, binary, "--root", fixture.entityService.Root(), "mcp")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAndWaitSession(t, session)

	var complex mcpserver.FindComplexTasksOutput
	callTestTool(t, session, "tasking_find_complex_tasks", map[string]any{}, &complex)
	found := false
	for _, candidate := range complex.Candidates {
		found = found || candidate.Entity.ID == task.ID
	}
	if !found {
		t.Fatalf("new complex task is missing: %#v", complex.Candidates)
	}
	var plan mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": string(task.ID)}, &plan)
	if len(plan.Drafts) != 3 || plan.Fingerprint == "" || !plan.Source.Version.Exists {
		t.Fatalf("plan = %#v", plan)
	}
	subtasks := []any{
		map[string]any{"title": "Migrate the queue"},
		map[string]any{"title": "Document the queue", "depends_on": []any{0}},
	}
	var dry mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": string(task.ID), "fingerprint": plan.Fingerprint, "subtasks": subtasks,
	}, &dry)
	if !dry.DryRun || len(dry.Planned) != 2 || len(dry.Created) != 0 {
		t.Fatalf("dry run = %#v", dry)
	}
	var applied mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": string(task.ID), "fingerprint": plan.Fingerprint, "subtasks": subtasks, "dry_run": false,
	}, &applied)
	if len(applied.Created) != 2 || len(applied.Created[1].DependsOn) != 1 || applied.Created[1].DependsOn[0] != applied.Created[0].ID {
		t.Fatalf("apply = %#v", applied)
	}
	var tree mcpserver.TreeOutput
	callTestTool(t, session, "tasking_tree", map[string]any{}, &tree)
	for _, created := range applied.Created {
		if !treeContainsID(tree.Nodes, created.ID) {
			t.Fatalf("created entity %s is missing from tree", created.ID)
		}
	}
	var ready mcpserver.ReadyOutput
	callTestTool(t, session, "tasking_ready", map[string]any{}, &ready)
	found = false
	for _, entity := range ready.Entities {
		found = found || entity.ID == applied.Created[0].ID
	}
	if !found {
		t.Fatalf("first subtask is not ready: %#v", ready.Entities)
	}
	var picked mcpserver.PickWorkOutput
	callTestTool(t, session, "tasking_pick_work", map[string]any{"ancestor_id": string(task.ID)}, &picked)
	if picked.Selected == nil || picked.Selected.ID != applied.Created[0].ID {
		t.Fatalf("PickWork = %#v", picked.Selected)
	}

	var repeat mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": string(task.ID), "fingerprint": plan.Fingerprint, "subtasks": subtasks, "dry_run": false,
	}, &repeat)
	if len(repeat.Created) != 0 || len(repeat.Planned) != 2 || repeat.Planned[0].Action != "no_op" {
		t.Fatalf("repeat = %#v", repeat)
	}
	var touched mcpserver.EntityView
	callTestTool(t, session, "tasking_update", map[string]any{
		"id": string(task.ID), "title": "Externally touched queue",
	}, &touched)
	var currentPlan mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": string(task.ID)}, &currentPlan)
	raw := callRawTool(t, session, "tasking_decompose_task", map[string]any{
		"id": string(task.ID), "fingerprint": currentPlan.Fingerprint, "dry_run": false, "expected_version": plan.Source.Version,
		"subtasks": append(subtasks, map[string]any{"title": "Must not be written"}),
	})
	assertToolError(t, raw, "version_conflict", string(task.ID))
	callTestTool(t, session, "tasking_tree", map[string]any{}, &tree)
	if treeContainsTitle(tree.Nodes, "Must not be written") {
		t.Fatal("stale decomposition wrote an entity")
	}
}

func treeContainsID(nodes []*mcpserver.NodeView, id domain.ID) bool {
	for _, node := range nodes {
		if node.Entity.ID == id || treeContainsID(node.Children, id) {
			return true
		}
	}
	return false
}

func treeContainsTitle(nodes []*mcpserver.NodeView, title string) bool {
	for _, node := range nodes {
		if node.Entity.Title == title || treeContainsTitle(node.Children, title) {
			return true
		}
	}
	return false
}
