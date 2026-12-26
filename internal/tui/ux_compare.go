package tui

import (
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type UXCompareScreen struct {
	app      *App
	Layout   *tview.Flex
	Filter   *tview.InputField
	List     *tview.List
	Preview  *tview.TextView
	baseline ux.Baseline
	reports  []ux.ListedReport
	filter   string
}

func (a *App) ShowUXCompare(baseline ux.Baseline) *UXCompareScreen {
	screen := &UXCompareScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Filter: tview.NewInputField(), List: tview.NewList(), Preview: tview.NewTextView(), baseline: baseline,
	}
	screen.Filter.SetLabel(a.actionText(ActionUXBaseline, l10n.Tr("tui.fuzzy"))).SetChangedFunc(func(text string) {
		screen.filter = text
		screen.refreshList()
	})
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXBaseline), l10n.Tr("tui.ux_compare_title", baseline.Name)))
	screen.List.SetChangedFunc(func(index int, _, _ string, _ rune) { screen.previewAt(index) })
	screen.Preview.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXBaseline), l10n.Tr("tui.preview")))
	screen.Preview.SetWrap(true).SetScrollable(true).SetDynamicColors(true)
	footer := tview.NewTextView().SetText(l10n.Tr("tui.ux_report_footer"))
	body := tview.NewFlex().AddItem(screen.List, 0, 1, true).AddItem(screen.Preview, 0, 2, false)
	screen.Layout.AddItem(screen.Filter, 1, 0, true).AddItem(body, 0, 1, true).AddItem(footer, 1, 0, false)
	screen.Layout.SetInputCapture(screen.handleInput)
	screen.reports = a.Service.ListUXReports()
	screen.refreshList()
	a.activeUXCompare = screen
	a.Pages.AddAndSwitchToPage("ux-compare", screen.Layout, true)
	a.Application.SetFocus(screen.Filter)
	return screen
}

func (s *UXCompareScreen) handleInput(event *tcell.EventKey) *tcell.EventKey {
	switch {
	case event.Key() == tcell.KeyEscape:
		s.Close()
		return nil
	case event.Key() == tcell.KeyDown && s.app.Application.GetFocus() == s.Filter:
		s.app.Application.SetFocus(s.List)
		return nil
	case event.Key() == tcell.KeyUp && s.app.Application.GetFocus() == s.List && s.List.GetCurrentItem() == 0:
		s.app.Application.SetFocus(s.Filter)
		return nil
	}
	return event
}

func (s *UXCompareScreen) refreshList() {
	s.List.Clear()
	for _, listed := range filterUXReports(s.reports, s.filter) {
		s.List.AddItem(tview.Escape(uxReportLabel(listed)), tview.Escape(uxReportSecondary(listed)), 0, nil)
	}
	if s.List.GetItemCount() == 0 {
		s.Preview.SetText(l10n.Tr("tui.ux_baseline_create_no_reports"))
		return
	}
	s.List.SetCurrentItem(0)
	s.previewAt(0)
}

func (s *UXCompareScreen) selected() (ux.ListedReport, bool) {
	return s.reportAt(s.List.GetCurrentItem())
}

// reportAt returns the filtered report at the given list index. Selection
// callbacks fire before tview moves the current item, so they must pass the
// index explicitly instead of reading GetCurrentItem.
func (s *UXCompareScreen) reportAt(index int) (ux.ListedReport, bool) {
	filtered := filterUXReports(s.reports, s.filter)
	if index < 0 || index >= len(filtered) {
		return ux.ListedReport{}, false
	}
	return filtered[index], true
}

func (s *UXCompareScreen) preview() {
	s.previewAt(s.List.GetCurrentItem())
}

func (s *UXCompareScreen) previewAt(index int) {
	listed, ok := s.reportAt(index)
	if !ok {
		s.Preview.SetText(l10n.Tr("tui.ux_baseline_create_no_reports"))
		return
	}
	if listed.Error != nil {
		s.Preview.SetText(l10n.Tr("tui.ux_report_unreadable", listed.Error))
		return
	}
	store := ux.NewStore(s.app.Service.Root())
	comparison, err := ux.CompareReports(s.baseline.Report, listed.Report, store.Load)
	if err != nil {
		s.Preview.SetText(err.Error())
		return
	}
	s.Preview.SetText(uxReportComparisonText(s.baseline, listed.Report, comparison))
}

func uxReportComparisonText(baseline ux.Baseline, current ux.Report, comparison ux.ReportComparison) string {
	var b strings.Builder
	b.WriteString(l10n.Tr("tui.ux_baseline_source", baseline.SourceReportID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_compare_current", current.ID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_diff_goal", yesNo(comparison.Baseline.GoalAchieved), yesNo(comparison.Current.GoalAchieved)) + "\n")
	b.WriteString(l10n.Tr("tui.ux_compare_delta", comparison.Delta.Steps, comparison.Delta.Returns, comparison.Delta.Deadlocks, comparison.Delta.RuleFindings) + "\n")
	if len(comparison.Incompatibilities) == 0 {
		b.WriteString(l10n.Tr("tui.ux_compare_no_incompatibilities") + "\n")
	} else {
		b.WriteString(l10n.Tr("tui.ux_compare_incompatibilities", len(comparison.Incompatibilities)) + "\n")
		for _, incompatibility := range comparison.Incompatibilities {
			b.WriteString(" · " + incompatibility + "\n")
		}
	}
	for _, section := range []struct {
		key    string
		deltas []ux.FindingDelta
	}{
		{"tui.ux_baseline_diff_fixed", comparison.Fixed},
		{"tui.ux_baseline_diff_new", comparison.New},
		{"tui.ux_compare_regressed", comparison.Regressed},
		{"tui.ux_baseline_diff_unchanged_findings", comparison.Unchanged},
	} {
		b.WriteString("\n" + l10n.Tr(section.key, len(section.deltas)) + "\n")
		for _, delta := range section.deltas {
			b.WriteString(l10n.Tr("tui.ux_baseline_diff_finding", delta.Fingerprint, delta.FindingID) + "\n")
		}
	}
	return b.String()
}

func (s *UXCompareScreen) Close() {
	if s.app.activeUXCompare != s {
		return
	}
	s.app.activeUXCompare = nil
	s.app.Pages.RemovePage("ux-compare")
	if baseline := s.app.activeUXBaseline; baseline != nil {
		s.app.Pages.SwitchToPage("ux-baseline")
		s.app.Application.SetFocus(baseline.View)
		return
	}
	if browser := s.app.activeUXResources; browser != nil {
		s.app.Pages.SwitchToPage("ux-resources")
		s.app.Application.SetFocus(browser.List)
		return
	}
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}
