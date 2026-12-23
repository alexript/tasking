package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
)

func openRegressionRun(t *testing.T, app *App) *RegressionRunScreen {
	t.Helper()
	screen := app.activeRegressions
	if screen == nil {
		t.Fatal("regression browser is not open")
	}
	if screen.OpenPlan(1) == nil {
		t.Fatal("plan viewer did not open")
	}
	capture := screen.viewer.TextView.GetInputCapture()
	if capture == nil {
		t.Fatal("viewer has no input capture")
	}
	if capture(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone)) != nil {
		t.Fatal("r was not consumed by the viewer")
	}
	run := app.activeRegressionRun
	if run == nil {
		t.Fatal("r did not open the run screen")
	}
	return run
}

func newRegressionRunTestApp(t *testing.T) (*App, *domain.RegressionPlan) {
	t.Helper()
	app, task := newTestApp(t)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Login regression", Description: "End to end login checks",
		Cases: []domain.RegressionCase{
			{Title: "Valid login", Steps: []string{"Open login", "Submit"}, Expected: "Dashboard opens", Enabled: true},
			{Title: "Wrong password", Steps: []string{"Open login", "Submit"}, Expected: "Error shown", Enabled: true},
			{Title: "Legacy flow", Enabled: false},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	return app, plan
}

func TestRegressionRunScreenWalkAndDraft(t *testing.T) {
	app, plan := newRegressionRunTestApp(t)
	screen := app.activeRegressions
	run := openRegressionRun(t, app)

	if got := run.Header.GetText(true); !strings.Contains(got, l10n.Tr("tui.regression_run_case", 1, 3)) {
		t.Fatalf("header misses progress: %q", got)
	}
	counts, status := run.summary()
	if counts.NotRun != 2 || counts.Skipped != 1 || status != domain.RunStatusNotRun {
		t.Fatalf("initial summary = %+v %s", counts, status)
	}

	run.setStatus(domain.RunStatusFail)
	counts, status = run.summary()
	if counts.Fail != 1 || status != domain.RunStatusFail {
		t.Fatalf("summary after fail = %+v %s", counts, status)
	}
	if cell := run.Cases.GetCell(0, 0); cell.Text != l10n.Tr("tui.regression_status_fail") {
		t.Fatalf("case row status = %q", cell.Text)
	}
	if foreground, _, _ := run.Cases.GetCell(0, 0).Style.Decompose(); foreground != app.ColorTheme.Error {
		t.Fatalf("fail color = %v", foreground)
	}

	run.step(1)
	if got := run.Header.GetText(true); !strings.Contains(got, l10n.Tr("tui.regression_run_case", 2, 3)) {
		t.Fatalf("header after next = %q", got)
	}
	run.setStatus(domain.RunStatusPass)
	if got := run.Header.GetText(true); strings.Count(got, l10n.Tr("tui.regression_status_pass")) != 1 {
		t.Fatalf("header duplicated counts: %q", got)
	}
	run.step(1)
	if item := run.current(); item.Enabled {
		t.Fatal("disabled case is editable")
	}
	if run.note.GetText() != "" {
		t.Fatalf("note prefill for disabled case: %q", run.note.GetText())
	}
	run.setStatus(domain.RunStatusPass)
	if got := run.results[plan.Cases[2].ID].Status; got != domain.RunStatusSkipped {
		t.Fatalf("disabled case status changed: %s", got)
	}
	if got := app.Status.GetText(true); !strings.Contains(got, l10n.Tr("tui.regression_run_disabled_case")) {
		t.Fatalf("status = %q", got)
	}

	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	content := drawRegressionScreen(app, simulation)
	for _, wanted := range []string{"Valid login", "Legacy flow", l10n.Tr("tui.regression_disabled")} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("run screen misses %q:\n%s", wanted, content)
		}
	}

	capture := tcell.NewEventKey(tcell.KeyBacktab, 0, tcell.ModNone)
	if run.Layout.GetInputCapture()(capture) != nil {
		t.Fatal("Backtab was not consumed by the run screen")
	}
	if run.row != 1 {
		t.Fatalf("Backtab did not move to the previous case: row %d", run.row)
	}
	if run.Layout.GetInputCapture()(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone)) != nil {
		t.Fatal("Tab was not consumed by the run screen")
	}
	if focus := app.Application.GetFocus(); focus != run.note {
		t.Fatal("Tab did not focus the note field")
	}
	run.note.SetText("retry after fix")
	if got := run.results[plan.Cases[1].ID].Note; got != "retry after fix" {
		t.Fatalf("note = %q", got)
	}
	if !run.dirty() {
		t.Fatal("run screen is not dirty after edits")
	}

	run.requestClose()
	if !app.Pages.HasPage("regression-run-confirm") {
		t.Fatal("unsaved confirmation did not open")
	}
	run.finishClose(false)
	if app.Pages.HasPage("regression-run-confirm") || app.activeRegressionRun != run {
		t.Fatal("cancelling the confirmation lost the run screen")
	}
	run.finishClose(true)
	if app.activeRegressionRun != nil || app.Pages.HasPage("regression-run") {
		t.Fatal("confirmed close kept the run screen")
	}
	if !app.Pages.HasPage("regression-plan") {
		t.Fatal("close did not return to the plan viewer")
	}
	if runs := app.Service.ListRegressionRuns(plan.ID); len(runs) != 0 {
		t.Fatalf("close recorded a run: %d", len(runs))
	}
	screen.Close()
}

func TestRegressionRunScreenCleanClose(t *testing.T) {
	app, _ := newRegressionRunTestApp(t)
	run := openRegressionRun(t, app)
	run.requestClose()
	if app.activeRegressionRun != nil || app.Pages.HasPage("regression-run-confirm") {
		t.Fatal("clean close opened a confirmation")
	}
	if !app.Pages.HasPage("regression-plan") {
		t.Fatal("close did not return to the plan viewer")
	}
}

func TestRegressionRunScreenNoCases(t *testing.T) {
	app, task := newTestApp(t)
	if _, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Empty plan", Description: "Nothing to run",
	}); err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	screen := app.activeRegressions
	if screen.OpenPlan(1) == nil {
		t.Fatal("plan viewer did not open")
	}
	capture := screen.viewer.TextView.GetInputCapture()
	if capture(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone)) != nil {
		t.Fatal("r was not consumed by the viewer")
	}
	if app.activeRegressionRun != nil {
		t.Fatal("run screen opened for a plan without cases")
	}
	if got := app.Status.GetText(true); !strings.Contains(got, l10n.Tr("tui.regression_run_no_cases")) {
		t.Fatalf("status = %q", got)
	}
	screen.Close()
}
