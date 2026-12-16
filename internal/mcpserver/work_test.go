package mcpserver_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

func TestPickWorkTool(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	first, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "First", ParentID: story.ID, Priority: int64Ptr(0)})
	second, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: story.ID, Priority: int64Ptr(10)})
	blocked, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Blocked", ParentID: story.ID})
	if err := entityService.SetDependencies(context.Background(), blocked.ID, []domain.ID{first.ID}); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	var output mcpserver.PickWorkOutput
	arguments := map[string]any{"ancestor_id": epic.ID, "kinds": []string{"task"}, "limit": 1}
	callTestTool(t, session, "tasking_pick_work", arguments, &output)
	if output.Selected == nil || output.Selected.ID != first.ID || len(output.Alternatives) != 1 || output.Alternatives[0].ID != second.ID {
		t.Fatalf("pick output = %#v", output)
	}
	if output.Reason.Priority != 0 || output.Reason.TransitivelyUnblockedCount != 1 || output.Reason.AppliedFilters.AncestorID != epic.ID {
		t.Fatalf("reason = %#v", output.Reason)
	}
	var repeated mcpserver.PickWorkOutput
	callTestTool(t, session, "tasking_pick_work", arguments, &repeated)
	if !reflect.DeepEqual(output, repeated) {
		t.Fatal("MCP work selection is not deterministic")
	}
	var empty mcpserver.PickWorkOutput
	callTestTool(t, session, "tasking_pick_work", map[string]any{
		"kinds": []string{"task"}, "exclude_ids": []domain.ID{first.ID, second.ID},
	}, &empty)
	if empty.Selected != nil || len(empty.BlockedCandidates) != 1 || empty.BlockedCandidates[0].Entity.ID != blocked.ID || len(empty.BlockedCandidates[0].BlockingDependencies) != 1 {
		t.Fatalf("empty/blocked output = %#v", empty)
	}
	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if tool.Name == "tasking_pick_work" && (tool.InputSchema == nil || tool.OutputSchema == nil) {
			t.Fatal("pick work schemas are missing")
		}
	}
}
