package mcpserver_test

import (
	"context"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

func TestWriteToolsEndToEnd(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	var epic, story, task, secondStory, secondTask mcpserver.MutationOutput
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "epic", "title": "MCP epic"}, &epic)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "story", "title": "MCP story", "parent_id": epic.Entity.ID}, &story)
	callTestTool(t, session, "tasking_create", map[string]any{"kind": "task", "title": "MCP task", "parent_id": story.Entity.ID, "description": "Initial", "priority": 10}, &task)
	callTestTool(t, session, "tasking_update", map[string]any{"id": task.Entity.ID, "title": "MCP updated", "description": "Updated Markdown", "priority": 3}, &task)
	if task.Entity.Title != "MCP updated" || task.Entity.Priority != 3 {
		t.Fatalf("updated task = %#v", task.Entity)
	}
	stored, err := storage.ReadEntityFile(storage.EntityPath(root, task.Entity.ID))
	if err != nil || stored.Title != "MCP updated" || stored.Description != "Updated Markdown\n" {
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
	callTestTool(t, session, "tasking_complete", map[string]any{"id": task.Entity.ID}, &task)
	callTestTool(t, session, "tasking_complete", map[string]any{"id": secondTask.Entity.ID}, &secondTask)
	if secondTask.Entity.State != domain.StateDone {
		t.Fatalf("completed dependent task = %#v", secondTask.Entity)
	}
	callTestTool(t, session, "tasking_reopen", map[string]any{"id": secondTask.Entity.ID}, &secondTask)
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
}
