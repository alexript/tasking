package tui

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestDiagnosticsScreenShowsAndRefreshesStorageIssues(t *testing.T) {
	app, task := newTestApp(t)
	app.queueUpdate = func(update func()) { update() }
	story, err := app.Service.Get(task.ParentID)
	if err != nil {
		t.Fatal(err)
	}
	missing := createDiagnosticTask(t, app, "Missing parent", story.ID)
	missing.ParentID = "TSK-01JEXAMPLE0000000000000"
	invalid := createDiagnosticTask(t, app, "Invalid parent", story.ID)
	invalid.ParentID = story.ParentID
	firstCycle := createDiagnosticTask(t, app, "First cycle", story.ID)
	secondCycle := createDiagnosticTask(t, app, "Second cycle", story.ID)
	firstCycle.DependsOn = []domain.ID{secondCycle.ID}
	secondCycle.DependsOn = []domain.ID{firstCycle.ID}
	for _, entity := range []*domain.Entity{missing, invalid, firstCycle, secondCycle} {
		if _, err := storage.WriteEntityAtomic(app.Service.Root(), entity, nil); err != nil {
			t.Fatal(err)
		}
	}
	taskPath := storage.EntityPath(app.Service.Root(), task.ID)
	if err := os.WriteFile(taskPath, []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}

	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'v', tcell.ModNone))
	screen := app.activeDiagnostics
	if screen == nil {
		t.Fatal("diagnostics screen did not open")
	}
	codes := map[string]bool{}
	for row, issue := range screen.issues {
		codes[issue.Code] = true
		if screen.Table.GetCell(row+1, 0).Text != issue.Code ||
			screen.Table.GetCell(row+1, 1).Text != issue.EntityID ||
			screen.Table.GetCell(row+1, 2).Text != issue.Path ||
			screen.Table.GetCell(row+1, 3).Text != issue.Message {
			t.Fatalf("issue row %d does not match %#v", row, issue)
		}
	}
	for _, code := range []string{"parse", "missing_parent", "invalid_parent", "dependency_cycle"} {
		if !codes[code] {
			t.Fatalf("issue %q is missing from %#v", code, codes)
		}
	}

	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(180, 35)
	screen.Layout.SetRect(0, 0, 180, 35)
	screen.Layout.Draw(simulation)
	simulation.Show()
	content := simulationText(simulation, 180, 35)
	for _, text := range []string{"Storage diagnostics", "Entity ID", "parse", "dependency_cycle", "missing_parent"} {
		if !strings.Contains(content, text) {
			t.Fatalf("diagnostics screen does not contain %q:\n%s", text, content)
		}
	}

	missing.ParentID = story.ID
	invalid.ParentID = story.ID
	firstCycle.DependsOn = nil
	secondCycle.DependsOn = nil
	for _, entity := range []*domain.Entity{task, missing, invalid, firstCycle, secondCycle} {
		if _, err := storage.WriteEntityAtomic(app.Service.Root(), entity, nil); err != nil {
			t.Fatal(err)
		}
	}
	app.handleExternal(storage.WatchEvent{Path: taskPath, Entity: task})
	if len(screen.issues) != 0 || screen.Table.GetCell(1, 0).Text != "Storage is valid" {
		t.Fatalf("issues after external repair = %#v", screen.issues)
	}
	if err := os.WriteFile(taskPath, []byte("broken again"), 0o644); err != nil {
		t.Fatal(err)
	}
	app.handleExternal(storage.WatchEvent{Path: taskPath, Err: errors.New("parse failed")})
	if len(screen.issues) != 1 || screen.issues[0].Code != "parse" {
		t.Fatalf("issues after external damage = %#v", screen.issues)
	}
	if _, err := storage.WriteEntityAtomic(app.Service.Root(), task, nil); err != nil {
		t.Fatal(err)
	}
	screen.handleInput(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone))
	if len(screen.issues) != 0 {
		t.Fatalf("issues after manual revalidation = %#v", screen.issues)
	}
	screen.handleInput(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if app.activeDiagnostics != nil {
		t.Fatal("diagnostics screen did not close")
	}
}

func TestDiagnosticsRefreshEscapeAndCtrlCRealEventLoop(t *testing.T) {
	app, task := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(120, 40)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	defer func() {
		app.Application.Stop()
		select {
		case <-runDone:
		case <-time.After(3 * time.Second):
		}
		screen.Fini()
	}()
	within := func(check func() bool, message string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			if check() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal(message)
	}
	screen.InjectKey(tcell.KeyRune, 'v', tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.activeDiagnostics != nil }) }, "v did not open diagnostics")
	diagnostics := uiValue(app, func() *DiagnosticsScreen { return app.activeDiagnostics })
	if err := os.WriteFile(storage.EntityPath(app.Service.Root(), task.ID), []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	screen.InjectKey(tcell.KeyRune, 'r', tcell.ModNone)
	within(func() bool { return uiValue(app, func() int { return len(diagnostics.issues) }) > 0 }, "r did not revalidate storage")
	if _, err := storage.WriteEntityAtomic(app.Service.Root(), task, nil); err != nil {
		t.Fatal(err)
	}
	screen.InjectKey(tcell.KeyRune, 'r', tcell.ModNone)
	within(func() bool { return uiValue(app, func() int { return len(diagnostics.issues) }) == 0 }, "second r did not revalidate repaired storage")
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.activeDiagnostics == nil }) }, "Esc did not close diagnostics")
	screen.InjectKey(tcell.KeyRune, 'v', tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.activeDiagnostics != nil }) }, "diagnostics did not reopen")
	screen.InjectKey(tcell.KeyCtrlC, 0, tcell.ModCtrl)
	select {
	case err := <-runDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Ctrl+C did not quit from diagnostics")
	}
}

func TestDiagnosticsQuitRealEventLoop(t *testing.T) {
	app, _ := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(80, 24)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	defer screen.Fini()
	deadline := time.Now().Add(3 * time.Second)
	for !uiValue(app, func() bool { return app.activeDiagnostics != nil }) && time.Now().Before(deadline) {
		screen.InjectKey(tcell.KeyRune, 'v', tcell.ModNone)
		time.Sleep(20 * time.Millisecond)
	}
	if !uiValue(app, func() bool { return app.activeDiagnostics != nil }) {
		app.Application.Stop()
		t.Fatal("diagnostics did not open")
	}
	screen.InjectKey(tcell.KeyRune, 'q', tcell.ModNone)
	select {
	case err := <-runDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		app.Application.Stop()
		t.Fatal("q did not quit from diagnostics")
	}
}

func createDiagnosticTask(t *testing.T, app *App, title string, parentID domain.ID) *domain.Entity {
	t.Helper()
	entity, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: title, ParentID: parentID})
	if err != nil {
		t.Fatal(err)
	}
	return entity
}
