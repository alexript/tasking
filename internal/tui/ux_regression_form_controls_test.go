package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func seedRegressionFormPlan(t *testing.T, app *App, entityID domain.ID) *domain.RegressionPlan {
	t.Helper()
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: entityID, Title: "Checkout plan", Description: "Checkout regression coverage",
		Cases: []domain.RegressionCase{
			{Title: "Case zero", Steps: []string{"Open cart", "Pay"}, Expected: "Paid zero", Enabled: true, Priority: 1},
			{Title: "Case one", Steps: []string{"Open cart", "Apply coupon"}, Expected: "Paid one", Enabled: false, Priority: 2},
			{Title: "Case two", Steps: []string{"Open cart", "Refund"}, Expected: "Refunded", Enabled: true, Priority: 3},
			{Title: "Case three", Steps: []string{"Open cart", "Cancel"}, Expected: "Cancelled", Enabled: true, Priority: 4},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestRegressionPlanAndCaseFormUXControlsSimulationSnapshots(t *testing.T) {
	app, task := newTestApp(t)
	plan := seedRegressionFormPlan(t, app, task.ID)

	planIDs := []string{
		"regression-plan-form.title", "regression-plan-form.description", "regression-plan-form.cases",
		"regression-plan-form.save", "regression-plan-form.cancel",
	}
	caseIDs := []string{
		"regression-case-form.title", "regression-case-form.preconditions", "regression-case-form.steps",
		"regression-case-form.expected", "regression-case-form.priority", "regression-case-form.enabled",
		"regression-case-form.save", "regression-case-form.cancel",
	}

	for _, size := range [][2]int{{120, 40}, {80, 24}} {
		t.Run(sizeName(size), func(t *testing.T) {
			form, err := app.ShowRegressionPlanEdit(plan.ID)
			if err != nil {
				t.Fatal(err)
			}
			simulation := newDrawnSimulation(t, app, size[0], size[1])
			snapshot := app.captureUXSnapshot(simulation)
			if err := snapshot.Validate(); err != nil {
				t.Fatalf("plan snapshot validate: %v", err)
			}
			assertUniqueControlIDs(t, snapshot.Controls)
			requireControls(t, snapshot.Controls, planIDs...)
			for _, id := range planIDs {
				control := controlByID(t, snapshot.Controls, id)
				if !control.Visible || control.Bounds.Width <= 0 || control.Bounds.Height <= 0 {
					t.Fatalf("plan control %s not visible on screen: %+v", id, control)
				}
				if control.Bounds.X < 0 || control.Bounds.Y < 0 || control.Bounds.X+control.Bounds.Width > size[0] || control.Bounds.Y+control.Bounds.Height > size[1] {
					t.Fatalf("plan control %s bounds outside screen %dx%d: %+v", id, size[0], size[1], control.Bounds)
				}
			}
			for _, id := range []string{"main.entities", "main.details", "main.dependencies"} {
				if controlByID(t, snapshot.Controls, id).Visible {
					t.Fatalf("covered %s visible on plan form", id)
				}
			}
			casesControl := controlByID(t, snapshot.Controls, "regression-plan-form.cases")
			if casesControl.Role != "list" || !strings.Contains(casesControl.Text, "Case two") || !strings.Contains(casesControl.Value, "Case") {
				t.Fatalf("cases control = %+v", casesControl)
			}
			if snapshot.FocusControlID != "regression-plan-form.title" {
				t.Fatalf("initial plan focus = %q", snapshot.FocusControlID)
			}

			app.Application.SetFocus(form.Cases)
			simulation = drawFormRoot(app, simulation, size[0], size[1])
			snapshot = app.captureUXSnapshot(simulation)
			if snapshot.FocusControlID != "regression-plan-form.cases" || !controlByID(t, snapshot.Controls, "regression-plan-form.cases").Focused {
				t.Fatalf("cases focus not reflected: focus=%q", snapshot.FocusControlID)
			}

			app.Application.SetFocus(form.saveButton)
			snapshot = app.captureUXSnapshot(drawFormRoot(app, simulation, size[0], size[1]))
			if snapshot.FocusControlID != "regression-plan-form.save" {
				t.Fatalf("save focus = %q", snapshot.FocusControlID)
			}

			form.Cases.SetCurrentItem(2)
			app.Application.SetFocus(form.Cases)
			form.Cases.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(p tview.Primitive) { app.Application.SetFocus(p) })
			if app.frontPage() != "regression-case-form" {
				t.Fatalf("Enter on case did not open case editor: %s", app.frontPage())
			}
			snapshot = app.captureUXSnapshot(drawFormRoot(app, simulation, size[0], size[1]))
			if err := snapshot.Validate(); err != nil {
				t.Fatalf("case snapshot validate: %v", err)
			}
			assertUniqueControlIDs(t, snapshot.Controls)
			requireControls(t, snapshot.Controls, caseIDs...)
			if control := controlByID(t, snapshot.Controls, "regression-case-form.title"); !control.Visible || control.Bounds.Width == 0 || control.Bounds.Height == 0 {
				t.Fatalf("case title control not visible: %+v", control)
			}
			for _, id := range planIDs {
				if controlByID(t, snapshot.Controls, id).Visible {
					t.Fatalf("underlying plan control %s reported visible above case editor", id)
				}
			}
			if title := controlByID(t, snapshot.Controls, "regression-case-form.title"); title.Value != "Case two" || snapshot.FocusControlID != "regression-case-form.title" {
				t.Fatalf("case title control/focus = %+v / %q", title, snapshot.FocusControlID)
			}
			if enabled := controlByID(t, snapshot.Controls, "regression-case-form.enabled"); enabled.Role != "checkbox" || enabled.Value != "true" {
				t.Fatalf("case enabled control = %+v", enabled)
			}

			caseForm := app.activeRegressionCaseForm
			caseForm.Form.SetFocus(0)
			focusedIDs := map[string]bool{}
			steps := caseForm.Form.GetFormItemCount() + caseForm.Form.GetButtonCount()
			for step := 0; step < steps; step++ {
				snapshot = app.captureUXSnapshot(drawFormRoot(app, simulation, size[0], size[1]))
				focusedIDs[snapshot.FocusControlID] = true
				focused := controlByID(t, snapshot.Controls, snapshot.FocusControlID)
				if !focused.Visible || focused.Bounds.Width == 0 || focused.Bounds.Height == 0 {
					t.Fatalf("tab-focused control %q is not visible after scrolling: %+v", snapshot.FocusControlID, focused)
				}
				caseForm.Form.InputHandler()(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone), func(p tview.Primitive) { app.Application.SetFocus(p) })
			}
			for _, id := range caseIDs {
				if !focusedIDs[id] {
					t.Fatalf("case control %q was never focused by Tab: visited=%v", id, focusedIDs)
				}
			}
		})
	}
}

func sizeName(size [2]int) string {
	return fmt.Sprintf("%dx%d", size[0], size[1])
}

func drawFormRoot(app *App, simulation tcell.SimulationScreen, width, height int) tcell.SimulationScreen {
	simulation.SetSize(width, height)
	app.Layout().SetRect(0, 0, width, height)
	app.Layout().Draw(simulation)
	simulation.Show()
	return simulation
}

func TestUXDriverRegressionPlanCaseRowClickAndControlClick(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	fixture := testUXFixture()
	fixture.Entities[1].State = "open"
	fixture.Entities = append(fixture.Entities, ux.FixtureEntity{ID: "task", Kind: "task", Title: "Task", ParentID: "story", State: "ready", Priority: 20})
	driver, err := StartUXDriver(ctx, fixture, UXDriverOptions{Width: 120, Height: 40, Locale: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = driver.Close(context.Background()) })

	var entityID domain.ID
	for _, entity := range driver.App.Service.Entities() {
		if entity.Kind == domain.KindTask {
			entityID = entity.ID
			break
		}
	}
	if entityID == "" {
		t.Fatal("fixture has no task entity")
	}
	plan, err := driver.App.Service.CreateRegressionPlan(ctx, service.CreateRegressionPlanInput{
		EntityID: entityID, Title: "Click plan",
		Cases: []domain.RegressionCase{
			{Title: "First row case", Steps: []string{"s0"}, Expected: "e0", Enabled: true},
			{Title: "Second row case", Steps: []string{"s1"}, Expected: "e1", Enabled: true},
			{Title: "Third row case", Steps: []string{"s2"}, Expected: "e2", Enabled: true},
			{Title: "Fourth row case", Steps: []string{"s3"}, Expected: "e3", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.syncWith(ctx, func() {
		driver.App.ShowRegressionPlanEdit(plan.ID)
	}); err != nil {
		t.Fatal(err)
	}

	snapshot, err := driver.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	casesControl := controlByID(t, snapshot.Controls, "regression-plan-form.cases")
	if !casesControl.Visible {
		t.Fatalf("cases control invisible: %+v", casesControl)
	}
	// Click the first item's main text row inside the list; clicking the list
	// center would select a later row and open a different case.
	clickX, clickY := 0, 0
	if err := driver.syncWith(ctx, func() {
		ix, iy, _, _ := driver.App.activeRegressionPlanForm.Cases.GetInnerRect()
		clickX, clickY = ix+2, iy
	}); err != nil {
		t.Fatal(err)
	}
	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{X: clickX, Y: clickY, Button: "left"}}); err != nil {
		t.Fatalf("coordinate click on case row: %v", err)
	}
	if driver.App.activeRegressionCaseForm == nil || driver.App.activeRegressionCaseForm.index != 0 {
		t.Fatalf("coordinate click opened case index %v, want 0", driver.App.activeRegressionCaseForm)
	}

	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{ControlID: "regression-case-form.cancel"}}); err != nil {
		t.Fatalf("control click on case cancel: %v", err)
	}
	if driver.App.frontPage() != "regression-plan-form" {
		t.Fatalf("case cancel left front page %s", driver.App.frontPage())
	}

	title := controlByID(t, mustDriverSnapshot(t, driver, ctx).Controls, "regression-plan-form.title")
	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{X: title.Bounds.X + 4, Y: title.Bounds.Y + title.Bounds.Height/2, Button: "left"}}); err != nil {
		t.Fatalf("coordinate click on plan title: %v", err)
	}
	if got := mustDriverSnapshot(t, driver, ctx).FocusControlID; got != "regression-plan-form.title" {
		t.Fatalf("click title focus = %q", got)
	}

	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{ControlID: "regression-plan-form.save"}}); err != nil {
		t.Fatalf("control click on plan save: %v", err)
	}
	if driver.App.frontPage() == "regression-plan-form" {
		t.Fatal("plan save click did not close the form")
	}

	if err := driver.syncWith(ctx, func() { driver.App.ShowRegressionPlanEdit(plan.ID) }); err != nil {
		t.Fatal(err)
	}
	wideSnapshot := mustDriverSnapshot(t, driver, ctx)
	wideCases := controlByID(t, wideSnapshot.Controls, "regression-plan-form.cases")
	clickX, clickY = 0, 0
	if err := driver.syncWith(ctx, func() {
		ix, iy, _, _ := driver.App.activeRegressionPlanForm.Cases.GetInnerRect()
		clickX, clickY = ix+2, iy+2
	}); err != nil {
		t.Fatal(err)
	}
	if err := driver.Perform(ctx, ux.Action{Resize: &ux.ResizeAction{Width: 80, Height: 24}}); err != nil {
		t.Fatal(err)
	}
	narrowCases := controlByID(t, mustDriverSnapshot(t, driver, ctx).Controls, "regression-plan-form.cases")
	mappedX := narrowCases.Bounds.X + clickX - wideCases.Bounds.X
	mappedY := narrowCases.Bounds.Y + clickY - wideCases.Bounds.Y
	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{X: mappedX, Y: mappedY, Button: "left"}}); err != nil {
		t.Fatalf("rebound coordinate click after resize: %v", err)
	}
	if editor := driver.App.activeRegressionCaseForm; editor == nil || editor.index != 1 {
		t.Fatalf("rebound click after resize opened case index %v, want 1", driver.App.activeRegressionCaseForm)
	}
}

func mustDriverSnapshot(t *testing.T, driver *UXDriver, ctx context.Context) ux.UXSnapshot {
	t.Helper()
	snapshot, err := driver.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}
