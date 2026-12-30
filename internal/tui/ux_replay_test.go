package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
)

type replaySessionDriver struct {
	actions int
	closed  int
}

func (d *replaySessionDriver) Perform(context.Context, ux.Action) error {
	d.actions++
	return nil
}

func (d *replaySessionDriver) Snapshot(context.Context) (ux.UXSnapshot, error) {
	return ux.UXSnapshot{
		Page: "main", Width: 80, Height: 24, Text: fmt.Sprintf("Sample epic; actions=%d", d.actions),
		Controls: []ux.ControlSnapshot{{ControlID: "main.entities", Value: "Sample epic", Enabled: true, Visible: true}},
	}, nil
}

func (d *replaySessionDriver) Close(context.Context) error {
	d.closed++
	return nil
}

func TestUXBaselineReplayShowsOutcomeAndClosesSession(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	report := seedUXBaselineReport(t, app, "RPT-REPLAY-SOURCE")
	report.GoalAchieved = false
	report.Criteria = []ux.CriterionResult{{CriterionID: "criterion-1", Achieved: false, Actual: "missing"}}
	if _, err := ux.NewStore(app.Service.Root()).Save(report); err != nil {
		t.Fatal(err)
	}
	seedUXBaseline(t, app, "checkout-baseline", report.ID, false)
	driver := &replaySessionDriver{}
	app.uxSessionDriverFactory = func(context.Context, ux.Scenario, ux.Persona, ux.SessionOptions) (ux.SessionDriver, error) {
		return driver, nil
	}

	browser := app.ShowUXResources()
	selectBaselineEntry(t, browser, "checkout-baseline")
	browser.OpenSelected()
	baseline := app.activeUXBaseline
	if hints := app.Actions.HintsFor("ux-baseline"); !strings.Contains(hints, "r replay") {
		t.Fatalf("baseline hints = %q", hints)
	}
	baseline.handleInput(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone))

	replay := app.activeUXReplay
	if replay == nil {
		t.Fatalf("replay screen was not opened: %s", app.Status.GetText(true))
	}
	if driver.actions != len(report.Steps) || driver.closed != 1 {
		t.Fatalf("replay driver actions = %d, closed = %d", driver.actions, driver.closed)
	}
	text := replay.View.GetText(true)
	for _, wanted := range []string{
		"Source report: RPT-REPLAY-SOURCE", "Goal achieved: no → yes", "Steps: 3", "End reason: finished",
		"Criteria comparison (1)", "≠ criterion-1: no → yes", "actual: missing →",
	} {
		if !strings.Contains(text, wanted) {
			t.Fatalf("replay outcome misses %q:\n%s", wanted, text)
		}
	}
	newReportID := app.activeUXReplay.View.GetText(true)
	if !strings.Contains(newReportID, "New report: RPT-") {
		t.Fatalf("new report ID missing:\n%s", newReportID)
	}
	drawn := drawResourceScreen(t, app)
	if !strings.Contains(drawn, "Replay result") || !strings.Contains(app.Actions.HintsFor(app.frontPage()), "Esc close") {
		t.Fatalf("replay screen =\n%s\nhints = %s", drawn, app.Actions.HintsFor(app.frontPage()))
	}

	replay.handleInput(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if app.activeUXReplay != nil || app.activeUXBaseline != baseline {
		t.Fatalf("close did not return to baseline: replay=%#v baseline=%#v", app.activeUXReplay, app.activeUXBaseline)
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline" {
		t.Fatalf("front page after replay close = %s", page)
	}
	source, err := ux.NewStore(app.Service.Root()).Load(report.ID)
	if err != nil || source.ReplayOfReportID != "" || source.GoalAchieved {
		t.Fatalf("source report changed: %#v, %v", source, err)
	}
}

func TestUXBaselineReplayUsesIsolatedTUI(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	report := seedUXBaselineReport(t, app, "RPT-REPLAY-REAL")
	seedUXBaseline(t, app, "checkout-baseline", report.ID, false)
	browser := app.ShowUXResources()
	selectBaselineEntry(t, browser, "checkout-baseline")
	browser.OpenSelected()

	app.activeUXBaseline.handleInput(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone))
	if app.activeUXReplay == nil {
		t.Fatalf("real TUI replay failed: %s", app.Status.GetText(true))
	}
	if err := acquireUXSession(); err != nil {
		t.Fatalf("replay left its isolated session active: %v", err)
	}
	releaseUXSession()
}

func TestUXBaselineReplayRejectsActiveSmokeSession(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	report := seedUXBaselineReport(t, app, "RPT-REPLAY-BUSY")
	seedUXBaseline(t, app, "checkout-baseline", report.ID, false)
	browser := app.ShowUXResources()
	selectBaselineEntry(t, browser, "checkout-baseline")
	browser.OpenSelected()
	if err := acquireUXSession(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(releaseUXSession)

	app.activeUXBaseline.handleInput(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone))
	if app.activeUXReplay != nil {
		t.Fatal("replay opened while another UX session was active")
	}
	if status := app.Status.GetText(true); !strings.Contains(status, l10n.Tr("tui.ux_replay_session_active")) {
		t.Fatalf("active session status = %q", status)
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline" {
		t.Fatalf("front page after rejected replay = %s", page)
	}
}
