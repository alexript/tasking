package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type RegressionRunSummaryScreen struct {
	run       *RegressionRunScreen
	Layout    *tview.Flex
	Editor    *scrollableTextArea
	Footer    *tview.TextView
	generated string
}

func (s *RegressionRunScreen) showSummary() {
	if s.readOnly {
		s.app.setError(fmt.Errorf("%s", l10n.Tr("tui.regression_plan_deleted_reject")))
		return
	}
	if s.summaryScreen == nil {
		editor := newScrollableTextArea(s.app)
		editor.SetTextStyle(tcell.StyleDefault.Foreground(s.app.ColorTheme.Styles.PrimaryTextColor).Background(s.app.ColorTheme.Styles.ContrastBackgroundColor))
		editor.SetBackgroundColor(s.app.ColorTheme.Styles.ContrastBackgroundColor)
		editor.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionRegressions), l10n.Tr("tui.regression_run_summary")))
		editor.SetBorderColor(s.app.ColorTheme.Styles.BorderColor).SetTitleColor(s.app.ColorTheme.Styles.TitleColor)
		footer := tview.NewTextView().SetText(l10n.Tr("tui.regression_run_summary_hint")).SetTextColor(s.app.ColorTheme.Muted)
		layout := tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(editor, 0, 1, true).
			AddItem(footer, 1, 0, false)
		s.summaryScreen = &RegressionRunSummaryScreen{run: s, Layout: layout, Editor: editor, Footer: footer}
		layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			switch event.Key() {
			case tcell.KeyEscape:
				s.closeSummary()
				return nil
			case tcell.KeyCtrlS:
				if err := s.recordSummary(); err != nil {
					s.app.setError(err)
				}
				return nil
			}
			return event
		})
		s.summaryScreen.generated = s.summaryMarkdown()
		editor.SetText(s.summaryScreen.generated, false)
		s.app.Pages.AddAndSwitchToPage("regression-run-summary", layout, true)
	} else {
		generated := s.summaryMarkdown()
		if s.summaryScreen.Editor.GetText() == s.summaryScreen.generated {
			s.summaryScreen.Editor.SetText(generated, false)
			s.summaryScreen.generated = generated
		}
		s.app.Pages.SwitchToPage("regression-run-summary")
	}
	s.app.Application.SetFocus(s.summaryScreen.Editor)
}

func (s *RegressionRunScreen) closeSummary() {
	s.app.Pages.SwitchToPage("regression-run")
	s.app.Application.SetFocus(s.Cases)
}

func (s *RegressionRunScreen) summaryMarkdown() string {
	counts, status := s.summary()
	var text strings.Builder
	fmt.Fprintf(&text, "# %s\n\n", s.plan.Title)
	for _, item := range s.plan.Cases {
		result := s.results[item.ID]
		fmt.Fprintf(&text, "- **%s** — %s", item.Title, regressionStatusLabel(result.Status))
		if strings.TrimSpace(result.Note) != "" {
			fmt.Fprintf(&text, " — %s: %s", l10n.Tr("tui.regression_run_note"), result.Note)
		}
		text.WriteString("\n")
	}
	fmt.Fprintf(&text, "\n%s · %s %d · %s %d · %s %d · %s %d · %s %d\n",
		l10n.Tr("tui.regression_run_overall", regressionStatusLabel(status)),
		l10n.Tr("tui.regression_status_pass"), counts.Pass,
		l10n.Tr("tui.regression_status_fail"), counts.Fail,
		l10n.Tr("tui.regression_status_blocked"), counts.Blocked,
		l10n.Tr("tui.regression_status_skipped"), counts.Skipped,
		l10n.Tr("tui.regression_not_run"), counts.NotRun)
	return text.String()
}

func (s *RegressionRunScreen) recordSummary() error {
	if s.readOnly || s.summaryScreen == nil {
		return fmt.Errorf("%s", l10n.Tr("tui.regression_plan_deleted_reject"))
	}
	results := make([]domain.RegressionCaseResult, 0, len(s.plan.Cases))
	for _, item := range s.plan.Cases {
		results = append(results, s.results[item.ID])
	}
	_, err := s.app.Service.RecordRegressionRun(context.Background(), s.plan.ID, service.RecordRegressionRunInput{
		ExpectedVersion: &s.version,
		StartedAt:       s.startedAt,
		Results:         results,
		Summary:         s.summaryScreen.Editor.GetText(),
	})
	if errors.Is(err, storage.ErrVersionConflict) {
		return fmt.Errorf("%s: %w", l10n.Tr("tui.regression_run_conflict"), err)
	}
	if err != nil {
		return err
	}
	if browser := s.app.activeRegressions; browser != nil {
		browser.Refresh()
	}
	s.app.refreshRegressionViewer(s.plan.ID)
	s.close()
	s.app.Status.SetText(l10n.Tr("tui.regression_run_recorded"))
	return nil
}
