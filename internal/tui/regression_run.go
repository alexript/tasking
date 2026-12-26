package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// RegressionRunScreen walks the cases of a regression plan and collects a
// draft result (status and note) for each enabled case. Disabled cases are
// pinned to skipped. Recording the run is a separate step: closing the screen
// with unsaved draft results asks for confirmation and then discards them.
type RegressionRunScreen struct {
	app     *App
	plan    *domain.RegressionPlan
	Layout  *tview.Flex
	Header  *tview.TextView
	Cases   *MouseTable
	Details *detailsPanel
	note    *tview.InputField
	Footer  *tview.TextView

	results       map[domain.RegressionCaseID]domain.RegressionCaseResult
	row           int
	loading       bool
	readOnly      bool
	version       storage.Version
	startedAt     time.Time
	summaryScreen *RegressionRunSummaryScreen
}

// ShowRegressionRun opens the run screen for the plan currently shown in the
// regression viewer.
func (a *App) ShowRegressionRun(plan *domain.RegressionPlan) *RegressionRunScreen {
	if plan == nil || len(plan.Cases) == 0 {
		a.setError(fmt.Errorf("%s", l10n.Tr("tui.regression_run_no_cases")))
		return nil
	}
	if plan.DeletedAt != nil {
		a.setError(fmt.Errorf("%s", l10n.Tr("tui.regression_plan_deleted_reject")))
		return nil
	}
	version, err := a.Service.RegressionPlanVersion(plan.ID)
	if err != nil {
		a.setError(err)
		return nil
	}
	screen := a.newRegressionRunScreen(plan, version)
	screen.initCasesTable()
	screen.initDetailsPanel()
	screen.initNoteInput()
	screen.initLayout()
	screen.Layout.SetInputCapture(screen.inputCapture)

	a.activeRegressionRun = screen
	a.Pages.AddAndSwitchToPage("regression-run", screen.Layout, true)
	screen.refreshTable()
	screen.selectCase(0)
	a.Application.SetFocus(screen.Cases)
	return screen
}

func (a *App) newRegressionRunScreen(plan *domain.RegressionPlan, version storage.Version) *RegressionRunScreen {
	screen := &RegressionRunScreen{
		app: a, plan: plan.Clone(),
		Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Header: tview.NewTextView().SetDynamicColors(true),
		Cases:  NewMouseTable(), Footer: tview.NewTextView(),
		results: map[domain.RegressionCaseID]domain.RegressionCaseResult{},
		version: version, startedAt: time.Now().UTC(),
	}
	for _, item := range screen.plan.Cases {
		status := domain.RunStatusNotRun
		if !item.Enabled {
			status = domain.RunStatusSkipped
		}
		screen.results[item.ID] = domain.RegressionCaseResult{CaseID: item.ID, Status: status}
	}
	return screen
}

// initCasesTable wires the case table: border and title, selection, and the
// row-change hook that refreshes the detail pane and note field.
func (s *RegressionRunScreen) initCasesTable() {
	s.Cases.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.regression_run_cases")))
	s.Cases.SetSelectable(true, true).SetFixed(0, 0)
	s.Cases.SetSelectionChangedFunc(func(row, _ int) { s.selectCase(row) })
}

// initDetailsPanel wires the case detail pane and re-renders its text when
// the pane is resized.
func (s *RegressionRunScreen) initDetailsPanel() {
	detailView := tview.NewTextView().SetWrap(true)
	detailView.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.regression_run_case_detail")))
	s.Details = &detailsPanel{TextView: detailView}
	s.Details.onResize = func() {
		if item := s.current(); item != nil {
			s.Details.SetText(s.detailText(*item))
		}
	}
}

// initNoteInput wires the per-case note field: edits are stored in the draft
// results while the screen is not loading and editable.
func (s *RegressionRunScreen) initNoteInput() {
	s.note = tview.NewInputField()
	s.note.SetLabel(l10n.Tr("tui.regression_run_note"))
	s.note.SetChangedFunc(func(text string) {
		if s.loading || s.readOnly {
			return
		}
		item := s.current()
		if item == nil || !item.Enabled {
			return
		}
		result := s.results[item.ID]
		result.Note = text
		s.results[item.ID] = result
	})
}

// initLayout assembles the body (case table on the left, details and note on
// the right) inside the header/footer frame.
func (s *RegressionRunScreen) initLayout() {
	right := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(s.Details, 0, 1, false).
		AddItem(s.note, 3, 0, false)
	body := tview.NewFlex().
		AddItem(s.Cases, 0, 1, true).
		AddItem(right, 0, 1, false)
	s.Layout.AddItem(s.Header, 1, 0, false).
		AddItem(body, 0, 1, true).
		AddItem(s.Footer, 1, 0, false)
	s.Footer.SetText(l10n.Tr("tui.regression_run_hint"))
}

// inputCapture handles the run screen keys: Escape asks to close, Tab and
// Backtab cycle the focus, ? opens help, and p/f/b/s/n set a draft status or
// jump to the next case.
func (s *RegressionRunScreen) inputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEscape:
		s.requestClose()
		return nil
	case tcell.KeyTab:
		switch s.app.Application.GetFocus() {
		case s.note:
			s.app.Application.SetFocus(s.Details.TextView)
		case s.Details.TextView:
			s.app.Application.SetFocus(s.Cases)
		default:
			s.app.Application.SetFocus(s.note)
		}
		return nil
	case tcell.KeyBacktab:
		s.step(-1)
		return nil
	}
	if event.Key() == tcell.KeyRune && event.Rune() == '?' && !acceptsRuneInput(s.app.Application.GetFocus()) {
		s.app.ShowHelp()
		return nil
	}
	if event.Key() == tcell.KeyRune && s.app.Application.GetFocus() == s.Cases {
		switch event.Rune() {
		case 'p':
			s.setStatus(domain.RunStatusPass)
			return nil
		case 'f':
			s.setStatus(domain.RunStatusFail)
			return nil
		case 'b':
			s.setStatus(domain.RunStatusBlocked)
			return nil
		case 's':
			s.setStatus(domain.RunStatusSkipped)
			return nil
		case 'n':
			s.next()
			return nil
		}
	}
	return event
}

func (s *RegressionRunScreen) current() *domain.RegressionCase {
	if s.row < 0 || s.row >= len(s.plan.Cases) {
		return nil
	}
	return &s.plan.Cases[s.row]
}

// step moves the selection by delta cases and clamps at the list bounds.
func (s *RegressionRunScreen) step(delta int) {
	row := min(max(s.row+delta, 0), len(s.plan.Cases)-1)
	s.Cases.Select(row, 0)
}

func (s *RegressionRunScreen) next() {
	for index := s.row + 1; index < len(s.plan.Cases); index++ {
		if s.plan.Cases[index].Enabled {
			s.Cases.Select(index, 0)
			return
		}
	}
	s.showSummary()
}

func (s *RegressionRunScreen) selectCase(index int) {
	if index < 0 || index >= len(s.plan.Cases) {
		return
	}
	s.row = index
	item := s.plan.Cases[index]
	s.Details.SetText(s.detailText(item))
	s.loading = true
	s.note.SetText(s.results[item.ID].Note)
	s.note.SetDisabled(s.readOnly || !item.Enabled)
	s.loading = false
	s.refreshHeader()
}

// setStatus assigns a draft status to the selected case; disabled cases keep
// their fixed skipped status.
func (s *RegressionRunScreen) setStatus(status domain.RegressionRunStatus) {
	if s.readOnly {
		s.app.setError(fmt.Errorf("%s", l10n.Tr("tui.regression_plan_deleted_reject")))
		return
	}
	item := s.current()
	if item == nil {
		return
	}
	if !item.Enabled {
		s.app.setError(fmt.Errorf("%s", l10n.Tr("tui.regression_run_disabled_case")))
		return
	}
	result := s.results[item.ID]
	result.Status = status
	s.results[item.ID] = result
	if cell := s.Cases.GetCell(s.row, 0); cell != nil {
		cell.Text = s.statusLabel(result.Status, item.Enabled)
		cell.SetTextColor(s.app.regressionStatusColor(result.Status, item.Enabled))
	}
	s.refreshHeader()
}

func (s *RegressionRunScreen) statusLabel(status domain.RegressionRunStatus, enabled bool) string {
	if !enabled {
		return l10n.Tr("tui.regression_status_skipped")
	}
	return regressionStatusLabel(status)
}

func (s *RegressionRunScreen) refreshTable() {
	s.Cases.Clear()
	for index, item := range s.plan.Cases {
		result := s.results[item.ID]
		title := tview.Escape(item.Title)
		if !item.Enabled {
			title = fmt.Sprintf("%s (%s)", title, l10n.Tr("tui.regression_disabled"))
		}
		status := tview.NewTableCell(s.statusLabel(result.Status, item.Enabled)).
			SetTextColor(s.app.regressionStatusColor(result.Status, item.Enabled))
		s.Cases.SetCell(index, 0, status)
		s.Cases.SetCell(index, 1, tview.NewTableCell(title).SetMaxWidth(regressionTitleMaxWidth))
	}
}

func (s *RegressionRunScreen) summary() (service.RegressionRunCounts, domain.RegressionRunStatus) {
	results := make([]domain.RegressionCaseResult, 0, len(s.plan.Cases))
	for _, item := range s.plan.Cases {
		results = append(results, s.results[item.ID])
	}
	return service.SummarizeRegressionRun(&domain.RegressionRun{Results: results})
}

func (s *RegressionRunScreen) refreshHeader() {
	counts, status := s.summary()
	header := fmt.Sprintf("%s · %s %d · %s %d · %s %d · %s %d · %s %d · [::b]%s[::-]",
		l10n.Tr("tui.regression_run_case", s.row+1, len(s.plan.Cases)),
		l10n.Tr("tui.regression_status_pass"), counts.Pass,
		l10n.Tr("tui.regression_status_fail"), counts.Fail,
		l10n.Tr("tui.regression_status_blocked"), counts.Blocked,
		l10n.Tr("tui.regression_status_skipped"), counts.Skipped,
		l10n.Tr("tui.regression_not_run"), counts.NotRun,
		l10n.Tr("tui.regression_run_overall", regressionStatusLabel(status)))
	if s.readOnly {
		header += " · " + l10n.Tr("tui.regression_plan_deleted")
	}
	s.Header.SetText(header)
}

// markDeleted switches the run screen to read-only after the plan was
// soft-deleted; the draft results stay visible but can no longer change.
func (s *RegressionRunScreen) markDeleted() {
	if s.readOnly {
		return
	}
	s.readOnly = true
	s.note.SetDisabled(true)
	s.Footer.SetText(l10n.Tr("tui.regression_plan_deleted_run_hint"))
	s.refreshHeader()
}

// markEditable returns the run screen to normal editing after the plan was
// restored.
func (s *RegressionRunScreen) markEditable() {
	if !s.readOnly {
		return
	}
	s.readOnly = false
	if item := s.current(); item != nil {
		s.note.SetDisabled(!item.Enabled)
	}
	s.Footer.SetText(l10n.Tr("tui.regression_run_hint"))
	s.refreshHeader()
}

// syncPlanState aligns the run screen read-only mode with the plan's deleted
// state after an external plan write.
func (s *RegressionRunScreen) syncPlanState(deleted bool) {
	if deleted {
		s.markDeleted()
		return
	}
	s.markEditable()
}

// regressionRunReadOnly reports whether the open run screen is in read-only
// mode, so status bindings stay hidden.
func (a *App) regressionRunReadOnly() bool {
	return a.activeRegressionRun != nil && a.activeRegressionRun.readOnly
}

func (s *RegressionRunScreen) detailText(item domain.RegressionCase) string {
	var detail strings.Builder
	fmt.Fprintf(&detail, "%s\n\n", tview.Escape(item.Title))
	if strings.TrimSpace(item.Preconditions) != "" {
		fmt.Fprintf(&detail, "%s %s\n\n", l10n.Tr("tui.regression_preconditions"), tview.Escape(strings.TrimSpace(item.Preconditions)))
	}
	if len(item.Steps) > 0 {
		fmt.Fprintf(&detail, "%s\n", l10n.Tr("tui.regression_steps"))
		for index, step := range item.Steps {
			fmt.Fprintf(&detail, "%d. %s\n", index+1, tview.Escape(step))
		}
		detail.WriteString("\n")
	}
	if strings.TrimSpace(item.Expected) != "" {
		fmt.Fprintf(&detail, "%s %s\n", l10n.Tr("tui.regression_expected"), tview.Escape(strings.TrimSpace(item.Expected)))
	}
	if !item.Enabled {
		fmt.Fprintf(&detail, "\n(%s)\n", l10n.Tr("tui.regression_disabled"))
	}
	return detail.String()
}

// dirty reports whether any draft result differs from its initial state.
func (s *RegressionRunScreen) dirty() bool {
	for _, item := range s.plan.Cases {
		if !item.Enabled {
			continue
		}
		result := s.results[item.ID]
		if result.Status != domain.RunStatusNotRun || strings.TrimSpace(result.Note) != "" {
			return true
		}
	}
	return false
}

func (s *RegressionRunScreen) requestClose() {
	if !s.dirty() {
		s.close()
		return
	}
	modal := tview.NewModal().SetText(l10n.Tr("tui.regression_run_unsaved_confirm")).
		AddButtons([]string{l10n.Tr("tui.close_without_saving"), l10n.Tr("tui.cancel")})
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		s.finishClose(buttonIndex == 0)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			s.finishClose(false)
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("regression-run-confirm", modal, true)
	s.app.Application.SetFocus(modal)
}

func (s *RegressionRunScreen) finishClose(confirmed bool) {
	s.app.Pages.RemovePage("regression-run-confirm")
	if confirmed {
		s.close()
		return
	}
	s.app.Application.SetFocus(s.Cases)
}

func (s *RegressionRunScreen) close() {
	s.app.activeRegressionRun = nil
	s.app.Pages.RemovePage("regression-run-confirm")
	s.app.Pages.RemovePage("regression-run-summary")
	s.app.Pages.RemovePage("regression-run")
	switch {
	case s.app.Pages.HasPage("regression-plan"):
		s.app.Pages.SwitchToPage("regression-plan")
	case s.app.Pages.HasPage("regressions"):
		s.app.Pages.SwitchToPage("regressions")
	default:
		s.app.Pages.SwitchToPage("main")
	}
	if screen := s.app.activeRegressions; screen != nil && screen.viewer != nil {
		s.app.Application.SetFocus(screen.viewer.TextView)
	}
}
