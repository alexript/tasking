package tui

import (
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
)

// clickListRow runs the application event loop on a simulation screen, waits
// for the layout to settle, and left-clicks the list row whose first cell is
// offset rows below the list's inner top (items with secondary text occupy two
// screen rows per entry).
func clickListRow(t *testing.T, app *App, layout interface{ Draw(tcell.Screen) }, list interface {
	GetInnerRect() (int, int, int, int)
}, screen tcell.SimulationScreen, offset int) {
	t.Helper()
	type point struct{ x, y int }
	rect := make(chan point, 1)
	// Draw inside the event loop: the loop may draw concurrently, and the
	// details panel mutates its TextView while drawing.
	app.Application.QueueUpdateDraw(func() {
		layout.Draw(screen)
		screen.Show()
		x, y, _, height := list.GetInnerRect()
		if height > 0 {
			rect <- point{x: x, y: y}
		}
	})
	var bounds point
	select {
	case bounds = <-rect:
	case <-time.After(5 * time.Second):
		t.Fatal("list layout did not settle")
	}
	screen.InjectMouse(bounds.x, bounds.y+offset, tcell.ButtonPrimary, tcell.ModNone)
	screen.InjectMouse(bounds.x, bounds.y+offset, tcell.ButtonNone, tcell.ModNone)
}

func runAppLoop(t *testing.T, app *App) {
	t.Helper()
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	t.Cleanup(func() {
		app.Application.Stop()
		if err := <-runDone; err != nil {
			t.Fatal(err)
		}
	})
}

func closeInLoop(t *testing.T, app *App, close func()) {
	t.Helper()
	done := make(chan struct{}, 1)
	app.Application.QueueUpdateDraw(func() {
		close()
		done <- struct{}{}
	})
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("screen did not close")
	}
}

func TestTrashMouseClickRestoresClickedRow(t *testing.T) {
	app, task := newTestApp(t)
	second, err := app.Service.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Second task", ParentID: task.ParentID,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []domain.ID{task.ID, second.ID} {
		if err := app.Service.Delete(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(100, 20)
	app.Application.SetScreen(screen)
	trash := app.ShowTrash()
	runAppLoop(t, app)
	defer closeInLoop(t, app, trash.Close)

	clickListRow(t, app, trash.Layout, trash.List, screen, 2)

	type states struct {
		secondRestored bool
		firstRestored  bool
	}
	readStates := func() states {
		return uiValue(app, func() states {
			restored, _ := app.Service.Get(second.ID)
			other, _ := app.Service.Get(task.ID)
			return states{secondRestored: restored.DeletedAt == nil, firstRestored: other.DeletedAt == nil}
		})
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		current := readStates()
		if current.secondRestored {
			if current.firstRestored {
				t.Fatal("click restored the wrong row: both entities restored")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("click restored nothing")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestDocumentsMouseClickOpensClickedRow(t *testing.T) {
	app, task := newTestApp(t)
	if _, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{
		EntityID: task.ID, Title: "First document", Content: "first body",
	}); err != nil {
		t.Fatal(err)
	}
	second, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{
		EntityID: task.ID, Title: "Second document", Content: "second body",
	})
	if err != nil {
		t.Fatal(err)
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(100, 24)
	app.Application.SetScreen(screen)
	documents := app.ShowDocuments(task.ID)
	runAppLoop(t, app)
	defer closeInLoop(t, app, documents.Close)

	clickListRow(t, app, documents.Layout, documents.List, screen, 2)

	deadline := time.Now().Add(5 * time.Second)
	for {
		if active := uiValue(app, func() domain.DocumentID { return app.activeDocumentID }); active == second.ID {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("click opened nothing, active document = %q", uiValue(app, func() domain.DocumentID { return app.activeDocumentID }))
		}
		time.Sleep(10 * time.Millisecond)
	}
}
