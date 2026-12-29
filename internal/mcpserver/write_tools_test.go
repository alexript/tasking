package mcpserver_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

func TestWriteToolsRejectUnavailableParents(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	doneStory, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Done", ParentID: epic.ID})
	doneTask, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Done task", ParentID: doneStory.ID})
	deletedStory, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Deleted", ParentID: epic.ID})
	availableStory, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Available", ParentID: epic.ID})
	movingTask, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Moving", ParentID: availableStory.ID})
	if err := entityService.Complete(context.Background(), doneTask.ID); err != nil {
		t.Fatal(err)
	}
	if err := entityService.Delete(context.Background(), deletedStory.ID); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	for _, parentID := range []domain.ID{doneStory.ID, deletedStory.ID} {
		created := callRawTool(t, session, "tasking_create", map[string]any{
			"kind": "task", "title": "Invalid child", "parent_id": parentID,
		})
		assertToolError(t, created, "invalid_parent", string(parentID))
		moved := callRawTool(t, session, "tasking_move", map[string]any{"id": movingTask.ID, "parent_id": parentID})
		assertToolError(t, moved, "invalid_parent", string(parentID))
	}
	actual, err := entityService.Get(movingTask.ID)
	if err != nil {
		t.Fatal(err)
	}
	if actual.ParentID != availableStory.ID {
		t.Fatalf("moving task parent = %s", actual.ParentID)
	}
}

func TestSetDependenciesExpectedVersion(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Dependency", ParentID: story.ID})
	dependent, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Dependent", ParentID: story.ID})
	session := connectTestServer(t, root)
	defer session.Close()

	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
	}
	for _, tool := range tools.Tools {
		if tool.Name != "tasking_set_dependencies" {
			continue
		}
		data, _ := json.Marshal(tool.InputSchema)
		if err := json.Unmarshal(data, &schema); err != nil {
			t.Fatal(err)
		}
	}
	if schema.Properties["expected_version"] == nil {
		t.Fatalf("expected_version missing from discovery schema: %v", schema.Properties)
	}
	if len(schema.Required) != 2 {
		t.Fatalf("expected_version must stay optional, required = %v", schema.Required)
	}

	stale, err := storage.FileVersion(storage.EntityPath(root, dependent.ID))
	if err != nil {
		t.Fatal(err)
	}
	title := "Bumped"
	if err := entityService.Update(context.Background(), dependent.ID, service.UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	conflict := callRawTool(t, session, "tasking_set_dependencies", map[string]any{
		"id": dependent.ID, "dependencies": []domain.ID{task.ID},
		"expected_version": map[string]any{"digest": stale.Digest, "exists": stale.Exists},
	})
	assertToolError(t, conflict, "version_conflict", string(dependent.ID))

	var loaded mcpserver.EntityView
	callTestTool(t, session, "tasking_get", map[string]any{"id": dependent.ID}, &loaded)
	var mutated mcpserver.MutationOutput
	callTestTool(t, session, "tasking_set_dependencies", map[string]any{
		"id": dependent.ID, "dependencies": []domain.ID{task.ID}, "expected_version": loaded.Version,
	}, &mutated)
	if len(mutated.Entity.DependsOn) != 1 || mutated.Entity.DependsOn[0] != task.ID {
		t.Fatalf("dependencies with current expected_version = %#v", mutated.Entity.DependsOn)
	}
}

func TestWriteToolsEndToEnd(t *testing.T) {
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
		if tool.Name == "tasking_complete" && !strings.Contains(tool.Description, "without active children") {
			t.Fatalf("complete description = %q", tool.Description)
		}
		if tool.Name == "tasking_complete" && !strings.Contains(tool.Description, "non-empty result") {
			t.Fatalf("complete description lacks the result rule: %q", tool.Description)
		}
		if tool.Name == "tasking_complete" && !strings.Contains(tool.Description, "existing non-empty result is preserved") {
			t.Fatalf("complete description lacks the preservation rule: %q", tool.Description)
		}
		if tool.Name == "tasking_update" && !strings.Contains(tool.Description, "tasking_complete preserves it") {
			t.Fatalf("update description lacks the result replacement rule: %q", tool.Description)
		}
		if tool.Name == "tasking_create" || tool.Name == "tasking_move" {
			if !strings.Contains(tool.Description, "subtask and bug require a task parent") {
				t.Fatalf("%s description lacks the hierarchy rule: %q", tool.Name, tool.Description)
			}
		}
		if tool.Name == "tasking_create" && !strings.Contains(tool.Description, "Typical sequence") {
			t.Fatalf("create description lacks the hierarchy example: %q", tool.Description)
		}
		if tool.Name == "tasking_move" && !strings.Contains(tool.Description, "completed or hidden parent") {
			t.Fatalf("move description lacks the availability rule: %q", tool.Description)
		}
		if tool.Name == "tasking_reopen" && !strings.Contains(tool.Description, "ancestors") {
			t.Fatalf("reopen description lacks the cascade rule: %q", tool.Description)
		}
		if tool.Name != "tasking_create" {
			continue
		}
		data, err := json.Marshal(tool.OutputSchema)
		if err != nil {
			t.Fatal(err)
		}
		var schema struct {
			Required   []string                   `json:"required"`
			Properties map[string]json.RawMessage `json:"properties"`
		}
		if err := json.Unmarshal(data, &schema); err != nil {
			t.Fatal(err)
		}
		if len(schema.Required) != 1 || schema.Required[0] != "entity" || schema.Properties["entity"] == nil {
			t.Fatalf("create output schema = %s", data)
		}
	}
	var epic, story, task, secondStory, secondTask mcpserver.MutationOutput
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "epic", "title": "MCP epic"}, &epic)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "story", "title": "MCP story", "parent_id": epic.Entity.ID}, &story)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "task", "title": "MCP task", "parent_id": story.Entity.ID, "description": "Initial", "priority": 10}, &task)
	callTestTool(t, session, "tasking_update", map[string]any{"id": task.Entity.ID, "title": "MCP updated", "description": "Updated Markdown", "priority": 3}, &task)
	if task.Entity.Title != "MCP updated" || task.Entity.Priority != 3 {
		t.Fatalf("updated task = %#v", task.Entity)
	}
	stored, err := storage.ReadEntityFile(storage.EntityPath(root, task.Entity.ID))
	if err != nil || stored.Title != "MCP updated" || stored.Description != "Updated Markdown" {
		t.Fatalf("stored task = %#v, error = %v", stored, err)
	}
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "story", "title": "Second story", "parent_id": epic.Entity.ID}, &secondStory)
	callTestTool(t, session, "tasking_move", map[string]any{"id": task.Entity.ID, "parent_id": secondStory.Entity.ID}, &task)
	if task.Entity.ParentID != secondStory.Entity.ID {
		t.Fatalf("moved task = %#v", task.Entity)
	}
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "task", "title": "Dependent task", "parent_id": secondStory.Entity.ID}, &secondTask)
	callTestTool(t, session, "tasking_set_dependencies", map[string]any{"id": secondTask.Entity.ID, "dependencies": []domain.ID{task.Entity.ID}}, &secondTask)
	if len(secondTask.Entity.DependsOn) != 1 || secondTask.Entity.State != domain.StateBlocked {
		t.Fatalf("dependent task = %#v", secondTask.Entity)
	}
	var blockedBy mcpserver.SearchOutput
	callTestTool(t, session, "tasking_search", map[string]any{"pattern": "", "depends_on": task.Entity.ID}, &blockedBy)
	if len(blockedBy.Results) != 1 || blockedBy.Results[0].Entity.ID != secondTask.Entity.ID {
		t.Fatalf("depends_on search = %#v", blockedBy)
	}
	var blockers mcpserver.SearchOutput
	callTestTool(t, session, "tasking_search", map[string]any{"pattern": "", "blocks": secondTask.Entity.ID}, &blockers)
	if len(blockers.Results) != 1 || blockers.Results[0].Entity.ID != task.Entity.ID {
		t.Fatalf("blocks search = %#v", blockers)
	}
	callTestTool(t, session, "tasking_search", map[string]any{"pattern": "", "blocks": task.Entity.ID}, &blockers)
	if len(blockers.Results) != 0 {
		t.Fatalf("reverse blocks search = %#v", blockers)
	}
	callTestTool(t, session, "tasking_complete", map[string]any{"id": task.Entity.ID}, &task)
	callTestTool(t, session, "tasking_complete", map[string]any{"id": secondTask.Entity.ID}, &secondTask)
	if secondTask.Entity.State != domain.StateDone {
		t.Fatalf("completed dependent task = %#v", secondTask.Entity)
	}
	callTestTool(t, session, "tasking_reopen", map[string]any{"id": secondTask.Entity.ID}, &secondTask)
	if secondTask.Entity.ReopenedAt == nil || !strings.Contains(secondTask.Entity.Markdown, "reopened_at:") {
		t.Fatalf("reopened task audit = %#v", secondTask.Entity)
	}
	callTestTool(t, session, "tasking_delete", map[string]any{"id": secondTask.Entity.ID}, &secondTask)
	if secondTask.Entity.DeletedAt == nil || secondTask.Entity.State != domain.StateDeleted {
		t.Fatalf("deleted task = %#v", secondTask.Entity)
	}
	callTestTool(t, session, "tasking_restore", map[string]any{"id": secondTask.Entity.ID}, &secondTask)
	if secondTask.Entity.DeletedAt != nil {
		t.Fatalf("restored task = %#v", secondTask.Entity)
	}
	verifyService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	verified, _ := verifyService.Get(secondTask.Entity.ID)
	if verified.Title != "Dependent task" || verified.CompletedAt != nil || verified.DeletedAt != nil {
		t.Fatalf("verified task = %#v", verified)
	}
	resources, err := session.ListResources(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, resource := range resources.Resources {
		if resource.URI == "tasking://entities/"+string(task.Entity.ID) {
			found = true
		}
	}
	if !found {
		t.Fatal("created entity resource was not registered")
	}

	var subtask, bug mcpserver.MutationOutput
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "subtask", "title": "MCP subtask", "parent_id": secondTask.Entity.ID}, &subtask)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "bug", "title": "MCP bug", "parent_id": secondTask.Entity.ID}, &bug)
	created := []struct {
		id   domain.ID
		kind domain.Kind
	}{
		{epic.Entity.ID, domain.KindEpic},
		{story.Entity.ID, domain.KindStory},
		{task.Entity.ID, domain.KindTask},
		{subtask.Entity.ID, domain.KindSubtask},
		{bug.Entity.ID, domain.KindBug},
	}
	for _, expected := range created {
		var actual mcpserver.EntityView
		callTestTool(t, session, "tasking_get", map[string]any{"id": expected.id}, &actual)
		if actual.ID != expected.id || actual.Kind != expected.kind {
			t.Fatalf("read back entity = %#v, want %s %s", actual, expected.kind, expected.id)
		}
	}
	filesBefore, err := filepath.Glob(filepath.Join(root, storage.ProjectDirName, storage.EntitiesDirName, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	resourcesBefore, err := session.ListResources(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	invalid := callRawTool(t, session, "tasking_create", map[string]any{
		"kind": "bug", "title": "Invalid bug", "parent_id": epic.Entity.ID,
	})
	assertToolError(t, invalid, "invalid_parent", string(epic.Entity.ID))
	filesAfter, err := filepath.Glob(filepath.Join(root, storage.ProjectDirName, storage.EntitiesDirName, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	resourcesAfter, err := session.ListResources(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(filesAfter) != len(filesBefore) || len(resourcesAfter.Resources) != len(resourcesBefore.Resources) {
		t.Fatalf("failed create left files %d -> %d or resources %d -> %d",
			len(filesBefore), len(filesAfter), len(resourcesBefore.Resources), len(resourcesAfter.Resources))
	}
	var validation mcpserver.ValidateOutput
	callTestTool(t, session, "tasking_validate", map[string]any{}, &validation)
	if !validation.Valid {
		t.Fatalf("validation = %#v", validation)
	}
}

func TestMCPCreateReopensCompletedTaskChain(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	subtask, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindSubtask, Title: "Subtask", ParentID: task.ID})
	result := "Done"
	if err := entityService.CompleteWithResult(t.Context(), subtask.ID, &result); err != nil {
		t.Fatal(err)
	}
	before := map[domain.ID]storage.Version{}
	for _, id := range []domain.ID{epic.ID, story.ID, task.ID} {
		version, err := entityService.Version(id)
		if err != nil {
			t.Fatal(err)
		}
		before[id] = version
	}
	session := connectTestServer(t, root)
	defer session.Close()
	invalid := callRawTool(t, session, "tasking_create", map[string]any{
		"kind": "task", "title": "Under done story", "parent_id": story.ID,
	})
	assertToolError(t, invalid, "invalid_parent", string(story.ID))
	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if tool.Name == "tasking_create" && !strings.Contains(tool.Description, "reopens that task together with its completed story and epic") {
			t.Fatalf("create description lacks the reopen rule: %q", tool.Description)
		}
	}
	var created mcpserver.CreateOutput
	callTestTool(t, session, "tasking_create", map[string]any{
		"kind": "bug", "title": "MCP follow-up", "parent_id": task.ID,
	}, &created)
	if created.Entity.Kind != domain.KindBug || created.Entity.ParentID != task.ID {
		t.Fatalf("created bug = %#v", created.Entity)
	}
	expected := []domain.ID{task.ID, story.ID, epic.ID}
	if len(created.Reopened) != len(expected) {
		t.Fatalf("reopened = %#v, want %v", created.Reopened, expected)
	}
	for index, id := range expected {
		view := created.Reopened[index]
		if view.ID != id || view.State != domain.StateOpen || view.CompletedAt != nil || view.ReopenedAt == nil {
			t.Fatalf("reopened[%d] = %#v, want open %s", index, view, id)
		}
		if view.Version == before[id] {
			t.Fatalf("reopened %s kept its old version", id)
		}
	}
	for _, id := range expected {
		var view mcpserver.EntityView
		callTestTool(t, session, "tasking_get", map[string]any{"id": id}, &view)
		if view.State != domain.StateOpen || view.ReopenedAt == nil {
			t.Fatalf("re-read %s = %#v", id, view)
		}
	}
	var second mcpserver.CreateOutput
	callTestTool(t, session, "tasking_create", map[string]any{
		"kind": "bug", "title": "Second follow-up", "parent_id": task.ID,
	}, &second)
	if len(second.Reopened) != 0 {
		t.Fatalf("repeated create reopened = %#v", second.Reopened)
	}
}

func TestMCPReopensComputedDoneContainerWithoutMarker(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	if err := entityService.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	computed, _ := entityService.Get(story.ID)
	computed.CompletedAt = nil
	if _, err := storage.WriteEntityAtomic(root, computed, nil); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	var reopened mcpserver.MutationOutput
	callTestTool(t, session, "tasking_reopen", map[string]any{"id": story.ID}, &reopened)
	if reopened.Entity.CompletedAt != nil || reopened.Entity.ReopenedAt == nil {
		t.Fatalf("MCP computed-done reopen = %#v", reopened.Entity)
	}
	stored, err := storage.ReadEntityFile(storage.EntityPath(root, story.ID))
	if err != nil || stored.ReopenedAt == nil || !stored.ReopenedAt.Equal(*reopened.Entity.ReopenedAt) {
		t.Fatalf("MCP stored computed-done reopen = %#v, %v", stored, err)
	}
}

func TestCreateToolAppliesConfiguredDefaultPriority(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic", Priority: int64Ptr(15)})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID, Priority: int64Ptr(15)})
	if err != nil {
		t.Fatal(err)
	}

	session := connectTestServer(t, root)
	defer session.Close()
	var created mcpserver.MutationOutput
	callTestTool(t, session, "tasking_create", map[string]any{
		"kind": "task", "title": "Default priority", "parent_id": story.ID,
	}, &created)
	if created.Entity.Priority != 20 {
		t.Fatalf("MCP default priority = %d, want builtin default 20", created.Entity.Priority)
	}

	var explicit mcpserver.MutationOutput
	callTestTool(t, session, "tasking_create", map[string]any{
		"kind": "task", "title": "Explicit priority", "parent_id": story.ID, "priority": 7,
	}, &explicit)
	if explicit.Entity.Priority != 7 {
		t.Fatalf("explicit priority = %d, want 7", explicit.Entity.Priority)
	}
}
