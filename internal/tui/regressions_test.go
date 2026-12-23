package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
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
