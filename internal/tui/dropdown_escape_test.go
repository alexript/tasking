package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// escapeTestLoop runs the application on a real tcell simulation event loop,
// so injected keys travel the full capture chain (application, pages, screen
// layouts, forms) exactly as in production.
type escapeTestLoop struct {
	t      *testing.T
	app    *App
	screen tcell.SimulationScreen
}

func newEscapeTestLoop(t *testing.T, width, height int) *escapeTestLoop {
	t.Helper()
	app, _ := newTestApp(t)
	app.Config.Values["nerdfont"] = "never"
	app.ApplyPreferences()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(width, height)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	t.Cleanup(func() {
		app.Application.Stop()
		select {
		case err := <-runDone:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("application did not stop")
		}
		screen.Fini()
	})
	return &escapeTestLoop{t: t, app: app, screen: screen}
}

func (h *escapeTestLoop) inject(key tcell.Key, r rune) {
	h.t.Helper()
	h.screen.InjectKey(key, r, tcell.ModNone)
}

func (h *escapeTestLoop) within(check func() bool, message string) {
	h.t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if check() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	h.t.Fatal(message)
}

func (h *escapeTestLoop) setFocus(primitive tview.Primitive) {
	h.t.Helper()
	h.app.Application.QueueUpdateDraw(func() { h.app.Application.SetFocus(primitive) })
}

func (h *escapeTestLoop) waitFocus(wanted tview.Primitive) {
	h.t.Helper()
	h.within(func() bool {
		return uiValue(h.app, func() bool { return baseFormPrimitive(h.app.Application.GetFocus()) == wanted })
	}, fmt.Sprintf("focus did not reach %T", wanted))
}

func (h *escapeTestLoop) openDropDown(dropDown *tview.DropDown) {
	h.t.Helper()
	h.setFocus(dropDown)
	h.waitFocus(dropDown)
	h.inject(tcell.KeyEnter, 0)
	h.within(func() bool {
		return uiValue(h.app, func() bool { return dropDown.IsOpen() })
	}, "drop-down list did not open")
}

func (h *escapeTestLoop) pressEscape(dropDown *tview.DropDown) {
	h.t.Helper()
	h.inject(tcell.KeyEscape, 0)
	h.within(func() bool {
		return uiValue(h.app, func() bool { return !dropDown.IsOpen() })
	}, "Escape did not close the open drop-down list")
}

func (h *escapeTestLoop) frontPage() string {
	return uiValue(h.app, func() string {
		page, _ := h.app.Pages.GetFrontPage()
		return page
	})
}

func TestEscapeWithOpenListClosesOnlyTheList(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			h := newEscapeTestLoop(t, size.width, size.height)
			var form *EntityForm
			h.app.Application.QueueUpdateDraw(func() {
				story := h.app.Service.Tree("")[0].Children[0]
				form = h.app.ShowCreate(domain.KindTask, story.Entity.ID)
				form.title.SetText("Draft title")
			})

			h.openDropDown(form.kind)
			h.pressEscape(form.kind)
			if focused := uiValue(h.app, func() tview.Primitive { return h.app.Application.GetFocus() }); focused != form.kind {
				t.Fatalf("focus after Escape = %T, want the kind drop-down field", focused)
			}
			if page := h.frontPage(); page != "entity-form" {
				t.Fatalf("front page = %s, want entity-form", page)
			}
			if title := uiValue(h.app, func() string { return form.title.GetText() }); title != "Draft title" {
				t.Fatalf("title lost after closing the list: %q", title)
			}

			h.openDropDown(form.parent)
			h.pressEscape(form.parent)
			if focused := uiValue(h.app, func() tview.Primitive { return h.app.Application.GetFocus() }); focused != form.parent {
				t.Fatalf("focus after Escape = %T, want the parent drop-down field", focused)
			}
			if page := h.frontPage(); page != "entity-form" {
				t.Fatalf("front page = %s, want entity-form", page)
			}

			h.inject(tcell.KeyEscape, 0)
			h.within(func() bool {
				return uiValue(h.app, func() bool { return h.app.activeForm == nil })
			}, "second Escape did not close the form")
			if page := h.frontPage(); page != "main" {
				t.Fatalf("front page after cancel = %s, want main", page)
			}
		})
	}
}

func TestEscapeWithOpenListOnSettingsSearchAndCriteria(t *testing.T) {
	h := newEscapeTestLoop(t, 120, 40)

	var settings *SettingsScreen
	h.app.Application.QueueUpdateDraw(func() { settings = h.app.ShowSettings() })
	h.openDropDown(settings.Theme)
	h.pressEscape(settings.Theme)
	if focused := uiValue(h.app, func() tview.Primitive { return h.app.Application.GetFocus() }); focused != settings.Theme {
		t.Fatalf("settings focus after Escape = %T, want the theme drop-down field", focused)
	}
	h.inject(tcell.KeyEscape, 0)
	h.within(func() bool {
		return uiValue(h.app, func() bool { return h.app.activeSettings == nil })
	}, "second Escape did not close settings")

	var search *SearchScreen
	h.app.Application.QueueUpdateDraw(func() { search = h.app.ShowSearch() })
	h.openDropDown(search.kind)
	h.pressEscape(search.kind)
	if focused := uiValue(h.app, func() tview.Primitive { return h.app.Application.GetFocus() }); focused != search.kind {
		t.Fatalf("search focus after Escape = %T, want the kind drop-down field", focused)
	}
	h.inject(tcell.KeyEscape, 0)
	h.within(func() bool {
		return uiValue(h.app, func() bool { return h.app.activeSearch == nil })
	}, "second Escape did not close search")

	seedPersona(t, h.app, ".tasking/ux/scenarios/checkout.yaml", criteriaScenario)
	h.app.Application.QueueUpdateDraw(func() {
		if _, err := h.app.ShowScenarioForm(".tasking/ux/scenarios/checkout.yaml"); err != nil {
			panic(err)
		}
	})
	h.app.Application.QueueUpdateDraw(func() {
		if form := h.app.activeScenarioForm; form != nil {
			form.showCriteriaEditor()
		}
	})
	var editor *CriteriaForm
	h.within(func() bool {
		editor = uiValue(h.app, func() *CriteriaForm { return h.app.activeCriteriaForm })
		return editor != nil
	}, "criteria editor did not open")
	h.openDropDown(editor.stateDirty)
	h.pressEscape(editor.stateDirty)
	if focused := uiValue(h.app, func() tview.Primitive { return h.app.Application.GetFocus() }); focused != editor.stateDirty {
		t.Fatalf("criteria focus after Escape = %T, want the state drop-down field", focused)
	}
	if page := h.frontPage(); page != "criteria-form" {
		t.Fatalf("front page = %s, want criteria-form", page)
	}
	h.inject(tcell.KeyEscape, 0)
	h.within(func() bool {
		return uiValue(h.app, func() bool { return h.app.activeCriteriaForm == nil })
	}, "second Escape did not close the criteria editor")
}

func TestQWithOpenDropDownSearchesWithoutQuitting(t *testing.T) {
	h := newEscapeTestLoop(t, 120, 40)
	var form *EntityForm
	h.app.Application.QueueUpdateDraw(func() {
		form = h.app.ShowCreate(domain.KindTask, h.app.Service.Tree("")[0].Children[0].Entity.ID)
		form.kind.SetOptions([]string{"story", "quartz"}, nil)
	})
	h.openDropDown(form.kind)
	h.inject(tcell.KeyRune, 'q')
	h.within(func() bool {
		return uiValue(h.app, func() bool {
			return strings.Contains(simulationText(h.screen, 120, 40), "> quartz")
		})
	}, "q did not reach the drop-down prefix search")
	if !h.app.running.Load() || !uiValue(h.app, func() bool { return form.kind.IsOpen() }) {
		t.Fatal("q stopped the application or closed the drop-down")
	}
	h.inject(tcell.KeyEnter, 0)
	h.within(func() bool {
		return uiValue(h.app, func() bool { return !form.kind.IsOpen() })
	}, "Enter did not select the prefix match")
	if option := uiValue(h.app, func() string {
		_, value := form.kind.GetCurrentOption()
		return value
	}); option != "quartz" {
		t.Fatalf("selected option = %q, want quartz", option)
	}
}

func TestDropDownFinishedFuncKeepsFocusOnField(t *testing.T) {
	app, task := newTestApp(t)
	form := app.ShowMove(task.ID)
	item := form.Form.GetFormItem(0)
	view, ok := item.(*dropDownView)
	if !ok {
		t.Fatalf("move form item = %T, want a drop-down decorator", item)
	}
	setFocus := func(primitive tview.Primitive) { app.Application.SetFocus(primitive) }
	handler := item.InputHandler()
	handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
	if !view.IsOpen() {
		t.Fatal("drop-down list did not open")
	}
	handler(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), setFocus)
	if view.IsOpen() {
		t.Fatal("Escape did not close the drop-down list")
	}
	if focused := app.Application.GetFocus(); focused != form.parent {
		t.Fatalf("focus after closing the list = %T, want the drop-down field", focused)
	}
	if app.activeForm == nil {
		t.Fatal("closing the list closed the form")
	}
	form.cancel()
}

func TestAnyDropDownOpen(t *testing.T) {
	app, task := newTestApp(t)
	form := app.ShowCreate(domain.KindTask, task.ParentID)
	move := app.ShowMove(task.ID)
	if anyDropDownOpen(form.Form.focusedForm) || anyDropDownOpen(move.Form.focusedForm) {
		t.Fatal("closed drop-downs reported open")
	}
	setFocus := func(primitive tview.Primitive) { app.Application.SetFocus(primitive) }
	form.Form.GetFormItem(0).InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
	if !anyDropDownOpen(form.Form.focusedForm) {
		t.Fatal("open drop-down not detected")
	}
	if anyDropDownOpen(move.Form.focusedForm) {
		t.Fatal("open drop-down leaked into another form")
	}
	move.cancel()
	form.cancel()
}
