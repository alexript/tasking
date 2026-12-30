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

// ActionUXBaselineSave identifies the screen that turns a finished report
// from the XDG runs store into a new baseline or an update of an existing
// one.
const ActionUXBaselineSave ActionID = "ux.baseline.save"

type UXBaselineSaveScreen struct {
	app        *App
	Layout     *tview.Flex
	Filter     *tview.InputField
	List       *tview.List
	Preview    *tview.TextView
	Form       *focusedForm
	updateName string
	previous   ux.Baseline

	reports       []ux.ListedReport
	filter        string
	nameField     *tview.InputField
	copySnapshots *tview.Checkbox
}

// ShowUXBaselineCreate opens the baseline creation flow: pick a stored report,
// preview its content, enter a stable name, and confirm the save.
func (a *App) ShowUXBaselineCreate() *UXBaselineSaveScreen {
	return a.showUXBaselineSave("")
}

// ShowUXBaselineUpdate opens the update flow for an existing baseline: pick a
// stored report, preview the diff against the stored baseline, and confirm.
func (a *App) ShowUXBaselineUpdate(name string) *UXBaselineSaveScreen {
	return a.showUXBaselineSave(name)
}

func (a *App) showUXBaselineSave(updateName string) *UXBaselineSaveScreen {
	screen := &UXBaselineSaveScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Filter: tview.NewInputField(), List: a.newList(), Preview: tview.NewTextView(), Form: newFocusedForm(a),
		updateName: updateName,
	}
	if screen.updating() {
		previous, err := a.Service.LoadUXBaseline(updateName)
		if err != nil {
			a.setError(err)
			return nil
		}
		screen.previous = previous
	}
	title := l10n.Tr("tui.ux_baseline_create_title")
	if screen.updating() {
		title = l10n.Tr("tui.ux_baseline_update_title", updateName)
	}
	screen.Filter.SetLabel(a.actionText(ActionUXBaselineSave, l10n.Tr("tui.fuzzy"))).SetChangedFunc(func(text string) {
		screen.filter = text
		screen.refreshList()
	})
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXBaselineSave), title))
	screen.List.SetChangedFunc(func(index int, _, _ string, _ rune) { screen.previewAt(index) })
	screen.List.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		screen.previewAt(index)
		if !screen.updating() {
			a.Application.SetFocus(screen.nameField)
		}
	})
	screen.Preview.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXBaselineSave), l10n.Tr("tui.preview")))
	screen.Preview.SetWrap(true).SetScrollable(true).SetDynamicColors(true)

	screen.copySnapshots = tview.NewCheckbox().SetLabel(l10n.Tr("tui.ux_baseline_create_copy")).
		SetChangedFunc(func(bool) { screen.preview() })
	screen.Form.AddFormItem(screen.copySnapshots)
	if !screen.updating() {
		screen.nameField = tview.NewInputField().SetLabel(l10n.Tr("tui.ux_baseline_create_name"))
		screen.Form.AddFormItem(screen.nameField)
	}
	saveLabel := l10n.Tr("tui.ux_baseline_create_save")
	formTitle := l10n.Tr("tui.ux_baseline_create_form")
	if screen.updating() {
		saveLabel = l10n.Tr("tui.ux_baseline_update_save")
		formTitle = l10n.Tr("tui.ux_baseline_update_title", updateName)
	}
	screen.Form.AddButton(a.iconText(iconSave, saveLabel), screen.requestSave).
		AddButton(a.iconText(iconCancel, l10n.Tr("tui.cancel")), screen.Close)
	screen.Form.SetButtonsAlign(tview.AlignCenter).SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXBaselineSave), formTitle))

	body := tview.NewFlex().AddItem(screen.List, 0, 1, true).AddItem(screen.Preview, 0, 2, false)
	formHeight := 6
	if screen.updating() {
		formHeight = 4
	}
	screen.Layout.AddItem(screen.Filter, 1, 0, true).AddItem(body, 0, 3, true).AddItem(screen.Form, formHeight, 0, false)
	screen.Layout.SetInputCapture(screen.handleInput)
	screen.refreshReports()
	a.activeUXBaselineSave = screen
	a.Pages.AddAndSwitchToPage("ux-baseline-save", screen.Layout, true)
	a.Application.SetFocus(screen.Filter)
	return screen
}

func (s *UXBaselineSaveScreen) updating() bool {
	return s.updateName != ""
}

func (s *UXBaselineSaveScreen) handleInput(event *tcell.EventKey) *tcell.EventKey {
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

func (s *UXBaselineSaveScreen) refreshReports() {
	s.reports = s.app.Service.ListUXReports()
	s.refreshList()
}

func (s *UXBaselineSaveScreen) refreshList() {
	s.List.Clear()
	for _, listed := range s.filterReports() {
		s.List.AddItem(tview.Escape(uxReportLabel(listed)), tview.Escape(uxReportSecondary(listed)), 0, nil)
	}
	if len(s.reports) == 0 || s.List.GetItemCount() == 0 {
		s.Preview.SetText(l10n.Tr("tui.ux_baseline_create_no_reports"))
		return
	}
	s.List.SetCurrentItem(0)
	s.previewAt(0)
}

func (s *UXBaselineSaveScreen) filterReports() []ux.ListedReport {
	return filterUXReports(s.reports, s.filter)
}

func filterUXReports(reports []ux.ListedReport, pattern string) []ux.ListedReport {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return reports
	}
	filtered := make([]ux.ListedReport, 0, len(reports))
	for _, listed := range reports {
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

func (s *UXBaselineSaveScreen) selected() (ux.ListedReport, bool) {
	return s.reportAt(s.List.GetCurrentItem())
}

// reportAt returns the filtered report at the given list index. Selection
// callbacks fire before tview moves the current item, so they must pass the
// index explicitly instead of reading GetCurrentItem.
func (s *UXBaselineSaveScreen) reportAt(index int) (ux.ListedReport, bool) {
	filtered := s.filterReports()
	if index < 0 || index >= len(filtered) {
		return ux.ListedReport{}, false
	}
	return filtered[index], true
}

func (s *UXBaselineSaveScreen) preview() {
	s.previewAt(s.List.GetCurrentItem())
}

// previewAt renders the report at the given list index. Selection callbacks
// fire before tview moves the current item, so they must pass the index
// explicitly instead of reading GetCurrentItem.
func (s *UXBaselineSaveScreen) previewAt(index int) {
	listed, ok := s.reportAt(index)
	if !ok {
		s.Preview.SetText(l10n.Tr("tui.ux_baseline_create_no_reports"))
		return
	}
	if listed.Error != nil {
		s.Preview.SetText(l10n.Tr("tui.ux_report_unreadable", listed.Error))
		return
	}
	if !s.updating() {
		s.Preview.SetText(uxReportPreviewText(listed.Report))
		return
	}
	diff, err := s.app.Service.PreviewUXBaselineUpdate(s.updateName, listed.Report.ID, s.copySnapshots.IsChecked())
	if err != nil {
		s.Preview.SetText(s.saveError(err).Error())
		return
	}
	s.Preview.SetText(uxBaselineDiffText(s.updateName, diff))
}

func (s *UXBaselineSaveScreen) requestSave() {
	listed, ok := s.selected()
	if !ok {
		s.app.setError(errors.New(l10n.Tr("tui.ux_baseline_create_report_required")))
		return
	}
	if listed.Error != nil {
		s.app.setError(errors.New(l10n.Tr("tui.ux_report_unreadable", listed.Error)))
		return
	}
	name := s.updateName
	if !s.updating() {
		name = strings.TrimSpace(s.nameField.GetText())
		if name == "" {
			s.app.setError(errors.New(l10n.Tr("tui.ux_baseline_create_name_required")))
			return
		}
	}
	saveLabel := l10n.Tr("tui.ux_baseline_create_save")
	message := l10n.Tr("tui.ux_baseline_create_confirm", name, listed.Report.ID)
	if s.updating() {
		saveLabel = l10n.Tr("tui.ux_baseline_update_save")
		message = l10n.Tr("tui.ux_baseline_update_confirm", name, listed.Report.ID)
	}
	colors := s.app.ColorTheme
	modal := tview.NewModal().SetText(message).
		AddButtons([]string{saveLabel, l10n.Tr("tui.cancel")})
	modal.SetButtonStyle(tcell.StyleDefault.Foreground(colors.ButtonText).Background(colors.ButtonBackground)).
		SetButtonActivatedStyle(tcell.StyleDefault.Foreground(colors.Styles.PrimitiveBackgroundColor).Background(colors.Highlight))
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		s.app.Pages.RemovePage("ux-baseline-save-confirm")
		if buttonIndex != 0 {
			s.app.Application.SetFocus(s.Form)
			return
		}
		if s.updating() {
			s.applyUpdate(listed.Report.ID)
			return
		}
		s.applySave(name, listed.Report.ID)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			s.app.Pages.RemovePage("ux-baseline-save-confirm")
			s.app.Application.SetFocus(s.Form)
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("ux-baseline-save-confirm", modal, true)
	s.app.Application.SetFocus(modal)
}

func (s *UXBaselineSaveScreen) applySave(name, reportID string) {
	if _, err := s.app.Service.CreateUXBaseline(context.Background(), name, reportID, s.copySnapshots.IsChecked()); err != nil {
		s.app.setError(s.saveError(err))
		return
	}
	s.Close()
	s.app.Status.SetText(l10n.Tr("tui.ux_baseline_create_saved", name))
}

func (s *UXBaselineSaveScreen) applyUpdate(reportID string) {
	result, err := s.app.Service.UpdateUXBaseline(context.Background(), s.updateName, reportID, s.copySnapshots.IsChecked())
	if err != nil {
		s.app.setError(s.saveError(err))
		return
	}
	s.Close()
	if !result.Changed {
		s.app.Status.SetText(l10n.Tr("tui.ux_baseline_update_unchanged", result.Name))
		return
	}
	s.app.Status.SetText(l10n.Tr("tui.ux_baseline_updated", result.Name, result.ReportID))
}

func (s *UXBaselineSaveScreen) saveError(err error) error {
	var exists *service.UXBaselineExistsError
	if errors.As(err, &exists) {
		return errors.New(l10n.Tr("error.ux_baseline_exists", exists.Name))
	}
	var unfinished *service.UXReportUnfinishedError
	if errors.As(err, &unfinished) {
		return errors.New(l10n.Tr("error.ux_report_unfinished", unfinished.ReportID, unfinished.EndReason))
	}
	var missing *service.UXBaselineMissingError
	if errors.As(err, &missing) {
		return errors.New(l10n.Tr("error.ux_baseline_missing", missing.Name))
	}
	var source *service.UXBaselineSourceError
	if errors.As(err, &source) {
		return errors.New(l10n.Tr("error.ux_baseline_source", source.ReportID, source.Cause))
	}
	var goalErr *service.UXBaselineGoalError
	if errors.As(err, &goalErr) {
		failed := strings.Join(goalErr.FailedCriteria, ", ")
		if failed == "" {
			failed = "-"
		}
		return errors.New(l10n.Tr("error.ux_report_goal_not_achieved", goalErr.ReportID, strconv.FormatBool(goalErr.GoalAchieved), failed))
	}
	var replayErr *service.UXBaselineReplayReportError
	if errors.As(err, &replayErr) {
		return errors.New(l10n.Tr("error.ux_report_replay_source", replayErr.ReportID, replayErr.ReplayOfReportID))
	}
	return err
}

func (s *UXBaselineSaveScreen) Close() {
	s.app.activeUXBaselineSave = nil
	s.app.Pages.RemovePage("ux-baseline-save")
	s.app.Pages.RemovePage("ux-baseline-save-confirm")
	if detail := s.app.activeUXBaseline; detail != nil {
		detail.Refresh()
		s.app.Pages.SwitchToPage("ux-baseline")
		s.app.Application.SetFocus(detail.View)
		return
	}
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

// uxBaselineDiffText renders the update preview: what the stored baseline and
// the rebuilt baseline disagree on, with stable identifiers only.
func uxBaselineDiffText(name string, diff ux.BaselineDiff) string {
	var b strings.Builder
	b.WriteString(l10n.Tr("tui.ux_baseline_diff_source", diff.Source.Old, diff.Source.New) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_diff_versions", diff.Scenario.Old+" · fixture "+diff.Fixture.Old+" · rules "+diff.Rules.Old, diff.Scenario.New+" · fixture "+diff.Fixture.New+" · rules "+diff.Rules.New) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_diff_goal", yesNoText(diff.Goal.Old), yesNoText(diff.Goal.New)) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_diff_snapshots", yesNoText(diff.Snapshots.Old), yesNoText(diff.Snapshots.New)) + "\n")
	if diff.Empty() {
		b.WriteString("\n" + l10n.Tr("tui.ux_baseline_diff_none") + "\n")
		return b.String()
	}
	if len(diff.Criteria) > 0 {
		b.WriteString("\n" + l10n.Tr("tui.ux_baseline_diff_criteria", len(diff.Criteria)) + "\n")
		for _, change := range diff.Criteria {
			b.WriteString(l10n.Tr("tui.ux_baseline_diff_criterion", change.CriterionID, criterionStateText(change.Old), criterionStateText(change.New)) + "\n")
		}
	}
	for _, section := range []struct {
		count  int
		key    string
		deltas []ux.FindingDelta
	}{
		{len(diff.FindingsFixed), "tui.ux_baseline_diff_fixed", diff.FindingsFixed},
		{len(diff.FindingsNew), "tui.ux_baseline_diff_new", diff.FindingsNew},
		{len(diff.FindingsUnchanged), "tui.ux_baseline_diff_unchanged_findings", diff.FindingsUnchanged},
	} {
		b.WriteString("\n" + l10n.Tr(section.key, section.count) + "\n")
		for _, delta := range section.deltas {
			b.WriteString(l10n.Tr("tui.ux_baseline_diff_finding", delta.Fingerprint, delta.FindingID) + "\n")
		}
	}
	return b.String()
}

func yesNoText(value string) string {
	achieved, err := strconv.ParseBool(value)
	if err != nil {
		return value
	}
	return yesNo(achieved)
}

func criterionStateText(state string) string {
	switch state {
	case ux.CriterionAchieved:
		return l10n.Tr("tui.yes")
	case ux.CriterionFailed:
		return l10n.Tr("tui.no")
	default:
		return l10n.Tr("tui.ux_baseline_state_absent")
	}
}
