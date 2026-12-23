package tui

import (
	"context"
	"errors"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type UXReplayScreen struct {
	app    *App
	Layout *tview.Flex
	View   *tview.TextView
}

func (a *App) startUXReplayDriver(ctx context.Context, scenario ux.Scenario, _ ux.Persona, options ux.SessionOptions) (ux.SessionDriver, error) {
	driver, err := StartUXDriver(ctx, scenario.Fixture, UXDriverOptions{
		Width: options.Width, Height: options.Height, App: UXAppOptions{Config: a.Config},
	})
	if errors.Is(err, ErrUXSessionActive) {
		return nil, ux.ErrSessionActive
	}
	return driver, err
}

func (a *App) replayUXReport(reportID string) {
	manager := ux.NewSessionManager(a.uxSessionDriverFactory)
	defer func() { _ = manager.Shutdown(context.Background()) }()
	outcome, err := ux.ReplayReport(context.Background(), manager, a.Service.Root(), reportID)
	if errors.Is(err, ux.ErrSessionActive) {
		a.Status.SetText(l10n.Tr("tui.ux_replay_session_active"))
		return
	}
	if err != nil {
		a.setError(err)
		return
	}
	a.ShowUXReplay(outcome)
	a.Status.SetText(l10n.Tr("tui.ux_replay_done", outcome.Current.ID))
}

func (a *App) ShowUXReplay(outcome ux.ReplayOutcome) *UXReplayScreen {
	screen := &UXReplayScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow), View: tview.NewTextView(),
	}
	screen.View.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXBaseline), l10n.Tr("tui.ux_replay_title")))
	screen.View.SetWrap(true).SetScrollable(true).SetDynamicColors(true)
	screen.View.SetText(uxReplayOutcomeText(outcome))
	footer := tview.NewTextView().SetText(l10n.Tr("tui.ux_report_footer"))
	screen.Layout.AddItem(screen.View, 0, 1, true).AddItem(footer, 1, 0, false)
	screen.Layout.SetInputCapture(screen.handleInput)
	a.Pages.RemovePage("ux-replay")
	a.activeUXReplay = screen
	a.Pages.AddAndSwitchToPage("ux-replay", screen.Layout, true)
	a.Application.SetFocus(screen.View)
	return screen
}

func uxReplayOutcomeText(outcome ux.ReplayOutcome) string {
	var b strings.Builder
	b.WriteString(l10n.Tr("tui.ux_replay_report", outcome.Current.ID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_replay_source", outcome.Baseline.ID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_replay_goal", yesNo(outcome.Baseline.GoalAchieved), yesNo(outcome.Current.GoalAchieved)) + "\n")
	b.WriteString(l10n.Tr("tui.ux_replay_steps", len(outcome.Current.Steps)) + "\n")
	b.WriteString(l10n.Tr("tui.ux_report_end_reason", outcome.Current.EndReason) + "\n\n")
	b.WriteString(l10n.Tr("tui.ux_replay_criteria", len(outcome.Criteria)) + "\n")
	for _, criterion := range outcome.Criteria {
		mark := "≠"
		if criterion.Same {
			mark = "="
		}
		b.WriteString(l10n.Tr("tui.ux_replay_criterion", mark, criterion.CriterionID, yesNo(criterion.BaselineAchieved), yesNo(criterion.CurrentAchieved)))
		if criterion.BaselineActual != "" || criterion.CurrentActual != "" {
			b.WriteString(l10n.Tr("tui.ux_replay_actual", criterion.BaselineActual, criterion.CurrentActual))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (s *UXReplayScreen) handleInput(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyEscape {
		s.Close()
		return nil
	}
	return event
}

func (s *UXReplayScreen) Close() {
	if s.app.activeUXReplay != s {
		return
	}
	s.app.activeUXReplay = nil
	s.app.Pages.RemovePage("ux-replay")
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
