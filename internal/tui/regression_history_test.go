package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
)

func openRegressionHistory(t *testing.T, app *App) *RegressionRunHistoryScreen {
	t.Helper()
	screen := app.activeRegressions
	if screen == nil {
		t.Fatal("regression browser is not open")
	}
	if screen.viewer == nil && screen.OpenPlan(1) == nil {
		t.Fatal("plan viewer did not open")
	}
	capture := screen.viewer.TextView.GetInputCapture()
	if capture(tcell.NewEventKey(tcell.KeyRune, 'h', tcell.ModNone)) != nil {
		t.Fatal("h was not consumed by the viewer")
	}
	history := app.activeRegressionHistory
	if history == nil {
		t.Fatal("h did not open the run history")
	}
	return history
}

func TestRegressionRunHistoryViewerAndScreens(t *testing.T) {
	app, plan := newRegressionRunTestApp(t)
	screen := app.activeRegressions
	old := time.Now().UTC().Add(-time.Hour)
	if _, err := app.Service.RecordRegressionRun(t.Context(), plan.ID, service.RecordRegressionRunInput{
		StartedAt: old, FinishedAt: old,
		Results: []domain.RegressionCaseResult{
			{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass, Note: "fast"},
			{CaseID: plan.Cases[1].ID, Status: domain.RunStatusFail, Note: "wrong message"},
		},
		Summary: "one failure",
	}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	now := time.Now().UTC()
	if _, err := app.Service.RecordRegressionRun(t.Context(), plan.ID, service.RecordRegressionRunInput{
		StartedAt: now, FinishedAt: now,
		Results: []domain.RegressionCaseResult{
			{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass},
			{CaseID: plan.Cases[1].ID, Status: domain.RunStatusPass},
		},
		Summary: "all good",
	}); err != nil {
		t.Fatal(err)
	}

	runs := app.Service.ListRegressionRuns(plan.ID)
	if len(runs) != 2 {
		t.Fatalf("recorded runs = %d", len(runs))
	}
	oldest, newest := runs[0], runs[1]

	if viewer := screen.OpenPlan(1); viewer == nil {
		t.Fatal("plan viewer did not open")
	}
	text := screen.viewer.GetText(true)
	for _, wanted := range []string{
		l10n.Tr("tui.regression_outcome"),
		l10n.Tr("tui.regression_history"),
		old.Format("2006-01-02 15:04"),
		now.Format("2006-01-02 15:04"),
		regressionStatusLabel(domain.RunStatusPass),
		regressionStatusLabel(domain.RunStatusFail),
	} {
		if !strings.Contains(text, wanted) {
			t.Fatalf("viewer misses %q:\n%s", wanted, text)
		}
	}
	if lines := strings.Count(text, old.Format("2006-01-02 15:04")); lines != 1 {
		t.Fatalf("viewer repeats a history line %d times", lines)
	}
	if index := strings.Index(text, now.Format("2006-01-02 15:04")); index > strings.Index(text, old.Format("2006-01-02 15:04")) {
		t.Fatalf("viewer history is not newest first:\n%s", text)
	}

	history := openRegressionHistory(t, app)
	if app.mode != "regression-run-history" {
		t.Fatalf("history mode = %q", app.mode)
	}
	if history.Table.GetRowCount() != 3 {
		t.Fatalf("history rows = %d", history.Table.GetRowCount())
	}
	if got := history.Table.GetCell(1, 0).Text; got != now.Format("2006-01-02 15:04") {
		t.Fatalf("newest run date = %q", got)
	}
	if got := history.Table.GetCell(1, 1).Text; got != regressionStatusLabel(domain.RunStatusPass) {
		t.Fatalf("newest run status = %q", got)
	}
	if foreground, _, _ := history.Table.GetCell(1, 1).Style.Decompose(); foreground != app.ColorTheme.Accent {
		t.Fatalf("pass color = %v", foreground)
	}
	if got := history.Table.GetCell(2, 0).Text; got != old.Format("2006-01-02 15:04") {
		t.Fatalf("oldest run date = %q", got)
	}
	if got := history.Table.GetCell(2, 1).Text; got != regressionStatusLabel(domain.RunStatusFail) {
		t.Fatalf("oldest run status = %q", got)
	}
	if foreground, _, _ := history.Table.GetCell(2, 1).Style.Decompose(); foreground != app.ColorTheme.Error {
		t.Fatalf("fail color = %v", foreground)
	}
	if got := history.Table.GetCell(1, 2).Text; got != "2" {
		t.Fatalf("newest pass count = %q", got)
	}
	if got := history.Table.GetCell(1, 3).Text; got != "0" {
		t.Fatalf("newest fail count = %q", got)
	}
	if got := history.Table.GetCell(1, 5).Text; got != "1" {
		t.Fatalf("newest skipped count = %q", got)
	}
	if got := history.Table.GetCell(2, 2).Text; got != "1" {
		t.Fatalf("oldest pass count = %q", got)
	}
	if got := history.Table.GetCell(2, 3).Text; got != "1" {
		t.Fatalf("oldest fail count = %q", got)
	}
	if hints := app.Actions.HintsFor("regression-run-history"); !strings.Contains(hints, l10n.Tr("action.open")) {
		t.Fatalf("history hints = %q", hints)
	}

	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	content := drawRegressionScreen(app, simulation)
	for _, wanted := range []string{strings.TrimSpace(l10n.Tr("tui.regression_history")), old.Format("2006-01-02 15:04")} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("history screen misses %q:\n%s", wanted, content)
		}
	}

	history.Table.Select(2, 0)
	detail := history.OpenRun(2)
	if detail == nil {
		t.Fatal("history did not open the oldest run")
	}
	if app.mode != "regression-run-detail" {
		t.Fatalf("detail mode = %q", app.mode)
	}
	if title := detail.GetTitle(); !strings.Contains(title, string(oldest.ID)) || strings.Contains(title, string(newest.ID)) {
		t.Fatalf("detail title = %q", title)
	}
	body := detail.GetText(true)
	for _, wanted := range []string{
		l10n.Tr("tui.regression_run_started"),
		l10n.Tr("tui.regression_run_finished"),
		l10n.Tr("tui.regression_run_digest"),
		oldest.PlanDigest,
		"1. Valid login — " + regressionStatusLabel(domain.RunStatusPass) + " — " + l10n.Tr("tui.regression_run_note") + ": fast",
		"2. Wrong password — " + regressionStatusLabel(domain.RunStatusFail),
		"3. Legacy flow — " + regressionStatusLabel(domain.RunStatusSkipped),
		l10n.Tr("tui.regression_run_overall", regressionStatusLabel(domain.RunStatusFail)),
		"one failure",
	} {
		if !strings.Contains(body, wanted) {
			t.Fatalf("run detail misses %q:\n%s", wanted, body)
		}
	}
	if strings.Contains(body, "all good") {
		t.Fatalf("run detail leaked another summary:\n%s", body)
	}

	content = drawRegressionScreen(app, simulation)
	for _, wanted := range []string{string(oldest.ID), "1. Valid login", "one failure"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("detail screen misses %q:\n%s", wanted, content)
		}
	}

	if capture := detail.TextView.GetInputCapture(); capture(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)) != nil {
		t.Fatal("Esc was not consumed by the run detail")
	}
	if app.mode != "regression-run-history" || !app.Pages.HasPage("regression-run-history") {
		t.Fatalf("detail close did not return to the history: %q", app.mode)
	}
	if focus := app.Application.GetFocus(); focus != history.Table {
		t.Fatalf("detail close focus = %T", focus)
	}
	history.Close()
	if app.mode != "regression-plan" || app.Pages.HasPage("regression-run-history") {
		t.Fatalf("history close mode = %q", app.mode)
	}
	if focus := app.Application.GetFocus(); focus != screen.viewer.TextView {
		t.Fatalf("history close focus = %T", focus)
	}
	screen.Close()
}

func TestRegressionRunHistoryAppendOnly(t *testing.T) {
	app, plan := newRegressionRunTestApp(t)
	now := time.Now().UTC()
	if _, err := app.Service.RecordRegressionRun(t.Context(), plan.ID, service.RecordRegressionRunInput{
		StartedAt: now, FinishedAt: now,
		Results: []domain.RegressionCaseResult{
			{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass, Note: "kept"},
			{CaseID: plan.Cases[1].ID, Status: domain.RunStatusFail},
		},
		Summary: "first run",
	}); err != nil {
		t.Fatal(err)
	}
	first := app.Service.ListRegressionRuns(plan.ID)[0]

	run := openRegressionRun(t, app)
	run.setStatus(domain.RunStatusPass)
	run.next()
	run.setStatus(domain.RunStatusPass)
	run.next()
	if run.summaryScreen == nil {
		t.Fatal("finishing enabled cases did not open the summary")
	}
	if event := run.summaryScreen.Layout.GetInputCapture()(tcell.NewEventKey(tcell.KeyCtrlS, 's', tcell.ModNone)); event != nil {
		t.Fatal("Ctrl+S was not consumed by the summary")
	}
	if !app.Pages.HasPage("regression-plan") || app.activeRegressionRun != nil {
		t.Fatal("recording did not return to the plan viewer")
	}

	after := app.Service.ListRegressionRuns(plan.ID)
	if len(after) != 2 {
		t.Fatalf("append-only runs = %d", len(after))
	}
	stored := after[0]
	if stored.ID != first.ID || stored.PlanDigest != first.PlanDigest || stored.Summary != first.Summary ||
		!stored.CreatedAt.Equal(first.CreatedAt) || !stored.StartedAt.Equal(first.StartedAt) {
		t.Fatalf("append-only violated for the first run: %#v vs %#v", stored, first)
	}
	if len(stored.Results) != len(first.Results) || stored.Results[0].Note != "kept" || stored.Results[1].Status != domain.RunStatusFail {
		t.Fatalf("append-only violated for the first run results: %#v", stored.Results)
	}

	history := openRegressionHistory(t, app)
	if history.Table.GetRowCount() != 3 {
		t.Fatalf("history rows = %d", history.Table.GetRowCount())
	}
	if got := history.Table.GetCell(1, 1).Text; got != regressionStatusLabel(domain.RunStatusPass) {
		t.Fatalf("newest run status = %q", got)
	}
	if got := history.Table.GetCell(2, 1).Text; got != regressionStatusLabel(domain.RunStatusFail) {
		t.Fatalf("oldest run status = %q", got)
	}
	text := app.activeRegressions.viewer.GetText(true)
	if strings.Count(text, "first run") != 0 {
		t.Fatal("viewer history leaked run summaries")
	}
	if index := strings.Index(text, l10n.Tr("tui.regression_status_pass")); index > strings.Index(text, l10n.Tr("tui.regression_status_fail")) && strings.Contains(text, l10n.Tr("tui.regression_status_fail")) {
		t.Fatalf("viewer history is not newest first:\n%s", text)
	}
	history.Close()
	app.activeRegressions.Close()
}

func TestRegressionRunHistoryEmpty(t *testing.T) {
	app, _ := newRegressionRunTestApp(t)
	screen := app.activeRegressions
	if viewer := screen.OpenPlan(1); viewer == nil {
		t.Fatal("plan viewer did not open")
	}
	if text := screen.viewer.GetText(true); strings.Contains(text, l10n.Tr("tui.regression_history")) {
		t.Fatalf("viewer shows a history section without runs:\n%s", text)
	}
	history := openRegressionHistory(t, app)
	if cell := history.Table.GetCell(1, 0); cell == nil || cell.Text != l10n.Tr("tui.no_regression_runs") {
		t.Fatalf("empty history row = %#v", cell)
	}
	if history.OpenRun(1) != nil || app.Pages.HasPage("regression-run-detail") {
		t.Fatal("empty history opened a run")
	}
	history.Close()
	screen.Close()
}

func TestRegressionRunHistoryDeletedPlan(t *testing.T) {
	app, plan := newRegressionRunTestApp(t)
	screen := app.activeRegressions
	if screen.OpenPlan(1) == nil {
		t.Fatal("plan viewer did not open")
	}
	version, err := app.Service.RegressionPlanVersion(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Service.DeleteRegressionPlan(t.Context(), plan.ID, &version); err != nil {
		t.Fatal(err)
	}
	app.refreshRegressionViewer(plan.ID)
	capture := screen.viewer.TextView.GetInputCapture()
	if capture(tcell.NewEventKey(tcell.KeyRune, 'h', tcell.ModNone)) != nil {
		t.Fatal("h was not consumed by the deleted viewer")
	}
	if app.activeRegressionHistory == nil {
		t.Fatal("history did not open for a deleted plan")
	}
	if cell := app.activeRegressionHistory.Table.GetCell(1, 0); cell == nil || cell.Text != l10n.Tr("tui.no_regression_runs") {
		t.Fatalf("deleted plan history row = %#v", cell)
	}
	app.activeRegressionHistory.Close()
	screen.Close()
}
