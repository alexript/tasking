package tui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// RegressionRunHistoryScreen lists every recorded run of the shown plan,
// newest first. Runs are append-only records: opening one only reads it.
// Enter opens the stored run with its plan digest, per-case results, and
// summary.
type RegressionRunHistoryScreen struct {
	app    *App
	plan   *domain.RegressionPlan
	Layout *tview.Flex
	Table  *MouseTable
	Footer *tview.TextView
	runs   []*domain.RegressionRun
	row    int
}

// ShowRegressionRunHistory opens the run history of the plan currently shown
// in the regression viewer.
func (a *App) ShowRegressionRunHistory(plan *domain.RegressionPlan) *RegressionRunHistoryScreen {
	if plan == nil {
		return nil
	}
	screen := &RegressionRunHistoryScreen{
		app: a, plan: plan.Clone(),
		Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Table:  NewMouseTable(), Footer: tview.NewTextView(),
	}
	screen.Table.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.regression_history")))
	screen.Table.SetSelectable(true, true).SetFixed(1, 0)
	screen.Table.SetSelectionChangedFunc(func(row, _ int) { screen.row = row })
	screen.Table.SetSelectedFunc(func(row, _ int) { screen.OpenRun(row) })
	screen.Table.SetMouseActivateFunc(func(row, _ int) { screen.OpenRun(row) })
	screen.Layout.AddItem(screen.Table, 0, 1, true).AddItem(screen.Footer, 1, 0, false)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			screen.Close()
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case '?':
				screen.app.ShowHelp()
				return nil
			}
		}
		return event
	})
	a.activeRegressionHistory = screen
	a.Pages.AddAndSwitchToPage("regression-run-history", screen.Layout, true)
	a.Application.SetFocus(screen.Table)
	screen.Refresh()
	return screen
}

func (s *RegressionRunHistoryScreen) Refresh() {
	selected := s.selectedRun()
	runs := s.app.Service.ListRegressionRuns(s.plan.ID)
	s.runs = make([]*domain.RegressionRun, 0, len(runs))
	for _, run := range slices.Backward(runs) {
		s.runs = append(s.runs, run)
	}
	s.Footer.SetText(l10n.Tr("tui.regression_history_hint"))
	s.Table.Clear()
	for column, title := range []string{
		l10n.Tr("tui.regression_history_date"),
		l10n.Tr("tui.regression_history_status"),
		l10n.Tr("tui.regression_status_pass"),
		l10n.Tr("tui.regression_status_fail"),
		l10n.Tr("tui.regression_status_blocked"),
		l10n.Tr("tui.regression_status_skipped"),
		l10n.Tr("tui.regression_not_run"),
	} {
		s.Table.SetCell(0, column, tview.NewTableCell(strings.TrimSpace(title)).SetTextColor(s.app.ColorTheme.Highlight).SetSelectable(false))
	}
	if len(s.runs) == 0 {
		s.Table.SetCell(1, 0, tview.NewTableCell(l10n.Tr("tui.no_regression_runs")).SetSelectable(false))
		s.row = 0
		return
	}
	for index, run := range s.runs {
		row := index + 1
		counts, status := service.SummarizeRegressionRun(run)
		s.Table.SetCellSimple(row, 0, run.FinishedAt.UTC().Format("2006-01-02 15:04"))
		s.Table.SetCell(row, 1, tview.NewTableCell(regressionStatusLabel(status)).
			SetTextColor(s.app.regressionStatusColor(status, true)))
		for column, count := range []int{counts.Pass, counts.Fail, counts.Blocked, counts.Skipped, counts.NotRun} {
			s.Table.SetCellSimple(row, column+2, fmt.Sprintf("%d", count))
		}
	}
	row := 1
	if selected != nil {
		for index, run := range s.runs {
			if run.ID == selected.ID {
				row = index + 1
				break
			}
		}
	}
	s.Table.Select(row, 0)
	s.row = row
}

// selectedRun returns the run behind the current table selection, or nil when
// the selection points outside the run list.
func (s *RegressionRunHistoryScreen) selectedRun() *domain.RegressionRun {
	index := s.row - 1
	if index < 0 || index >= len(s.runs) {
		return nil
	}
	return s.runs[index]
}

// OpenRun reveals the stored run behind the table row: dates, plan digest at
// record time, per-case results, and the recorded summary.
func (s *RegressionRunHistoryScreen) OpenRun(row int) *detailsPanel {
	index := row - 1
	if index < 0 || index >= len(s.runs) {
		return nil
	}
	return s.app.ShowRegressionRunDetail(s.plan, s.runs[index])
}

func (s *RegressionRunHistoryScreen) Close() {
	s.app.activeRegressionHistory = nil
	s.app.Pages.RemovePage("regression-run-history")
	s.app.Pages.SwitchToPage("regression-plan")
	if screen := s.app.activeRegressions; screen != nil && screen.viewer != nil {
		s.app.Application.SetFocus(screen.viewer.TextView)
	}
}

// ShowRegressionRunDetail opens the stored run as a read-only document.
func (a *App) ShowRegressionRunDetail(plan *domain.RegressionPlan, run *domain.RegressionRun) *detailsPanel {
	if plan == nil || run == nil {
		return nil
	}
	view := tview.NewTextView().SetWrap(true)
	view.SetDynamicColors(true)
	view.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.regression_run_detail_title", string(run.ID))))
	panel := &detailsPanel{TextView: view}
	panel.onResize = func() {
		view.SetText(a.regressionRunDetailText(plan, run, textViewWidth(view)))
	}
	panel.SetText(a.regressionRunDetailText(plan, run, textViewWidth(view)))
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			a.closeRegressionRunDetail()
			return nil
		case tcell.KeyRune:
			if event.Rune() == '?' {
				a.ShowHelp()
				return nil
			}
		}
		return event
	})
	a.Pages.AddAndSwitchToPage("regression-run-detail", panel, true)
	a.Application.SetFocus(view)
	return panel
}

func (a *App) closeRegressionRunDetail() {
	a.Pages.RemovePage("regression-run-detail")
	a.Pages.SwitchToPage("regression-run-history")
	if history := a.activeRegressionHistory; history != nil {
		a.Application.SetFocus(history.Table)
	}
}

// regressionRunDetailText renders the stored run: dates, the plan digest
// captured at record time, one line per case result, the overall counts, and
// the recorded Markdown summary.
func (a *App) regressionRunDetailText(plan *domain.RegressionPlan, run *domain.RegressionRun, width int) string {
	var text strings.Builder
	fmt.Fprintf(&text, "%s %s\n", l10n.Tr("tui.regression_run_started"), run.StartedAt.UTC().Format("2006-01-02 15:04"))
	fmt.Fprintf(&text, "%s %s\n", l10n.Tr("tui.regression_run_finished"), run.FinishedAt.UTC().Format("2006-01-02 15:04"))
	fmt.Fprintf(&text, "%s %s\n\n", l10n.Tr("tui.regression_run_digest"), run.PlanDigest)
	fmt.Fprintf(&text, "%s\n", l10n.Tr("tui.regression_run_results"))
	for index, result := range run.Results {
		title := string(result.CaseID)
		if item, ok := plan.Case(result.CaseID); ok {
			title = item.Title
			if strings.TrimSpace(title) == "" {
				title = l10n.Tr("tui.regression_case_untitled")
			}
		}
		fmt.Fprintf(&text, "%d. %s — %s", index+1, tview.Escape(title), regressionStatusLabel(result.Status))
		if note := strings.TrimSpace(result.Note); note != "" {
			fmt.Fprintf(&text, " — %s: %s", l10n.Tr("tui.regression_run_note"), tview.Escape(note))
		}
		text.WriteString("\n")
	}
	counts, status := service.SummarizeRegressionRun(run)
	fmt.Fprintf(&text, "\n%s · %s %d · %s %d · %s %d · %s %d · %s %d\n",
		l10n.Tr("tui.regression_run_overall", regressionStatusLabel(status)),
		l10n.Tr("tui.regression_status_pass"), counts.Pass,
		l10n.Tr("tui.regression_status_fail"), counts.Fail,
		l10n.Tr("tui.regression_status_blocked"), counts.Blocked,
		l10n.Tr("tui.regression_status_skipped"), counts.Skipped,
		l10n.Tr("tui.regression_not_run"), counts.NotRun)
	if summary := strings.TrimSpace(run.Summary); summary != "" {
		fmt.Fprintf(&text, "\n%s\n\n", strings.TrimSpace(l10n.Tr("tui.regression_run_summary")))
		text.WriteString(renderMarkdown(summary, width, a.ColorTheme))
	}
	return text.String()
}
