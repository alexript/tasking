package tui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestMouseWheelScrollsTreeAndDetails(t *testing.T) {
	app, original := newTestApp(t)
	for i := 0; i < 30; i++ {
		_, err := app.Service.Create(context.Background(), service.CreateInput{
			Kind: domain.KindTask, Title: fmt.Sprintf("Task %02d", i), ParentID: original.ParentID,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	app.Refresh()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.Layout().SetRect(0, 0, 70, 24)
	app.Layout().Draw(screen)
	screen.Show()

	x, y, _, _ := app.Tree.GetInnerRect()
	mouse := app.Tree.MouseHandler()
	if consumed, _ := mouse(tview.MouseScrollDown, tcell.NewEventMouse(x+1, y+1, tcell.WheelDown, tcell.ModNone), func(tview.Primitive) {}); !consumed {
		t.Fatal("tree wheel down was not consumed")
	}
	app.Tree.Draw(screen)
	if row := app.Tree.GetScrollOffset(); row == 0 {
		t.Fatal("tree did not scroll down")
	}
	mouse(tview.MouseScrollUp, tcell.NewEventMouse(x+1, y+1, tcell.WheelUp, tcell.ModNone), func(tview.Primitive) {})
	app.Tree.Draw(screen)
	if row := app.Tree.GetScrollOffset(); row != 0 {
		t.Fatalf("tree scroll up offset = %d", row)
	}

	app.Details.SetText(strings.Repeat("detail line\n", 50))
	app.Details.SetRect(0, 0, 30, 5)
	app.Details.Draw(screen)
	detailsMouse := app.Details.MouseHandler()
	detailsEvent := tcell.NewEventMouse(1, 1, tcell.WheelDown, tcell.ModNone)
	detailsMouse(tview.MouseScrollDown, detailsEvent, func(tview.Primitive) {})
	if row, _ := app.Details.GetScrollOffset(); row == 0 {
		t.Fatal("details did not scroll down")
	}
	detailsMouse(tview.MouseScrollUp, tcell.NewEventMouse(1, 1, tcell.WheelUp, tcell.ModNone), func(tview.Primitive) {})
	if row, _ := app.Details.GetScrollOffset(); row != 0 {
		t.Fatalf("details scroll up offset = %d", row)
	}
}

func TestMouseListClickAndWheel(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	list := tview.NewList()
	for i := 0; i < 30; i++ {
		list.AddItem(fmt.Sprintf("Item %02d", i), "", 0, nil)
	}
	activated := -1
	list.SetSelectedFunc(func(index int, _, _ string, _ rune) { activated = index })
	list.SetRect(0, 0, 25, 5)
	list.Draw(screen)
	mouse := list.MouseHandler()
	mouse(tview.MouseScrollDown, tcell.NewEventMouse(1, 1, tcell.WheelDown, tcell.ModNone), func(tview.Primitive) {})
	if item, _ := list.GetOffset(); item == 0 {
		t.Fatal("list did not scroll down")
	}
	mouse(tview.MouseScrollUp, tcell.NewEventMouse(1, 1, tcell.WheelUp, tcell.ModNone), func(tview.Primitive) {})
	if item, _ := list.GetOffset(); item != 0 {
		t.Fatalf("list scroll up offset = %d", item)
	}
	focused := false
	consumed, _ := mouse(tview.MouseLeftClick, tcell.NewEventMouse(1, 1, tcell.Button1, tcell.ModNone), func(tview.Primitive) { focused = true })
	if !consumed || !focused || activated != 0 {
		t.Fatalf("list click consumed=%t focused=%t activated=%d", consumed, focused, activated)
	}
}

func TestMouseSearchResultsActivateAndWheel(t *testing.T) {
	app, original := newTestApp(t)
	for i := 0; i < 20; i++ {
		_, err := app.Service.Create(context.Background(), service.CreateInput{
			Kind: domain.KindTask, Title: fmt.Sprintf("Search %02d", i), ParentID: original.ParentID,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	search := app.ShowSearch()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	search.Results.SetRect(0, 0, 60, 6)
	search.Results.Draw(screen)
	mouse := search.Results.MouseHandler()
	mouse(tview.MouseScrollDown, tcell.NewEventMouse(1, 1, tcell.WheelDown, tcell.ModNone), func(tview.Primitive) {})
	if row, _ := search.Results.GetOffset(); row == 0 {
		t.Fatal("search results did not scroll down")
	}
	mouse(tview.MouseScrollUp, tcell.NewEventMouse(1, 1, tcell.WheelUp, tcell.ModNone), func(tview.Primitive) {})
	if row, _ := search.Results.GetOffset(); row != 0 {
		t.Fatalf("search results scroll up offset = %d", row)
	}

	index := search.rowResults[1]
	wanted := search.flattenedResult(index).Entity.ID
	secondIndex := search.rowResults[2]
	secondWanted := search.flattenedResult(secondIndex).Entity.ID
	x, y, _, _ := search.Results.GetInnerRect()
	// A single click selects the row and updates the Preview without leaving
	// the search page.
	consumed, _ := mouse(tview.MouseLeftClick, tcell.NewEventMouse(x+1, y+2, tcell.Button1, tcell.ModNone), func(tview.Primitive) {})
	if !consumed || app.activeSearch == nil || app.selected == wanted {
		t.Fatalf("search single click consumed=%t active=%p selected=%s", consumed, app.activeSearch, app.selected)
	}
	if text := search.Preview.GetText(true); !strings.Contains(text, string(secondWanted)) {
		t.Fatalf("single click did not update the preview with the clicked row:\n%s", text)
	}
	// A double click opens the entity on the main page.
	consumed, _ = mouse(tview.MouseLeftDoubleClick, tcell.NewEventMouse(x+1, y+1, tcell.Button1, tcell.ModNone), func(tview.Primitive) {})
	if !consumed || app.activeSearch != nil || app.selected != wanted {
		t.Fatalf("search double click consumed=%t active=%p selected=%s want=%s", consumed, app.activeSearch, app.selected, wanted)
	}
}

func TestMouseSearchPreviewWheel(t *testing.T) {
	app, _ := newTestApp(t)
	search := app.ShowSearch()
	search.Preview.SetText(strings.Repeat("preview line\n", 50))
	search.Preview.SetRect(0, 0, 30, 5)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	search.Preview.Draw(screen)
	mouse := search.Preview.MouseHandler()
	mouse(tview.MouseScrollDown, tcell.NewEventMouse(1, 1, tcell.WheelDown, tcell.ModNone), func(tview.Primitive) {})
	if row, _ := search.Preview.GetScrollOffset(); row == 0 {
		t.Fatal("preview did not scroll down")
	}
	mouse(tview.MouseScrollUp, tcell.NewEventMouse(1, 1, tcell.WheelUp, tcell.ModNone), func(tview.Primitive) {})
	if row, _ := search.Preview.GetScrollOffset(); row != 0 {
		t.Fatalf("preview scroll up offset = %d", row)
	}
}

func TestRegularAppActivatesConsecutiveButtonsWithMouseAndKeyboard(t *testing.T) {
	app, _ := newTestApp(t)
	form := app.ShowCreate(domain.KindEpic, "")
	form.title.SetText("Mouse epic")
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	app.Application.SetScreen(screen)
	screen.SetSize(100, 30)
	initialDraw := make(chan struct{})
	firstSaved := make(chan struct{})
	secondSaved := make(chan struct{})
	var initialOnce, firstOnce, secondOnce sync.Once
	app.Application.SetAfterDrawFunc(func(tcell.Screen) {
		initialOnce.Do(func() { close(initialDraw) })
		for _, entity := range app.Service.Entities() {
			if entity.Title == "Mouse epic" {
				firstOnce.Do(func() { close(firstSaved) })
			}
			if entity.Title == "Mouse story" {
				secondOnce.Do(func() { close(secondSaved) })
			}
		}
	})
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	select {
	case <-initialDraw:
	case <-ctx.Done():
		t.Fatal("regular application did not draw")
	}
	x, y, width, height := form.Form.GetButton(0).GetRect()
	clickX, clickY := x+width/2, y+height/2
	screen.InjectMouse(clickX, clickY, tcell.ButtonPrimary, tcell.ModNone)
	screen.InjectMouse(clickX, clickY, tcell.ButtonNone, tcell.ModNone)
	select {
	case <-firstSaved:
	case <-ctx.Done():
		t.Fatal("regular application mouse click did not activate Save")
	}

	screen.InjectKey(tcell.KeyInsert, 0, tcell.ModNone)
	screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	for _, character := range "Mouse story" {
		screen.InjectKey(tcell.KeyRune, character, tcell.ModNone)
	}
	screen.InjectMouse(clickX, clickY, tcell.ButtonPrimary, tcell.ModNone)
	screen.InjectMouse(clickX, clickY, tcell.ButtonNone, tcell.ModNone)
	select {
	case <-secondSaved:
	case <-ctx.Done():
		t.Fatal("second rapid click did not activate Save after keyboard input")
	}
	app.Application.Stop()
	select {
	case err := <-runDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("regular application did not stop")
	}
	entities := app.Service.Entities()
	if len(entities) != 5 {
		t.Fatalf("entity count after consecutive mouse Saves = %d", len(entities))
	}
	foundFirst, foundSecond := false, false
	for _, entity := range entities {
		if entity.Title == "Mouse epic" {
			foundFirst = true
		}
		if entity.Title == "Mouse story" && entity.Kind == domain.KindStory {
			foundSecond = true
		}
	}
	if !foundFirst || !foundSecond {
		t.Fatalf("mouse-created entities missing: first=%t second=%t", foundFirst, foundSecond)
	}
}
