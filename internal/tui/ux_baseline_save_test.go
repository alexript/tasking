package tui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
)

func selectReportEntry(t *testing.T, screen *UXBaselineSaveScreen, id string) {
	t.Helper()
	for index := range screen.List.GetItemCount() {
		if text, _ := screen.List.GetItemText(index); strings.Contains(text, id) {
			screen.List.SetCurrentItem(index)
			screen.preview()
			return
		}
	}
	t.Fatalf("report %q is not listed", id)
}

func TestUXBaselineCreateScreenListsPreviewsAndSaves(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	report := seedUXBaselineReport(t, app, "RPT-TEST-1")

	app.ShowUXResources()
	screen := app.ShowUXBaselineCreate()
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline-save" {
		t.Fatalf("front page = %s", page)
	}
	if screen.List.GetItemCount() != 1 {
		t.Fatalf("report list = %d items", screen.List.GetItemCount())
	}
	if text, _ := screen.List.GetItemText(0); !strings.Contains(text, "RPT-TEST-1") || !strings.Contains(text, "✓") {
		t.Fatalf("report entry = %q", text)
	}
	preview := screen.Preview.GetText(true)
	for _, wanted := range []string{
		"ID: RPT-TEST-1", "End reason: finished", "Criteria (2)", "✓ crit-menu", "✗ crit-cart",
		"Findings (2)", "Evidence (5)", "Metrics: steps 3",
	} {
		if !strings.Contains(preview, wanted) {
			t.Fatalf("report preview misses %q:\n%s", wanted, preview)
		}
	}

	screen.nameField.SetText("saved-baseline")
	screen.requestSave()
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline-save-confirm" {
		t.Fatalf("confirm modal not shown, front page = %s", page)
	}
	report.GoalAchieved = true
	for i := range report.Criteria {
		report.Criteria[i].Achieved = true
	}
	if _, err := ux.NewStore(app.Service.Root()).Save(report); err != nil {
		t.Fatal(err)
	}
	screen.applySave("saved-baseline", report.ID)
	if app.activeUXBaselineSave != nil {
		t.Fatal("create screen stayed open after save")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-resources" {
		t.Fatalf("front page after save = %s", page)
	}
	for _, name := range []string{"saved-baseline.json", "saved-baseline.md"} {
		if _, err := os.Stat(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, name)); err != nil {
			t.Fatalf("baseline %s missing: %v", name, err)
		}
	}
	if !strings.Contains(app.Status.GetText(true), "saved-baseline saved") {
		t.Fatalf("status = %s", app.Status.GetText(true))
	}

	// the browser now lists the saved baseline once, by stable name
	if app.activeUXResources.List.GetItemCount() != 5 {
		t.Fatalf("browser items = %d", app.activeUXResources.List.GetItemCount())
	}
	selectBaselineEntry(t, app.activeUXResources, "saved-baseline")
	if _, ok := app.activeUXResources.selected(); !ok {
		t.Fatal("saved baseline not selectable")
	}
}

func TestUXBaselineCreateScreenValidationErrors(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	report := seedUXBaselineReport(t, app, "RPT-TEST-1")

	screen := app.ShowUXBaselineCreate()
	screen.nameField.SetText("")
	screen.requestSave()
	if !strings.Contains(app.Status.GetText(true), "Baseline name is required") {
		t.Fatalf("missing name error = %s", app.Status.GetText(true))
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline-save" {
		t.Fatalf("confirmation opened without a name, front page = %s", page)
	}

	seedUXBaseline(t, app, "checkout-baseline", report.ID, false)
	screen.applySave("checkout-baseline", report.ID)
	if !strings.Contains(app.Status.GetText(true), "already exists") {
		t.Fatalf("duplicate error = %s", app.Status.GetText(true))
	}
	if app.activeUXBaselineSave == nil {
		t.Fatal("create screen closed after a failed save")
	}

	saved, err := ux.NewStore(app.Service.Root()).Load(report.ID)
	if err != nil {
		t.Fatal(err)
	}
	saved.EndReason = "cancelled"
	if _, err := ux.NewStore(app.Service.Root()).Save(saved); err != nil {
		t.Fatal(err)
	}
	screen.applySave("from-cancelled", saved.ID)
	if !strings.Contains(app.Status.GetText(true), "did not finish") {
		t.Fatalf("unfinished error = %s", app.Status.GetText(true))
	}
	screen.Close()
	if app.activeUXBaselineSave != nil {
		t.Fatal("close did not reset the create screen")
	}
}

func TestUXBaselineCreateScreenFilterEntryAndUnreadable(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	seedUXBaselineReport(t, app, "RPT-TEST-1")

	browser := app.ShowUXResources()
	selectBaselineEntry(t, browser, "checkout-baseline")
	browser.createSelected()
	if app.activeUXBaselineSave == nil {
		t.Fatal("Insert on the baseline group did not open the creation flow")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline-save" {
		t.Fatalf("front page = %s", page)
	}
	app.activeUXBaselineSave.Close()

	screen := app.ShowUXBaselineCreate()
	screen.Filter.SetText("zzz-none")
	if screen.List.GetItemCount() != 0 || !strings.Contains(screen.Preview.GetText(true), "No UX reports") {
		t.Fatalf("empty filter state = %d items, %s", screen.List.GetItemCount(), screen.Preview.GetText(true))
	}
	screen.requestSave()
	if !strings.Contains(app.Status.GetText(true), "Select a UX report") {
		t.Fatalf("missing report error = %s", app.Status.GetText(true))
	}
	screen.Filter.SetText("RPT-TEST")
	if screen.List.GetItemCount() != 1 {
		t.Fatalf("filtered reports = %d", screen.List.GetItemCount())
	}
	screen.Filter.SetText("")

	brokenPath := filepath.Join(state.UXRunsDirectory(app.Service.Root()), "RPT-BROKEN.zip")
	if err := os.WriteFile(brokenPath, []byte("garbage"), 0o644); err != nil {
		t.Fatal(err)
	}
	screen.refreshReports()
	if screen.List.GetItemCount() != 2 {
		t.Fatalf("reports with broken entry = %d", screen.List.GetItemCount())
	}
	selectReportEntry(t, screen, "RPT-BROKEN")
	if text, _ := screen.List.GetItemText(screen.List.GetCurrentItem()); !strings.Contains(text, "(broken)") {
		t.Fatalf("broken entry label = %q", text)
	}
	if !strings.Contains(screen.Preview.GetText(true), "Report cannot be read") {
		t.Fatalf("broken preview = %s", screen.Preview.GetText(true))
	}
	screen.nameField.SetText("from-broken")
	screen.requestSave()
	if !strings.Contains(app.Status.GetText(true), "Report cannot be read") {
		t.Fatalf("broken save error = %s", app.Status.GetText(true))
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline-save" {
		t.Fatalf("confirmation opened for a broken report, front page = %s", page)
	}
	screen.Close()
}

func TestUXBaselineUpdateScreenDiffApplyAndCancel(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	first := seedUXBaselineReport(t, app, "RPT-FIRST")
	seedUXBaseline(t, app, "checkout-baseline", first.ID, false)
	second := seedUXBaselineReport(t, app, "RPT-SECOND")
	second.ScenarioVersion = ux.CurrentScenarioVersion + 1
	second.Criteria[0].Achieved = true
	second.Findings[0].Actual = "partial"
	if _, err := ux.NewStore(app.Service.Root()).Save(second); err != nil {
		t.Fatal(err)
	}

	browser := app.ShowUXResources()
	selectBaselineEntry(t, browser, "checkout-baseline")
	browser.OpenSelected()
	detail := app.activeUXBaseline
	if detail == nil {
		t.Fatal("baseline detail did not open")
	}
	detail.handleInput(tcell.NewEventKey(tcell.KeyRune, 'u', tcell.ModNone))
	screen := app.activeUXBaselineSave
	if screen == nil || !screen.updating() {
		t.Fatalf("update screen = %#v", screen)
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline-save" {
		t.Fatalf("front page = %s", page)
	}

	// the failing source report itself is flagged ineligible by the baseline policy
	selectReportEntry(t, screen, "RPT-FIRST")
	if preview := screen.Preview.GetText(true); !strings.Contains(preview, "goal_achieved=true") || !strings.Contains(preview, "crit-cart") {
		t.Fatalf("failed-source policy preview = %s", preview)
	}

	selectReportEntry(t, screen, "RPT-SECOND")
	preview := screen.Preview.GetText(true)
	for _, wanted := range []string{
		"Source report: RPT-FIRST → RPT-SECOND",
		"checkout@1 · fixture 1 · rules 1 → checkout@" + strconv.Itoa(ux.CurrentScenarioVersion+1),
		"Criteria changed (1)", "crit-cart: no → yes",
		"Fixed (1)", "New (1)", "Unchanged (1)",
	} {
		if !strings.Contains(preview, wanted) {
			t.Fatalf("diff preview misses %q:\n%s", wanted, preview)
		}
	}

	screen.requestSave()
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline-save-confirm" {
		t.Fatalf("confirm modal not shown, front page = %s", page)
	}

	// leaving without confirmation writes nothing
	screen.Close()
	if app.activeUXBaselineSave != nil {
		t.Fatal("close did not reset the update screen")
	}
	unchanged, err := app.Service.LoadUXBaseline("checkout-baseline")
	if err != nil || unchanged.SourceReportID != first.ID {
		t.Fatalf("cancelled update changed the baseline: %v, %#v", err, unchanged)
	}

	// confirming applies the update and refreshes the detail view
	screen = app.ShowUXBaselineUpdate("checkout-baseline")
	selectReportEntry(t, screen, "RPT-SECOND")
	screen.copySnapshots.SetChecked(false)
	screen.applyUpdate("RPT-SECOND")
	if app.activeUXBaselineSave != nil {
		t.Fatal("update screen stayed open")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline" {
		t.Fatalf("front page after update = %s", page)
	}
	if !strings.Contains(app.Status.GetText(true), "updated from report RPT-SECOND") {
		t.Fatalf("status = %s", app.Status.GetText(true))
	}
	if !strings.Contains(detail.View.GetText(true), "Source report: RPT-SECOND") {
		t.Fatalf("detail view did not refresh:\n%s", detail.View.GetText(true))
	}

	// updating from the same source again reports the baseline as current
	screen = app.ShowUXBaselineUpdate("checkout-baseline")
	before, err := os.ReadFile(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, "checkout-baseline.json"))
	if err != nil {
		t.Fatal(err)
	}
	screen.applyUpdate("RPT-SECOND")
	after, err := os.ReadFile(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, "checkout-baseline.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("no-op update rewrote the baseline JSON")
	}
	if !strings.Contains(app.Status.GetText(true), "already up to date") {
		t.Fatalf("status = %s", app.Status.GetText(true))
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-baseline" {
		t.Fatalf("front page after no-op = %s", page)
	}
	detail.Close()
}

func TestUXBaselineUpdateScreenRejectsUnfinishedSource(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	first := seedUXBaselineReport(t, app, "RPT-FIRST")
	seedUXBaseline(t, app, "checkout-baseline", first.ID, false)
	cancelled := seedUXBaselineReport(t, app, "RPT-CANCELLED")
	saved, err := ux.NewStore(app.Service.Root()).Load(cancelled.ID)
	if err != nil {
		t.Fatal(err)
	}
	saved.EndReason = "cancelled"
	if _, err := ux.NewStore(app.Service.Root()).Save(saved); err != nil {
		t.Fatal(err)
	}

	screen := app.ShowUXBaselineUpdate("checkout-baseline")
	selectReportEntry(t, screen, "RPT-CANCELLED")
	if !strings.Contains(screen.Preview.GetText(true), "did not finish") {
		t.Fatalf("unfinished preview = %s", screen.Preview.GetText(true))
	}
	screen.applyUpdate("RPT-CANCELLED")
	if !strings.Contains(app.Status.GetText(true), "did not finish") {
		t.Fatalf("unfinished status = %s", app.Status.GetText(true))
	}
	if app.activeUXBaselineSave == nil {
		t.Fatal("update screen closed after a rejected save")
	}
	screen.Close()
}
