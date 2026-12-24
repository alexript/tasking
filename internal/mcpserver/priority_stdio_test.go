package mcpserver_test

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/mcpserver"
	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPriorityToolsStdioEndToEnd(t *testing.T) {
	fixture := analysisToolProject(t)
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
	client := mcp.NewClient(&mcp.Implementation{Name: "priority-stdio-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.Command(binary, "--root", fixture.entityService.Root(), "mcp")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAndWaitSession(t, session)

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tasking_analyze_priorities", "tasking_adjust_priorities"} {
		found := false
		for _, tool := range tools.Tools {
			if tool.Name != name {
				continue
			}
			found = true
			wanted := "ancestor_id"
			if name == "tasking_adjust_priorities" {
				wanted = "changes"
			}
			schema, _ := json.Marshal(tool.InputSchema)
			if !strings.Contains(string(schema), wanted) {
				t.Fatalf("typed schema %s = %s", name, schema)
			}
		}
		if !found {
			t.Fatalf("tool %s is missing", name)
		}
	}

	var analysis mcpserver.AnalyzePrioritiesOutput
	callTestTool(t, session, "tasking_analyze_priorities", map[string]any{"ancestor_id": string(fixture.epic)}, &analysis)
	if analysis.Scope.AncestorID != fixture.epic || len(analysis.Recommendations) == 0 {
		t.Fatalf("analysis = %#v", analysis)
	}
	recommendation := analysis.Recommendations[0]
	staleVersion := recommendation.Entity.Version
	changes := []any{map[string]any{"id": string(fixture.story), "priority": 30}}
	var dry mcpserver.AdjustPrioritiesOutput
	callTestTool(t, session, "tasking_adjust_priorities", map[string]any{"changes": changes}, &dry)
	if !dry.DryRun || len(dry.Preview) != 1 || dry.Preview[0].Entity.ID != fixture.story || dry.Preview[0].Before.Priority == dry.Preview[0].After.Priority {
		t.Fatalf("dry run = %#v", dry)
	}

	var repeated mcpserver.AnalyzePrioritiesOutput
	callTestTool(t, session, "tasking_analyze_priorities", map[string]any{"ancestor_id": string(fixture.epic)}, &repeated)
	if repeated.Recommendations[0].Entity.ID != recommendation.Entity.ID || repeated.Recommendations[0].CurrentPriority != recommendation.CurrentPriority {
		t.Fatalf("dry run changed analysis = %#v", repeated.Recommendations[0])
	}
	var applied mcpserver.AdjustPrioritiesOutput
	callTestTool(t, session, "tasking_adjust_priorities", map[string]any{"changes": changes, "dry_run": false}, &applied)
	if applied.DryRun || len(applied.Applied) != 1 || applied.Applied[0].Entity.Priority != 30 || applied.Applied[0].After.Priority != 30 {
		t.Fatalf("apply = %#v", applied)
	}
	var entity mcpserver.EntityView
	callTestTool(t, session, "tasking_get", map[string]any{"id": string(fixture.story)}, &entity)
	if entity.ID != fixture.story || entity.Priority != 30 {
		t.Fatalf("get after apply = %#v", entity)
	}
	var ready mcpserver.ReadyOutput
	callTestTool(t, session, "tasking_ready", map[string]any{}, &ready)
	if len(ready.Entities) != 1 || ready.Entities[0].ID != fixture.task {
		t.Fatalf("ready after apply = %#v", ready.Entities)
	}
	var picked mcpserver.PickWorkOutput
	callTestTool(t, session, "tasking_pick_work", map[string]any{}, &picked)
	if picked.Selected == nil || picked.Selected.ID != fixture.task {
		t.Fatalf("pick_work after apply = %#v", picked.Selected)
	}

	var noOp mcpserver.AdjustPrioritiesOutput
	callTestTool(t, session, "tasking_adjust_priorities", map[string]any{"changes": changes, "dry_run": false}, &noOp)
	if len(noOp.Applied) != 0 || len(noOp.NoOps) != 1 || noOp.NoOps[0].Entity.ID != fixture.story {
		t.Fatalf("no-op apply = %#v", noOp)
	}
	raw := callRawTool(t, session, "tasking_adjust_priorities", map[string]any{
		"dry_run": false,
		"changes": []any{map[string]any{"id": string(fixture.story), "priority": 40, "expected_version": staleVersion}},
	})
	assertToolError(t, raw, "version_conflict", string(fixture.story))
	callTestTool(t, session, "tasking_get", map[string]any{"id": string(fixture.story)}, &entity)
	if entity.Priority != 30 {
		t.Fatalf("stale conflict changed priority = %d", entity.Priority)
	}
}
