package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
)

// startRegressionWatcher runs a file watcher against the app project and
// executes watcher updates on the test goroutine, mirroring the buffered
// queueUpdate pattern of the config watcher test.
func startRegressionWatcher(t *testing.T, app *App) (pumpUntil func(check func() bool, message string)) {
	t.Helper()
	for _, dir := range []string{"regressions/plans", "regressions/runs"} {
		if err := os.MkdirAll(filepath.Join(app.Service.Root(), storage.ProjectDirName, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	watcher, err := storage.WatchProject(t.Context(), app.Service.Root(), 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	updates := make(chan func(), 64)
	app.queueUpdate = func(update func()) { updates <- update }
	done := make(chan struct{})
	go func() {
		app.consumeWatcher(watcher)
		close(done)
	}()
	t.Cleanup(func() {
		if err := watcher.Close(); err != nil {
			t.Fatal(err)
		}
		for {
			select {
			case update := <-updates:
				update()
			case <-done:
				return
			}
		}
	})
	return func(check func() bool, message string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			select {
			case update := <-updates:
				update()
				continue
			default:
			}
			if check() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal(message)
	}
}

func TestExternalRegressionPlanWatcherUpdatesScreens(t *testing.T) {
	app, task := newTestApp(t)
	pumpUntil := startRegressionWatcher(t, app)
	first, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Login regression", Description: "First plan",
		Cases: []domain.RegressionCase{
			{Title: "Valid login", Steps: []string{"Open login", "Submit"}, Expected: "Dashboard opens", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Signup regression", Description: "Second plan",
		Cases: []domain.RegressionCase{
			{Title: "Signup", Steps: []string{"Open form"}, Expected: "Account created", Enabled: true},
		},
	}); err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	screen := app.activeRegressions
	if screen == nil || len(screen.plans) != 2 {
		t.Fatalf("regression browser did not list two plans: %d", len(screen.plans))
	}
	external, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	externalTitle := "Renamed login regression"
	description := "Externalized"
	externalVersion, err := external.RegressionPlanVersion(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := external.UpdateRegressionPlan(t.Context(), first.ID, service.UpdateRegressionPlanInput{
		Title: &externalTitle, Description: &description, ExpectedVersion: &externalVersion,
	}); err != nil {
		t.Fatal(err)
	}

	screen.Table.Select(2, 0)
	if screen.row != 2 {
		t.Fatalf("selection row = %d", screen.row)
	}
	pumpUntil(func() bool {
		return len(screen.plans) == 2 && screen.plans[0].Title == externalTitle && screen.row == 2
	}, "external plan edit did not refresh the browser")
	if got := screen.plans[1].Title; got != "Signup regression" {
		t.Fatalf("second plan title = %q", got)
	}
	if cell := screen.Table.GetCell(1, 0); cell == nil || cell.Text != externalTitle {
		t.Fatalf("renamed plan cell = %#v", cell)
	}
	if preview := screen.Preview.GetText(true); !strings.Contains(preview, "Signup regression") {
		t.Fatalf("preview lost the selected plan: %q", preview)
	}
	screen.Table.Select(1, 0)
	if preview := screen.Preview.GetText(true); !strings.Contains(preview, externalTitle) || !strings.Contains(preview, description) {
		t.Fatalf("preview was not refreshed: %q", preview)
	}

	viewer := screen.OpenPlan(2)
	if viewer == nil || screen.viewerPlan == nil || screen.viewerPlan.ID != screen.plans[1].ID {
		t.Fatal("viewer did not open the selected plan")
	}
	viewerDescription := "Viewer round trip"
	viewerVersion, err := external.RegressionPlanVersion(screen.viewerPlan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := external.UpdateRegressionPlan(t.Context(), screen.viewerPlan.ID, service.UpdateRegressionPlanInput{
		Description: &viewerDescription, ExpectedVersion: &viewerVersion,
	}); err != nil {
		t.Fatal(err)
	}
	pumpUntil(func() bool {
		return screen.viewerPlan != nil && screen.viewerPlan.Description == viewerDescription
	}, "external edit did not refresh the open viewer")
	if text := viewer.GetText(true); !strings.Contains(text, "Viewer") {
		t.Fatalf("viewer text misses updated description: %q", text)
	}

	if _, err := external.DeleteRegressionPlan(t.Context(), screen.viewerPlan.ID, nil); err != nil {
		t.Fatal(err)
	}
	pumpUntil(func() bool {
		return screen.viewerPlan != nil && screen.viewerPlan.DeletedAt != nil && len(screen.plans) == 1
	}, "external deletion did not switch the viewer to read-only")
	if !app.Pages.HasPage("regression-plan") {
		t.Fatal("plan page was closed by a soft delete")
	}
	if text := viewer.GetText(true); !strings.Contains(text, l10n.Tr("tui.regression_plan_deleted_banner")) {
		t.Fatalf("viewer does not show the deletion notice: %q", text)
	}
	if screen.viewer != nil && screen.viewerHint.GetText(true) != l10n.Tr("tui.regression_plan_deleted_viewer_hint") {
		t.Fatalf("viewer hint = %q", screen.viewerHint.GetText(true))
	}
	if got := screen.plans[0].Title; got != externalTitle {
		t.Fatalf("remaining plan title = %q", got)
	}
}

func TestExternalRegressionPlanWatcherWarnsEditingForm(t *testing.T) {
	app, task := newTestApp(t)
	pumpUntil := startRegressionWatcher(t, app)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Login regression", Description: "Stored description",
	})
	if err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	screen := app.activeRegressions
	if screen == nil || len(screen.plans) != 1 {
		t.Fatal("regression browser did not open")
	}
	if viewer := screen.OpenPlan(1); viewer == nil {
		t.Fatal("viewer did not open")
	}
	capture := screen.viewer.TextView.GetInputCapture()
	if capture == nil {
		t.Fatal("viewer has no input capture")
	} else if capture(tcell.NewEventKey(tcell.KeyRune, 'e', tcell.ModNone)) != nil {
		t.Fatal("e was not consumed by the viewer")
	}
	form := app.activeRegressionPlanForm
	if form == nil || form.creating {
		t.Fatal("e did not open the editing form")
	}
	form.description.SetText("Unsaved local input", true)

	external, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	externalTitle := "Externally renamed"
	externalDescription := "Changed on disk"
	externalVersion, err := external.RegressionPlanVersion(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := external.UpdateRegressionPlan(t.Context(), plan.ID, service.UpdateRegressionPlanInput{
		Title: &externalTitle, Description: &externalDescription, ExpectedVersion: &externalVersion,
	}); err != nil {
		t.Fatal(err)
	}
	pumpUntil(func() bool {
		return app.Status.GetText(true) == l10n.Tr("tui.regression_plan_external_change")
	}, "external plan change did not warn the editing form")
	if form.title.GetText() != "Login regression" {
		t.Fatalf("external change reloaded the title field: %q", form.title.GetText())
	}
	if form.description.GetText() != "Unsaved local input" {
		t.Fatalf("external change clobbered the input: %q", form.description.GetText())
	}
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	if !app.Pages.HasPage("regression-plan-form-conflict") {
		t.Fatal("stale save did not open the conflict choice")
	}
	form.finishConflict(true)
	if form.title.GetText() != externalTitle || strings.TrimRight(form.description.GetText(), "\n") != externalDescription {
		t.Fatalf("reload did not fetch the stored plan: %q / %q", form.title.GetText(), form.description.GetText())
	}
	if form.dirty() {
		t.Fatal("form stayed dirty after reload")
	}
	if app.Status.GetText(true) != l10n.Tr("tui.regression_plan_reloaded") {
		t.Fatalf("status after reload = %q", app.Status.GetText(true))
	}
	form.title.SetText("Merged title")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	if app.activeRegressionPlanForm != nil {
		t.Fatal("form stayed open after save")
	}
	stored, err := app.Service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Title != "Merged title" || strings.TrimRight(stored.Description, "\n") != externalDescription {
		t.Fatalf("saved plan after reload = %+v", stored)
	}
	screen.Close()
}

func TestExternalRegressionRunWatcherUpdatesOutcome(t *testing.T) {
	app, task := newTestApp(t)
	pumpUntil := startRegressionWatcher(t, app)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Login regression",
		Cases: []domain.RegressionCase{
			{Title: "Valid login", Steps: []string{"Open login", "Submit"}, Expected: "Dashboard opens", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	screen := app.activeRegressions
	if screen == nil || len(screen.plans) != 1 {
		t.Fatal("regression browser did not open")
	}
	if outcome := screen.outcome(screen.plans[0]); outcome != "not run" {
		t.Fatalf("outcome before run = %q", outcome)
	}
	external, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, err := external.RecordRegressionRun(t.Context(), plan.ID, service.RecordRegressionRunInput{
		StartedAt: now, FinishedAt: now,
		Results: []domain.RegressionCaseResult{{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass}},
	}); err != nil {
		t.Fatal(err)
	}
	pumpUntil(func() bool {
		return len(screen.plans) == 1 && screen.outcome(screen.plans[0]) == "pass"
	}, "external run record did not refresh the outcome column")
	if preview := screen.Preview.GetText(true); !strings.Contains(preview, "pass") {
		t.Fatalf("preview was not refreshed after run: %q", preview)
	}
}

func TestExternalRegressionPlanDeleteMarksRunScreenReadOnly(t *testing.T) {
	app, plan := newRegressionRunTestApp(t)
	pumpUntil := startRegressionWatcher(t, app)
	run := openRegressionRun(t, app)
	external, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := external.DeleteRegressionPlan(t.Context(), plan.ID, nil); err != nil {
		t.Fatal(err)
	}
	pumpUntil(func() bool {
		return run.readOnly && app.activeRegressionRun == run
	}, "external deletion did not make the run screen read-only")
	if state := domain.EntityState(app.Service.Entities(), plan.EntityID); state != domain.StateReady {
		t.Fatalf("entity state after the plan delete = %s", state)
	}
	run.note.SetText("blocked by outage")
	if got := run.results[plan.Cases[0].ID].Note; got != "" {
		t.Fatalf("note changed while read-only: %q", got)
	}
	run.setStatus(domain.RunStatusPass)
	if got := run.results[plan.Cases[0].ID].Status; got != domain.RunStatusNotRun {
		t.Fatalf("status changed while read-only: %s", got)
	}
	if footer := run.Footer.GetText(true); !strings.Contains(footer, l10n.Tr("tui.regression_plan_deleted_run_hint")) {
		t.Fatalf("run footer = %q", footer)
	}
	if header := run.Header.GetText(true); !strings.Contains(header, l10n.Tr("tui.regression_plan_deleted")) {
		t.Fatalf("run header = %q", header)
	}
	if viewer := app.activeRegressions; viewer == nil || viewer.viewerPlan == nil || viewer.viewerPlan.DeletedAt == nil {
		t.Fatal("viewer did not follow the external deletion")
	}

	if _, err := external.RestoreRegressionPlan(t.Context(), plan.ID, nil); err != nil {
		t.Fatal(err)
	}
	pumpUntil(func() bool {
		return !run.readOnly
	}, "external restore did not re-enable the run screen")
	run.setStatus(domain.RunStatusFail)
	if got := run.results[plan.Cases[0].ID].Status; got != domain.RunStatusFail {
		t.Fatalf("status after restore = %s", got)
	}
}
