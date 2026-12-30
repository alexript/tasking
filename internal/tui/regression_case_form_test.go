package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
)

func newRegressionCaseTestApp(t *testing.T) (*App, *domain.RegressionPlan) {
	t.Helper()
	app, task := newTestApp(t)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Checkout regression", Description: "Before release",
		Cases: []domain.RegressionCase{
			{Title: "Pay order", Preconditions: "Cart is full", Steps: []string{"Open cart", "Pay"}, Expected: "Order paid", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return app, plan
}

func openRegressionCaseEditor(t *testing.T, plan *RegressionPlanForm, index int) *RegressionCaseForm {
	t.Helper()
	plan.Cases.SetCurrentItem(index)
	app := plan.app
	app.Application.SetFocus(plan.Cases)
	plan.Cases.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), nil)
	editor := app.activeRegressionCaseForm
	if editor == nil {
		t.Fatal("Enter did not open the case editor")
	}
	return editor
}

func TestRegressionCaseFormEditAndSave(t *testing.T) {
	app, plan := newRegressionCaseTestApp(t)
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

	if page, _ := app.Pages.GetFrontPage(); page != "regression-plan-form" {
		t.Fatalf("front page = %s", page)
	}
	if strings.Contains(app.Actions.HintsFor(app.frontPage()), "Enter "+l10n.Tr("action.regression_case_edit")) {
		t.Fatalf("case edit hint shown while title field focused: %q", app.Actions.HintsFor(app.frontPage()))
	}
	app.Application.SetFocus(form.Cases)
	if !strings.Contains(app.Actions.HintsFor(app.frontPage()), "Enter "+l10n.Tr("action.regression_case_edit")) {
		t.Fatalf("case list hints miss the case edit binding: %q", app.Actions.HintsFor(app.frontPage()))
	}

	editor := openRegressionCaseEditor(t, form, 0)
	if app.activeRegressionPlanForm != form {
		t.Fatal("case editor lost the owning plan form")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "regression-case-form" {
		t.Fatalf("front page = %s", page)
	}
	if strings.Contains(app.Actions.HintsFor(app.mode), "Enter "+l10n.Tr("action.regression_case_edit")) {
		t.Fatal("case edit binding stayed visible behind the editor")
	}
	if editor.title.GetText() != "Pay order" || editor.preconditions.GetText() != "Cart is full" ||
		editor.steps.GetText() != "Open cart\nPay" || editor.expected.GetText() != "Order paid" ||
		editor.priority.GetText() != "" || !editor.enabled.IsChecked() {
		t.Fatalf("editor prefill = %q / %q / %q / %q / %q / %v", editor.title.GetText(),
			editor.preconditions.GetText(), editor.steps.GetText(), editor.expected.GetText(),
			editor.priority.GetText(), editor.enabled.IsChecked())
	}
	content := drawRegressionScreen(app, simulation)
	for _, wanted := range []string{"Pay order", "Cart is full", "Open cart", "Order paid",
		l10n.Tr("tui.regression_case_edit"), l10n.Tr("tui.regression_case_enabled"),
		l10n.Tr("tui.regression_case_form_hint")} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("case editor misses %q:\n%s", wanted, content)
		}
	}

	editor.title.SetText("Pay order v2")
	editor.preconditions.SetText("Cart is full", true)
	editor.steps.SetText("Open cart\n\nPay\n", true)
	editor.expected.SetText("Order paid", true)
	editor.priority.SetText("15")
	if err := editor.save(); err != nil {
		t.Fatal(err)
	}
	if app.activeRegressionCaseForm != nil {
		t.Fatal("editor stayed open after save")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "regression-plan-form" {
		t.Fatalf("front page after save = %s", page)
	}
	if focus := app.Application.GetFocus(); focus != form.Cases {
		t.Fatalf("focus after save = %T", focus)
	}
	edited := form.cases[0]
	if edited.Title != "Pay order v2" || edited.Preconditions != "Cart is full" ||
		len(edited.Steps) != 2 || edited.Steps[0] != "Open cart" || edited.Steps[1] != "Pay" ||
		edited.Expected != "Order paid" || edited.Priority != 15 || !edited.Enabled {
		t.Fatalf("edited case = %+v", edited)
	}
	if edited.ID != plan.Cases[0].ID {
		t.Fatal("save changed the case ID")
	}
	if label, _ := form.Cases.GetItemText(0); !strings.Contains(label, "Pay order v2") {
		t.Fatalf("case row after save = %q", label)
	}
	stored, err := app.Service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Cases[0].Title != "Pay order" {
		t.Fatalf("case editor persisted the draft: %+v", stored.Cases)
	}
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	stored, err = app.Service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Cases[0].Title != "Pay order v2" || stored.Cases[0].Priority != 15 ||
		len(stored.Cases[0].Steps) != 2 {
		t.Fatalf("plan save lost the case edit: %+v", stored.Cases)
	}
}

func TestRegressionCaseFormFieldErrors(t *testing.T) {
	app, plan := newRegressionCaseTestApp(t)
	form, err := app.ShowRegressionPlanEdit(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	editor := openRegressionCaseEditor(t, form, 0)
	editor.title.SetText("  ")
	editor.expected.SetText("", true)
	editor.steps.SetText("\n  \n", true)

	if saveErr := editor.save(); saveErr == nil || saveErr.Error() != l10n.Tr("tui.regression_case_title_required") {
		t.Fatalf("title error = %v", saveErr)
	}
	if foreground, _, _ := editor.title.GetLabelStyle().Decompose(); foreground != app.ColorTheme.Error {
		t.Fatalf("title label color = %v", foreground)
	}
	if app.activeRegressionCaseForm != editor {
		t.Fatal("editor closed on a validation error")
	}

	editor.title.SetText("Pay order")
	if saveErr := editor.save(); saveErr == nil || saveErr.Error() != l10n.Tr("tui.regression_case_expected_required") {
		t.Fatalf("expected error = %v", saveErr)
	}
	if foreground, _, _ := editor.expected.GetLabelStyle().Decompose(); foreground != app.ColorTheme.Error {
		t.Fatalf("expected label color = %v", foreground)
	}

	editor.expected.SetText("Order paid", true)
	if saveErr := editor.save(); saveErr == nil || saveErr.Error() != l10n.Tr("tui.regression_case_steps_required") {
		t.Fatalf("steps error = %v", saveErr)
	}
	if foreground, _, _ := editor.steps.GetLabelStyle().Decompose(); foreground != app.ColorTheme.Error {
		t.Fatalf("steps label color = %v", foreground)
	}

	editor.steps.SetText("Open cart\nPay", true)
	if err := editor.save(); err != nil {
		t.Fatal(err)
	}

	editor = openRegressionCaseEditor(t, form, 0)
	editor.priority.SetText("abc")
	if saveErr := editor.save(); saveErr == nil || saveErr.Error() != l10n.Tr("error.priority_nonnegative") {
		t.Fatalf("priority error = %v", saveErr)
	}
	if foreground, _, _ := editor.priority.GetLabelStyle().Decompose(); foreground != app.ColorTheme.Error {
		t.Fatalf("priority label color = %v", foreground)
	}
	editor.priority.SetText("-5")
	if saveErr := editor.save(); saveErr == nil || saveErr.Error() != l10n.Tr("error.priority_nonnegative") {
		t.Fatalf("negative priority error = %v", saveErr)
	}
	editor.priority.SetText("7")
	if err := editor.save(); err != nil {
		t.Fatal(err)
	}
	if form.cases[0].Priority != 7 {
		t.Fatalf("saved priority = %d", form.cases[0].Priority)
	}

	editor = openRegressionCaseEditor(t, form, 0)
	editor.title.SetText("")
	editor.expected.SetText("", true)
	editor.steps.SetText("", true)
	editor.enabled.SetChecked(false)
	if err := editor.save(); err != nil {
		t.Fatalf("disabled case rejected empty fields: %v", err)
	}
	disabled := form.cases[0]
	if disabled.Enabled || disabled.Title != "" || disabled.Priority != 7 {
		t.Fatalf("disabled case = %+v", disabled)
	}
	if label, _ := form.Cases.GetItemText(0); !strings.Contains(label, l10n.Tr("tui.regression_disabled")) {
		t.Fatalf("disabled case row = %q", label)
	}
}

func TestRegressionCaseFormCancelKeepsPlanInput(t *testing.T) {
	app, plan := newRegressionCaseTestApp(t)
	form, err := app.ShowRegressionPlanEdit(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	form.title.SetText("Renamed plan")
	if !form.dirty() {
		t.Fatal("plan form is not dirty after renaming")
	}
	editor := openRegressionCaseEditor(t, form, 0)
	editor.title.SetText("Changed title")
	editor.steps.SetText("New step", true)
	if event := editor.inputCapture(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)); event != nil {
		t.Fatal("Esc was not consumed by the case editor")
	}
	if app.activeRegressionCaseForm != nil {
		t.Fatal("editor stayed open after cancel")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "regression-plan-form" {
		t.Fatalf("front page after cancel = %s", page)
	}
	if focus := app.Application.GetFocus(); focus != form.Cases {
		t.Fatalf("focus after cancel = %T", focus)
	}
	if form.cases[0].Title != "Pay order" || len(form.cases[0].Steps) != 2 {
		t.Fatalf("cancel changed the case: %+v", form.cases[0])
	}
	if form.title.GetText() != "Renamed plan" {
		t.Fatalf("cancel lost the plan input: %q", form.title.GetText())
	}
	if !form.dirty() {
		t.Fatal("cancel cleared the plan form dirty state")
	}

	form.requestClose()
	if !app.Pages.HasPage("regression-plan-form-confirm") {
		t.Fatal("unsaved confirmation did not open")
	}
	form.finishClose(false)
	if app.activeRegressionPlanForm != form {
		t.Fatal("cancelling the confirmation lost the form")
	}
	if form.title.GetText() != "Renamed plan" {
		t.Fatal("confirmation cancel lost the plan input")
	}
}
