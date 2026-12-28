package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func newRegressionHelpApp(t *testing.T) (*App, *domain.RegressionPlan) {
	t.Helper()
	app, task := newTestApp(t)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Login regression", Description: "End to end login checks",
		Cases: []domain.RegressionCase{
			{Title: "Valid login", Steps: []string{"Open login", "Submit"}, Expected: "Dashboard opens", Enabled: true},
			{Title: "Wrong password", Steps: []string{"Open login", "Submit"}, Expected: "Error shown", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if app.activeRegressions == nil {
		t.Fatal("g did not open the regression browser")
	}
	return app, plan
}

func openHelpFrom(t *testing.T, app *App, capture func(*tcell.EventKey) *tcell.EventKey, event *tcell.EventKey) *tview.TextView {
	t.Helper()
	if capture(event) != nil {
		t.Fatal("help key was not consumed")
	}
	page, primitive := app.Pages.GetFrontPage()
	if page != "help" {
		t.Fatalf("? did not open help, front page is %s", page)
	}
	help, ok := primitive.(*tview.TextView)
	if !ok {
		t.Fatalf("help page is %T", primitive)
	}
	return help
}

func closeHelpFrom(t *testing.T, app *App, help *tview.TextView, wantedPage string) tview.Primitive {
	t.Helper()
	if help.GetInputCapture()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)) != nil {
		t.Fatal("Escape was not consumed by help")
	}
	page, _ := app.Pages.GetFrontPage()
	if page != wantedPage {
		t.Fatalf("Escape did not return to %s, front page is %s", wantedPage, page)
	}
	return app.Application.GetFocus()
}

func assertHintsContain(t *testing.T, hints string, wanted ...string) {
	t.Helper()
	for _, item := range wanted {
		if !strings.Contains(hints, item) {
			t.Fatalf("hints miss %q: %q", item, hints)
		}
	}
}

func assertHintsOmit(t *testing.T, hints string, unwanted ...string) {
	t.Helper()
	for _, item := range unwanted {
		if strings.Contains(hints, item) {
			t.Fatalf("hints keep %q: %q", item, hints)
		}
	}
}

func TestRegressionBrowserHelpListsBindings(t *testing.T) {
	app, _ := newRegressionHelpApp(t)
	screen := app.activeRegressions
	newPlan := l10n.Tr("action.regression_plan_new")
	open := l10n.Tr("action.open")
	includeDeleted := l10n.Tr("action.regression_include_deleted")
	restore := l10n.Tr("action.restore")
	close := l10n.Tr("action.close")
	edit := l10n.Tr("action.edit")

	hints := app.Actions.HintsFor(app.mode)
	assertHintsContain(t, hints, "Insert "+newPlan, "Enter "+open, "v "+includeDeleted, "u "+restore, "Esc "+close)
	assertHintsOmit(t, hints, "e "+edit)
	if status := app.Status.GetText(false); !strings.Contains(status, newPlan) {
		t.Fatalf("status hints do not follow the regression page: %q", status)
	}

	help := openHelpFrom(t, app, screen.Layout.GetInputCapture(), tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	assertHintsContain(t, help.GetText(true), "Insert "+newPlan, "Enter "+open, "Esc "+close)
	if focus := closeHelpFrom(t, app, help, "regressions"); focus != screen.Table {
		t.Fatalf("help close did not refocus the browser table: %T", focus)
	}

	screen.Close()
	assertHintsOmit(t, app.Actions.HintsFor(app.mode), newPlan)
	if status := app.Status.GetText(false); strings.Contains(status, newPlan) {
		t.Fatalf("status hints keep regression bindings on the main page: %q", status)
	}
}

func TestRegressionViewerHelpBindingsFollowDeletedState(t *testing.T) {
	app, plan := newRegressionHelpApp(t)
	screen := app.activeRegressions
	edit := l10n.Tr("action.edit")
	run := l10n.Tr("action.regression_run")
	restore := l10n.Tr("action.restore")
	deleteLabel := l10n.Tr("action.delete")

	if viewer := screen.OpenPlan(1); viewer == nil {
		t.Fatal("plan viewer is nil")
	}
	viewerCapture := screen.viewer.TextView.GetInputCapture()
	help := openHelpFrom(t, app, viewerCapture, tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	assertHintsContain(t, help.GetText(true), "Delete "+deleteLabel, "e "+edit, "r "+run)
	if focus := closeHelpFrom(t, app, help, "regression-plan"); focus != screen.viewer.TextView {
		t.Fatalf("help close did not refocus the viewer: %T", focus)
	}

	version, err := app.Service.RegressionPlanVersion(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Service.DeleteRegressionPlan(t.Context(), plan.ID, &version); err != nil {
		t.Fatal(err)
	}
	app.refreshRegressionViewer(plan.ID)
	hints := app.Actions.HintsFor(app.mode)
	assertHintsContain(t, hints, "u "+restore)
	assertHintsOmit(t, hints, "e "+edit, "r "+run)

	if viewerCapture(tcell.NewEventKey(tcell.KeyRune, 'u', tcell.ModNone)) != nil {
		t.Fatal("u was not consumed by the viewer")
	}
	hints = app.Actions.HintsFor(app.mode)
	assertHintsContain(t, hints, "e "+edit, "r "+run)
	assertHintsOmit(t, hints, "u "+restore)
}

func TestRegressionRunHelpBindingsAndSummary(t *testing.T) {
	app, _ := newRegressionHelpApp(t)
	screen := app.activeRegressions
	if viewer := screen.OpenPlan(1); viewer == nil {
		t.Fatal("plan viewer is nil")
	}
	run := app.ShowRegressionRun(screen.viewerPlan)
	if run == nil {
		t.Fatal("run screen is nil")
	}
	status := l10n.Tr("action.regression_run_status")
	next := l10n.Tr("action.regression_run_next")
	record := l10n.Tr("action.regression_run_record")

	help := openHelpFrom(t, app, run.Layout.GetInputCapture(), tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	assertHintsContain(t, help.GetText(true), "p/f/b/s "+status, "n "+next)
	if focus := closeHelpFrom(t, app, help, "regression-run"); focus != run.Cases {
		t.Fatalf("help close did not refocus the run cases: %T", focus)
	}

	for range 2 {
		if run.Layout.GetInputCapture()(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone)) != nil {
			t.Fatal("n was not consumed by the run screen")
		}
		if page, _ := app.Pages.GetFrontPage(); page == "regression-run-summary" {
			break
		}
	}
	if page, _ := app.Pages.GetFrontPage(); page != "regression-run-summary" {
		t.Fatalf("n did not reach the run summary: %s", page)
	}
	assertHintsContain(t, app.Actions.HintsFor(app.mode), "Ctrl-S "+record)

	run.summaryScreen.Editor.InputHandler()(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone), nil)
	if !strings.Contains(run.summaryScreen.Editor.GetText(), "?") {
		t.Fatal("summary editor did not accept ? as text")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "regression-run-summary" {
		t.Fatalf("? opened help from the summary editor: %s", page)
	}
}

func TestRegressionFormHelpBindings(t *testing.T) {
	app, _ := newRegressionHelpApp(t)
	screen := app.activeRegressions
	form := screen.CreatePlan()
	if form == nil || app.activeRegressionPlanForm != form {
		t.Fatal("create form did not open")
	}
	duplicate := l10n.Tr("action.regression_case_duplicate")
	preview := l10n.Tr("action.regression_plan_preview")

	if event := form.Layout.GetInputCapture()(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone)); event == nil {
		t.Fatal("? was consumed while a form field accepts text")
	}
	if page, _ := app.Pages.GetFrontPage(); page == "help" {
		t.Fatal("? opened help while the title field accepts text")
	}
	app.Application.SetFocus(form.Cases)
	help := openHelpFrom(t, app, form.Layout.GetInputCapture(), tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	assertHintsContain(t, help.GetText(true), "Ctrl-D "+duplicate, "Ctrl-P "+preview)
	if focus := closeHelpFrom(t, app, help, "regression-plan-form"); focus != form.Form && focus != form.Form.GetFormItem(0) {
		t.Fatalf("help close did not refocus the form: %T", focus)
	}
	form.close()
}
