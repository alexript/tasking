package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func newRegressionDeleteTestApp(t *testing.T) (*App, *domain.Entity, *domain.RegressionPlan) {
	t.Helper()
	app, task := newTestApp(t)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Login regression", Description: "End to end login checks",
		Cases: []domain.RegressionCase{
			{Title: "Valid login", Steps: []string{"Open login", "Submit"}, Expected: "Dashboard opens", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if app.activeRegressions == nil {
		t.Fatal("g did not open regression plans")
	}
	return app, task, plan
}

func TestRegressionPlanBrowserDeleteConfirmation(t *testing.T) {
	app, task, plan := newRegressionDeleteTestApp(t)
	screen := app.activeRegressions
	state := domain.EntityState(app.Service.Entities(), task.ID)
	ready := len(app.Service.Ready())

	if screen.Layout.GetInputCapture()(tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone)) != nil {
		t.Fatal("Delete was not consumed by the browser")
	}
	if !app.Pages.HasPage("regression-plan-delete") {
		t.Fatal("delete confirmation did not open")
	}
	modal := app.Pages.GetPage("regression-plan-delete").(*tview.Modal)
	if modal.GetInputCapture()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)) != nil {
		t.Fatal("escape was not consumed by the confirmation")
	}
	if app.Pages.HasPage("regression-plan-delete") {
		t.Fatal("confirmation survived escape")
	}
	if stored, err := app.Service.GetRegressionPlan(plan.ID); err != nil || stored.DeletedAt != nil {
		t.Fatalf("escape deleted the plan: %v %v", stored, err)
	}
	if len(screen.plans) != 1 {
		t.Fatalf("plan list after cancel: %d", len(screen.plans))
	}

	screen.finishDeletePlan(plan.ID, true)
	if stored, err := app.Service.GetRegressionPlan(plan.ID); err != nil || stored.DeletedAt == nil {
		t.Fatalf("confirmed delete did not remove the plan: %v %v", stored, err)
	}
	if len(screen.plans) != 0 {
		t.Fatalf("deleted plan stayed in the browser: %d", len(screen.plans))
	}
	if app.Pages.HasPage("regression-plan-delete") {
		t.Fatal("confirmation stayed open after the delete")
	}
	if status := app.Status.GetText(true); !strings.Contains(status, l10n.Tr("tui.regression_plan_delete_done")) {
		t.Fatalf("status = %q", status)
	}
	if got := domain.EntityState(app.Service.Entities(), task.ID); got != state {
		t.Fatalf("entity state changed by the plan delete: %s -> %s", state, got)
	}
	if after := len(app.Service.Ready()); after != ready {
		t.Fatalf("readiness changed by the plan delete: %d -> %d", ready, after)
	}
}

func TestRegressionPlanViewerDeleteReadOnlyAndRestore(t *testing.T) {
	app, _, plan := newRegressionDeleteTestApp(t)
	screen := app.activeRegressions
	viewer := screen.OpenPlan(1)
	if viewer == nil {
		t.Fatal("plan viewer did not open")
	}
	capture := viewer.GetInputCapture()

	if capture(tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone)) != nil {
		t.Fatal("Delete was not consumed by the viewer")
	}
	if !app.Pages.HasPage("regression-plan-delete") {
		t.Fatal("delete confirmation did not open from the viewer")
	}
	modal := app.Pages.GetPage("regression-plan-delete").(*tview.Modal)
	if modal.GetInputCapture()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)) != nil {
		t.Fatal("escape was not consumed by the confirmation")
	}
	if screen.viewerPlan.DeletedAt != nil {
		t.Fatal("escape deleted the plan")
	}

	screen.finishDeletePlan(plan.ID, true)
	if screen.viewerPlan == nil || screen.viewerPlan.DeletedAt == nil {
		t.Fatal("delete did not reach the viewer plan")
	}
	if text := viewer.GetText(true); !strings.Contains(text, l10n.Tr("tui.regression_plan_deleted_banner")) {
		t.Fatalf("viewer misses the deletion notice: %q", text)
	}
	if title := viewer.GetTitle(); !strings.Contains(title, l10n.Tr("tui.regression_plan_deleted")) {
		t.Fatalf("viewer title = %q", title)
	}
	if hints := app.Actions.HintsFor("regression-plan"); !strings.Contains(hints, l10n.Tr("action.restore")) || strings.Contains(hints, l10n.Tr("action.edit")) {
		t.Fatalf("deleted viewer hints = %q", hints)
	}

	if capture(tcell.NewEventKey(tcell.KeyRune, 'e', tcell.ModNone)) != nil {
		t.Fatal("e was not consumed by the read-only viewer")
	}
	if app.activeRegressionPlanForm != nil {
		t.Fatal("edit opened for a deleted plan")
	}
	if status := app.Status.GetText(true); !strings.Contains(status, l10n.Tr("tui.regression_plan_deleted_reject")) {
		t.Fatalf("status = %q", status)
	}
	if capture(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone)) != nil {
		t.Fatal("r was not consumed by the read-only viewer")
	}
	if app.activeRegressionRun != nil {
		t.Fatal("run opened for a deleted plan")
	}

	if capture(tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone)) != nil {
		t.Fatal("Delete was not consumed by the read-only viewer")
	}
	if app.Pages.HasPage("regression-plan-delete") {
		t.Fatal("confirmation opened for an already deleted plan")
	}

	if capture(tcell.NewEventKey(tcell.KeyRune, 'u', tcell.ModNone)) != nil {
		t.Fatal("u was not consumed by the read-only viewer")
	}
	if screen.viewerPlan == nil || screen.viewerPlan.DeletedAt != nil {
		t.Fatal("restore did not reach the viewer plan")
	}
	if text := viewer.GetText(true); strings.Contains(text, l10n.Tr("tui.regression_plan_deleted_banner")) {
		t.Fatalf("deletion notice survived the restore: %q", text)
	}
	if hints := app.Actions.HintsFor("regression-plan"); strings.Contains(hints, l10n.Tr("action.restore")) || !strings.Contains(hints, l10n.Tr("action.edit")) {
		t.Fatalf("viewer hints after restore = %q", hints)
	}
	if len(screen.plans) != 1 {
		t.Fatalf("restored plan is missing from the browser: %d", len(screen.plans))
	}
	if status := app.Status.GetText(true); !strings.Contains(status, l10n.Tr("tui.regression_plan_restored")) {
		t.Fatalf("status = %q", status)
	}
	if capture(tcell.NewEventKey(tcell.KeyRune, 'e', tcell.ModNone)) != nil {
		t.Fatal("e was not consumed after the restore")
	}
	if form := app.activeRegressionPlanForm; form == nil {
		t.Fatal("edit did not open after the restore")
	} else {
		form.close()
	}
}

func TestRegressionRunAllowsCompletedParent(t *testing.T) {
	app, task, _ := newRegressionDeleteTestApp(t)
	version, err := app.Service.Version(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.CompleteWithVersion(t.Context(), task.ID, &version); err != nil {
		t.Fatal(err)
	}
	if state := domain.EntityState(app.Service.Entities(), task.ID); state != domain.StateDone {
		t.Fatalf("state after completion = %s", state)
	}
	screen := app.activeRegressions
	viewer := screen.OpenPlan(1)
	if viewer == nil {
		t.Fatal("plan viewer did not open")
	}
	if capture := viewer.GetInputCapture(); capture(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone)) != nil {
		t.Fatal("r was not consumed by the viewer")
	}
	if app.activeRegressionRun == nil {
		t.Fatal("completed parent blocked the run screen")
	}
	if state := domain.EntityState(app.Service.Entities(), task.ID); state != domain.StateDone {
		t.Fatalf("run changed the entity state to %s", state)
	}
}
