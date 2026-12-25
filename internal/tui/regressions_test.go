package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func drawRegressionScreen(app *App, simulation tcell.SimulationScreen) string {
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(simulation)
	simulation.Show()
	return simulationText(simulation, 120, 40)
}

func TestRegressionPlansBrowser(t *testing.T) {
	app, task := newTestApp(t)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Login regression", Description: "End to end login checks",
		Cases: []domain.RegressionCase{
			{Title: "Valid login", Steps: []string{"Open login", "Submit"}, Expected: "Dashboard opens", Enabled: true},
			{Title: "Wrong password", Steps: []string{"Open login", "Submit"}, Expected: "Error shown", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, err := app.Service.RecordRegressionRun(t.Context(), plan.ID, service.RecordRegressionRunInput{
		StartedAt: now, FinishedAt: now,
		Results: []domain.RegressionCaseResult{
			{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass},
			{CaseID: plan.Cases[1].ID, Status: domain.RunStatusFail},
		},
		Summary: "one failure",
	}); err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	screen := app.activeRegressions
	if screen == nil || screen.entityID != task.ID {
		t.Fatal("p did not open regression plans")
	}
	if screen.Table.GetRowCount() != 2 {
		t.Fatalf("rows = %d", screen.Table.GetRowCount())
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	content := drawRegressionScreen(app, simulation)
	for _, wanted := range []string{"Regression plans", "Login regression", "fail", "cases", "updated"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("regression screen does not contain %q:\n%s", wanted, content)
		}
	}
	preview := screen.Preview.GetText(true)
	for _, wanted := range []string{"Login regression", "2", "fail"} {
		if !strings.Contains(preview, wanted) {
			t.Fatalf("preview misses %q:\n%s", wanted, preview)
		}
	}
	viewer := screen.OpenPlan(1)
	if viewer == nil {
		t.Fatal("plan viewer is nil")
	}
	content = drawRegressionScreen(app, simulation)
	if title := viewer.GetTitle(); !strings.Contains(title, "Login regression") {
		t.Fatalf("viewer title = %q", title)
	}
	if text := viewer.GetText(true); !strings.Contains(text, "Valid login") || !strings.Contains(text, "Dashboard opens") {
		t.Fatalf("viewer text misses plan content: %q", text)
	}
	app.closeRegressionPlan()
	if app.activeRegression != nil {
		t.Fatal("plan viewer did not close")
	}
	screen.Close()
	if app.activeRegressions != nil {
		t.Fatal("regression screen did not close")
	}
}

func TestRegressionPlansMouseSelectionAndKeyboardOpen(t *testing.T) {
	app, task := newTestApp(t)
	for _, title := range []string{"First regression", "Second regression"} {
		if _, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{EntityID: task.ID, Title: title}); err != nil {
			t.Fatal(err)
		}
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	screen := app.activeRegressions
	if screen == nil || len(screen.plans) != 2 {
		t.Fatalf("browser = %#v", screen)
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	drawRegressionScreen(app, simulation)
	wanted := screen.plans[1]
	x, y, _, _ := screen.Table.GetInnerRect()
	consumed, _ := screen.Table.MouseHandler()(tview.MouseLeftClick,
		tcell.NewEventMouse(x+1, y+2, tcell.Button1, tcell.ModNone),
		func(primitive tview.Primitive) { app.Application.SetFocus(primitive) })
	if !consumed || screen.selectedPlan() == nil || screen.selectedPlan().ID != wanted.ID {
		t.Fatalf("mouse selection = %#v, want %s", screen.selectedPlan(), wanted.ID)
	}
	if preview := screen.Preview.GetText(true); !strings.Contains(preview, wanted.Title) {
		t.Fatalf("mouse preview = %q", preview)
	}
	screen.Table.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(primitive tview.Primitive) {
		app.Application.SetFocus(primitive)
	})
	if app.activeRegression == nil || screen.viewerPlan == nil || screen.viewerPlan.ID != wanted.ID {
		t.Fatalf("keyboard open after mouse selection = %#v", screen.viewerPlan)
	}
}

func TestRegressionPlansEmptyState(t *testing.T) {
	app, task := newTestApp(t)
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	screen := app.activeRegressions
	if screen == nil {
		t.Fatal("p did not open regression plans")
	}
	if got := screen.Preview.GetText(true); got != "No regression plans" {
		t.Fatalf("empty state = %q", got)
	}
	if viewer := screen.OpenPlan(1); viewer != nil {
		t.Fatal("empty list opened a plan")
	}
	screen.Close()
}

func TestRegressionPlansUnavailableForEpicAndStory(t *testing.T) {
	app, task := newTestApp(t)
	story, err := app.Service.Get(task.ParentID)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := app.Service.Get(story.ParentID)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []*domain.Entity{epic, story} {
		app.Select(target.ID)
		app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
		if app.activeRegressions != nil {
			t.Fatalf("%s opened the regression browser", target.Kind)
		}
		if got := app.Status.GetText(true); got != l10n.Tr("tui.regression_unavailable_kind") {
			t.Fatalf("%s status = %q", target.Kind, got)
		}
	}
}
