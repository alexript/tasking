package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// RegressionCaseForm edits one regression case of the plan form: title,
// preconditions, multiline steps, expected result, priority, and the enabled
// flag. Saving writes the edited case back into the owning plan form's case
// list; cancelling leaves the plan form input untouched.
type RegressionCaseForm struct {
	app    *App
	plan   *RegressionPlanForm
	Form   *focusedForm
	Layout *tview.Flex
	hint   *tview.TextView
	index  int

	title         *tview.InputField
	preconditions *scrollableTextArea
	steps         *scrollableTextArea
	expected      *scrollableTextArea
	priority      *tview.InputField
	enabled       *tview.Checkbox
}

func (a *App) newRegressionCaseForm(plan *RegressionPlanForm, index int) *RegressionCaseForm {
	form := &RegressionCaseForm{
		app: a, plan: plan, Form: newFocusedForm(a), Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		hint: tview.NewTextView(), index: index,
		title: tview.NewInputField(), preconditions: newScrollableTextArea(a), steps: newScrollableTextArea(a),
		expected: newScrollableTextArea(a), priority: tview.NewInputField(), enabled: tview.NewCheckbox(),
	}
	form.title.SetLabel(l10n.Tr("tui.title")).SetFieldWidth(40)
	form.preconditions.SetLabel(l10n.Tr("tui.regression_preconditions"))
	form.steps.SetLabel(l10n.Tr("tui.regression_steps")).SetSize(5, 0)
	form.expected.SetLabel(l10n.Tr("tui.regression_expected"))
	form.priority.SetLabel(l10n.Tr("tui.priority") + " ").SetFieldWidth(8)
	form.enabled.SetLabel(l10n.Tr("tui.regression_case_enabled"))
	form.Form.AddFormItem(form.title).
		AddFormItem(form.preconditions).
		AddFormItem(form.steps).
		AddFormItem(form.expected).
		AddFormItem(form.priority).
		AddFormItem(form.enabled)
	form.Form.AddButton(a.iconText(iconSave, l10n.Tr("tui.save")), func() {
		if err := form.save(); err != nil {
			a.setError(err)
		}
	}).
		AddButton(a.iconText(iconCancel, l10n.Tr("tui.cancel")), form.close)
	form.Form.SetButtonsAlign(tview.AlignCenter)
	form.Form.SetBorder(true)
	form.Form.SetTitle(a.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.regression_case_edit")))
	form.hint.SetText(l10n.Tr("tui.regression_case_form_hint")).SetTextColor(a.ColorTheme.Muted)
	form.Layout.AddItem(form.Form, 0, 1, true).
		AddItem(form.hint, 1, 0, false)
	form.Layout.SetInputCapture(form.inputCapture)
	return form
}

// show loads the selected case into the fields and opens the editor over the
// plan form.
func (f *RegressionCaseForm) show() {
	item := f.plan.cases[f.index]
	f.title.SetText(item.Title)
	f.preconditions.SetText(item.Preconditions, false)
	// The steps field keeps its top visible: with the cursor at the end tview
	// scrolls the last line to the top, hiding earlier numbered steps.
	f.steps.SetText(strings.Join(item.Steps, "\n"), false)
	f.expected.SetText(item.Expected, false)
	if item.Priority == 0 {
		f.priority.SetText("")
	} else {
		f.priority.SetText(strconv.FormatInt(item.Priority, 10))
	}
	f.enabled.SetChecked(item.Enabled)
	f.app.activeRegressionCaseForm = f
	f.app.Pages.AddAndSwitchToPage("regression-case-form", f.Layout, true)
	f.app.Application.SetFocus(f.Form)
}

func (f *RegressionCaseForm) inputCapture(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyEscape {
		f.close()
		return nil
	}
	if event.Key() == tcell.KeyRune && event.Rune() == '?' && !acceptsRuneInput(f.app.Application.GetFocus()) {
		f.app.ShowHelp()
		return nil
	}
	return event
}

func (f *RegressionCaseForm) save() error {
	f.clearFieldErrors()
	title := strings.TrimSpace(f.title.GetText())
	priority := int64(0)
	if text := strings.TrimSpace(f.priority.GetText()); text != "" {
		value, err := strconv.ParseInt(text, 10, 64)
		if err != nil || value < 0 {
			return f.markError(f.priority, l10n.Tr("error.priority_nonnegative"))
		}
		priority = value
	}
	steps := caseSteps(f.steps.GetText())
	preconditions := strings.TrimRight(f.preconditions.GetText(), "\n")
	expected := strings.TrimRight(f.expected.GetText(), "\n")
	if f.enabled.IsChecked() {
		if title == "" {
			return f.markError(f.title, l10n.Tr("tui.regression_case_title_required"))
		}
		if strings.TrimSpace(expected) == "" {
			return f.markError(f.expected, l10n.Tr("tui.regression_case_expected_required"))
		}
		if len(steps) == 0 {
			return f.markError(f.steps, l10n.Tr("tui.regression_case_steps_required"))
		}
	}
	updated := f.plan.cases[f.index]
	updated.Title = title
	updated.Preconditions = preconditions
	updated.Steps = steps
	updated.Expected = expected
	updated.Priority = priority
	updated.Enabled = f.enabled.IsChecked()
	f.plan.cases[f.index] = updated
	f.plan.refreshCases(f.index)
	f.close()
	return nil
}

// caseSteps splits the multiline steps field into trimmed non-blank steps.
func caseSteps(text string) []string {
	steps := []string{}
	for _, line := range strings.Split(text, "\n") {
		if step := strings.TrimSpace(line); step != "" {
			steps = append(steps, step)
		}
	}
	return steps
}

func (f *RegressionCaseForm) markError(item tview.FormItem, message string) error {
	f.Form.SetFieldError(item, true)
	colorizeLabel(item, f.app.ColorTheme.Error)
	return fmt.Errorf("%s", message)
}

// colorizeLabel tints a form item's label; TextArea styles its label with a
// full tcell.Style while the other widgets expose a dedicated setter.
func colorizeLabel(item tview.FormItem, color tcell.Color) {
	switch field := item.(type) {
	case *tview.InputField:
		field.SetLabelColor(color)
	case *scrollableTextArea:
		field.SetLabelStyle(tcell.StyleDefault.Foreground(color))
	case *tview.Checkbox:
		field.SetLabelColor(color)
	}
}

func (f *RegressionCaseForm) clearFieldErrors() {
	f.Form.ClearFieldErrors()
	for _, item := range []tview.FormItem{f.title, f.preconditions, f.steps, f.expected, f.priority, f.enabled} {
		colorizeLabel(item, f.app.ColorTheme.Muted)
	}
}

// close returns to the plan form without touching its input and refocuses the
// case list the editor was opened from.
func (f *RegressionCaseForm) close() {
	f.app.activeRegressionCaseForm = nil
	f.app.Pages.RemovePage("regression-case-form")
	f.app.Pages.SwitchToPage("regression-plan-form")
	f.app.Application.SetFocus(f.plan.Cases)
}
