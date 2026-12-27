package mcpserver_test

import (
	"context"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
)

func TestPickWorkExcludesDependencyBlockedTask(t *testing.T) {
	testutil.IsolateCLIEnvironment(t)
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	epic, err := entityService.Create(ctx, service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(ctx, service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	a, err := entityService.Create(ctx, service.CreateInput{Kind: domain.KindTask, Title: "A blocked", ParentID: story.ID, Priority: ptr10()})
	if err != nil {
		t.Fatal(err)
	}
	b, err := entityService.Create(ctx, service.CreateInput{Kind: domain.KindTask, Title: "B open", ParentID: story.ID, Priority: ptr20()})
	if err != nil {
		t.Fatal(err)
	}
	if err := entityService.SetDependencies(ctx, a.ID, []domain.ID{b.ID}); err != nil {
		t.Fatal(err)
	}
	session := connectTestServerWithService(t, entityService, nil)
	defer session.Close()
	result := testutil.CallTool[mcpserver.PickWorkOutput](t, session, "tasking_pick_work", map[string]any{})
	if result.Selected == nil {
		t.Fatal("no selected entity")
	}
	if result.Selected.ID == a.ID {
		t.Fatalf("selected the dependency-blocked task %s; blocked=%+v", a.ID, result.BlockedCandidates)
	}
	if result.Selected.ID != b.ID {
		t.Fatalf("selected = %s, want %s", result.Selected.ID, b.ID)
	}
	found := false
	for _, candidate := range result.BlockedCandidates {
		if candidate.Entity.ID == a.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("blocked candidates = %+v, want A listed", result.BlockedCandidates)
	}
}

func ptr10() *int64 { v := int64(10); return &v }
func ptr20() *int64 { v := int64(20); return &v }
