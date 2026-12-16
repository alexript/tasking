package mcpserver_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/tui"
	"github.com/gdamore/tcell/v2"
)

func TestMCPAndTUIConcurrentIntegration(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(xdg, "config"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(xdg, "system"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(xdg, "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	first, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "First", ParentID: story.ID, Priority: int64Ptr(0)})
	second, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: story.ID})
	app := tui.New(entityService)
	app.Select(first.ID)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(100, 30)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	app.Application.QueueUpdateDraw(func() { app.Select(first.ID) })
	session := connectTestServer(t, root)
	defer session.Close()
	var picked mcpserver.PickWorkOutput
	callTestTool(t, session, "tasking_pick_work", map[string]any{"kinds": []string{"task"}}, &picked)
	if picked.Selected == nil || picked.Selected.ID != first.ID {
		t.Fatalf("picked = %#v", picked)
	}
	var updated mcpserver.MutationOutput
	callTestTool(t, session, "tasking_update", map[string]any{"id": first.ID, "title": "MCP external title"}, &updated)
	waitForEntityTitle(t, entityService, first.ID, "MCP external title")
	var details string
	app.Application.QueueUpdateDraw(func() { details = app.Details.GetText(true) })
	if !strings.Contains(details, "MCP external title") {
		t.Fatalf("TUI details = %q", details)
	}

	otherService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errors := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		for index := 0; index < 5; index++ {
			title := fmt.Sprintf("MCP %d", index)
			var out mcpserver.MutationOutput
			callTestTool(t, session, "tasking_update", map[string]any{"id": first.ID, "title": title}, &out)
		}
	}()
	go func() {
		defer wg.Done()
		for index := 0; index < 5; index++ {
			title := fmt.Sprintf("TUI %d", index)
			if err := otherService.Update(context.Background(), second.ID, service.UpdateInput{Title: &title}); err != nil {
				errors <- err
				return
			}
		}
	}()
	wg.Wait()
	close(errors)
	for err := range errors {
		t.Fatal(err)
	}
	waitForEntityTitle(t, entityService, second.ID, "TUI 4")
	project, err := storage.LoadProject(root)
	if err != nil || !project.Valid() {
		t.Fatalf("project = %#v, error = %v", project, err)
	}
	var validation mcpserver.ValidateOutput
	callTestTool(t, session, "tasking_validate", map[string]any{}, &validation)
	if !validation.Valid {
		t.Fatalf("validation = %#v", validation)
	}
	app.Application.Stop()
	if err := <-runDone; err != nil {
		t.Fatal(err)
	}
}

func waitForEntityTitle(t *testing.T, service *service.Service, id domain.ID, title string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		entity, _ := service.Get(id)
		if entity != nil && entity.Title == title {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("entity %s did not become %q", id, title)
}
