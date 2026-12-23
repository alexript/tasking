package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/ux"
)

const scenarioFixture = `id: checkout
version: 2
title: Checkout flow
goal: Finish the checkout flow
fixture:
  version: 1
  entities:
    - id: cart
      kind: epic
      title: Cart
success_criteria:
  - id: confirmed
    description: The order is confirmed
    expected: Order confirmed
  - id: closed
    description: The cart is closed
    control_id: main.entities
max_steps: 12
`

func TestScenarioFormEditSavesSurgically(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/scenarios/checkout.yaml"
	seedPersona(t, app, path, scenarioFixture)

	form, err := app.ShowScenarioForm(path)
	if err != nil {
		t.Fatal(err)
	}
	if form.id.GetText() != "checkout" || form.maxSteps.GetText() != "12" {
		t.Fatalf("form fields = id %q steps %q", form.id.GetText(), form.maxSteps.GetText())
	}

	form.version.SetText("3")
	form.title.SetText("Checkout flow v3")
	form.goal.SetText("Finish the checkout flow faster", true)
	form.maxSteps.SetText("9")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	for _, wanted := range []string{
		"version: 3", "title: Checkout flow v3", "goal: Finish the checkout flow faster", "max_steps: 9",
	} {
		if !strings.Contains(saved, wanted) {
			t.Fatalf("saved scenario misses %q:\n%s", wanted, saved)
		}
	}
	// unrelated blocks stay byte-identical, including indentation style
	for _, wanted := range []string{"  entities:\n    - id: cart\n      kind: epic\n      title: Cart\n", "  - id: confirmed\n    description: The order is confirmed\n"} {
		if !strings.Contains(saved, wanted) {
			t.Fatalf("unrelated YAML was rewritten:\n%s", saved)
		}
	}
	second, err := app.ShowScenarioForm(path)
	if err != nil {
		t.Fatal(err)
	}
	if second.version.GetText() != "3" || second.maxSteps.GetText() != "9" {
		t.Fatalf("reopened = version %q steps %q", second.version.GetText(), second.maxSteps.GetText())
	}
}

func TestScenarioFormCreateDuplicateAndValidation(t *testing.T) {
	app, _ := newTestApp(t)
	form, err := app.ShowScenarioCreate()
	if err != nil {
		t.Fatal(err)
	}
	if !form.creatingNow || form.version.GetText() != "1" || len(form.fixture.Entities) == 0 || len(form.criteria) == 0 {
		t.Fatalf("create form = creating %v version %q fixture %d", form.creatingNow, form.version.GetText(), len(form.fixture.Entities))
	}
	form.title.SetText("Created scenario")
	form.goal.SetText("Create a scenario through the form", true)
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	path := ".tasking/ux/scenarios/" + form.id.GetText() + ".yaml"
	scenario, err := ux.ParseResource[ux.Scenario](path, func() *strings.Reader {
		data, _ := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
		return strings.NewReader(string(data))
	}())
	if err != nil || scenario.Title != "Created scenario" || scenario.MaxSteps != 10 {
		t.Fatalf("created scenario = %#v, %v", scenario, err)
	}

	form.version.SetText("0")
	if err := form.save(); err == nil || !strings.Contains(err.Error(), "positive number") {
		t.Fatalf("version validation error = %v", err)
	}
	form.version.SetText("1")
	form.maxSteps.SetText("0")
	if err := form.save(); err == nil || !strings.Contains(err.Error(), "between 1 and 1000") {
		t.Fatalf("max steps validation error = %v", err)
	}
	form.maxSteps.SetText("1001")
	if err := form.save(); err == nil {
		t.Fatal("max steps above 1000 was accepted")
	}
	form.maxSteps.SetText("9")
	form.goal.SetText("   ", true)
	if err := form.save(); err == nil || !strings.Contains(err.Error(), "Goal is required") {
		t.Fatalf("goal validation error = %v", err)
	}

	seedPersona(t, app, ".tasking/ux/scenarios/checkout.yaml", scenarioFixture)
	editor, err := app.ShowScenarioForm(".tasking/ux/scenarios/checkout.yaml")
	if err != nil {
		t.Fatal(err)
	}
	editor.duplicate()
	if app.activeScenarioForm == editor || app.activeScenarioForm == nil {
		t.Fatal("duplicate did not open a new scenario form")
	}
	copied := app.activeScenarioForm
	if copied.id.GetText() == "checkout" || copied.goal.GetText() != "Finish the checkout flow" || len(copied.criteria) != 2 {
		t.Fatalf("copy form = id %q goal %q criteria %d", copied.id.GetText(), copied.goal.GetText(), len(copied.criteria))
	}
	if err := copied.save(); err != nil {
		t.Fatal(err)
	}
}

func TestScenarioFormPreviewShowsSummary(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/scenarios/checkout.yaml"
	seedPersona(t, app, path, scenarioFixture)

	form, err := app.ShowScenarioForm(path)
	if err != nil {
		t.Fatal(err)
	}
	form.showPreview()
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-preview" {
		t.Fatalf("front page = %s", page)
	}
	drawn := drawResourceScreen(t, app)
	if !strings.Contains(drawn, "Finish the checkout flow") {
		t.Fatalf("preview wraps the goal:\n%s", drawn)
	}
	if !strings.Contains(form.previewText(), "Finish the checkout flow") ||
		!strings.Contains(form.previewText(), "1 entities") ||
		!strings.Contains(form.previewText(), "2") {
		t.Fatalf("preview = %q", form.previewText())
	}
	if strings.Contains(form.previewText(), "Warning") {
		t.Fatalf("sufficient limit warned: %q", form.previewText())
	}
	form.maxSteps.SetText("2")
	if !strings.Contains(form.previewText(), "Warning") {
		t.Fatalf("small limit did not warn: %q", form.previewText())
	}
	form.closePreview()
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-form" {
		t.Fatalf("front page after preview = %s", page)
	}
}

func TestUXResourcesBrowserOpensScenarioForm(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/scenarios/checkout.yaml"
	seedPersona(t, app, path, scenarioFixture)

	browser := app.ShowUXResources()
	browser.Refresh()
	browser.List.SetCurrentItem(0)
	summary, ok := browser.selected()
	if !ok || summary.Kind != ux.ResourceScenario {
		t.Fatalf("selected = %#v", summary)
	}
	browser.OpenSelected()
	if app.activeScenarioForm == nil {
		t.Fatal("scenario did not open in the scenario form")
	}
	app.activeScenarioForm.cancel()

	browser.createSelected()
	if app.activeScenarioForm == nil || !app.activeScenarioForm.creatingNow {
		t.Fatal("Insert did not open the scenario creation form")
	}
	app.activeScenarioForm.cancel()
}
