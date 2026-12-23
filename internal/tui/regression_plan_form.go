package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// RegressionPlanForm edits the regression plan header: title and description.
// Cases are managed by a dedicated editor opened from this form. Saving an
// existing plan passes the version captured when the form was opened, so a
// concurrent external change fails with a conflict instead of overwriting the
// foreign edit, and the unsaved input stays in the fields.
type RegressionPlanForm struct {
	app         *App
	Form        *tview.Form
	title       *tview.InputField
	description *tview.TextArea

	creating bool
	planID   domain.RegressionPlanID
	entityID domain.ID
	version  storage.Version
	plan     *domain.RegressionPlan
	fromPage string

	originalTitle       string
	originalDescription string
}

func (a *App) newRegressionPlanForm(creating bool) *RegressionPlanForm {
	form := &RegressionPlanForm{
		app: a, Form: tview.NewForm(),
		title: tview.NewInputField(), description: tview.NewTextArea(),
		creating: creating, fromPage: "regressions",
	}
	form.title.SetLabel(l10n.Tr("tui.title"))
	form.description.SetLabel(l10n.Tr("tui.description"))
	form.Form.AddFormItem(form.title).
		AddFormItem(form.description)
	form.Form.AddButton(a.iconText(iconSave, l10n.Tr("tui.save")), func() {
		if err := form.save(); err != nil {
			a.setError(err)
		}
	}).
		AddButton(a.iconText(iconCancel, l10n.Tr("tui.cancel")), form.requestClose)
	form.Form.SetButtonsAlign(tview.AlignCenter)
	form.Form.SetBorder(true)
	form.Form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			form.requestClose()
			return nil
		case tcell.KeyCtrlP:
			form.showPreview()
			return nil
		}
		return event
	})
	a.styleForm(form.Form)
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
	form.plan = plan
	form.version = version
	form.originalTitle = plan.Title
	form.originalDescription = plan.Description
	form.title.SetText(plan.Title)
	form.description.SetText(plan.Description, true)
	form.fromPage = "regression-plan"
	form.show(l10n.Tr("tui.regression_plan_edit", tview.Escape(plan.Title)))
	return form, nil
}

func (f *RegressionPlanForm) show(title string) {
	action := ActionEdit
	if f.creating {
		action = ActionCreate
	}
	f.Form.SetTitle(f.app.symbolTitle(iconForAction(action), title))
	f.app.activeRegressionPlanForm = f
	f.app.Pages.AddAndSwitchToPage("regression-plan-form", f.Form, true)
	f.app.Application.SetFocus(f.Form)
}

func (f *RegressionPlanForm) dirty() bool {
	return f.title.GetText() != f.originalTitle ||
		strings.TrimRight(f.description.GetText(), "\n") != f.originalDescription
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
	ctx := context.Background()
	if f.creating {
		plan, err := f.app.Service.CreateRegressionPlan(ctx, service.CreateRegressionPlanInput{
			EntityID: f.entityID, Title: title, Description: description,
		})
		if err != nil {
			return err
		}
		f.planID = plan.ID
	} else if _, err := f.app.Service.UpdateRegressionPlan(ctx, f.planID, service.UpdateRegressionPlanInput{
		Title: &title, Description: &description, ExpectedVersion: &f.version,
	}); err != nil {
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

// showPreview renders the draft plan as Markdown without YAML noise, using the
// stored cases for an existing plan. The panel re-renders on width changes so
// the first paint is not hard-wrapped at the fresh primitive width.
func (f *RegressionPlanForm) showPreview() {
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
	f.app.Application.SetFocus(f.Form)
}

func (f *RegressionPlanForm) previewMarkdown() string {
	cases := []domain.RegressionCase{}
	if f.plan != nil {
		cases = f.plan.Cases
	}
	draft := &domain.RegressionPlan{
		Title:       strings.TrimSpace(f.title.GetText()),
		Description: f.description.GetText(),
		Cases:       cases,
	}
	return regressionPlanMarkdown(draft)
}
