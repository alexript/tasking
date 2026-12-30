package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestCachedMainScreenNavigationResizeAndExternalChanges(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, task := newTestApp(t)
			other, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Second sibling", ParentID: task.ParentID})
			if err != nil {
				t.Fatal(err)
			}
			app.Refresh()
			app.selectNode(task.ID)

			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			draw := func(w, h int) string {
				screen.Clear()
				screen.SetSize(w, h)
				app.Layout().SetRect(0, 0, w, h)
				app.Layout().Draw(screen)
				screen.Show()
				return simulationText(screen, w, h)
			}

			if content := draw(size.width, size.height); !strings.Contains(content, "Task title") || !strings.Contains(content, "Second sibling") {
				t.Fatalf("initial screen missing rows:\n%s", content)
			}

			nodes := app.Tree.visibleNodes()
			taskRow := -1
			for index, node := range nodes {
				if node.GetReference() == task.ID {
					taskRow = index
					break
				}
			}
			if taskRow < 0 || taskRow+1 >= len(nodes) {
				t.Fatalf("task row %d not found among %d visible nodes", taskRow, len(nodes))
			}
			wantNext, _ := nodes[taskRow+1].GetReference().(domain.ID)
			app.Tree.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), func(tview.Primitive) {})
			if app.selected != wantNext {
				t.Fatalf("selection after KeyDown = %q, want %q", app.selected, wantNext)
			}
			draw(size.width, size.height)
			if details := app.Details.GetText(true); !strings.Contains(details, string(wantNext)) {
				t.Fatalf("details after KeyDown = %q, want ID %s", details, wantNext)
			}

			storyID := task.ParentID
			app.selectNode(storyID)
			app.handleKey(tcell.NewEventKey(tcell.KeyRune, '-', tcell.ModNone))
			if content := draw(size.width, size.height); strings.Contains(content, "Task title") {
				t.Fatalf("collapsed branch still shows child title:\n%s", content)
			}
			if app.selected != storyID {
				t.Fatalf("selection lost on collapse: %q, want %q", app.selected, storyID)
			}
			app.handleKey(tcell.NewEventKey(tcell.KeyRune, '+', tcell.ModNone))
			if content := draw(size.width, size.height); !strings.Contains(content, "Task title") {
				t.Fatalf("expanded branch does not show child title:\n%s", content)
			}

			_, _, _, beforeRectHeight := app.Tree.GetRect()
			app.handleKey(tcell.NewEventKey(tcell.KeyRune, ']', tcell.ModNone))
			app.Layout().SetRect(0, 0, size.width, size.height)
			app.Layout().Draw(screen)
			_, _, _, grownHeight := app.Tree.GetRect()
			if grownHeight <= beforeRectHeight {
				t.Fatalf("panel resize key ] did not grow tree height: before=%d after=%d", beforeRectHeight, grownHeight)
			}
			app.handleKey(tcell.NewEventKey(tcell.KeyRune, '[', tcell.ModNone))
			app.Tree.SetCurrentNode(app.nodes[task.ID])
			app.Select(task.ID)
			if content := draw(size.width, size.height); !strings.Contains(content, "Task title") || app.selected != task.ID {
				t.Fatalf("selection or tree content lost after resize:\n%s", content)
			}
			if content := draw(size.width-20, size.height); !strings.Contains(content, "Task title") || app.selected != task.ID {
				t.Fatalf("selection or tree content lost after narrower terminal draw:\n%s", content)
			}

			updates := make(chan func(), 64)
			app.queueUpdate = func(update func()) { updates <- update }
			watcher, err := storage.WatchProject(t.Context(), app.Service.Root(), 20*time.Millisecond)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() {
				app.consumeWatcher(watcher)
				close(done)
			}()
			drain := func() {
				for {
					select {
					case update := <-updates:
						update()
					default:
						return
					}
				}
			}
			defer func() {
				_ = watcher.Close()
				<-done
				drain()
			}()

			external, err := service.Open(app.Service.Root())
			if err != nil {
				t.Fatal(err)
			}
			newTitle := "Externally renamed task"
			newDescription := "External **description** paragraph after external edit"
			if err := external.Update(context.Background(), task.ID, service.UpdateInput{Title: &newTitle, Description: &newDescription}); err != nil {
				t.Fatal(err)
			}
			pumpUntil := func(check func() bool, label string) {
				t.Helper()
				deadline := time.Now().Add(3 * time.Second)
				for time.Now().Before(deadline) {
					select {
					case update := <-updates:
						update()
					case <-time.After(10 * time.Millisecond):
					}
					if check() {
						return
					}
				}
				entity, _ := app.Service.Get(task.ID)
				t.Fatalf("timed out waiting for %s: stored title=%v description=%v details=%q", label, entityTitle(entity), entityDescription(entity), app.Details.GetText(true))
			}
			pumpUntil(func() bool {
				entity, _ := app.Service.Get(task.ID)
				details := app.Details.GetText(true)
				return entity != nil && entity.Title == newTitle && entity.Description == newDescription &&
					strings.Contains(details, "description") && strings.Contains(details, "external edit")
			}, "external selected entity update")
			if content := draw(size.width, size.height); !strings.Contains(content, newTitle) || app.selected != task.ID {
				t.Fatalf("external selected update missing on screen or selection changed (selected=%s):\n%s", app.selected, content)
			}

			otherTitle := "Externally renamed sibling"
			if err := external.Update(context.Background(), other.ID, service.UpdateInput{Title: &otherTitle}); err != nil {
				t.Fatal(err)
			}
			pumpUntil(func() bool {
				entity, _ := app.Service.Get(other.ID)
				return entity != nil && entity.Title == otherTitle
			}, "external sibling title update")
			if content := draw(size.width, size.height); !strings.Contains(content, otherTitle) || app.selected != task.ID {
				t.Fatalf("external sibling update not reflected on screen or selection changed (selected=%s):\n%s", app.selected, content)
			}
		})
	}
}

func entityTitle(e *domain.Entity) string {
	if e == nil {
		return "<nil>"
	}
	return e.Title
}

func entityDescription(e *domain.Entity) string {
	if e == nil {
		return "<nil>"
	}
	return e.Description
}
