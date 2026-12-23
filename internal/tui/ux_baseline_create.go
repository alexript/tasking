package tui

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ActionUXBaselineCreate identifies the screen that turns a finished report
// from the XDG runs store into a new baseline.
const ActionUXBaselineCreate ActionID = "ux.baseline.create"

type UXBaselineCreateScreen struct {
	app     *App
	Layout  *tview.Flex
	Filter  *tview.InputField
	List    *tview.List
	Preview *tview.TextView
	Form    *tview.Form
	Footer  *tview.TextView

	reports       []ux.ListedReport
	filter        string
	nameField     *tview.InputField
	copySnapshots *tview.Checkbox
}

// ShowUXBaselineCreate opens the baseline creation flow: pick a stored report,
// preview its content, enter a stable name, and confirm the save.
func (a *App) ShowUXBaselineCreate() *UXBaselineCreateScreen {
	screen := &UXBaselineCreateScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Filter: tview.NewInputField(), List: tview.NewList(), Preview: tview.NewTextView(), Form: tview.NewForm(), Footer: tview.NewTextView(),
	}
	screen.Filter.SetLabel(a.actionText(ActionUXBaselineCreate, l10n.Tr("tui.fuzzy"))).SetChangedFunc(func(text string) {
		screen.filter = text
		screen.refreshList()
	})
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXBaselineCreate), l10n.Tr("tui.ux_baseline_create_title")))
	screen.List.SetChangedFunc(func(int, string, string, rune) { screen.preview() })
	screen.List.SetSelectedFunc(func(int, string, string, rune) {
		screen.preview()
		a.Application.SetFocus(screen.nameField)
	})
	screen.Preview.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXBaselineCreate), l10n.Tr("tui.preview")))
	screen.Preview.SetWrap(true).SetScrollable(true).SetDynamicColors(true)

	screen.nameField = tview.NewInputField().SetLabel(l10n.Tr("tui.ux_baseline_create_name"))
	screen.copySnapshots = tview.NewCheckbox().SetLabel(l10n.Tr("tui.ux_baseline_create_copy"))
	screen.Form.AddFormItem(screen.nameField).AddFormItem(screen.copySnapshots).
		AddButton(a.iconText(iconSave, l10n.Tr("tui.ux_baseline_create_save")), screen.requestSave).
		AddButton(a.iconText(iconCancel, l10n.Tr("tui.cancel")), screen.Close)
	screen.Form.SetButtonsAlign(tview.AlignCenter).SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXBaselineCreate), l10n.Tr("tui.ux_baseline_create_form")))

	screen.Footer.SetText(l10n.Tr("tui.ux_baseline_create_footer"))
	body := tview.NewFlex().AddItem(screen.List, 0, 1, true).AddItem(screen.Preview, 0, 2, false)
	screen.Layout.AddItem(screen.Filter, 1, 0, true).AddItem(body, 0, 3, true).AddItem(screen.Form, 6, 0, false).AddItem(screen.Footer, 1, 0, false)
	screen.Layout.SetInputCapture(screen.handleInput)
	screen.refreshReports()
	a.activeUXBaselineCreate = screen
	a.Pages.AddAndSwitchToPage("ux-baseline-create", screen.Layout, true)
	a.Application.SetFocus(screen.Filter)
	return screen
}

func (s *UXBaselineCreateScreen) handleInput(event *tcell.EventKey) *tcell.EventKey {
	switch {
	case event.Key() == tcell.KeyEscape:
		s.Close()
		return nil
	case event.Key() == tcell.KeyCtrlS:
		s.requestSave()
		return nil
	case event.Key() == tcell.KeyDown && s.app.Application.GetFocus() == s.Filter:
		s.app.Application.SetFocus(s.List)
		return nil
	case event.Key() == tcell.KeyUp && s.app.Application.GetFocus() == s.List:
		if s.List.GetCurrentItem() == 0 {
			s.app.Application.SetFocus(s.Filter)
			return nil
		}
	case event.Key() == tcell.KeyRune && event.Rune() == 'c' && s.app.Application.GetFocus() == s.List:
		s.copySnapshots.SetChecked(!s.copySnapshots.IsChecked())
		return nil
	}
	return event
}

func (s *UXBaselineCreateScreen) refreshReports() {
	s.reports = s.app.Service.ListUXReports()
	s.refreshList()
}

func (s *UXBaselineCreateScreen) refreshList() {
	s.List.Clear()
	for _, listed := range s.filterReports() {
		s.List.AddItem(tview.Escape(uxReportLabel(listed)), tview.Escape(uxReportSecondary(listed)), 0, nil)
	}
	if len(s.reports) == 0 || s.List.GetItemCount() == 0 {
		s.Preview.SetText(l10n.Tr("tui.ux_baseline_create_no_reports"))
		return
	}
	s.List.SetCurrentItem(0)
	s.preview()
}

func (s *UXBaselineCreateScreen) filterReports() []ux.ListedReport {
	pattern := strings.TrimSpace(s.filter)
	if pattern == "" {
		return s.reports
	}
	filtered := make([]ux.ListedReport, 0, len(s.reports))
	for _, listed := range s.reports {
		haystack := listed.ID + " " + listed.Report.PersonaID + " " + listed.Report.ScenarioID
		if listed.Error != nil {
			haystack = listed.ID
		}
		if strings.Contains(strings.ToLower(haystack), strings.ToLower(pattern)) {
			filtered = append(filtered, listed)
		}
	}
	return filtered
}

func (s *UXBaselineCreateScreen) selected() (ux.ListedReport, bool) {
	index := s.List.GetCurrentItem()
	filtered := s.filterReports()
	if index < 0 || index >= len(filtered) {
		return ux.ListedReport{}, false
	}
	return filtered[index], true
}

func (s *UXBaselineCreateScreen) preview() {
	listed, ok := s.selected()
	if !ok {
		s.Preview.SetText(l10n.Tr("tui.ux_baseline_create_no_reports"))
		return
	}
	if listed.Error != nil {
		s.Preview.SetText(l10n.Tr("tui.ux_report_unreadable", listed.Error))
		return
	}
	s.Preview.SetText(uxReportPreviewText(listed.Report))
}

func (s *UXBaselineCreateScreen) requestSave() {
	listed, ok := s.selected()
	if !ok {
		s.app.setError(errors.New(l10n.Tr("tui.ux_baseline_create_report_required")))
		return
	}
	if listed.Error != nil {
		s.app.setError(errors.New(l10n.Tr("tui.ux_report_unreadable", listed.Error)))
		return
	}
	name := strings.TrimSpace(s.nameField.GetText())
	if name == "" {
		s.app.setError(errors.New(l10n.Tr("tui.ux_baseline_create_name_required")))
		return
	}
	message := l10n.Tr("tui.ux_baseline_create_confirm", name, listed.Report.ID)
	modal := tview.NewModal().SetText(message).
		AddButtons([]string{l10n.Tr("tui.ux_baseline_create_save"), l10n.Tr("tui.cancel")})
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		s.app.Pages.RemovePage("ux-baseline-create-confirm")
		if buttonIndex != 0 {
			s.app.Application.SetFocus(s.Form)
			return
		}
		s.applySave(name, listed.Report.ID)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			s.app.Pages.RemovePage("ux-baseline-create-confirm")
			s.app.Application.SetFocus(s.Form)
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("ux-baseline-create-confirm", modal, true)
	s.app.Application.SetFocus(modal)
}

func (s *UXBaselineCreateScreen) applySave(name, reportID string) {
	if _, err := s.app.Service.CreateUXBaseline(context.Background(), name, reportID, s.copySnapshots.IsChecked()); err != nil {
		s.app.setError(s.saveError(err))
		return
	}
	s.Close()
	s.app.Status.SetText(l10n.Tr("tui.ux_baseline_create_saved", name))
}

func (s *UXBaselineCreateScreen) saveError(err error) error {
	var exists *service.UXBaselineExistsError
	if errors.As(err, &exists) {
		return errors.New(l10n.Tr("error.ux_baseline_exists", exists.Name))
	}
	var unfinished *service.UXReportUnfinishedError
	if errors.As(err, &unfinished) {
		return errors.New(l10n.Tr("error.ux_report_unfinished", unfinished.ReportID, unfinished.EndReason))
	}
	var source *service.UXBaselineSourceError
	if errors.As(err, &source) {
		return errors.New(l10n.Tr("error.ux_baseline_source", source.ReportID, source.Cause))
	}
	return err
}

func (s *UXBaselineCreateScreen) Close() {
	s.app.activeUXBaselineCreate = nil
	s.app.Pages.RemovePage("ux-baseline-create")
	s.app.Pages.RemovePage("ux-baseline-create-confirm")
	if browser := s.app.activeUXResources; browser != nil {
		browser.Refresh()
		s.app.Pages.SwitchToPage("ux-resources")
		s.app.Application.SetFocus(browser.Filter)
		return
	}
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}

// uxReportLabel renders the list entry of a stored report; unreadable runs
// keep their identifier and are marked as broken.
func uxReportLabel(listed ux.ListedReport) string {
	if listed.Error != nil {
		return listed.ID + l10n.Tr("tui.ux_report_broken")
	}
	mark := "✗"
	if listed.Report.GoalAchieved {
		mark = "✓"
	}
	return listed.Report.ID + " " + mark
}

func uxReportSecondary(listed ux.ListedReport) string {
	report := listed.Report
	secondary := report.PersonaID + " · " + report.ScenarioID + "@" + strconv.Itoa(report.ScenarioVersion)
	if !report.FinishedAt.IsZero() {
		secondary += " · " + report.FinishedAt.UTC().Format("2006-01-02")
	}
	return secondary + l10n.Tr("tui.ux_report_counts", len(report.Steps), len(report.Findings))
}
