package tui

import (
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const smokeReadyScenario = `id: smoke-ready
version: 1
title: Smoke ready scenario
goal: Show the fixture epic for the smoke run
max_steps: 5
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Smoke fixture epic
success_criteria:
  - id: visible
    description: The smoke fixture epic is visible
    expected: Smoke fixture epic
`

func seedScenarioFile(t *testing.T, app *App, id, content string) string {
	t.Helper()
	path := ".tasking/ux/scenarios/" + id + ".yaml"
	if err := os.MkdirAll(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestScenarioSmokeReadinessGate(t *testing.T) {
	app, _ := newTestApp(t)
	seedPersona(t, app, ".tasking/ux/personas/researcher.yaml", "id: researcher\nversion: 1\nname: Researcher\ndescription: D\nexperience: E\ngoals:\n  - Explore the tree\n")
	path := seedScenarioFile(t, app, "broken", "id: broken\nversion: 1\ngoal: Broken\nfixture:\n  version: 1\n  entities:\n    - id: epic\n      kind: vehicle\n      title: Epic\nsuccess_criteria:\n  - id: visible\n    description: The epic is visible\n    expected: Epic\nmax_steps: 5\n")

	form, err := app.ShowScenarioForm(path)
	if err != nil {
		t.Fatal(err)
	}
	form.requestScenarioSmoke()
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-smoke-issues" {
		t.Fatalf("front page = %s", page)
	}
	drawn := drawResourceScreen(t, app)
	if !strings.Contains(drawn, "fixture.entities[0].kind") {
		t.Fatalf("issues screen misses the fixture problem:\n%s", drawn)
	}
	if form.smokePick != nil || form.smoke != nil {
		t.Fatal("issues screen started a smoke state")
	}

	_, panel := app.Pages.GetFrontPage()
	panel.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-form" {
		t.Fatalf("front page after close = %s", page)
	}

	path = seedScenarioFile(t, app, "unobserved", "id: unobserved\nversion: 1\ngoal: Unobserved\nfixture:\n  version: 1\n  entities:\n    - id: epic\n      kind: epic\n      title: Epic\nsuccess_criteria:\n  - id: visible\n    description: Nothing observable\nmax_steps: 5\n")
	if _, err := app.ShowScenarioForm(path); err != nil {
		t.Fatal(err)
	}
	form = app.activeScenarioForm
	form.requestScenarioSmoke()
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-smoke-issues" {
		t.Fatalf("second front page = %s", page)
	}
	drawn = drawResourceScreen(t, app)
	if !strings.Contains(drawn, "expectation is required") {
		t.Fatalf("issues screen misses the expectation problem:\n%s", drawn)
	}
	form.closeScenarioSmokeIssues()
}

func TestScenarioSmokeUnsavedAndNoPersonas(t *testing.T) {
	app, _ := newTestApp(t)
	form, err := app.ShowScenarioCreate()
	if err != nil {
		t.Fatal(err)
	}
	form.requestScenarioSmoke()
	if !strings.Contains(app.Status.GetText(false), "Save the scenario") {
		t.Fatalf("unsaved status = %q", app.Status.GetText(false))
	}
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-form" {
		t.Fatalf("front page = %s", page)
	}
	form.close()

	path := seedScenarioFile(t, app, "lonely", smokeReadyScenario)
	saved, err := app.ShowScenarioForm(path)
	if err != nil {
		t.Fatal(err)
	}
	saved.requestScenarioSmoke()
	if !strings.Contains(app.Status.GetText(false), "No personas") {
		t.Fatalf("no personas status = %q", app.Status.GetText(false))
	}
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-form" {
		t.Fatalf("front page after no personas = %s", page)
	}
	saved.close()
}

func TestScenarioSmokePickerAndRun(t *testing.T) {
	app, _ := newTestApp(t)
	seedPersona(t, app, ".tasking/ux/personas/researcher.yaml", "id: researcher\nversion: 1\nname: Researcher\ndescription: Studies the interface\nexperience: Expert researcher\ngoals:\n  - Explore the fixture tree\n")
	path := seedScenarioFile(t, app, "smoke-ready", smokeReadyScenario)

	form, err := app.ShowScenarioForm(path)
	if err != nil {
		t.Fatal(err)
	}
	entitiesBefore := countProjectFiles(t, app.Service.Root())
	form.requestScenarioSmoke()
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-smoke-pick" {
		t.Fatalf("front page = %s", page)
	}
	if form.smokePick == nil || form.smokePick.width != 120 || form.smokePick.height != 40 {
		t.Fatalf("picker state = %+v", form.smokePick)
	}
	if len(form.smokePick.personas) != 1 || form.smokePick.personas[0].ID != "researcher" {
		t.Fatalf("picker personas = %#v", form.smokePick.personas)
	}

	_, panel := app.Pages.GetFrontPage()
	panel.InputHandler()(tcell.NewEventKey(tcell.KeyRune, 's', tcell.ModNone), func(tview.Primitive) {})
	if form.smokePick.width != 80 || form.smokePick.height != 24 {
		t.Fatalf("size toggle = %dx%d", form.smokePick.width, form.smokePick.height)
	}
	if !strings.Contains(form.smokePick.hint.GetText(true), "80×24") {
		t.Fatalf("picker hint = %q", form.smokePick.hint.GetText(true))
	}

	form.startScenarioSmoke(form.smokePick.personas[0])
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-smoke" {
		t.Fatalf("smoke page = %s", page)
	}
	if form.smoke == nil || form.smoke.sessionID == "" {
		t.Fatal("smoke session was not started")
	}
	drawn := drawResourceScreen(t, app)
	for _, wanted := range []string{"Show the fixture epic for the smoke run", "Smoke fixture epic", "The smoke fixture epic is visible", "expected \"Smoke fixture epic\""} {
		if !strings.Contains(drawn, wanted) {
			t.Fatalf("smoke screen misses %q:\n%s", wanted, drawn)
		}
	}

	form.finishScenarioSmoke()
	if !form.smoke.finished {
		t.Fatal("finish did not complete the smoke run")
	}
	status := app.Status.GetText(false)
	if !strings.Contains(status, "RPT-") || !strings.Contains(status, "criteria 1/1") {
		t.Fatalf("status after finish = %q", status)
	}
	reportID := strings.TrimSpace(strings.SplitN(strings.SplitN(status, "Smoke finished: ", 2)[1], " · ", 2)[0])
	if _, err := ux.NewStore(app.Service.Root()).Load(reportID); err != nil {
		t.Fatalf("smoke report was not saved: %v", err)
	}
	if entitiesAfter := countProjectFiles(t, app.Service.Root()); entitiesAfter != entitiesBefore {
		t.Fatalf("smoke run changed the original project: %d -> %d files", entitiesBefore, entitiesAfter)
	}

	form.closeScenarioSmokeScreen()
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-form" {
		t.Fatalf("front page after close = %s", page)
	}

	form.close()
	if form.smoke != nil || form.smokePick != nil {
		t.Fatal("scenario form close left smoke state behind")
	}
}
