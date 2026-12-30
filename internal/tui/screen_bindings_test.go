package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func routeFrontKey(app *App, event *tcell.EventKey) {
	if next := app.handleKey(event); next != nil {
		if _, item := app.Pages.GetFrontPage(); item != nil {
			item.InputHandler()(next, func(primitive tview.Primitive) {
				app.Application.SetFocus(primitive)
			})
		}
	}
}

func assertScreenHintsUnique(t *testing.T, app *App, page string) {
	t.Helper()
	hints := app.Actions.HintsFor(page)
	if hints == "" {
		t.Fatalf("no hints for front page %q", page)
	}
	seen := map[string]bool{}
	for _, part := range strings.Split(hints, " · ") {
		keyPart, _, ok := strings.Cut(part, " ")
		if !ok {
			t.Fatalf("hint %q has no label on %q", part, page)
		}
		keys := []string{keyPart}
		if keyPart != "/" {
			keys = strings.Split(keyPart, "/")
		}
		for _, key := range keys {
			if seen[key] {
				t.Fatalf("duplicate visible hint key %q on %q: %q", key, page, hints)
			}
			seen[key] = true
		}
	}
}

func TestCoreScreenHintGroups(t *testing.T) {
	app, task := newTestApp(t)
	entityForm := app.ShowCreate(domain.KindSubtask, task.ID)
	hints := app.Actions.HintsFor(app.frontPage())
	for _, want := range []string{"Tab/Backtab", l10n.Tr("action.activate"), l10n.Tr("action.cancel")} {
		if !strings.Contains(hints, want) {
			t.Fatalf("entity form hints miss %q: %q", want, hints)
		}
	}
	if strings.Contains(hints, l10n.Tr("action.quit")) {
		t.Fatalf("entity form leaked global quit hint: %q", hints)
	}
	assertScreenHintsUnique(t, app, "entity-form")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if app.frontPage() != "main" {
		t.Fatalf("Esc did not close entity form: %s (form=%p)", app.frontPage(), entityForm)
	}

	app.ShowReady()
	if hints := app.Actions.HintsFor("ready"); !strings.Contains(hints, "Enter "+l10n.Tr("action.open")) {
		t.Fatalf("ready initial hints = %q", hints)
	}
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
	if hints := app.Actions.HintsFor("ready"); strings.Contains(hints, "Enter "+l10n.Tr("action.open")) {
		t.Fatalf("ready Enter hint stayed while details focused: %q", hints)
	}
	assertScreenHintsUnique(t, app, "ready")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if app.frontPage() != "main" {
		t.Fatalf("ready Esc left %s", app.frontPage())
	}

	if _, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Sibling candidate", ParentID: task.ParentID}); err != nil {
		t.Fatal(err)
	}
	app.ShowDependencies(task.ID)
	assertScreenHintsUnique(t, app, "dependencies")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
	if hints := app.Actions.HintsFor("dependencies"); !strings.Contains(hints, "a "+l10n.Tr("action.add")) || strings.Contains(hints, "r "+l10n.Tr("action.remove")) {
		t.Fatalf("dependencies candidates hints = %q", hints)
	}
	routeRune(app, 'a')
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
	if hints := app.Actions.HintsFor("dependencies"); !strings.Contains(hints, "r "+l10n.Tr("action.remove")) || strings.Contains(hints, "a "+l10n.Tr("action.add")) {
		t.Fatalf("dependencies current list hints = %q", hints)
	}
	assertScreenHintsUnique(t, app, "dependencies")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if app.frontPage() != "main" {
		t.Fatalf("dependencies Esc left %s", app.frontPage())
	}

	app.ShowSearch()
	assertScreenHintsUnique(t, app, "search")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	app.ShowDiagnostics()
	if hints := app.Actions.HintsFor("diagnostics"); !strings.Contains(hints, "r "+l10n.Tr("action.reload")) {
		t.Fatalf("diagnostics hints = %q", hints)
	}
	assertScreenHintsUnique(t, app, "diagnostics")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))

	app.ShowTrash()
	if hints := app.Actions.HintsFor("trash"); !strings.Contains(hints, l10n.Tr("action.restore")) {
		t.Fatalf("trash hints = %q", hints)
	}
	assertScreenHintsUnique(t, app, "trash")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))

	app.ShowSettings()
	assertScreenHintsUnique(t, app, "settings")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if app.frontPage() != "main" {
		t.Fatalf("settings Esc left %s", app.frontPage())
	}

	app.ShowHelp()
	if hints := app.Actions.HintsFor("help"); !strings.Contains(hints, l10n.Tr("action.close")) {
		t.Fatalf("help hints = %q", hints)
	}
	assertScreenHintsUnique(t, app, "help")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone))
	if app.frontPage() != "main" {
		t.Fatalf("help ? did not close help: %s", app.frontPage())
	}
}

func TestLogicAndModalHintGroups(t *testing.T) {
	app, _ := newTestApp(t)
	sources := app.ShowLogicSources()
	hints := app.Actions.HintsFor(app.frontPage())
	for _, want := range []string{"Ctrl-P", "Enter " + l10n.Tr("action.open"), "Esc " + l10n.Tr("action.close")} {
		if !strings.Contains(hints, want) {
			t.Fatalf("logic list hints miss %q: %q", want, hints)
		}
	}
	assertScreenHintsUnique(t, app, "logic")

	search := sources.ShowLogicSearch()
	if hints := app.Actions.HintsFor("logic-search"); !strings.Contains(hints, "Ctrl-D") {
		t.Fatalf("logic search hints miss Ctrl-D: %q", hints)
	}
	assertScreenHintsUnique(t, app, "logic-search")
	app.Application.SetFocus(search.List)
	if hints := app.Actions.HintsFor("logic-search"); !strings.Contains(hints, "Enter "+l10n.Tr("action.open")) {
		t.Fatalf("logic search list focus hints = %q", hints)
	}
	assertScreenHintsUnique(t, app, "logic-search")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if app.frontPage() != "logic" {
		t.Fatalf("logic search Esc returned to %s", app.frontPage())
	}

	modeBefore := app.mode
	modal := tview.NewModal().AddButtons([]string{"OK", "Cancel"})
	app.Pages.AddAndSwitchToPage("confirm-delete", modal, true)
	app.Application.SetFocus(modal)
	if app.mode != modeBefore || app.frontPage() != "confirm-delete" {
		t.Fatalf("transient modal changed mode: mode=%q front=%q", app.mode, app.frontPage())
	}
	hints = app.Actions.HintsFor(app.frontPage())
	for _, want := range []string{"Tab/Backtab", "Enter " + l10n.Tr("action.select"), "Esc " + l10n.Tr("action.cancel")} {
		if !strings.Contains(hints, want) {
			t.Fatalf("modal hints miss %q: %q", want, hints)
		}
	}
	if strings.Contains(hints, l10n.Tr("action.logic_search")) || strings.Contains(hints, "Ctrl-P") {
		t.Fatalf("modal leaked underlying logic hints: %q", hints)
	}
	assertScreenHintsUnique(t, app, "confirm-delete")
	app.Pages.RemovePage("confirm-delete")
	app.Pages.SwitchToPage("logic")
}

func TestRegressionExtendedHintPages(t *testing.T) {
	app, plan := newRegressionHelpApp(t)
	screen := app.activeRegressions
	if viewer := screen.OpenPlan(1); viewer == nil {
		t.Fatal("plan viewer did not open")
	}
	form, err := app.ShowRegressionPlanEdit(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	openRegressionCaseEditor(t, form, 0)
	hints := app.Actions.HintsFor(app.frontPage())
	if strings.Contains(hints, l10n.Tr("action.regression_case_edit")) {
		t.Fatalf("case editor leaked plan case-edit hint: %q", hints)
	}
	for _, want := range []string{"Tab/Backtab", "Esc"} {
		if !strings.Contains(hints, want) {
			t.Fatalf("case form hints miss %q: %q", want, hints)
		}
	}
	assertScreenHintsUnique(t, app, "regression-case-form")
	form, err = app.ShowRegressionPlanEdit(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	form.showPreview()
	if page := app.frontPage(); page != "regression-plan-form-preview" {
		t.Fatalf("preview front page = %s", page)
	}
	if hints := app.Actions.HintsFor("regression-plan-form-preview"); !strings.Contains(hints, l10n.Tr("action.close")) || strings.Contains(hints, "Ctrl-D") {
		t.Fatalf("plan preview hints = %q", hints)
	}
	assertScreenHintsUnique(t, app, "regression-plan-form-preview")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	if app.frontPage() != "regression-plan-form" {
		t.Fatalf("preview Esc returned to %s", app.frontPage())
	}

	app.ShowRegressionRunHistory(plan)
	hints = app.Actions.HintsFor("regression-run-history")
	for _, want := range []string{"Enter " + l10n.Tr("action.open"), "Esc", "?"} {
		if !strings.Contains(hints, want) {
			t.Fatalf("run history hints miss %q: %q", want, hints)
		}
	}
	assertScreenHintsUnique(t, app, "regression-run-history")

	for _, page := range []string{"regression-run-detail", "ux-report-01TEST"} {
		if got := app.Actions.HintsFor(page); !strings.Contains(got, "Esc") || strings.Contains(got, "Insert") {
			t.Fatalf("page %s hints = %q", page, got)
		}
	}

	app.Pages.AddAndSwitchToPage("regression-plan-delete", tview.NewModal(), true)
	assertScreenHintsUnique(t, app, "regression-plan-delete")
	if hints := app.Actions.HintsFor("regression-plan-delete"); strings.Contains(hints, l10n.Tr("action.regression_plan_new")) {
		t.Fatalf("delete modal leaked browser hints: %q", hints)
	}
}

func TestUXAndResourceHintGroups(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	browser := app.ShowUXResources()
	initial := app.Actions.HintsFor("ux-resources")
	if strings.Contains(initial, "Enter "+l10n.Tr("action.open")) {
		t.Fatalf("filter focus advertised list Enter open: %q", initial)
	}
	assertScreenHintsUnique(t, app, "ux-resources")
	routeFrontKey(app, tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
	if app.Application.GetFocus() != browser.List {
		t.Fatal("Down from filter did not focus UX resources list")
	}
	after := app.Actions.HintsFor("ux-resources")
	if !strings.Contains(after, "Enter "+l10n.Tr("action.open")) || !strings.Contains(after, "v "+l10n.Tr("action.relations")) {
		t.Fatalf("list focus hints = %q", after)
	}
	assertScreenHintsUnique(t, app, "ux-resources")

	skillPath := ".agents/skills/ux-researcher/loop.md"
	if _, err := app.ShowResourceEditor(skillPath); err != nil {
		t.Fatal(err)
	}
	resourceHints := app.Actions.HintsFor("resource")
	for _, want := range []string{"Ctrl-S", "Ctrl-P", "Esc"} {
		if !strings.Contains(resourceHints, want) {
			t.Fatalf("resource hints miss %q: %q", want, resourceHints)
		}
	}
	if strings.Contains(resourceHints, "Tab ") {
		t.Fatalf("resource editor advertised Tab navigation while Tab inserts text: %q", resourceHints)
	}
	assertScreenHintsUnique(t, app, "resource")

	persona, err := app.ShowPersonaCreate()
	if err != nil {
		t.Fatal(err)
	}
	if hints := app.Actions.HintsFor("persona-form"); !strings.Contains(hints, "Ctrl-P") || !strings.Contains(hints, "Esc "+l10n.Tr("action.cancel")) {
		t.Fatalf("persona form hints = %q", hints)
	}
	app.Application.SetFocus(persona.goalsList)
	if hints := app.Actions.HintsFor("persona-form"); !strings.Contains(hints, "n "+l10n.Tr("action.add")) {
		t.Fatalf("persona goals focus hints = %q", hints)
	}
	assertScreenHintsUnique(t, app, "persona-form")
}

func TestStatusHintsFocusPredicatesDrawUnderApplicationLock(t *testing.T) {
	app, task := newTestApp(t)
	if _, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Candidate task", ParentID: task.ParentID}); err != nil {
		t.Fatal(err)
	}
	editor := app.ShowDependencies(task.ID)
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	app.Application.SetScreen(simulation)

	drawn := make(chan struct{}, 1)
	go func() {
		app.Application.ForceDraw()
		drawn <- struct{}{}
	}()
	select {
	case <-drawn:
	case <-time.After(3 * time.Second):
		t.Fatal("ForceDraw deadlocked on focus-dependent Available predicate")
	}
	app.Application.SetFocus(editor.Candidates)
	if hints := app.Actions.HintsFor(app.frontPage()); !strings.Contains(hints, "a "+l10n.Tr("action.add")) {
		t.Fatalf("hints after focus switch = %q", hints)
	}
}
