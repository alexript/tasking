package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionRegressions ActionID = "regression.list"

// Screen binding IDs of the regression screens. The screens consume these
// keys through their own input captures; the registry only surfaces them in
// hints and help while the owning page is front.
const (
	ActionRegressionPlanNew       ActionID = "regression.plan.new"
	ActionRegressionPlanOpen      ActionID = "regression.plan.open"
	ActionRegressionPlanDelete    ActionID = "regression.plan.delete"
	ActionRegressionPlanRestore   ActionID = "regression.plan.restore"
	ActionRegressionPlanEdit      ActionID = "regression.plan.edit"
	ActionRegressionPlanRun       ActionID = "regression.plan.run"
	ActionRegressionPlanHistory   ActionID = "regression.plan.history"
	ActionRegressionPlanPreview   ActionID = "regression.plan.preview"
	ActionRegressionIncludeDelete ActionID = "regression.plan.include-deleted"
	ActionRegressionScreenClose   ActionID = "regression.screen.close"
	ActionRegressionRunStatus     ActionID = "regression.run.status"
	ActionRegressionRunNext       ActionID = "regression.run.next"
	ActionRegressionRunBack       ActionID = "regression.run.back"
	ActionRegressionRunRecord     ActionID = "regression.run.record"
	ActionRegressionCaseAdd       ActionID = "regression.case.add"
	ActionRegressionCaseEdit      ActionID = "regression.case.edit"
	ActionRegressionCaseDuplicate ActionID = "regression.case.duplicate"
	ActionRegressionCaseDelete    ActionID = "regression.case.delete"
	ActionRegressionCaseReorder   ActionID = "regression.case.reorder"
	ActionRegressionFocusToggle   ActionID = "regression.focus_toggle"
	ActionRegressionTabFocus      ActionID = "regression.tab_focus"
	ActionRegressionPrevCase      ActionID = "regression.prev_case"
	ActionRegressionHelp          ActionID = "regression.help"
	ActionRegressionHistoryOpen   ActionID = "regression.history_open"
	ActionRegressionHistoryClose  ActionID = "regression.history_close"
	ActionRegressionPreviewClose  ActionID = "regression.preview_close"
)

// regressionTitleMaxWidth caps plan and case title cells so narrow panels keep
// all columns visible; full titles remain readable in the preview and viewer.
const regressionTitleMaxWidth = 30

type RegressionPlansScreen struct {
	app            *App
	entityID       domain.ID
	Layout         *tview.Flex
	Table          *MouseTable
	Preview        *detailsPanel
	plans          []*domain.RegressionPlan
	row            int
	includeDeleted bool
	viewer         *detailsPanel
	viewerPlan     *domain.RegressionPlan
}

func (a *App) registerRegressionsAction() {
	if err := a.Actions.Register(Action{ID: ActionRegressions, Label: l10n.Tr("action.regressions"), Keys: []KeyBinding{runeBinding('g')}, Run: func() {
		if a.selected == "" {
			return
		}
		entity, err := a.Service.Get(a.selected)
		if err != nil || !entity.Kind.CanHaveRelations() {
			a.Status.SetText(l10n.Tr("tui.regression_unavailable_kind"))
			return
		}
		a.ShowRegressionPlans(a.selected)
	}}); err != nil {
		panic(err)
	}
	if err := a.Actions.RegisterScreenBindings(regressionScreenBindings(a)); err != nil {
		panic(err)
	}
}

// regressionScreenBindings describes the keys each regression screen owns.
// Pages scopes every binding to its front page, and viewer bindings hide
// themselves while the shown plan is soft-deleted.
func regressionScreenBindings(a *App) []ScreenBinding {
	always := func() bool { return true }
	viewer := func() bool { return a.mode == "regression-plan" && !a.regressionViewerDeleted() }
	deletedViewer := func() bool { return a.mode == "regression-plan" && a.regressionViewerDeleted() }
	browserOrViewer := func() bool { return a.mode == "regressions" || viewer() }
	editableRun := func() bool {
		return a.mode == "regression-run" && !a.regressionRunReadOnly() && a.activeRegressionRun != nil && a.activeRegressionRun.Cases.HasFocus()
	}
	form := func() bool { return a.mode == "regression-plan-form" }
	caseList := func() bool {
		return form() && a.activeRegressionPlanForm != nil && a.activeRegressionPlanForm.Cases.HasFocus()
	}
	helpAvailable := func() bool {
		switch a.mode {
		case "regression-plan-form":
			f := a.activeRegressionPlanForm
			return f == nil || (!f.title.HasFocus() && !f.description.HasFocus() && !anyDropDownOpen(f.Form))
		case "regression-case-form":
			f := a.activeRegressionCaseForm
			return f == nil || (!f.title.HasFocus() && !f.preconditions.HasFocus() && !f.steps.HasFocus() && !f.expected.HasFocus() && !f.priority.HasFocus())
		case "regression-run":
			return a.activeRegressionRun == nil || !a.activeRegressionRun.note.HasFocus()
		}
		return true
	}
	return []ScreenBinding{
		{ID: ActionRegressionPlanNew, Label: l10n.Tr("action.regression_plan_new"), Keys: []KeyBinding{{Key: tcell.KeyInsert}}, Pages: []string{"regressions"}, Available: always},
		{ID: ActionRegressionPlanOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"regressions"}, Available: func() bool {
			return a.activeRegressions != nil && a.activeRegressions.Table.HasFocus()
		}},
		{ID: ActionRegressionIncludeDelete, Label: l10n.Tr("action.regression_include_deleted"), Keys: []KeyBinding{runeBinding('v')}, Pages: []string{"regressions"}, Available: always},
		{ID: ActionRegressionScreenClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"regressions", "regression-plan", "regression-plan-form"}, Available: always},
		{ID: ActionRegressionPlanDelete, Label: l10n.Tr("action.regression_plan_delete"), Keys: []KeyBinding{{Key: tcell.KeyDelete}}, Pages: []string{"regressions", "regression-plan"}, Available: browserOrViewer},
		{ID: ActionRegressionPlanRestore, Label: l10n.Tr("action.restore"), Keys: []KeyBinding{runeBinding('u')}, Pages: []string{"regressions", "regression-plan"}, Available: func() bool { return a.mode == "regressions" || deletedViewer() }},
		{ID: ActionRegressionPlanEdit, Label: l10n.Tr("action.edit"), Keys: []KeyBinding{runeBinding('e')}, Pages: []string{"regression-plan"}, Available: viewer},
		{ID: ActionRegressionPlanRun, Label: l10n.Tr("action.regression_run"), Keys: []KeyBinding{runeBinding('r')}, Pages: []string{"regression-plan"}, Available: viewer},
		{ID: ActionRegressionPlanHistory, Label: l10n.Tr("action.regression_plan_history"), Keys: []KeyBinding{runeBinding('h')}, Pages: []string{"regression-plan"}, Available: always},
		{ID: ActionRegressionRunStatus, Label: l10n.Tr("action.regression_run_status"), Keys: []KeyBinding{runeBinding('p'), runeBinding('f'), runeBinding('b'), runeBinding('s')}, Pages: []string{"regression-run"}, Available: editableRun},
		{ID: ActionRegressionRunNext, Label: l10n.Tr("action.regression_run_next"), Keys: []KeyBinding{runeBinding('n')}, Pages: []string{"regression-run"}, Available: func() bool {
			return a.mode == "regression-run" && a.activeRegressionRun != nil && a.activeRegressionRun.Cases.HasFocus()
		}},
		{ID: ActionRegressionRunBack, Label: l10n.Tr("action.back"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"regression-run", "regression-run-summary"}, Available: always},
		{ID: ActionRegressionRunRecord, Label: l10n.Tr("action.regression_run_record"), Keys: []KeyBinding{{Key: tcell.KeyCtrlS}}, Pages: []string{"regression-run-summary"}, Available: always},
		{ID: ActionRegressionCaseAdd, Label: l10n.Tr("action.regression_case_add"), Keys: []KeyBinding{runeBinding('n')}, Pages: []string{"regression-plan-form"}, Available: caseList},
		{ID: ActionRegressionCaseEdit, Label: l10n.Tr("action.regression_case_edit"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"regression-plan-form"}, Available: caseList},
		{ID: ActionRegressionCaseDuplicate, Label: l10n.Tr("action.regression_case_duplicate"), Keys: []KeyBinding{{Key: tcell.KeyCtrlD}}, Pages: []string{"regression-plan-form"}, Available: caseList},
		{ID: ActionRegressionCaseDelete, Label: l10n.Tr("action.regression_case_delete"), Keys: []KeyBinding{{Key: tcell.KeyDelete}}, Pages: []string{"regression-plan-form"}, Available: caseList},
		{ID: ActionRegressionCaseReorder, Label: l10n.Tr("action.regression_case_reorder"), Keys: []KeyBinding{{Key: tcell.KeyUp, Mod: tcell.ModCtrl}, {Key: tcell.KeyDown, Mod: tcell.ModCtrl}}, Pages: []string{"regression-plan-form"}, Available: caseList},
		{ID: ActionRegressionPlanPreview, Label: l10n.Tr("action.regression_plan_preview"), Keys: []KeyBinding{{Key: tcell.KeyCtrlP}}, Pages: []string{"regression-plan-form"}, Available: form},

		{ID: ActionRegressionFocusToggle, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}, {Key: tcell.KeyBacktab}}, Pages: []string{"regressions", "regression-plan-form"}, Available: always},
		{ID: ActionRegressionTabFocus, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}}, Pages: []string{"regression-run"}, Available: always},
		{ID: ActionRegressionPrevCase, Label: l10n.Tr("action.previous"), Keys: []KeyBinding{{Key: tcell.KeyBacktab}}, Pages: []string{"regression-run"}, Available: always},
		{ID: ActionRegressionHelp, Label: l10n.Tr("action.help"), Keys: []KeyBinding{runeBinding('?')}, Pages: []string{"regressions", "regression-plan", "regression-plan-form", "regression-case-form", "regression-run", "regression-run-history", "regression-run-detail"}, Available: helpAvailable},
		{ID: ActionRegressionHistoryOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"regression-run-history"}, Available: always},
		{ID: ActionRegressionHistoryClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"regression-run-history", "regression-run-detail"}, Available: always},
		{ID: ActionRegressionPreviewClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}, {Key: tcell.KeyCtrlP}}, Pages: []string{"regression-plan-form-preview"}, Available: always},
	}
}

func (a *App) ShowRegressionPlans(entityID domain.ID) *RegressionPlansScreen {
	preview := tview.NewTextView()
	preview.SetWrap(true)
	preview.SetDynamicColors(true)
	preview.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.preview")))
	screen := &RegressionPlansScreen{
		app: a, entityID: entityID, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Table: NewMouseTable(), Preview: &detailsPanel{TextView: preview},
	}
	screen.Preview.onResize = func() {
		if screen.row > 0 {
			screen.preview(screen.row)
		}
	}
	screen.Table.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.regressions")))
	screen.Table.SetSelectable(true, true).SetFixed(1, 0)
	screen.Table.SetSelectionChangedFunc(func(row, _ int) { screen.preview(row) })
	screen.Table.SetSelectedFunc(func(row, _ int) { screen.OpenPlan(row) })
	body := tview.NewFlex().AddItem(screen.Table, 0, 2, true).AddItem(screen.Preview, 0, 1, false)
	screen.Layout.AddItem(body, 0, 1, true)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			screen.Close()
			return nil
		case tcell.KeyInsert:
			screen.CreatePlan()
			return nil
		case tcell.KeyTab, tcell.KeyBacktab:
			if screen.app.Application.GetFocus() == screen.Preview.TextView {
				screen.app.Application.SetFocus(screen.Table)
			} else {
				screen.app.Application.SetFocus(screen.Preview.TextView)
			}
			return nil
		case tcell.KeyDelete:
			if plan := screen.selectedPlan(); plan != nil {
				screen.requestDeletePlan(plan.ID)
			}
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'v':
				screen.toggleIncludeDeleted()
				return nil
			case 'u':
				screen.restoreSelectedPlan()
				return nil
			case '?':
				screen.app.ShowHelp()
				return nil
			}
		}
		return event
	})
	a.activeRegressions = screen
	a.Pages.AddAndSwitchToPage("regressions", screen.Layout, true)
	a.Application.SetFocus(screen.Table)
	screen.Refresh()
	return screen
}

func (s *RegressionPlansScreen) Refresh() {
	selected := s.selectedPlan()
	s.plans = s.app.Service.ListRegressionPlans(s.entityID, s.includeDeleted)
	s.Table.Clear()
	for column, title := range []string{l10n.Tr("tui.title"), l10n.Tr("tui.regression_cases"), l10n.Tr("tui.regression_outcome"), l10n.Tr("tui.regression_updated")} {
		s.Table.SetCell(0, column, tview.NewTableCell(strings.TrimSpace(title)).SetTextColor(s.app.ColorTheme.Highlight).SetSelectable(false))
	}
	for index, plan := range s.plans {
		row := index + 1
		title := tview.Escape(plan.Title)
		if plan.DeletedAt != nil {
			title += " " + semanticText("["+l10n.Tr("tui.regression_plan_deleted")+"]", s.app.ColorTheme.Muted)
		}
		s.Table.SetCell(row, 0, tview.NewTableCell(title).SetMaxWidth(regressionTitleMaxWidth))
		s.Table.SetCellSimple(row, 1, fmt.Sprintf("%d", len(plan.Cases)))
		s.Table.SetCellSimple(row, 2, s.outcome(plan))
		s.Table.SetCellSimple(row, 3, plan.UpdatedAt.UTC().Format("2006-01-02 15:04"))
	}
	if len(s.plans) == 0 {
		s.Table.SetCell(1, 0, tview.NewTableCell(l10n.Tr("tui.no_regression_plans")).SetSelectable(false))
		s.row = 0
		s.Preview.SetText(l10n.Tr("tui.no_regression_plans"))
		return
	}
	row := 1
	if selected != nil {
		if index := s.planIndex(selected.ID); index >= 0 {
			row = index + 1
		}
	}
	s.Table.Select(row, 0)
	s.preview(row)
}

// selectedPlan returns the plan behind the current table selection, or nil
// when the selection points outside the plan list.
func (s *RegressionPlansScreen) selectedPlan() *domain.RegressionPlan {
	index := s.row - 1
	if index < 0 || index >= len(s.plans) {
		return nil
	}
	return s.plans[index]
}

// planIndex returns the list position of the plan with the given ID, or -1.
func (s *RegressionPlansScreen) planIndex(id domain.RegressionPlanID) int {
	for index, plan := range s.plans {
		if plan.ID == id {
			return index
		}
	}
	return -1
}

func (s *RegressionPlansScreen) outcome(plan *domain.RegressionPlan) string {
	run, ok := s.app.Service.LatestRegressionRun(plan.ID)
	if !ok {
		return l10n.Tr("tui.regression_not_run")
	}
	_, status := service.SummarizeRegressionRun(run)
	return regressionStatusLabel(status)
}

func regressionStatusLabel(status domain.RegressionRunStatus) string {
	switch status {
	case domain.RunStatusPass:
		return l10n.Tr("tui.regression_status_pass")
	case domain.RunStatusFail:
		return l10n.Tr("tui.regression_status_fail")
	case domain.RunStatusBlocked:
		return l10n.Tr("tui.regression_status_blocked")
	case domain.RunStatusSkipped:
		return l10n.Tr("tui.regression_status_skipped")
	default:
		return l10n.Tr("tui.regression_not_run")
	}
}

// regressionStatusColor maps a run status to a semantic theme color for the
// run screen and future history views.
func (a *App) regressionStatusColor(status domain.RegressionRunStatus, enabled bool) tcell.Color {
	if !enabled {
		return a.ColorTheme.Muted
	}
	switch status {
	case domain.RunStatusPass:
		return a.ColorTheme.Accent
	case domain.RunStatusFail:
		return a.ColorTheme.Error
	case domain.RunStatusBlocked:
		return a.ColorTheme.Highlight
	default:
		return a.ColorTheme.Muted
	}
}

func (s *RegressionPlansScreen) preview(row int) {
	s.row = row
	index := row - 1
	if index < 0 || index >= len(s.plans) {
		s.Preview.SetText("")
		return
	}
	plan := s.plans[index]
	var details strings.Builder
	if plan.DeletedAt != nil {
		fmt.Fprintf(&details, "%s\n\n", semanticText(l10n.Tr("tui.regression_plan_deleted_banner"), s.app.ColorTheme.Error))
	}
	fmt.Fprintf(&details, "%s\n\n", tview.Escape(plan.Title))
	fmt.Fprintf(&details, "%s %s\n", l10n.Tr("tui.id"), plan.ID)
	fmt.Fprintf(&details, "%s %d\n", strings.TrimSpace(l10n.Tr("tui.regression_cases")), len(plan.Cases))
	if run, ok := s.app.Service.LatestRegressionRun(plan.ID); ok {
		counts, status := service.SummarizeRegressionRun(run)
		fmt.Fprintf(&details, "%s %s\n", l10n.Tr("tui.regression_outcome"), regressionStatusLabel(status))
		fmt.Fprintf(&details, "%s %d · %s %d · %s %d · %s %d · %s %d\n",
			l10n.Tr("tui.regression_status_pass"), counts.Pass,
			l10n.Tr("tui.regression_status_fail"), counts.Fail,
			l10n.Tr("tui.regression_status_blocked"), counts.Blocked,
			l10n.Tr("tui.regression_status_skipped"), counts.Skipped,
			l10n.Tr("tui.regression_not_run"), counts.NotRun)
	} else {
		fmt.Fprintf(&details, "%s %s\n", l10n.Tr("tui.regression_outcome"), l10n.Tr("tui.regression_not_run"))
	}
	fmt.Fprintf(&details, "%s %s\n\n", l10n.Tr("tui.regression_updated"), plan.UpdatedAt.UTC().Format("2006-01-02 15:04"))
	details.WriteString(renderMarkdown(plan.Description, textViewWidth(s.Preview.TextView), s.app.ColorTheme))
	s.Preview.SetText(details.String())
}

func (s *RegressionPlansScreen) OpenPlan(row int) *detailsPanel {
	index := row - 1
	if index < 0 || index >= len(s.plans) {
		return nil
	}
	plan := s.plans[index]
	view := tview.NewTextView()
	view.SetWrap(true)
	view.SetDynamicColors(true)
	view.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.regression_plan", tview.Escape(plan.Title))))
	panel := &detailsPanel{TextView: view}
	panel.onResize = func() {
		if s.viewerPlan != nil {
			view.SetText(s.app.regressionViewerText(s.viewerPlan, textViewWidth(view)))
		}
	}
	panel.SetText(s.app.regressionViewerText(plan, textViewWidth(view)))
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			s.app.closeRegressionPlan()
			return nil
		case tcell.KeyDelete:
			if s.viewerPlan != nil {
				s.requestDeletePlan(s.viewerPlan.ID)
			}
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'e':
				if s.viewerDeleted() {
					s.app.setError(fmt.Errorf("%s", l10n.Tr("tui.regression_plan_deleted_reject")))
					return nil
				}
				s.EditPlan(s.viewerPlan)
				return nil
			case 'r':
				if s.viewerDeleted() {
					s.app.setError(fmt.Errorf("%s", l10n.Tr("tui.regression_plan_deleted_reject")))
					return nil
				}
				s.app.ShowRegressionRun(s.viewerPlan)
				return nil
			case 'h':
				s.app.ShowRegressionRunHistory(s.viewerPlan)
				return nil
			case 'u':
				s.requestRestorePlan()
				return nil
			case '?':
				s.app.ShowHelp()
				return nil
			}
		}
		return event
	})
	s.viewer = panel
	s.viewerPlan = plan
	s.app.activeRegression = panel
	body := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(panel, 0, 1, true)
	s.app.Pages.AddAndSwitchToPage("regression-plan", body, true)
	s.app.Application.SetFocus(view)
	return panel
}

func regressionPlanMarkdown(plan *domain.RegressionPlan) string {
	var planMarkdown strings.Builder
	fmt.Fprintf(&planMarkdown, "# %s\n\n", plan.Title)
	if strings.TrimSpace(plan.Description) != "" {
		fmt.Fprintf(&planMarkdown, "%s\n\n", strings.TrimSpace(plan.Description))
	}
	for index, item := range plan.Cases {
		title := item.Title
		if strings.TrimSpace(title) == "" {
			title = l10n.Tr("tui.regression_case_untitled")
		}
		fmt.Fprintf(&planMarkdown, "## %d. %s\n\n", index+1, title)
		if strings.TrimSpace(item.Preconditions) != "" {
			fmt.Fprintf(&planMarkdown, "%s: %s\n\n", l10n.Tr("tui.regression_preconditions"), strings.TrimSpace(item.Preconditions))
		}
		if len(item.Steps) > 0 {
			fmt.Fprintf(&planMarkdown, "%s:\n\n", l10n.Tr("tui.regression_steps"))
			for stepIndex, step := range item.Steps {
				fmt.Fprintf(&planMarkdown, "%d. %s\n", stepIndex+1, step)
			}
			planMarkdown.WriteString("\n")
		}
		if strings.TrimSpace(item.Expected) != "" {
			fmt.Fprintf(&planMarkdown, "%s: %s\n\n", l10n.Tr("tui.regression_expected"), strings.TrimSpace(item.Expected))
		}
		state := l10n.Tr("tui.regression_enabled")
		if !item.Enabled {
			state = l10n.Tr("tui.regression_disabled")
		}
		fmt.Fprintf(&planMarkdown, "%s · %s %d · %s\n\n", item.ID, l10n.Tr("tui.priority"), item.Priority, state)
	}
	return planMarkdown.String()
}

func (a *App) closeRegressionPlan() {
	a.activeRegression = nil
	if screen := a.activeRegressions; screen != nil {
		screen.viewer = nil
		screen.viewerPlan = nil
	}
	a.closeRegressionHistoryViews()
	a.Pages.RemovePage("regression-plan")
	a.Pages.SwitchToPage("regressions")
	if a.activeRegressions != nil {
		a.Application.SetFocus(a.activeRegressions.Table)
	}
}

// closeRegressionHistoryViews removes the run history and run detail pages
// that hang off the plan viewer.
func (a *App) closeRegressionHistoryViews() {
	a.activeRegressionHistory = nil
	a.Pages.RemovePage("regression-run-history")
	a.Pages.RemovePage("regression-run-detail")
}

// refreshRegressionViewer re-renders the open plan viewer after a save so the
// title and Markdown content follow the updated plan.
func (a *App) refreshRegressionViewer(planID domain.RegressionPlanID) {
	screen := a.activeRegressions
	if screen == nil || screen.viewer == nil || screen.viewerPlan == nil || screen.viewerPlan.ID != planID {
		return
	}
	plan, err := a.Service.GetRegressionPlan(planID)
	if err != nil {
		return
	}
	screen.viewerPlan = plan
	a.applyRegressionViewerChrome(screen)
}

// viewerDeleted reports whether the plan shown in the viewer is soft-deleted.
func (s *RegressionPlansScreen) viewerDeleted() bool {
	return s.viewerPlan != nil && s.viewerPlan.DeletedAt != nil
}

// regressionViewerDeleted reports whether the front plan viewer shows a
// soft-deleted plan, so edit and run bindings stay hidden.
func (a *App) regressionViewerDeleted() bool {
	return a.activeRegressions != nil && a.activeRegressions.viewerDeleted()
}

// regressionViewerText renders the plan body with the run history and a
// deletion notice when the plan is soft-deleted.
func (a *App) regressionViewerText(plan *domain.RegressionPlan, width int) string {
	body := renderMarkdown(regressionPlanMarkdown(plan), width, a.ColorTheme)
	head := a.regressionViewerHistory(plan)
	if plan.DeletedAt == nil {
		return head + body
	}
	banner := semanticText(l10n.Tr("tui.regression_plan_deleted_banner"), a.ColorTheme.Error) + "\n\n"
	return banner + head + body
}

// regressionViewerHistory renders the latest outcome followed by the run
// history: date, overall status, and counts for every recorded run, newest
// first. Runs are append-only, so each line is immutable stored data.
func (a *App) regressionViewerHistory(plan *domain.RegressionPlan) string {
	runs := a.Service.ListRegressionRuns(plan.ID)
	if len(runs) == 0 {
		return ""
	}
	_, status := service.SummarizeRegressionRun(runs[len(runs)-1])
	outcome := fmt.Sprintf("%s %s", l10n.Tr("tui.regression_outcome"), regressionStatusLabel(status))
	var history strings.Builder
	history.WriteString(semanticText(outcome, a.regressionStatusColor(status, true)))
	history.WriteString("\n")
	history.WriteString(semanticText(l10n.Tr("tui.regression_history"), a.ColorTheme.Highlight))
	history.WriteString("\n")
	for _, run := range slices.Backward(runs) {
		runCounts, runStatus := service.SummarizeRegressionRun(run)
		fmt.Fprintf(&history, "%s · %s · %s %d · %s %d · %s %d · %s %d · %s %d\n",
			run.FinishedAt.UTC().Format("2006-01-02 15:04"),
			regressionStatusLabel(runStatus),
			l10n.Tr("tui.regression_status_pass"), runCounts.Pass,
			l10n.Tr("tui.regression_status_fail"), runCounts.Fail,
			l10n.Tr("tui.regression_status_blocked"), runCounts.Blocked,
			l10n.Tr("tui.regression_status_skipped"), runCounts.Skipped,
			l10n.Tr("tui.regression_not_run"), runCounts.NotRun)
	}
	history.WriteString("\n")
	return history.String()
}

// applyRegressionViewerChrome aligns the viewer title and body with the
// deleted state of the shown plan.
func (a *App) applyRegressionViewerChrome(screen *RegressionPlansScreen) {
	if screen.viewer == nil || screen.viewerPlan == nil {
		return
	}
	plan := screen.viewerPlan
	title := l10n.Tr("tui.regression_plan", tview.Escape(plan.Title))
	if plan.DeletedAt != nil {
		title = l10n.Tr("tui.regression_plan", tview.Escape(plan.Title)+" · "+l10n.Tr("tui.regression_plan_deleted"))
	}
	screen.viewer.SetTitle(a.symbolTitle(iconForAction(ActionRegressions), title))
	screen.viewer.SetText(a.regressionViewerText(plan, textViewWidth(screen.viewer.TextView)))
}

// requestDeletePlan opens the delete confirmation; the browser table and the
// plan viewer both land here, and the plan is removed with its stored version.
func (s *RegressionPlansScreen) requestDeletePlan(planID domain.RegressionPlanID) *tview.Modal {
	plan, err := s.app.Service.GetRegressionPlan(planID)
	if err != nil {
		s.app.setError(err)
		return nil
	}
	if plan.DeletedAt != nil {
		return nil
	}
	modal := tview.NewModal().SetText(l10n.Tr("tui.regression_plan_delete_confirm", tview.Escape(plan.Title))).
		AddButtons([]string{s.app.actionText(ActionDelete, l10n.Tr("tui.delete")), s.app.iconText(iconCancel, l10n.Tr("tui.cancel"))})
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		s.finishDeletePlan(planID, buttonIndex == 0)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			s.finishDeletePlan(planID, false)
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("regression-plan-delete", modal, true)
	s.app.Application.SetFocus(modal)
	return modal
}

func (s *RegressionPlansScreen) finishDeletePlan(planID domain.RegressionPlanID, confirmed bool) {
	s.app.Pages.RemovePage("regression-plan-delete")
	s.refocusRegressionScreens()
	if !confirmed {
		return
	}
	version, err := s.app.Service.RegressionPlanVersion(planID)
	if err != nil {
		s.app.setError(err)
		return
	}
	if _, err := s.app.Service.DeleteRegressionPlan(context.Background(), planID, &version); err != nil {
		s.app.setError(err)
		return
	}
	s.app.Status.SetText(l10n.Tr("tui.regression_plan_delete_done"))
	s.Refresh()
	s.app.refreshRegressionViewer(planID)
}

// requestRestorePlan returns the deleted plan shown in the viewer to the
// active list and re-enables editing and running.
func (s *RegressionPlansScreen) requestRestorePlan() {
	if !s.viewerDeleted() {
		return
	}
	planID := s.viewerPlan.ID
	if !s.restorePlan(planID) {
		return
	}
	s.Refresh()
	s.app.refreshRegressionViewer(planID)
}

// restorePlan returns a soft-deleted plan to the active list with its stored
// version and reports the outcome in the status line.
func (s *RegressionPlansScreen) restorePlan(planID domain.RegressionPlanID) bool {
	version, err := s.app.Service.RegressionPlanVersion(planID)
	if err != nil {
		s.app.setError(err)
		return false
	}
	if _, err := s.app.Service.RestoreRegressionPlan(context.Background(), planID, &version); err != nil {
		s.app.setError(err)
		return false
	}
	s.app.Status.SetText(l10n.Tr("tui.regression_plan_restored"))
	return true
}

// restoreSelectedPlan restores the deleted plan behind the current browser
// selection, so the plan is visible again in the active list.
func (s *RegressionPlansScreen) restoreSelectedPlan() {
	plan := s.selectedPlan()
	if plan == nil || plan.DeletedAt == nil {
		return
	}
	if !s.restorePlan(plan.ID) {
		return
	}
	s.Refresh()
}

// toggleIncludeDeleted switches the browser between active plans and the
// full list including soft-deleted ones.
func (s *RegressionPlansScreen) toggleIncludeDeleted() {
	s.includeDeleted = !s.includeDeleted
	s.Refresh()
}

// refocusRegressionScreens puts focus back behind a plan confirmation modal.
func (s *RegressionPlansScreen) refocusRegressionScreens() {
	if s.viewer != nil && s.app.Pages.HasPage("regression-plan") {
		s.app.Application.SetFocus(s.viewer.TextView)
		return
	}
	s.app.Application.SetFocus(s.Table)
}

// CreatePlan opens the plan creation form for the entity of this browser.
func (s *RegressionPlansScreen) CreatePlan() *RegressionPlanForm {
	return s.app.ShowRegressionPlanCreate(s.entityID)
}

// EditPlan opens the editing form for the plan currently shown in the viewer.
func (s *RegressionPlansScreen) EditPlan(plan *domain.RegressionPlan) *RegressionPlanForm {
	if plan == nil {
		return nil
	}
	form, err := s.app.ShowRegressionPlanEdit(plan.ID)
	if err != nil {
		s.app.setError(err)
		return nil
	}
	return form
}

func (s *RegressionPlansScreen) Close() {
	s.app.activeRegressions = nil
	s.app.closeRegressionHistoryViews()
	s.app.Pages.RemovePage("regressions")
	s.app.Pages.SwitchToPage("main")
	if s.entityID != "" {
		s.app.selectNode(s.entityID)
	}
	s.app.Application.SetFocus(s.app.Tree)
}
