package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

func TestRegressionPlanFormCreate(t *testing.T) {
	app, task := newTestApp(t)
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	screen := app.activeRegressions
	if screen == nil {
		t.Fatal("g did not open regression plans")
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	if capture := screen.Layout.GetInputCapture(); capture == nil {
		t.Fatal("browser has no input capture")
	} else if capture(tcell.NewEventKey(tcell.KeyInsert, 0, tcell.ModNone)) != nil {
		t.Fatal("Insert was not consumed by the browser")
	}
	form := app.activeRegressionPlanForm
	if form == nil || !form.creating {
		t.Fatal("Insert did not open the creation form")
	}
	form.title.SetText("Login regression")
	form.description.SetText("End to end login checks", true)
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	if app.activeRegressionPlanForm != nil {
		t.Fatal("form stayed open after save")
	}
	plans := app.Service.ListRegressionPlans(task.ID, false)
	if len(plans) != 1 {
		t.Fatalf("plans = %d", len(plans))
	}
	plan := plans[0]
	if plan.Title != "Login regression" || strings.TrimRight(plan.Description, "\n") != "End to end login checks" || len(plan.Cases) != 0 {
		t.Fatalf("saved plan = %+v", plan)
	}
	if screen.Table.GetRowCount() != 2 {
		t.Fatalf("browser rows = %d", screen.Table.GetRowCount())
	}
	if text := screen.Table.GetCell(1, 0).Text; text != "Login regression" {
		t.Fatalf("browser row = %q", text)
	}
	if got := app.Status.GetText(true); got != l10n.Tr("tui.regression_plan_saved") {
		t.Fatalf("status = %q", got)
	}
	content := drawRegressionScreen(app, simulation)
	if !strings.Contains(content, "Login regression") {
		t.Fatalf("browser does not render the new plan:\n%s", content)
	}
	screen.Close()
}

func TestRegressionPlanFormEmptyTitleFieldError(t *testing.T) {
	app, task := newTestApp(t)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Original", Description: "Original description",
	})
	if err != nil {
		t.Fatal(err)
	}
	form, err := app.ShowRegressionPlanEdit(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if form.title.GetText() != "Original" || strings.TrimRight(form.description.GetText(), "\n") != "Original description" {
		t.Fatalf("edit form prefill = %q / %q", form.title.GetText(), form.description.GetText())
	}
	form.title.SetText("  ")
	saveErr := form.save()
	if saveErr == nil || saveErr.Error() != l10n.Tr("error.title_required") {
		t.Fatalf("save error = %v", saveErr)
	}
	if foreground, _, _ := form.title.GetLabelStyle().Decompose(); foreground != app.ColorTheme.Error {
		t.Fatalf("title label color = %v", foreground)
	}
	if app.activeRegressionPlanForm != form {
		t.Fatal("form closed on validation error")
	}
	stored, err := app.Service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Title != "Original" {
		t.Fatalf("plan title = %q", stored.Title)
	}
	form.title.SetText("Renamed plan")
	form.clearFieldErrors()
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	stored, err = app.Service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Title != "Renamed plan" {
		t.Fatalf("plan title after save = %q", stored.Title)
	}
	if foreground, _, _ := form.title.GetLabelStyle().Decompose(); foreground != app.ColorTheme.Muted {
		t.Fatalf("title label color after fix = %v", foreground)
	}
}

func TestRegressionPlanFormDirtyConfirmAndConflict(t *testing.T) {
	app, task := newTestApp(t)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Checkout regression", Description: "Before release",
		Cases: []domain.RegressionCase{
			{Title: "Pay order", Steps: []string{"Open cart", "Pay"}, Expected: "Order paid", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	screen := app.activeRegressions
	viewer := screen.OpenPlan(1)
	if viewer == nil {
		t.Fatal("viewer did not open")
	}
	capture := screen.viewer.TextView.GetInputCapture()
	if capture == nil {
		t.Fatal("viewer has no input capture")
	} else if capture(tcell.NewEventKey(tcell.KeyRune, 'e', tcell.ModNone)) != nil {
		t.Fatal("e was not consumed by the viewer")
	}
	form := app.activeRegressionPlanForm
	if form == nil || form.creating {
		t.Fatal("e did not open the editing form")
	}
	if form.description.GetText() != "Before release\n" {
		t.Fatalf("form description = %q", form.description.GetText())
	}
	form.description.SetText("Changed description", true)
	if !form.dirty() {
		t.Fatal("form is not dirty after edit")
	}
	form.requestClose()
	if !app.Pages.HasPage("regression-plan-form-confirm") {
		t.Fatal("unsaved confirmation did not open")
	}
	form.finishClose(false)
	if app.Pages.HasPage("regression-plan-form-confirm") || app.activeRegressionPlanForm != form {
		t.Fatal("cancelling the confirmation lost the form")
	}
	version, err := app.Service.RegressionPlanVersion(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	external := "Changed externally"
	if _, err := app.Service.UpdateRegressionPlan(t.Context(), plan.ID, service.UpdateRegressionPlanInput{
		Title: &external, ExpectedVersion: &version,
	}); err != nil {
		t.Fatal(err)
	}
	saveErr := form.save()
	if !errors.Is(saveErr, storage.ErrVersionConflict) {
		t.Fatalf("save error = %v", saveErr)
	}
	if app.activeRegressionPlanForm != form {
		t.Fatal("form closed after version conflict")
	}
	if form.title.GetText() != "Checkout regression" {
		t.Fatalf("conflict clobbered the input: %q", form.title.GetText())
	}
	form.requestClose()
	form.finishClose(true)
	if app.activeRegressionPlanForm != nil {
		t.Fatal("confirmed close kept the form open")
	}
	stored, err := app.Service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimRight(stored.Description, "\n") != "Before release" || stored.Title != "Changed externally" {
		t.Fatalf("external edit was lost: %+v", stored)
	}
	if stored.Cases[0].Title != "Pay order" {
		t.Fatalf("cases were lost: %+v", stored.Cases)
	}
	screen.Close()
}

func TestRegressionPlanFormPreviewAndViewerRefresh(t *testing.T) {
	app, task := newTestApp(t)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Search regression", Description: "Search quality",
		Cases: []domain.RegressionCase{
			{Title: "Find entity", Steps: []string{"Type query", "Enter"}, Expected: "Entity found", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	screen := app.activeRegressions
	viewer := screen.OpenPlan(1)
	if viewer == nil {
		t.Fatal("viewer did not open")
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	content := drawRegressionScreen(app, simulation)
	if !strings.Contains(viewer.GetText(true), "Find entity") {
		t.Fatalf("viewer misses case: %q", viewer.GetText(true))
	}
	capture := screen.viewer.TextView.GetInputCapture()
	capture(tcell.NewEventKey(tcell.KeyRune, 'e', tcell.ModNone))
	form := app.activeRegressionPlanForm
	if form == nil {
		t.Fatal("e did not open the editing form")
	}
	form.showPreview()
	if !app.Pages.HasPage("regression-plan-form-preview") {
		t.Fatal("preview did not open")
	}
	content = drawRegressionScreen(app, simulation)
	for _, wanted := range []string{"Search regression", "Find entity", "Entity found"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("preview misses %q:\n%s", wanted, content)
		}
	}
	form.closePreview()
	if app.Pages.HasPage("regression-plan-form-preview") {
		t.Fatal("preview stayed open")
	}
	form.title.SetText("Search regression v2")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	if title := screen.viewer.GetTitle(); !strings.Contains(title, "Search regression v2") {
		t.Fatalf("viewer title = %q", title)
	}
	if text := screen.viewer.GetText(true); !strings.Contains(text, "Find entity") {
		t.Fatalf("viewer misses case after save: %q", text)
	}
	if text := screen.Table.GetCell(1, 0).Text; text != "Search regression v2" {
		t.Fatalf("browser row after save = %q", text)
	}
	stored, err := app.Service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Title != "Search regression v2" || strings.TrimRight(stored.Description, "\n") != "Search quality" || len(stored.Cases) != 1 {
		t.Fatalf("saved plan = %+v", stored)
	}
	screen.Close()
}
