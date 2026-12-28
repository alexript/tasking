package tui

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// RegressionPlanForm edits the regression plan header and its ordered cases.
// Saving an existing plan passes the version captured when the form was opened:
// an external change keeps the unsaved input and warns the user, and a save
// against the stale version opens a conflict choice that either reloads the
// stored plan (losing the input) or continues editing instead of overwriting
// the foreign edit.
type RegressionPlanForm struct {
	resourceFormBase
	Cases            *tview.List
	title            *tview.InputField
	description      *scrollableTextArea
	caseHint         *tview.TextView
	previewFromCases bool

	creating bool
	planID   domain.RegressionPlanID
	entityID domain.ID
	version  storage.Version
	fromPage string
	cases    []domain.RegressionCase

	originalTitle       string
	originalDescription string
	originalCases       []domain.RegressionCase
}

func (a *App) newRegressionPlanForm(creating bool) *RegressionPlanForm {
	form := &RegressionPlanForm{
		resourceFormBase: newResourceFormBase(a),
		Cases:            tview.NewList(), title: tview.NewInputField(), description: newScrollableTextArea(a),
		caseHint: tview.NewTextView(), creating: creating, fromPage: "regressions",
		cases: []domain.RegressionCase{}, originalCases: []domain.RegressionCase{},
	}
	form.title.SetLabel(l10n.Tr("tui.title"))
	form.description.SetLabel(l10n.Tr("tui.description"))
	form.Form.AddFormItem(form.title).
		AddFormItem(form.description)
	form.addSaveCancelButtons(form.save, form.requestClose)
	form.Cases.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.regression_cases")))
	form.Cases.SetMainTextColor(a.ColorTheme.Styles.PrimaryTextColor).
		SetSelectedTextColor(a.ColorTheme.Highlight).
		SetBackgroundColor(a.ColorTheme.Styles.PrimitiveBackgroundColor)
	form.Cases.SetBorderColor(a.ColorTheme.Styles.BorderColor).SetTitleColor(a.ColorTheme.Styles.TitleColor)
	form.Cases.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		form.editCase(index)
	})
	form.caseHint.SetText(l10n.Tr("tui.regression_case_list_hint")).SetTextColor(a.ColorTheme.Muted)
	form.Layout.AddItem(form.Form, 0, 1, true).
		AddItem(form.Cases, 8, 0, true).
		AddItem(form.caseHint, 1, 0, false)
	form.Layout.SetInputCapture(form.inputCapture)
	return form
}

// ShowRegressionPlanCreate opens the creation form for a plan attached to the
// entity shown in the regression browser.
func (a *App) ShowRegressionPlanCreate(entityID domain.ID) *RegressionPlanForm {
	form := a.newRegressionPlanForm(true)
	form.entityID = entityID
	form.fromPage = "regressions"
	form.show(l10n.Tr("tui.regression_plan_create"))
	return form
}

// ShowRegressionPlanEdit opens the editing form for a stored plan, capturing
// its current version for the optimistic save.
func (a *App) ShowRegressionPlanEdit(planID domain.RegressionPlanID) (*RegressionPlanForm, error) {
	plan, err := a.Service.GetRegressionPlan(planID)
	if err != nil {
		return nil, err
	}
	version, err := a.Service.RegressionPlanVersion(planID)
	if err != nil {
		return nil, err
	}
	form := a.newRegressionPlanForm(false)
	form.planID = plan.ID
	form.entityID = plan.EntityID
	form.version = version
	form.originalTitle = plan.Title
	form.originalDescription = plan.Description
	form.cases = cloneRegressionCases(plan.Cases)
	form.originalCases = cloneRegressionCases(plan.Cases)
	form.title.SetText(plan.Title)
	form.description.SetText(plan.Description, false)
	form.refreshCases(0)
	form.fromPage = "regression-plan"
	form.show(l10n.Tr("tui.regression_plan_edit", tview.Escape(plan.Title)))
	return form, nil
}

func (f *RegressionPlanForm) show(title string) {
	action := ActionEdit
	if f.creating {
		action = ActionCreate
	}
	f.setTitle(action, title)
	f.app.activeRegressionPlanForm = f
	f.resourceFormBase.show("regression-plan-form", f.Form)
}

func (f *RegressionPlanForm) dirty() bool {
	return f.title.GetText() != f.originalTitle ||
		strings.TrimRight(f.description.GetText(), "\n") != f.originalDescription ||
		!reflect.DeepEqual(f.cases, f.originalCases)
}

func (f *RegressionPlanForm) requestClose() {
	if !f.dirty() {
		f.close()
		return
	}
	modal := tview.NewModal().SetText(l10n.Tr("tui.regression_plan_unsaved_confirm")).
		AddButtons([]string{l10n.Tr("tui.close_without_saving"), l10n.Tr("tui.cancel")})
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		f.finishClose(buttonIndex == 0)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			f.finishClose(false)
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("regression-plan-form-confirm", modal, true)
	f.app.Application.SetFocus(modal)
}

func (f *RegressionPlanForm) finishClose(confirmed bool) {
	f.app.Pages.RemovePage("regression-plan-form-confirm")
	if confirmed {
		f.close()
		return
	}
	f.app.Application.SetFocus(f.Form)
}

func (f *RegressionPlanForm) save() error {
	f.clearFieldErrors()
	title := strings.TrimSpace(f.title.GetText())
	if title == "" {
		return f.markTitleError(l10n.Tr("error.title_required"))
	}
	description := strings.TrimRight(f.description.GetText(), "\n")
	cases := cloneRegressionCases(f.cases)
	ctx := context.Background()
	if f.creating {
		plan, err := f.app.Service.CreateRegressionPlan(ctx, service.CreateRegressionPlanInput{
			EntityID: f.entityID, Title: title, Description: description, Cases: cases,
		})
		if err != nil {
			return err
		}
		f.planID = plan.ID
	} else if _, err := f.app.Service.UpdateRegressionPlan(ctx, f.planID, service.UpdateRegressionPlanInput{
		Title: &title, Description: &description, Cases: &cases, ExpectedVersion: &f.version,
	}); err != nil {
		if errors.Is(err, storage.ErrVersionConflict) {
			f.showConflict()
			return nil
		}
		return err
	}
	f.close()
	f.app.Status.SetText(l10n.Tr("tui.regression_plan_saved"))
	if browser := f.app.activeRegressions; browser != nil {
		browser.Refresh()
	}
	if !f.creating {
		f.app.refreshRegressionViewer(f.planID)
	}
	return nil
}

// showConflict explains that the stored plan moved on while the form held a
// stale version and offers to reload it, losing the unsaved input, or to keep
// editing the draft.
func (f *RegressionPlanForm) showConflict() {
	modal := tview.NewModal().SetText(l10n.Tr("tui.regression_plan_conflict_text")).
		AddButtons([]string{l10n.Tr("tui.regression_plan_conflict_reload"), l10n.Tr("tui.regression_plan_conflict_keep")})
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		f.finishConflict(buttonIndex == 0)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			f.finishConflict(false)
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("regression-plan-form-conflict", modal, true)
	f.app.Application.SetFocus(modal)
}

func (f *RegressionPlanForm) finishConflict(reload bool) {
	f.app.Pages.RemovePage("regression-plan-form-conflict")
	f.app.Application.SetFocus(f.Form)
	if !reload {
		return
	}
	if err := f.reloadStoredPlan(); err != nil {
		f.app.setError(err)
	}
}

// reloadStoredPlan replaces the draft with the stored plan and captures its
// fresh version so the next save applies against the external edit.
func (f *RegressionPlanForm) reloadStoredPlan() error {
	plan, err := f.app.Service.GetRegressionPlan(f.planID)
	if err != nil {
		return err
	}
	version, err := f.app.Service.RegressionPlanVersion(f.planID)
	if err != nil {
		return err
	}
	f.version = version
	f.originalTitle = plan.Title
	f.originalDescription = plan.Description
	f.cases = cloneRegressionCases(plan.Cases)
	f.originalCases = cloneRegressionCases(plan.Cases)
	f.title.SetText(plan.Title)
	f.description.SetText(plan.Description, false)
	f.refreshCases(0)
	f.clearFieldErrors()
	f.app.Status.SetText(l10n.Tr("tui.regression_plan_reloaded"))
	return nil
}

func cloneRegressionCases(cases []domain.RegressionCase) []domain.RegressionCase {
	clones := make([]domain.RegressionCase, len(cases))
	for index, item := range cases {
		clones[index] = *item.Clone()
	}
	return clones
}

func (f *RegressionPlanForm) selectedCase() int {
	index := f.Cases.GetCurrentItem()
	if index < 0 || index >= len(f.cases) {
		return -1
	}
	return index
}

func (f *RegressionPlanForm) refreshCases(selected int) {
	f.Cases.Clear()
	for _, item := range f.cases {
		title := item.Title
		if strings.TrimSpace(title) == "" {
			title = l10n.Tr("tui.regression_case_untitled")
		}
		state := l10n.Tr("tui.regression_enabled")
		if !item.Enabled {
			state = l10n.Tr("tui.regression_disabled")
		}
		label := fmt.Sprintf("%s · %s %d · %s", title, l10n.Tr("tui.priority_label"), item.Priority, state)
		f.Cases.AddItem(tview.Escape(label), string(item.ID), 0, nil)
	}
	if len(f.cases) == 0 {
		return
	}
	if selected < 0 || selected >= len(f.cases) {
		selected = 0
	}
	f.Cases.SetCurrentItem(selected)
}

// editCase opens the case editor for the selected case of the plan form.
func (f *RegressionPlanForm) editCase(index int) {
	if index < 0 || index >= len(f.cases) {
		return
	}
	f.app.newRegressionCaseForm(f, index).show()
}

func (f *RegressionPlanForm) addCase() error {
	id, err := domain.NewRegressionCaseID(time.Now())
	if err != nil {
		return err
	}
	f.cases = append(f.cases, domain.RegressionCase{ID: id})
	f.refreshCases(len(f.cases) - 1)
	return nil
}

func (f *RegressionPlanForm) duplicateCase(index int) error {
	if index < 0 || index >= len(f.cases) {
		return nil
	}
	id, err := domain.NewRegressionCaseID(time.Now())
	if err != nil {
		return err
	}
	copied := *f.cases[index].Clone()
	copied.ID = id
	f.cases = append(f.cases, domain.RegressionCase{})
	copy(f.cases[index+2:], f.cases[index+1:])
	f.cases[index+1] = copied
	f.refreshCases(index + 1)
	return nil
}

func (f *RegressionPlanForm) deleteCase(index int) {
	if index < 0 || index >= len(f.cases) {
		return
	}
	f.cases = append(f.cases[:index:index], f.cases[index+1:]...)
	f.refreshCases(min(index, len(f.cases)-1))
}

func (f *RegressionPlanForm) moveCase(delta int) {
	index := f.selectedCase()
	target := index + delta
	if index < 0 || target < 0 || target >= len(f.cases) {
		return
	}
	f.cases[index], f.cases[target] = f.cases[target], f.cases[index]
	f.refreshCases(target)
}

func (f *RegressionPlanForm) inputCapture(event *tcell.EventKey) *tcell.EventKey {
	focus := f.app.Application.GetFocus()
	item, button := f.Form.GetFocusedItemIndex()
	switch event.Key() {
	case tcell.KeyEscape:
		f.requestClose()
		return nil
	case tcell.KeyCtrlP:
		f.showPreview()
		return nil
	case tcell.KeyTab:
		lastButton := f.Form.GetButtonCount() - 1
		if (focus == f.Form || focus == f.Form.GetButton(lastButton)) && button == lastButton {
			f.app.Application.SetFocus(f.Cases)
			return nil
		}
		if focus == f.Cases {
			f.Form.SetFocus(0)
			f.app.Application.SetFocus(f.Form)
			return nil
		}
	case tcell.KeyBacktab:
		if focus == f.Cases {
			f.Form.SetFocus(f.Form.GetFormItemCount() + f.Form.GetButtonCount() - 1)
			f.app.Application.SetFocus(f.Form)
			return nil
		}
		if focus == f.Form && button == -1 && item == 0 {
			f.app.Application.SetFocus(f.Cases)
			return nil
		}
		if focus == f.title {
			f.app.Application.SetFocus(f.Cases)
			return nil
		}
	}
	if event.Key() == tcell.KeyRune && event.Rune() == '?' && !acceptsRuneInput(focus) {
		f.app.ShowHelp()
		return nil
	}
	if !f.caseKeysApply(focus) {
		return event
	}
	switch {
	case event.Key() == tcell.KeyRune && event.Rune() == 'n':
		if err := f.addCase(); err != nil {
			f.app.setError(err)
		}
		return nil
	case event.Key() == tcell.KeyCtrlD:
		if err := f.duplicateCase(f.selectedCase()); err != nil {
			f.app.setError(err)
		}
		return nil
	case event.Key() == tcell.KeyDelete:
		f.deleteCase(f.selectedCase())
		return nil
	case event.Key() == tcell.KeyUp && event.Modifiers()&tcell.ModCtrl != 0:
		f.moveCase(-1)
		return nil
	case event.Key() == tcell.KeyDown && event.Modifiers()&tcell.ModCtrl != 0:
		f.moveCase(1)
		return nil
	}
	return event
}

// caseKeysApply reports whether the case shortcuts (n add, Ctrl+D duplicate,
// Delete, Ctrl+Up/Down reorder) stay active for the current focus: on the
// case list, on a form button, or on any control that does not accept rune
// input. Title and Description keep their runes for typing.
func (f *RegressionPlanForm) caseKeysApply(focus tview.Primitive) bool {
	if focus == f.Cases {
		return true
	}
	if focus == f.Form {
		item, button := f.Form.GetFocusedItemIndex()
		if button >= 0 {
			return true
		}
		if item >= 0 {
			switch f.Form.GetFormItem(item).(type) {
			case *tview.InputField, *scrollableTextArea:
				return false
			}
		}
		return true
	}
	return !acceptsRuneInput(focus)
}

func (f *RegressionPlanForm) markTitleError(message string) error {
	f.title.SetLabelColor(f.app.ColorTheme.Error)
	return fmt.Errorf("%s", message)
}

func (f *RegressionPlanForm) clearFieldErrors() {
	f.title.SetLabelColor(f.app.ColorTheme.Muted)
}

func (f *RegressionPlanForm) close() {
	f.app.activeRegressionPlanForm = nil
	f.app.Pages.RemovePage("regression-plan-form-preview")
	f.app.Pages.RemovePage("regression-plan-form-confirm")
	f.app.Pages.RemovePage("regression-plan-form")
	if f.app.Pages.HasPage(f.fromPage) {
		f.app.Pages.SwitchToPage(f.fromPage)
	} else {
		f.app.Pages.SwitchToPage("main")
		f.app.Application.SetFocus(f.app.Tree)
		return
	}
	if screen := f.app.activeRegressions; screen != nil {
		if f.fromPage == "regression-plan" && screen.viewer != nil {
			f.app.Application.SetFocus(screen.viewer.TextView)
		} else {
			f.app.Application.SetFocus(screen.Table)
		}
	}
}

// showPreview renders the draft plan as Markdown without YAML noise. The panel
// re-renders on width changes so the first paint is not hard-wrapped at the
// fresh primitive width.
func (f *RegressionPlanForm) showPreview() {
	f.previewFromCases = f.app.Application.GetFocus() == f.Cases
	view := tview.NewTextView().SetWrap(true).SetDynamicColors(true)
	view.SetBorder(true).SetTitle(f.app.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.resource_preview")))
	panel := &detailsPanel{TextView: view}
	panel.onResize = func() {
		view.SetText(renderMarkdown(f.previewMarkdown(), textViewWidth(view), f.app.ColorTheme))
	}
	panel.SetText(renderMarkdown(f.previewMarkdown(), textViewWidth(view), f.app.ColorTheme))
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyCtrlP {
			f.closePreview()
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("regression-plan-form-preview", panel, true)
	f.app.Application.SetFocus(view)
}

func (f *RegressionPlanForm) closePreview() {
	f.app.Pages.RemovePage("regression-plan-form-preview")
	f.app.Pages.SwitchToPage("regression-plan-form")
	if f.previewFromCases {
		f.app.Application.SetFocus(f.Cases)
		return
	}
	f.app.Application.SetFocus(f.Form)
}

func (f *RegressionPlanForm) previewMarkdown() string {
	draft := &domain.RegressionPlan{
		Title:       strings.TrimSpace(f.title.GetText()),
		Description: f.description.GetText(),
		Cases:       f.cases,
	}
	return regressionPlanMarkdown(draft)
}
