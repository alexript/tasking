package tui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// scenarioSmokeState tracks one isolated scenario smoke run: the session
// manager, the terminal size, and whether the run already finished.
type scenarioSmokeState struct {
	manager   *ux.SessionManager
	sessionID string
	width     int
	height    int
	view      *tview.TextView
	finished  bool
}

// scenarioSmokePick is the persona and terminal size picker of a scenario
// smoke run; it carries the validated saved scenario to start.
type scenarioSmokePick struct {
	scenario ux.Scenario
	personas []ux.Persona
	width    int
	height   int
	hint     *tview.TextView
}

// requestScenarioSmoke validates the saved scenario and opens the persona
// picker for an isolated smoke run through the same machinery as
// tasking_ux_start.
func (f *ScenarioForm) requestScenarioSmoke() {
	if f.creatingNow {
		f.app.Status.SetText(l10n.Tr("tui.scenario_smoke_unsaved"))
		return
	}
	snapshot, err := f.app.Service.ReadUXResource(f.path)
	if err != nil {
		f.app.setError(err)
		return
	}
	issues, err := ux.ValidateResourceIssues(f.path, snapshot.Content)
	if err != nil {
		f.app.setError(err)
		return
	}
	var blocking []ux.ResourceIssue
	for _, issue := range issues {
		if issue.Blocking() {
			blocking = append(blocking, issue)
		}
	}
	if len(blocking) > 0 {
		f.showScenarioSmokeIssues(blocking)
		return
	}
	scenario, err := ux.ParseResource[ux.Scenario](f.path, strings.NewReader(string(snapshot.Content)))
	if err != nil {
		f.app.setError(err)
		return
	}
	personas, err := ux.LoadPersonas(f.app.Service.Root())
	if err != nil {
		f.app.setError(err)
		return
	}
	if len(personas) == 0 {
		f.app.Status.SetText(l10n.Tr("tui.scenario_smoke_no_personas"))
		return
	}
	f.showScenarioSmokePicker(scenario, personas)
}

func (f *ScenarioForm) showScenarioSmokeIssues(issues []ux.ResourceIssue) {
	list := tview.NewList()
	for _, issue := range issues {
		list.AddItem(tview.Escape(issue.Field+": "+issue.Message), "", 0, nil)
	}
	panel := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.scenario_smoke_issues")).SetTextAlign(tview.AlignCenter), 1, 0, false).
		AddItem(list, 0, 1, false)
	panel.SetBorder(true)
	panel.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyEnter {
			f.closeScenarioSmokeIssues()
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("scenario-smoke-issues", panel, true)
	f.app.Application.SetFocus(list)
}

func (f *ScenarioForm) closeScenarioSmokeIssues() {
	f.app.Pages.RemovePage("scenario-smoke-issues")
	f.app.Pages.SwitchToPage("scenario-form")
	f.app.Application.SetFocus(f.Form)
}

func (f *ScenarioForm) showScenarioSmokePicker(scenario ux.Scenario, personas []ux.Persona) {
	f.smokePick = &scenarioSmokePick{scenario: scenario, personas: personas, width: 120, height: 40}
	list := tview.NewList()
	for _, persona := range personas {
		persona := persona
		list.AddItem(tview.Escape(persona.ID+" · "+persona.Name), tview.Escape(persona.Description), 0, func() {
			f.startScenarioSmoke(persona)
		})
	}
	f.smokePick.hint = tview.NewTextView().SetTextAlign(tview.AlignCenter)
	f.refreshScenarioSmokePickHint()
	panel := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.scenario_smoke")).SetTextAlign(tview.AlignCenter), 1, 0, false).
		AddItem(list, 0, 1, false).
		AddItem(f.smokePick.hint, 1, 0, false)
	panel.SetBorder(true)
	panel.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			f.closeScenarioSmokePicker()
			return nil
		case tcell.KeyRune:
			if event.Rune() == 's' {
				if f.smokePick.width == 120 {
					f.smokePick.width, f.smokePick.height = 80, 24
				} else {
					f.smokePick.width, f.smokePick.height = 120, 40
				}
				f.refreshScenarioSmokePickHint()
				return nil
			}
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("scenario-smoke-pick", panel, true)
	f.app.Application.SetFocus(list)
}

func (f *ScenarioForm) refreshScenarioSmokePickHint() {
	if f.smokePick != nil && f.smokePick.hint != nil {
		f.smokePick.hint.SetText(fmt.Sprintf("%d×%d · %s", f.smokePick.width, f.smokePick.height, l10n.Tr("tui.persona_smoke_hint")))
	}
}

func (f *ScenarioForm) closeScenarioSmokePicker() {
	f.smokePick = nil
	f.app.Pages.RemovePage("scenario-smoke-pick")
	f.app.Pages.SwitchToPage("scenario-form")
	f.app.Application.SetFocus(f.Form)
}

// startScenarioSmoke launches an isolated session on the saved scenario with
// the picked persona; loader errors surface in the scenario editor without
// touching the original project.
func (f *ScenarioForm) startScenarioSmoke(persona ux.Persona) {
	f.app.Pages.RemovePage("scenario-smoke-pick")
	scenario := f.smokePick.scenario
	width, height := f.smokePick.width, f.smokePick.height
	f.smokePick = nil
	manager := ux.NewSessionManager(func(ctx context.Context, scenario ux.Scenario, _ ux.Persona, options ux.SessionOptions) (ux.SessionDriver, error) {
		driver, err := StartUXDriver(ctx, scenario.Fixture, UXDriverOptions{
			Width: options.Width, Height: options.Height, App: UXAppOptions{Config: f.app.Config},
		})
		if errors.Is(err, ErrUXSessionActive) {
			return nil, ux.ErrSessionActive
		}
		return driver, err
	})
	session, err := manager.Start(context.Background(), scenario, persona, ux.SessionOptions{Width: width, Height: height})
	if err != nil {
		f.app.setError(err)
		f.app.Pages.SwitchToPage("scenario-form")
		f.app.Application.SetFocus(f.Form)
		return
	}
	f.smoke = &scenarioSmokeState{manager: manager, sessionID: session.ID, width: width, height: height}
	f.showScenarioSmokeScreen(session)
}

func (f *ScenarioForm) showScenarioSmokeScreen(session ux.Session) {
	view := tview.NewTextView().SetWrap(false).SetDynamicColors(true)
	f.smoke.view = view
	view.SetText(f.scenarioSmokeStartedText(session))
	footer := tview.NewTextView().SetText(l10n.Tr("tui.persona_smoke_finish_hint")).SetTextAlign(tview.AlignCenter)
	panel := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.scenario_smoke", fmt.Sprintf("%d×%d", f.smoke.width, f.smoke.height))).SetTextAlign(tview.AlignCenter), 1, 0, false).
		AddItem(view, 0, 1, false).
		AddItem(footer, 1, 0, false)
	panel.SetBorder(true)
	panel.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEnter, tcell.KeyEscape:
			if f.smoke.finished {
				f.closeScenarioSmokeScreen()
				return nil
			}
			f.finishScenarioSmoke()
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("scenario-smoke", panel, true)
	f.app.Application.SetFocus(panel)
}

func (f *ScenarioForm) scenarioSmokeStartedText(session ux.Session) string {
	var b strings.Builder
	b.WriteString(l10n.Tr("tui.persona") + " " + session.PersonaID + "\n")
	b.WriteString(session.Scenario.ID + " v" + strconv.Itoa(session.Scenario.Version) + "\n\n")
	b.WriteString(l10n.Tr("tui.persona_smoke_goal_label") + ": " + session.Scenario.Goal + "\n\n")
	b.WriteString(l10n.Tr("tui.persona_smoke_criteria_label") + ":\n")
	for _, criterion := range session.Scenario.SuccessCriteria {
		b.WriteString("• " + criterion.Description)
		if summary := ux.CriterionMatcherSummary(criterion); len(summary) > 0 {
			b.WriteString(" · " + strings.Join(summary, ", "))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n" + session.Initial.Text)
	return b.String()
}

func (f *ScenarioForm) finishScenarioSmoke() {
	session, err := f.smoke.manager.Finish(context.Background(), f.smoke.sessionID)
	if err != nil {
		f.app.setError(err)
		return
	}
	report := ux.BuildReport(session, l10n.Tr("tui.scenario_smoke_summary"), false)
	if _, err := ux.NewStore(f.app.Service.Root()).Save(report); err != nil {
		f.app.setError(err)
		return
	}
	achieved := 0
	for _, criterion := range report.Criteria {
		if criterion.Achieved {
			achieved++
		}
	}
	f.smoke.finished = true
	f.smoke.view.SetText(f.scenarioSmokeFinishedText(session, report, achieved))
	f.app.Status.SetText(l10n.Tr("tui.persona_smoke_done", report.ID, achieved, len(report.Criteria)))
}

func (f *ScenarioForm) scenarioSmokeFinishedText(session ux.Session, report ux.Report, achieved int) string {
	var b strings.Builder
	b.WriteString(l10n.Tr("tui.persona_smoke_done", report.ID, achieved, len(report.Criteria)) + "\n\n")
	for _, result := range report.Criteria {
		mark := "✗"
		if result.Achieved {
			mark = "✓"
		}
		b.WriteString(mark + " " + criterionDescription(session, result.CriterionID))
		if result.Actual != "" {
			b.WriteString(" · " + result.Actual)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n" + l10n.Tr("tui.persona_smoke_finish_hint") + "\n")
	return b.String()
}

func (f *ScenarioForm) closeScenarioSmokeScreen() {
	f.smoke = nil
	f.app.Pages.RemovePage("scenario-smoke")
	f.app.Pages.SwitchToPage("scenario-form")
	f.app.Application.SetFocus(f.Form)
}

// shutdownScenarioSmoke releases an active smoke session when the owning
// scenario form closes.
func (f *ScenarioForm) shutdownScenarioSmoke() {
	if f.smoke != nil {
		_ = f.smoke.manager.Shutdown(context.Background())
		f.smoke = nil
	}
	f.smokePick = nil
	f.app.Pages.RemovePage("scenario-smoke-pick")
	f.app.Pages.RemovePage("scenario-smoke")
	f.app.Pages.RemovePage("scenario-smoke-issues")
}
