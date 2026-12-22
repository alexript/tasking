package mcpserver_test

import (
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
)

func planDecompositionProject(t *testing.T) (complexityFixture, string) {
	t.Helper()
	fixture := complexityProject(t)
	plannable, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Implement queue layer", ParentID: fixture.story,
		Description: "- Update internal/service/queue.go\n- Add internal/service/worker.go\n- Update CLI documentation in README.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	return fixture, string(plannable.ID)
}

func TestPlanDecompositionTool(t *testing.T) {
	fixture, taskID := planDecompositionProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": taskID}, &output)
	if output.AlgorithmVersion == "" || output.Fingerprint == "" {
		t.Fatalf("plan header = %#v", output)
	}
	if output.Source.ID != domain.ID(taskID) || output.Source.Kind != domain.KindTask {
		t.Fatalf("source = %#v", output.Source)
	}
	if output.Source.Version.Digest == "" || !output.Source.Version.Exists {
		t.Fatalf("source version = %#v", output.Source.Version)
	}
	if len(output.Drafts) != 3 {
		t.Fatalf("drafts = %#v", output.Drafts)
	}
	for index, draft := range output.Drafts {
		if draft.Index != index || draft.Title == "" || draft.Description == "" {
			t.Fatalf("draft %d = %#v", index, draft)
		}
		if draft.Priority != output.Source.Priority {
			t.Fatalf("draft %d priority = %d, want %d", index, draft.Priority, output.Source.Priority)
		}
		if len(draft.DependsOnIndexes) != 0 {
			t.Fatalf("draft %d invented dependencies: %#v", index, draft.DependsOnIndexes)
		}
	}
	if len(output.Signals) == 0 {
		t.Fatal("signals missing")
	}
	if output.NeedsClarification || len(output.Questions) != 0 {
		t.Fatalf("unexpected clarification = %v %v", output.NeedsClarification, output.Questions)
	}
	for _, warning := range output.Warnings {
		if warning == "" {
			t.Fatalf("empty warning in %#v", output.Warnings)
		}
	}
	repeat := mcpserver.DecompositionPlanOutput{}
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": taskID}, &repeat)
	if repeat.Fingerprint != output.Fingerprint || len(repeat.Drafts) != len(output.Drafts) {
		t.Fatalf("repeat plan = %#v", repeat)
	}
}

func TestPlanDecompositionToolClarificationAndRefinement(t *testing.T) {
	fixture, taskID := planDecompositionProject(t)
	ambiguous, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Improve the subsystem", ParentID: fixture.otherStory,
		Description: "Требуется переработать взаимодействие компонентов и проверить поведение. " +
			"Требуется переработать взаимодействие компонентов и проверить поведение. " +
			"Требуется переработать взаимодействие компонентов и проверить поведение. " +
			"Требуется переработать взаимодействие компонентов и проверить поведение.",
	})
	if err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": string(ambiguous.ID)}, &output)
	if !output.NeedsClarification || len(output.Questions) == 0 || len(output.Drafts) != 0 {
		t.Fatalf("clarification output = %#v", output)
	}

	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{
		"id": string(ambiguous.ID), "refinement": "First: migrate the queue\nSecond: rewrite the worker",
	}, &output)
	if output.NeedsClarification || len(output.Questions) != 0 || len(output.Drafts) != 2 {
		t.Fatalf("refined output = %#v", output)
	}
	if output.Drafts[0].Title != "First: migrate the queue" || output.Drafts[1].Title != "Second: rewrite the worker" {
		t.Fatalf("refined drafts = %#v", output.Drafts)
	}
	if output.Source.ID != ambiguous.ID {
		t.Fatalf("source = %#v", output.Source)
	}
	_ = taskID
}

func TestPlanDecompositionToolErrors(t *testing.T) {
	fixture, taskID := planDecompositionProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	raw := callRawTool(t, session, "tasking_plan_decomposition", map[string]any{"id": "TSK-unknown"})
	assertToolError(t, raw, "not_found", "TSK-unknown")

	raw = callRawTool(t, session, "tasking_plan_decomposition", map[string]any{"id": string(fixture.epic)})
	assertToolError(t, raw, "invalid_argument", "")
	raw = callRawTool(t, session, "tasking_plan_decomposition", map[string]any{"id": string(fixture.story)})
	assertToolError(t, raw, "invalid_argument", "")
	raw = callRawTool(t, session, "tasking_plan_decomposition", map[string]any{"id": string(fixture.doneTask)})
	assertToolError(t, raw, "invalid_argument", "")
	_ = taskID
}

func TestPlanDecompositionToolDoesNotWrite(t *testing.T) {
	fixture, taskID := planDecompositionProject(t)
	root := fixture.entityService.Root()
	before, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	entityCount := len(before.Entities())
	session := connectTestServer(t, root)
	defer session.Close()

	var output mcpserver.DecompositionPlanOutput
	callTestTool(t, session, "tasking_plan_decomposition", map[string]any{"id": taskID}, &output)
	if len(output.Drafts) == 0 {
		t.Fatal("no drafts returned")
	}
	after, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Entities()) != entityCount {
		t.Fatalf("entity count changed: %d -> %d", entityCount, len(after.Entities()))
	}
	issues, err := after.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation issues after read: %#v, %v", issues, err)
	}
}
