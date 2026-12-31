package mcpserver_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func decomposableTask(t *testing.T) (complexityFixture, string, string) {
	t.Helper()
	fixture := complexityProject(t)
	plannable, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Implement queue layer", ParentID: fixture.story,
		Description: "- Update internal/service/queue.go\n- Add internal/service/worker.go\n- Update CLI documentation in README.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	var plan mcpserver.DecompositionPlanOutput
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": string(plannable.ID)}, &plan)
	return fixture, string(plannable.ID), plan.Fingerprint
}

func TestDecomposeTaskToolDryRunFromPlan(t *testing.T) {
	fixture, taskID, fingerprint := decomposableTask(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": taskID, "fingerprint": fingerprint,
	}, &output)
	if !output.DryRun || output.Fingerprint != fingerprint {
		t.Fatalf("output header = %#v", output)
	}
	if output.Parent.ID != domain.ID(taskID) || output.Parent.Kind != domain.KindTask {
		t.Fatalf("parent = %#v", output.Parent)
	}
	if len(output.Planned) != 3 {
		t.Fatalf("planned = %#v", output.Planned)
	}
	for index, preview := range output.Planned {
		if preview.Index != index || preview.Action != "create" || preview.Title == "" {
			t.Fatalf("preview %d = %#v", index, preview)
		}
	}
	if output.Impact.ParentLeavesPickWork != true || output.Impact.ProjectedChildren != 3 || output.Impact.ProjectedParentState != domain.StateOpen {
		t.Fatalf("impact = %#v", output.Impact)
	}
	if len(output.Created) != 0 {
		t.Fatalf("dry run created entities: %#v", output.Created)
	}
	if output.ParentMetrics.Entity == nil || output.ParentMetrics.Entity.ID != domain.ID(taskID) {
		t.Fatalf("parent metrics = %#v", output.ParentMetrics)
	}

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 11 {
		t.Fatalf("dry run wrote entities: %d", len(loaded.Entities()))
	}
}

func TestDecomposeTaskToolAppliesAndRepeats(t *testing.T) {
	fixture, taskID, fingerprint := decomposableTask(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": taskID, "fingerprint": fingerprint, "dry_run": false,
		"subtasks": []any{
			map[string]any{"title": "Migrate the queue", "description": "Update internal/service/queue.go"},
			map[string]any{"title": "Rewrite the worker", "priority": 7},
			map[string]any{"title": "Update documentation", "depends_on": []any{0, 1}},
		},
	}, &output)
	if output.DryRun || len(output.Created) != 3 || len(output.Planned) != 3 {
		t.Fatalf("apply output = %#v", output)
	}
	for index, preview := range output.Planned {
		if preview.Index != index || preview.Action != "create" {
			t.Fatalf("planned %d = %#v", index, preview)
		}
	}
	third := output.Created[2]
	if len(third.DependsOn) != 2 || third.Priority != output.Parent.Priority {
		t.Fatalf("third created = %#v (parent priority %d)", third, output.Parent.Priority)
	}
	second := output.Created[1]
	if second.Priority != 7 {
		t.Fatalf("explicit priority = %d", second.Priority)
	}
	if output.Impact.ProjectedChildren != 3 || output.Impact.ProjectedParentState != domain.StateOpen {
		t.Fatalf("impact = %#v", output.Impact)
	}
	if output.Parent.State != domain.StateOpen {
		t.Fatalf("parent state = %s", output.Parent.State)
	}

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	parent, err := loaded.Get(domain.ID(taskID))
	if err != nil {
		t.Fatal(err)
	}
	if parent.Title != "Implement queue layer" || len(parent.Description) == 0 {
		t.Fatalf("parent changed: %#v", parent)
	}
	children := 0
	for _, entity := range loaded.Entities() {
		if entity.ParentID == parent.ID && entity.Kind == domain.KindSubtask {
			children++
		}
	}
	if children != 3 {
		t.Fatalf("created subtasks = %d", children)
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after decompose: %#v, %v", issues, err)
	}

	repeat := mcpserver.DecomposeTaskOutput{}
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": taskID, "fingerprint": fingerprint, "dry_run": false,
		"subtasks": []any{
			map[string]any{"title": "Migrate the queue", "description": "Update internal/service/queue.go"},
			map[string]any{"title": "Rewrite the worker", "priority": 7},
			map[string]any{"title": "Update documentation", "depends_on": []any{0, 1}},
		},
	}, &repeat)
	if len(repeat.Created) != 0 || len(repeat.Planned) != 3 {
		t.Fatalf("repeat output = %#v", repeat)
	}
	for index, preview := range repeat.Planned {
		if preview.Action != "no_op" || preview.ExistingID == "" || preview.ExistingState == "" {
			t.Fatalf("repeat preview %d = %#v", index, preview)
		}
	}
}

func TestDecomposeTaskToolReportsMarkerConflicts(t *testing.T) {
	fixture, taskID, fingerprint := decomposableTask(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	marker := fmt.Sprintf("<!-- tasking-decompose:fingerprint=%s:index=0 -->", fingerprint)
	if _, err := fixture.entityService.CreateSubtaskBatch(t.Context(), domain.ID(taskID), nil, []service.SubtaskBatchDraft{
		{Title: "First", Description: "first", Marker: marker},
		{Title: "Second", Description: "second"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindSubtask, Title: "Second marker carrier", ParentID: domain.ID(taskID),
		Description: "duplicate dedup marker\n\n" + marker + "\n",
	}); err != nil {
		t.Fatal(err)
	}

	subtasks := []any{
		map[string]any{"title": "First", "description": "first"},
		map[string]any{"title": "Second", "description": "second"},
	}
	var output mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": taskID, "fingerprint": fingerprint, "subtasks": subtasks,
	}, &output)
	if output.Planned[0].Action != "conflict" || output.Planned[0].ExistingID == "" || output.Planned[0].ExistingState == "" {
		t.Fatalf("conflict preview = %#v", output.Planned[0])
	}
	if output.Planned[1].Action != "create" {
		t.Fatalf("second preview = %#v", output.Planned[1])
	}

	raw := callRawTool(t, session, "tasking_decompose_task", map[string]any{
		"id": taskID, "fingerprint": fingerprint, "dry_run": false, "subtasks": subtasks,
	})
	assertToolError(t, raw, "invalid_dependency", taskID)

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 14 {
		t.Fatalf("conflicting apply wrote entities: %d", len(loaded.Entities()))
	}
}

func TestDecomposeTaskToolErrors(t *testing.T) {
	fixture, taskID, fingerprint := decomposableTask(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	raw := callRawTool(t, session, "tasking_decompose_task", map[string]any{"id": "TSK-unknown", "fingerprint": fingerprint})
	assertToolError(t, raw, "not_found", "TSK-unknown")

	raw = callRawTool(t, session, "tasking_decompose_task", map[string]any{"id": string(fixture.story)})
	assertToolError(t, raw, "invalid_argument", "")

	raw = callRawTool(t, session, "tasking_decompose_task", map[string]any{"id": string(fixture.doneTask)})
	assertToolError(t, raw, "invalid_argument", "")

	raw = callRawTool(t, session, "tasking_decompose_task", map[string]any{"id": taskID})
	assertToolError(t, raw, "invalid_argument", "")

	raw = callRawTool(t, session, "tasking_decompose_task", map[string]any{
		"id": taskID, "fingerprint": strings.Repeat("a", 64),
		"subtasks": []any{map[string]any{"title": "Anything"}},
	})
	assertToolError(t, raw, "invalid_argument", "")

	staleVersion, err := fixture.entityService.Version(domain.ID(taskID))
	if err != nil {
		t.Fatal(err)
	}
	stale := staleVersion
	stale.Digest = "0000000000000000000000000000000000000000000000000000000000000000"
	raw = callRawTool(t, session, "tasking_decompose_task", map[string]any{
		"id": taskID, "fingerprint": fingerprint, "expected_version": map[string]any{"digest": stale.Digest, "exists": stale.Exists},
		"dry_run": false, "subtasks": []any{map[string]any{"title": "Stale apply"}},
	})
	assertToolError(t, raw, "version_conflict", taskID)

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 11 {
		t.Fatalf("failed apply wrote entities: %d", len(loaded.Entities()))
	}
}

func TestDecomposeTaskToolAppliesRefinementPlan(t *testing.T) {
	fixture := complexityProject(t)
	plannable, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Ambiguous refactor", ParentID: fixture.story,
		Description: "Restructure the queue layer",
	})
	if err != nil {
		t.Fatal(err)
	}
	refinement := "Split the cache interface from the store\nSplit the worker pool from the scheduler"
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var plan mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{
		"id": string(plannable.ID), "refinement": refinement,
	}, &plan)
	if plan.Fingerprint == "" || len(plan.Drafts) != 2 {
		t.Fatalf("refinement plan = %#v", plan)
	}

	var output mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": string(plannable.ID), "refinement": refinement, "fingerprint": plan.Fingerprint, "dry_run": false,
	}, &output)
	if len(output.Planned) != 2 {
		t.Fatalf("planned = %#v", output.Planned)
	}
	for index, preview := range output.Planned {
		if preview.Index != index || preview.Action != "create" {
			t.Fatalf("preview %d = %#v", index, preview)
		}
	}
	if len(output.Created) != 2 {
		t.Fatalf("created = %#v", output.Created)
	}

	// the same refinement reproduces the fingerprint, so a repeated apply
	// reports the created subtasks as no-ops instead of fingerprint drift
	var repeat mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": string(plannable.ID), "refinement": refinement, "fingerprint": plan.Fingerprint,
	}, &repeat)
	if len(repeat.Planned) != 2 {
		t.Fatalf("repeat planned = %#v", repeat.Planned)
	}
	for _, preview := range repeat.Planned {
		if preview.Action != "no_op" || preview.ExistingID == "" {
			t.Fatalf("repeat preview = %#v", preview)
		}
	}
}

func TestDecomposeTaskToolFingerprintMismatchExplainsRefinement(t *testing.T) {
	fixture := complexityProject(t)
	plannable, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Ambiguous refactor", ParentID: fixture.story,
		Description: "Restructure the queue layer",
	})
	if err != nil {
		t.Fatal(err)
	}
	refinement := "Split the cache interface from the store\nSplit the worker pool from the scheduler"
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var plan mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{
		"id": string(plannable.ID), "refinement": refinement,
	}, &plan)

	raw := callRawTool(t, session, "tasking_decompose_task", map[string]any{
		"id": string(plannable.ID), "fingerprint": plan.Fingerprint,
	})
	assertToolError(t, raw, "invalid_argument", "")
	var structured mcpserver.ErrorOutput
	if err := json.Unmarshal([]byte(raw.Content[0].(*mcp.TextContent).Text), &structured); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(structured.Message, "pass the same refinement used for planning") {
		t.Fatalf("mismatch message = %s", structured.Message)
	}
}

func decomposableSubtask(t *testing.T) (complexityFixture, string, string) {
	t.Helper()
	fixture := complexityProject(t)
	task, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Implement queue layer", ParentID: fixture.story,
		Description: "- Update internal/service/queue.go",
	})
	if err != nil {
		t.Fatal(err)
	}
	subtask, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindSubtask, Title: "Migrate the queue", ParentID: task.ID,
		Description: "- Update internal/service/queue.go\n- Rewrite the worker loop\n- Update CLI documentation in README.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	return fixture, string(task.ID), string(subtask.ID)
}

func decomposableBug(t *testing.T) (complexityFixture, string, string) {
	t.Helper()
	fixture := complexityProject(t)
	task, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Implement queue layer", ParentID: fixture.story,
		Description: "- Update internal/service/queue.go",
	})
	if err != nil {
		t.Fatal(err)
	}
	bug, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindBug, Title: "Queue drops messages on reconnect", ParentID: task.ID,
		Description: "- Update internal/service/queue.go\n- Rewrite the worker loop\n- Update CLI documentation in README.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	return fixture, string(task.ID), string(bug.ID)
}

func TestDecomposeBugToolPlansSiblingsAndCompletesSource(t *testing.T) {
	fixture, taskID, bugID := decomposableBug(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var plan mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": bugID}, &plan)
	if plan.Source.ID != domain.ID(bugID) || plan.Source.Kind != domain.KindBug {
		t.Fatalf("plan source = %#v", plan.Source)
	}
	if len(plan.Drafts) != 3 {
		t.Fatalf("drafts = %#v", plan.Drafts)
	}
	warnings := strings.Join(plan.Warnings, "\n")
	if !strings.Contains(warnings, "decomposing a bug creates sibling fix bugs under the parent task "+taskID) {
		t.Fatalf("sibling fix bugs warning missing: %v", plan.Warnings)
	}
	if plan.DraftKind != domain.KindBug {
		t.Fatalf("plan draft_kind = %q, want bug", plan.DraftKind)
	}

	var dry mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": bugID, "fingerprint": plan.Fingerprint,
	}, &dry)
	if !dry.DryRun || len(dry.Planned) != 3 {
		t.Fatalf("dry run = %#v", dry)
	}
	for _, item := range dry.Planned {
		if item.Kind != domain.KindBug {
			t.Fatalf("dry planned kind = %q, want bug", item.Kind)
		}
	}
	if dry.Source.ID != domain.ID(bugID) || dry.Source.Kind != domain.KindBug || dry.Parent.ID != domain.ID(taskID) {
		t.Fatalf("views = %#v %#v", dry.Source, dry.Parent)
	}

	var output mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": bugID, "fingerprint": plan.Fingerprint, "dry_run": false,
	}, &output)
	if output.DryRun || len(output.Created) != 3 {
		t.Fatalf("apply output = %#v", output)
	}
	for _, created := range output.Created {
		if created.ParentID != domain.ID(taskID) || created.Kind != domain.KindBug {
			t.Fatalf("created = %#v, want kind bug under parent %s", created, taskID)
		}
	}
	if output.Source.State != domain.StateDone || !strings.HasPrefix(output.Source.Result, "Decomposed into fix bugs:") {
		t.Fatalf("source = %#v", output.Source)
	}
	for _, created := range output.Created {
		if !strings.Contains(output.Source.Result, string(created.ID)) {
			t.Fatalf("source result %q misses created bug ID %s", output.Source.Result, created.ID)
		}
	}
	if output.Parent.State != domain.StateOpen {
		t.Fatalf("parent = %#v", output.Parent)
	}

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after decomposition: %#v, %v", issues, err)
	}

	raw := callRawTool(t, session, "tasking_decompose_task", map[string]any{
		"id": bugID, "fingerprint": plan.Fingerprint,
	})
	assertToolError(t, raw, "invalid_argument", "")
}

func TestDecomposeSubtaskToolPlansSiblings(t *testing.T) {
	fixture, taskID, subtaskID := decomposableSubtask(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var plan mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": subtaskID}, &plan)
	if plan.Source.ID != domain.ID(subtaskID) || plan.Source.Kind != domain.KindSubtask {
		t.Fatalf("plan source = %#v", plan.Source)
	}
	if len(plan.Drafts) != 3 {
		t.Fatalf("drafts = %#v", plan.Drafts)
	}
	if len(plan.ExistingChildren) != 0 {
		t.Fatalf("existing children = %v", plan.ExistingChildren)
	}
	warnings := strings.Join(plan.Warnings, "\n")
	if !strings.Contains(warnings, "sibling subtasks under the parent task "+taskID) {
		t.Fatalf("sibling warning missing: %v", plan.Warnings)
	}

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 12 {
		t.Fatalf("planning wrote entities: %d", len(loaded.Entities()))
	}
}

func TestDecomposeSubtaskToolAppliesAndCompletesSource(t *testing.T) {
	fixture, taskID, subtaskID := decomposableSubtask(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var plan mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": subtaskID}, &plan)

	var dry mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": subtaskID, "fingerprint": plan.Fingerprint,
	}, &dry)
	if !dry.DryRun || len(dry.Planned) != 3 {
		t.Fatalf("dry run = %#v", dry)
	}
	if dry.Source.ID != domain.ID(subtaskID) || dry.Parent.ID != domain.ID(taskID) || dry.Parent.Kind != domain.KindTask {
		t.Fatalf("views = %#v %#v", dry.Source, dry.Parent)
	}
	if dry.Impact.ProjectedChildren != 4 || dry.Impact.ProjectedParentState != domain.StateOpen || dry.Impact.ParentLeavesPickWork {
		t.Fatalf("impact = %#v", dry.Impact)
	}
	if len(dry.Created) != 0 {
		t.Fatalf("dry run created entities: %#v", dry.Created)
	}

	var output mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", map[string]any{
		"id": subtaskID, "fingerprint": plan.Fingerprint, "dry_run": false,
		"source_result": "декомпозирован",
	}, &output)
	if output.DryRun || len(output.Created) != 3 || len(output.Planned) != 3 {
		t.Fatalf("apply output = %#v", output)
	}
	for index, preview := range output.Planned {
		if preview.Index != index || preview.Action != "create" {
			t.Fatalf("planned %d = %#v", index, preview)
		}
	}
	for _, created := range output.Created {
		if created.ParentID != domain.ID(taskID) || created.Kind != domain.KindSubtask {
			t.Fatalf("created = %#v", created)
		}
	}
	if output.Source.State != domain.StateDone || output.Source.Result != "декомпозирован" {
		t.Fatalf("source = %#v", output.Source)
	}
	if output.Parent.State != domain.StateOpen {
		t.Fatalf("parent = %#v", output.Parent)
	}

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 15 {
		t.Fatalf("entity count = %d", len(loaded.Entities()))
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after decomposition: %#v, %v", issues, err)
	}

	raw := callRawTool(t, session, "tasking_decompose_task", map[string]any{
		"id": subtaskID, "fingerprint": plan.Fingerprint,
	})
	assertToolError(t, raw, "invalid_argument", "")
}

func TestDecomposeTaskToolStaleVersionAfterApply(t *testing.T) {
	fixture, taskID, fingerprint := decomposableTask(t)
	version, err := fixture.entityService.Version(domain.ID(taskID))
	if err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()
	type snapshot struct {
		entities map[domain.ID]*domain.Entity
		tree     mcpserver.TreeOutput
		ready    mcpserver.ReadyOutput
		picked   mcpserver.PickWorkOutput
	}
	capture := func() snapshot {
		t.Helper()
		loaded, err := service.Open(fixture.entityService.Root())
		if err != nil {
			t.Fatal(err)
		}
		result := snapshot{entities: loaded.Entities()}
		callTestTool(t, session, "tasking_tree", map[string]any{}, &result.tree)
		callTestTool(t, session, "tasking_ready", map[string]any{}, &result.ready)
		callTestTool(t, session, "tasking_pick_work", map[string]any{"ancestor_id": taskID}, &result.picked)
		return result
	}
	assertUnchanged := func(before, after snapshot) {
		t.Helper()
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("decomposition state changed:\nbefore = %#v\nafter = %#v", before, after)
		}
	}
	input := map[string]any{
		"id": taskID, "fingerprint": fingerprint, "dry_run": false,
		"subtasks": []any{map[string]any{"title": "First"}},
	}
	var applied mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", input, &applied)
	if len(applied.Created) != 1 {
		t.Fatalf("apply = %#v", applied)
	}

	beforeRepeat := capture()
	var repeated mcpserver.DecomposeTaskOutput
	callTestTool(t, session, "tasking_decompose_task", input, &repeated)
	if len(repeated.Created) != 0 || len(repeated.Planned) != 1 || repeated.Planned[0].Action != "no_op" {
		t.Fatalf("repeat = %#v", repeated)
	}
	assertUnchanged(beforeRepeat, capture())

	title := "Externally touched queue"
	if err := fixture.entityService.Update(t.Context(), domain.ID(taskID), service.UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	var currentPlan mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": taskID}, &currentPlan)
	beforeStale := capture()
	raw := callRawTool(t, session, "tasking_decompose_task", map[string]any{
		"id": taskID, "fingerprint": currentPlan.Fingerprint, "dry_run": false, "expected_version": version,
		"subtasks": []any{
			map[string]any{"title": "First"},
			map[string]any{"title": "Second"},
		},
	})
	assertToolError(t, raw, "version_conflict", taskID)
	assertUnchanged(beforeStale, capture())
	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	for _, entity := range loaded.Entities() {
		if entity.Title == "Second" {
			t.Fatal("stale decomposition wrote Second")
		}
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after rejected decomposition: %#v, %v", issues, err)
	}
}
