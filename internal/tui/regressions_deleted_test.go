package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
)

func newRegressionDeletedTestApp(t *testing.T) (*App, *domain.Entity, *domain.RegressionPlan, *domain.RegressionPlan) {
	t.Helper()
	app, task := newTestApp(t)
	first, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Login regression",
		Cases: []domain.RegressionCase{{Title: "Valid login", Steps: []string{"Open login"}, Expected: "Dashboard opens", Enabled: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Export regression",
		Cases: []domain.RegressionCase{{Title: "Export CSV", Steps: []string{"Open export"}, Expected: "CSV saved", Enabled: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if app.activeRegressions == nil {
		t.Fatal("g did not open regression plans")
	}
	return app, task, first, second
}

func TestRegressionBrowserIncludeDeletedToggle(t *testing.T) {
	app, _, deleted, active := newRegressionDeletedTestApp(t)
	screen := app.activeRegressions
	if len(screen.plans) != 2 {
		t.Fatalf("initial plans = %d", len(screen.plans))
	}
	if hints := app.Actions.HintsFor(app.frontPage()); !strings.Contains(hints, l10n.Tr("action.regression_plan_new")) {
		t.Fatalf("initial hints = %q", hints)
	}
	capture := screen.Layout.GetInputCapture()

	screen.finishDeletePlan(deleted.ID, true)
	if len(screen.plans) != 1 || screen.plans[0].ID != active.ID {
		t.Fatalf("plans after the delete = %d", len(screen.plans))
	}

	if capture(tcell.NewEventKey(tcell.KeyRune, 'v', tcell.ModNone)) != nil {
		t.Fatal("v was not consumed by the browser")
	}
	if !screen.includeDeleted {
		t.Fatal("v did not enable include deleted")
	}
	if len(screen.plans) != 2 {
		t.Fatalf("plans with deleted included = %d", len(screen.plans))
	}
	row := screen.planIndex(deleted.ID)
	if row < 0 {
		t.Fatal("deleted plan missing from the browser list")
	}
	if text := screen.Table.GetCell(row+1, 0).Text; !strings.Contains(text, l10n.Tr("tui.regression_plan_deleted")) {
		t.Fatalf("deleted row misses the marker: %q", text)
	}
	if hints := app.Actions.HintsFor(app.frontPage()); !strings.Contains(hints, l10n.Tr("action.restore")) {
		t.Fatalf("hints with deleted included = %q", hints)
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	if content := drawRegressionScreen(app, simulation); !strings.Contains(content, "["+l10n.Tr("tui.regression_plan_deleted")+"]") {
		t.Fatalf("screen misses the deleted marker:\n%s", content)
	}
	screen.Table.Select(row+1, 0)
	if preview := screen.Preview.GetText(true); !strings.Contains(preview, l10n.Tr("tui.regression_plan_deleted_banner")) {
		t.Fatalf("preview misses the deletion banner:\n%s", preview)
	}

	if capture(tcell.NewEventKey(tcell.KeyRune, 'v', tcell.ModNone)) != nil {
		t.Fatal("v was not consumed by the second toggle")
	}
	if screen.includeDeleted || len(screen.plans) != 1 || screen.plans[0].ID != active.ID {
		t.Fatalf("toggle back to active plans failed: included=%v plans=%d", screen.includeDeleted, len(screen.plans))
	}
}

func TestRegressionBrowserRestoreDeletedPlan(t *testing.T) {
	app, _, deleted, _ := newRegressionDeletedTestApp(t)
	screen := app.activeRegressions
	screen.finishDeletePlan(deleted.ID, true)
	capture := screen.Layout.GetInputCapture()

	if capture(tcell.NewEventKey(tcell.KeyRune, 'u', tcell.ModNone)) != nil {
		t.Fatal("u was not consumed by the browser")
	}
	if stored, err := app.Service.GetRegressionPlan(deleted.ID); err != nil || stored.DeletedAt == nil {
		t.Fatalf("u restored the plan behind the active selection: %v %v", stored.DeletedAt, err)
	}

	capture(tcell.NewEventKey(tcell.KeyRune, 'v', tcell.ModNone))
	row := screen.planIndex(deleted.ID)
	if row < 0 {
		t.Fatal("deleted plan missing after include deleted")
	}
	screen.Table.Select(row+1, 0)
	if plan := screen.selectedPlan(); plan == nil || plan.ID != deleted.ID {
		t.Fatal("selection did not move to the deleted plan")
	}
	if capture(tcell.NewEventKey(tcell.KeyRune, 'u', tcell.ModNone)) != nil {
		t.Fatal("u was not consumed for the restore")
	}
	if stored, err := app.Service.GetRegressionPlan(deleted.ID); err != nil || stored.DeletedAt != nil {
		t.Fatalf("restore did not clear the deletion: %v %v", stored.DeletedAt, err)
	}
	if len(screen.plans) != 2 {
		t.Fatalf("plans after the restore = %d", len(screen.plans))
	}
	if status := app.Status.GetText(true); !strings.Contains(status, l10n.Tr("tui.regression_plan_restored")) {
		t.Fatalf("status = %q", status)
	}

	if capture(tcell.NewEventKey(tcell.KeyRune, 'v', tcell.ModNone)) != nil {
		t.Fatal("v was not consumed after the restore")
	}
	if len(screen.plans) != 2 {
		t.Fatalf("restored plan missing from the active list: %d", len(screen.plans))
	}
	for _, plan := range screen.plans {
		if plan.DeletedAt != nil {
			t.Fatal("active list contains a deleted plan")
		}
	}
}
