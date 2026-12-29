package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestReadyScreenRankingNavigationAndExternalRefresh(t *testing.T) {
	app, task := newTestApp(t)
	bugPriority := int64(10)
	bug, err := app.Service.Create(t.Context(), service.CreateInput{
		Kind: domain.KindBug, Title: "Ready bug", Description: "Bug **details**", ParentID: task.ID, Priority: &bugPriority,
	})
	if err != nil {
		t.Fatal(err)
	}
	subtaskPriority := int64(30)
	subtask, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindSubtask, Title: "Ready subtask", ParentID: task.ID, Priority: &subtaskPriority})
	if err != nil {
		t.Fatal(err)
	}
	secondPriority := int64(20)
	second, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Second ready task", ParentID: task.ParentID, Priority: &secondPriority})
	if err != nil {
		t.Fatal(err)
	}
	blocked, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Blocked task", ParentID: task.ParentID})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.SetDependencies(t.Context(), blocked.ID, []domain.ID{bug.ID}); err != nil {
		t.Fatal(err)
	}
	done, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Done task", ParentID: task.ParentID})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.Complete(t.Context(), done.ID); err != nil {
		t.Fatal(err)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone))
	screen := app.activeReady
	if screen == nil || len(screen.entities) != 3 || screen.entities[0].ID != bug.ID || screen.entities[1].ID != second.ID || screen.entities[2].ID != subtask.ID {
		t.Fatalf("ready entities = %#v", screen.entities)
	}
	if details := screen.Details.GetText(true); !strings.Contains(details, "Ready bug") || !strings.Contains(details, "Bug") {
		t.Fatalf("ready details = %q", details)
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(simulation)
	simulation.Show()
	content := simulationText(simulation, 120, 40)
	for _, wanted := range []string{"Ready tasks and bugs", "Ready bug", "Second ready task", "Ready subtask"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("ready screen does not contain %q:\n%s", wanted, content)
		}
	}
	for _, unwanted := range []string{"Blocked task", "Done task"} {
		if strings.Contains(content, unwanted) {
			t.Fatalf("ready screen contains %q:\n%s", unwanted, content)
		}
	}
	screen.OpenRow(2)
	if app.activeReady != nil || app.selected != second.ID {
		t.Fatalf("selected after open = %s, want %s", app.selected, second.ID)
	}

	screen = app.ShowReady()
	external, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	result := "Fixed"
	if err := external.CompleteWithResult(t.Context(), bug.ID, &result); err != nil {
		t.Fatal(err)
	}
	updated, _ := external.Get(bug.ID)
	version, _ := storage.FileVersion(storage.EntityPath(app.Service.Root(), bug.ID))
	app.queueUpdate = func(update func()) { update() }
	app.handleExternal(storage.WatchEvent{Path: storage.EntityPath(app.Service.Root(), bug.ID), Entity: updated, Version: version})
	if len(screen.entities) != 3 || screen.entities[0].ID != second.ID || screen.entities[1].ID != blocked.ID || screen.entities[2].ID != subtask.ID {
		t.Fatalf("ready after external completion = %#v", screen.entities)
	}
	if err := external.Complete(t.Context(), second.ID); err != nil {
		t.Fatal(err)
	}
	updated, _ = external.Get(second.ID)
	version, _ = storage.FileVersion(storage.EntityPath(app.Service.Root(), second.ID))
	app.handleExternal(storage.WatchEvent{Path: storage.EntityPath(app.Service.Root(), second.ID), Entity: updated, Version: version})
	if len(screen.entities) != 2 || screen.entities[0].ID != blocked.ID || screen.entities[1].ID != subtask.ID {
		t.Fatalf("newly unblocked entity = %#v", screen.entities)
	}
	if err := external.Complete(t.Context(), blocked.ID); err != nil {
		t.Fatal(err)
	}
	updated, _ = external.Get(blocked.ID)
	version, _ = storage.FileVersion(storage.EntityPath(app.Service.Root(), blocked.ID))
	app.handleExternal(storage.WatchEvent{Path: storage.EntityPath(app.Service.Root(), blocked.ID), Entity: updated, Version: version})
	if len(screen.entities) != 1 || screen.entities[0].ID != subtask.ID {
		t.Fatalf("remaining ready entity = %#v", screen.entities)
	}
	subtaskResult := "Subtask done"
	if err := external.CompleteWithResult(t.Context(), subtask.ID, &subtaskResult); err != nil {
		t.Fatal(err)
	}
	updated, _ = external.Get(subtask.ID)
	version, _ = storage.FileVersion(storage.EntityPath(app.Service.Root(), subtask.ID))
	app.handleExternal(storage.WatchEvent{Path: storage.EntityPath(app.Service.Root(), subtask.ID), Entity: updated, Version: version})
	if len(screen.entities) != 0 || !strings.Contains(screen.Details.GetText(true), "No ready work candidates") {
		t.Fatalf("empty ready state = %#v, %q", screen.entities, screen.Details.GetText(true))
	}
	screen.Close()
}

func TestReadyPreviewRendersFullWidthOnFirstOpen(t *testing.T) {
	app, task := newTestApp(t)
	description := "This is a fairly long description line that should wrap across the full width of the details panel when the ready screen is first opened without any navigation."
	priority := int64(10)
	bug, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindBug, Title: "Ready bug", Description: description, ParentID: task.ID, Priority: &priority})
	if err != nil {
		t.Fatal(err)
	}
	drawReady := func(width, height int) string {
		t.Helper()
		simulation := tcell.NewSimulationScreen("UTF-8")
		if err := simulation.Init(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(simulation.Fini)
		simulation.SetSize(width, height)
		app.Layout().SetRect(0, 0, width, height)
		app.Layout().Draw(simulation)
		simulation.Show()
		return simulationText(simulation, width, height)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone))
	if app.activeReady == nil {
		t.Fatal("ready screen not opened")
	}
	content := drawReady(120, 40)
	if !strings.Contains(content, "This is a fairly long description") {
		t.Fatalf("preview not rendered at full width on first open at 120x40:\n%s", content)
	}
	if !strings.Contains(content, "Ready bug") {
		t.Fatalf("ready screen missing entity title:\n%s", content)
	}
	resized := drawReady(80, 24)
	if !strings.Contains(resized, "This is a fairly long") {
		t.Fatalf("preview not re-rendered at full width after resize to 80x24:\n%s", resized)
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
	app.handleKey(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone))
	afterNavigation := drawReady(80, 24)
	if !strings.Contains(afterNavigation, "This is a fairly long") {
		t.Fatalf("preview width broken after navigation:\n%s", afterNavigation)
	}
	result := "Fixed"
	if err := app.Service.CompleteWithResult(t.Context(), bug.ID, &result); err != nil {
		t.Fatal(err)
	}
	screen := app.ShowReady()
	if len(screen.entities) != 0 {
		t.Fatalf("ready entities = %#v, want empty", screen.entities)
	}
	empty := drawReady(120, 40)
	if !strings.Contains(empty, "No ready work candidates") {
		t.Fatalf("empty ready state not rendered:\n%s", empty)
	}
	screen.Close()
}

func TestReadyScreenAppliesBugsFirstSessionSetting(t *testing.T) {
	app, parent := newTestApp(t)
	bugPriority := int64(100)
	bug, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindBug, Title: "Bug first", ParentID: parent.ID, Priority: &bugPriority})
	if err != nil {
		t.Fatal(err)
	}
	taskPriority := int64(0)
	task, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Priority task", ParentID: parent.ParentID, Priority: &taskPriority})
	if err != nil {
		t.Fatal(err)
	}
	ready := app.ShowReady()
	if len(ready.entities) != 2 || ready.entities[0].ID != task.ID || ready.entities[1].ID != bug.ID {
		t.Fatalf("default ready = %#v", ready.entities)
	}
	settings := app.ShowSettings()
	settings.WorkSelectionMode.SetCurrentOption(1)
	if err := settings.ApplySession(); err != nil {
		t.Fatal(err)
	}
	if app.Config.String("work.selection_mode") != "bugs-first" || app.Config.Source("work.selection_mode") != "session" {
		t.Fatalf("effective mode = %q, source = %q", app.Config.String("work.selection_mode"), app.Config.Source("work.selection_mode"))
	}
	if len(ready.entities) != 2 || ready.entities[0].ID != bug.ID || ready.entities[1].ID != task.ID {
		t.Fatalf("bugs-first ready = %#v", ready.entities)
	}
	ready.preview(1)
	details := ready.Details.GetText(true)
	if !strings.Contains(details, "bugs-first") || !strings.Contains(details, "bug") {
		t.Fatalf("mode details = %q", details)
	}
	app.configOptions.Session = nil
	path := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.ConfigFileName)
	if err := os.WriteFile(path, []byte("schema_version: 1\nwork:\n  selection_mode: default\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	app.queueUpdate = func(update func()) { update() }
	app.handleExternal(storage.WatchEvent{Path: path, Config: true})
	if len(ready.entities) != 2 || ready.entities[0].ID != task.ID || ready.entities[1].ID != bug.ID {
		t.Fatalf("external default ready = %#v", ready.entities)
	}
}

func TestReadyScreenFocusScrollingAndScrollbars(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, task := newTestApp(t)
			description := "FIRST\n" + strings.Repeat("Details line with words that wrap\n", 100) + "LAST"
			if err := app.Service.Update(t.Context(), task.ID, service.UpdateInput{Description: &description}); err != nil {
				t.Fatal(err)
			}
			for index := 0; index < 60; index++ {
				if _, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: fmt.Sprintf("Ready %02d", index), ParentID: task.ParentID}); err != nil {
					t.Fatal(err)
				}
			}
			ready := app.ShowReady()
			simulation := newDrawnSimulation(t, app, size.width, size.height)
			assertReadyPanelScrollbar(t, simulation, ready.Table, true)
			assertReadyPanelScrollbar(t, simulation, ready.Details, true)
			if app.Application.GetFocus() != ready.Table {
				t.Fatal("initial focus is not the table")
			}
			pressKey(t, ready.Table, tcell.KeyDown, 0)
			if ready.selectedRow <= 1 {
				t.Fatalf("Down did not move table selection: %d", ready.selectedRow)
			}
			pressKey(t, ready.Table, tcell.KeyUp, 0)

			pressKey(t, ready.Layout, tcell.KeyTab, 0)
			if app.Application.GetFocus() != ready.Details {
				t.Fatal("Tab did not focus Details")
			}
			pressKey(t, ready.Details, tcell.KeyDown, 0)
			pressKey(t, ready.Details, tcell.KeyPgDn, 0)
			newDrawnSimulation(t, app, size.width, size.height)
			if row, _ := ready.Details.GetScrollOffset(); row <= 0 {
				t.Fatalf("Details did not scroll: %d", row)
			}
			pressKey(t, ready.Details, tcell.KeyHome, 0)
			newDrawnSimulation(t, app, size.width, size.height)
			if row, _ := ready.Details.GetScrollOffset(); row != 0 {
				t.Fatalf("Home did not restore the beginning: %d", row)
			}
			pressKey(t, ready.Layout, tcell.KeyBacktab, 0)
			if app.Application.GetFocus() != ready.Table {
				t.Fatal("Backtab did not return to the table")
			}

			x, y, width, height := ready.Details.GetRect()
			mouse := ready.Details.MouseHandler()
			mouse(tview.MouseScrollDown, tcell.NewEventMouse(x+width/2, y+height/2, tcell.WheelDown, tcell.ModNone), func(tview.Primitive) {})
			if row, _ := ready.Details.GetScrollOffset(); row == 0 {
				t.Fatal("mouse wheel did not scroll Details")
			}

			app.Config.Values["scrollbars"] = false
			simulation = newDrawnSimulation(t, app, size.width, size.height)
			assertReadyPanelScrollbar(t, simulation, ready.Table, false)
			assertReadyPanelScrollbar(t, simulation, ready.Details, false)
		})
	}
}

func TestReadyScrollbarsHiddenWhenContentFits(t *testing.T) {
	app, _ := newTestApp(t)
	ready := app.ShowReady()
	simulation := newDrawnSimulation(t, app, 120, 40)
	assertReadyPanelScrollbar(t, simulation, ready.Table, false)
	assertReadyPanelScrollbar(t, simulation, ready.Details, false)
}

func TestReadyTabAfterMouseClick(t *testing.T) {
	app, _ := newTestApp(t)
	ready := app.ShowReady()
	x, y, width, _ := ready.Table.GetRect()
	mouse := ready.Table.MouseHandler()
	mouse(tview.MouseLeftClick, tcell.NewEventMouse(x+width/2, y+1, tcell.ButtonPrimary, tcell.ModNone), func(p tview.Primitive) {
		app.Application.SetFocus(p)
	})
	if app.Application.GetFocus() == ready.Table {
		t.Fatal("mouse click did not move focus off the readyTable wrapper")
	}
	if !ready.Table.HasFocus() {
		t.Fatal("mouse click did not focus the table box")
	}
	pressKey(t, ready.Layout, tcell.KeyTab, 0)
	if app.Application.GetFocus() != ready.Details {
		t.Fatal("Tab after a mouse click did not focus Details")
	}
	pressKey(t, ready.Layout, tcell.KeyBacktab, 0)
	if app.Application.GetFocus() != ready.Table {
		t.Fatal("Backtab did not return to the table")
	}
}

func assertReadyPanelScrollbar(t *testing.T, screen tcell.SimulationScreen, panel tview.Primitive, wanted bool) {
	t.Helper()
	x, y, width, _ := panel.GetRect()
	char, _, _, _ := screen.GetContent(x+width-1, y+1)
	if (char == '┃') != wanted {
		box, _ := panel.(interface{ GetInnerRect() (int, int, int, int) })
		_, _, _, innerHeight := box.GetInnerRect()
		t.Fatalf("scrollbar at %d/%d = %q, want visible=%v; rect=%d/%d/%d inner=%d", x+width-1, y+1, char, wanted, x, y, width, innerHeight)
	}
}
