package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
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
	drawRegressionScreen(app, simulation)
	if !clickFormButton(app, form.Form, 0) {
		t.Fatal("mouse click did not reach Save")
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
	if form.description.GetText() != "Before release" {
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
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	if !app.Pages.HasPage("regression-plan-form-conflict") {
		t.Fatal("stale save did not open the conflict choice")
	}
	if app.activeRegressionPlanForm != form {
		t.Fatal("conflict closed the form")
	}
	if form.title.GetText() != "Checkout regression" {
		t.Fatalf("conflict clobbered the input: %q", form.title.GetText())
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	if content := drawRegressionScreen(app, simulation); !strings.Contains(content, l10n.Tr("tui.regression_plan_conflict_reload")) {
		t.Fatalf("conflict choice is not rendered:\n%s", content)
	}
	form.finishConflict(false)
	if app.Pages.HasPage("regression-plan-form-conflict") {
		t.Fatal("conflict choice stayed open")
	}
	if form.title.GetText() != "Checkout regression" || !form.dirty() {
		t.Fatalf("continue editing lost the input: %q dirty=%v", form.title.GetText(), form.dirty())
	}
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	if !app.Pages.HasPage("regression-plan-form-conflict") {
		t.Fatal("second stale save did not open the conflict choice")
	}
	form.finishConflict(true)
	if form.title.GetText() != "Changed externally" {
		t.Fatalf("reload did not fetch the stored plan: %q", form.title.GetText())
	}
	if form.dirty() {
		t.Fatal("form stayed dirty after reload")
	}
	form.title.SetText("Merged title")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	if app.activeRegressionPlanForm != nil {
		t.Fatal("form stayed open after save")
	}
	stored, err := app.Service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Title != "Merged title" || strings.TrimRight(stored.Description, "\n") != "Before release" {
		t.Fatalf("saved plan after reload = %+v", stored)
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
	drawRegressionScreen(app, simulation)
	if !clickFormButton(app, form.Form, 0) {
		t.Fatal("mouse click did not reach Save")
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

func TestRegressionPlanFormCaseListOperationsAndCreate(t *testing.T) {
	app, task := newTestApp(t)
	form := app.ShowRegressionPlanCreate(task.ID)
	form.title.SetText("Draft regression")
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	if hints := app.Actions.HintsFor(app.frontPage()); strings.Contains(hints, l10n.Tr("action.regression_case_add")) {
		t.Fatalf("case shortcut hint shown on title field focus: %s", hints)
	}

	app.Application.SetFocus(form.Cases)
	if hints := app.Actions.HintsFor(app.frontPage()); !strings.Contains(hints, l10n.Tr("action.regression_case_add")) {
		t.Fatalf("case shortcuts are missing from case list hints: %s", hints)
	}
	form.Form.SetFocus(form.Form.GetFormItemCount() + form.Form.GetButtonCount() - 1)
	app.Application.SetFocus(form.Form)
	form.inputCapture(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
	if app.Application.GetFocus() != form.Cases {
		_, button := form.Form.GetFocusedItemIndex()
		t.Fatalf("Tab on Cancel did not focus the case list: focus %T, button %d", app.Application.GetFocus(), button)
	}
	if event := form.inputCapture(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone)); event != nil {
		t.Fatal("n was not consumed by the case list")
	}
	if len(form.cases) != 1 || form.cases[0].ID == "" || form.cases[0].Enabled {
		t.Fatalf("added case = %#v", form.cases)
	}
	firstID := form.cases[0].ID
	if label, secondary := form.Cases.GetItemText(0); !strings.Contains(label, l10n.Tr("tui.regression_case_untitled")) ||
		!strings.Contains(label, l10n.Tr("tui.priority_label")) || !strings.Contains(label, l10n.Tr("tui.regression_disabled")) || secondary != string(firstID) {
		t.Fatalf("added case row = %q / %q", label, secondary)
	}

	if event := form.inputCapture(tcell.NewEventKey(tcell.KeyCtrlD, 'd', tcell.ModNone)); event != nil {
		t.Fatal("Ctrl+D was not consumed by the case list")
	}
	if len(form.cases) != 2 || form.cases[1].ID == "" || form.cases[1].ID == firstID {
		t.Fatalf("duplicated cases = %#v", form.cases)
	}
	duplicateID := form.cases[1].ID
	form.inputCapture(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModCtrl))
	if form.cases[0].ID != duplicateID || form.cases[1].ID != firstID || form.Cases.GetCurrentItem() != 0 {
		t.Fatalf("cases after reorder = %#v, selected %d", form.cases, form.Cases.GetCurrentItem())
	}
	form.inputCapture(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone))
	removedID := form.cases[2].ID
	form.inputCapture(tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone))
	if len(form.cases) != 2 || form.cases[0].ID != duplicateID || form.cases[1].ID != firstID {
		t.Fatalf("cases after delete = %#v", form.cases)
	}
	if !form.dirty() {
		t.Fatal("case operations did not mark the form dirty")
	}
	form.showPreview()
	form.closePreview()
	if app.Application.GetFocus() != form.Cases {
		t.Fatal("preview did not restore focus to the case list")
	}
	form.inputCapture(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
	if app.Application.GetFocus() != form.title {
		t.Fatalf("Tab on the case list returned to %T", app.Application.GetFocus())
	}
	if item, _ := form.Form.GetFocusedItemIndex(); item != 0 {
		t.Fatalf("form focus after case list = %d", item)
	}
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	plans := app.Service.ListRegressionPlans(task.ID, false)
	if len(plans) != 1 || len(plans[0].Cases) != 2 {
		t.Fatalf("saved plans = %#v", plans)
	}
	if plans[0].Cases[0].ID != duplicateID || plans[0].Cases[1].ID != firstID {
		t.Fatalf("saved case order = %#v", plans[0].Cases)
	}
	for _, item := range plans[0].Cases {
		if item.ID == removedID || item.Enabled {
			t.Fatalf("unexpected saved case = %#v", item)
		}
	}
}

func TestRegressionPlanFormCaseShortcutsScopedToCaseList(t *testing.T) {
	app, task := newTestApp(t)
	form := app.ShowRegressionPlanCreate(task.ID)
	form.title.SetText("Draft regression")

	// n on the Cancel button must neither add a stray empty case nor be
	// advertised as active; hints name the action only on the case list.
	lastButton := form.Form.GetFormItemCount() + form.Form.GetButtonCount() - 1
	form.Form.SetFocus(lastButton)
	app.Application.SetFocus(form.Form)
	if event := form.inputCapture(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone)); event == nil {
		t.Fatal("n on a form button was consumed as a case shortcut")
	}
	if len(form.cases) != 0 {
		t.Fatalf("n on a form button created stray cases: %#v", form.cases)
	}
	if hints := app.Actions.HintsFor(app.frontPage()); strings.Contains(hints, l10n.Tr("action.regression_case_add")) {
		t.Fatalf("case add hint shown on button focus: %s", hints)
	}
	for _, key := range []tcell.Key{tcell.KeyCtrlD, tcell.KeyDelete} {
		if event := form.inputCapture(tcell.NewEventKey(key, 0, tcell.ModNone)); event == nil {
			t.Fatalf("key %v on a form button was consumed as a case shortcut", key)
		}
	}

	// Tab from the last button moves focus to the case list, where shortcuts
	// and their hints both apply.
	if event := form.inputCapture(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone)); event != nil {
		t.Fatal("Tab on last button was not consumed by focus navigation")
	}
	if app.Application.GetFocus() != form.Cases {
		t.Fatalf("Tab from last button focused %T, want case list", app.Application.GetFocus())
	}
	if hints := app.Actions.HintsFor(app.frontPage()); !strings.Contains(hints, l10n.Tr("action.regression_case_add")) {
		t.Fatalf("case list hints missing case add: %s", hints)
	}
	if event := form.inputCapture(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone)); event != nil {
		t.Fatal("n on the case list was not consumed")
	}
	if len(form.cases) != 1 {
		t.Fatalf("n on the case list did not add a case: %#v", form.cases)
	}

	// Backtab from Title focuses the case list in one key.
	form.Form.SetFocus(0)
	app.Application.SetFocus(form.Form)
	if event := form.inputCapture(tcell.NewEventKey(tcell.KeyBacktab, 0, tcell.ModNone)); event != nil {
		t.Fatal("Backtab on Title was not consumed")
	}
	if app.Application.GetFocus() != form.Cases {
		t.Fatalf("Backtab from Title focused %T, want the case list", app.Application.GetFocus())
	}

	// Title and Description keep their runes for typing.
	form.Form.SetFocus(0)
	app.Application.SetFocus(form.Form)
	if event := form.inputCapture(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone)); event == nil {
		t.Fatal("n in the Title field was consumed instead of being typed")
	}
	form.Form.SetFocus(1)
	app.Application.SetFocus(form.Form)
	if event := form.inputCapture(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone)); event == nil {
		t.Fatal("n in the Description field was consumed instead of being typed")
	}
}

func TestRegressionPlanFormCaseReorderPreservesExistingCases(t *testing.T) {
	app, task := newTestApp(t)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Checkout",
		Cases: []domain.RegressionCase{
			{Title: "Pay order", Preconditions: "Cart is full", Steps: []string{"Pay"}, Expected: "Paid", Priority: 20, Enabled: true},
			{Title: "Empty cart", Steps: []string{"Open cart"}, Expected: "Empty state", Priority: 10, Enabled: false},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	form, err := app.ShowRegressionPlanEdit(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	firstID, secondID := plan.Cases[0].ID, plan.Cases[1].ID
	if label, _ := form.Cases.GetItemText(0); !strings.Contains(label, "Pay order") ||
		!strings.Contains(label, "20") || !strings.Contains(label, l10n.Tr("tui.regression_enabled")) {
		t.Fatalf("existing case row = %q", label)
	}
	form.Cases.SetCurrentItem(1)
	app.Application.SetFocus(form.Cases)
	form.inputCapture(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModCtrl))
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	stored, err := app.Service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Cases) != 2 || stored.Cases[0].ID != secondID || stored.Cases[1].ID != firstID {
		t.Fatalf("stored order = %#v", stored.Cases)
	}
	if stored.Cases[1].Title != "Pay order" || stored.Cases[1].Preconditions != "Cart is full" ||
		stored.Cases[1].Steps[0] != "Pay" || stored.Cases[1].Expected != "Paid" || stored.Cases[1].Priority != 20 || !stored.Cases[1].Enabled {
		t.Fatalf("existing case changed = %#v", stored.Cases[1])
	}
}

func TestRegressionPlanFormPreviewReflectsDraftCases(t *testing.T) {
	app, task := newTestApp(t)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Checkout regression",
		Cases: []domain.RegressionCase{
			{Title: "Pay order", Preconditions: "Cart is full", Steps: []string{"Open cart", "Pay"}, Expected: "Order paid", Priority: 15, Enabled: true},
			{Title: "Empty cart"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	form, err := app.ShowRegressionPlanEdit(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)

	assertPreview := func(wanted, unwanted []string) string {
		t.Helper()
		form.showPreview()
		if page, _ := app.Pages.GetFrontPage(); page != "regression-plan-form-preview" {
			t.Fatalf("preview did not open, front page = %s", page)
		}
		content := drawRegressionScreen(app, simulation)
		for _, text := range wanted {
			if !strings.Contains(content, text) {
				t.Fatalf("preview misses %q:\n%s", text, content)
			}
		}
		for _, text := range unwanted {
			if strings.Contains(content, text) {
				t.Fatalf("preview shows stale %q:\n%s", text, content)
			}
		}
		form.closePreview()
		return content
	}

	content := assertPreview([]string{"Checkout regression", "Pay order", "Cart is full", "Open cart",
		"Order paid", "Priority: 15", l10n.Tr("tui.regression_enabled"), "Empty cart",
		l10n.Tr("tui.regression_disabled")}, nil)
	if strings.Index(content, "Pay order") > strings.Index(content, "Empty cart") {
		t.Fatalf("preview lost the case order:\n%s", content)
	}

	editor := openRegressionCaseEditor(t, form, 0)
	editor.title.SetText("Pay order v2")
	editor.preconditions.SetText("Cart is empty", true)
	editor.steps.SetText("Open cart\nPay\nCheck receipt", true)
	editor.expected.SetText("Receipt shown", true)
	editor.priority.SetText("20")
	editor.enabled.SetChecked(false)
	if err := editor.save(); err != nil {
		t.Fatal(err)
	}
	assertPreview([]string{"Pay order v2", "Cart is empty", "Check receipt", "Receipt shown",
		"Priority: 20", l10n.Tr("tui.regression_disabled")},
		[]string{"Cart is full", "Order paid", "Priority: 15"})

	form.Cases.SetCurrentItem(1)
	app.Application.SetFocus(form.Cases)
	form.inputCapture(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModCtrl))
	content = assertPreview([]string{"Empty cart", "Pay order v2"}, nil)
	if strings.Index(content, "Empty cart") > strings.Index(content, "Pay order v2") {
		t.Fatalf("preview lost the reordered cases:\n%s", content)
	}

	form.inputCapture(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone))
	content = assertPreview([]string{l10n.Tr("tui.regression_case_untitled"), "Pay order v2"}, nil)
	if strings.Index(content, l10n.Tr("tui.regression_case_untitled")) < strings.Index(content, "Pay order v2") {
		t.Fatalf("preview lost the appended case:\n%s", content)
	}

	form.Cases.SetCurrentItem(0)
	form.inputCapture(tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone))
	assertPreview([]string{"Pay order v2", l10n.Tr("tui.regression_case_untitled")}, []string{"Empty cart"})
}
