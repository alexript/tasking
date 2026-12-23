package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
)

const criteriaScenario = `id: checkout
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

func openCriteriaEditor(t *testing.T, app *App, path, content string) (*ScenarioForm, *CriteriaForm) {
	t.Helper()
	seedPersona(t, app, path, content)
	form, err := app.ShowScenarioForm(path)
	if err != nil {
		t.Fatal(err)
	}
	form.showCriteriaEditor()
	editor := app.activeCriteriaForm
	if editor == nil {
		t.Fatal("criteria editor did not open")
	}
	return form, editor
}

func TestCriteriaFormOpensWithLoadedCriteria(t *testing.T) {
	app, _ := newTestApp(t)
	_, editor := openCriteriaEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", criteriaScenario)

	if got := editor.List.GetItemCount(); got != 2 {
		t.Fatalf("list items = %d", got)
	}
	first, _ := editor.List.GetItemText(0)
	if !strings.Contains(first, "confirmed") || !strings.Contains(first, `expected "Order confirmed"`) {
		t.Fatalf("first list item = %q", first)
	}
	second, _ := editor.List.GetItemText(1)
	if !strings.Contains(second, "closed") || !strings.Contains(second, "control main.entities") {
		t.Fatalf("second list item = %q", second)
	}
	if page, _ := app.Pages.GetFrontPage(); page != "criteria-form" {
		t.Fatalf("front page = %s", page)
	}

	editor.loadCriterion(1)
	if editor.id.GetText() != "closed" || editor.controlID.GetText() != "main.entities" {
		t.Fatalf("loaded criterion = id %q control %q", editor.id.GetText(), editor.controlID.GetText())
	}
	if editor.description.GetText() != "The cart is closed" {
		t.Fatalf("loaded description = %q", editor.description.GetText())
	}
	editor.close()
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-form" {
		t.Fatalf("front page after close = %s", page)
	}
	if app.activeCriteriaForm != nil {
		t.Fatal("criteria editor stayed active after close")
	}
}

func TestCriteriaFormLoadsOptionalMatchers(t *testing.T) {
	app, _ := newTestApp(t)
	_, editor := openCriteriaEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", criteriaScenario)

	criteria := append(editor.scenario.criteria, ux.SuccessCriteria{
		ID: "guarded", Description: "The tree is guarded", Page: "main", Focus: "main.entities",
		Cursor: ux.OptionalBool(true), StateDirty: ux.OptionalBool(false), StateBusy: ux.OptionalBool(true),
		StateSelected: "TSK-1", StateMinEntities: 3, StatusLevel: ux.StatusLevelError, StatusText: "Error:",
	})
	editor.scenario.criteria = criteria
	editor.refreshList()
	editor.loadCriterion(2)

	if editor.page.GetText() != "main" || editor.focus.GetText() != "main.entities" {
		t.Fatalf("page and focus = %q %q", editor.page.GetText(), editor.focus.GetText())
	}
	if editor.selectedTriState(editor.cursor) != "true" || editor.selectedTriState(editor.stateDirty) != "false" ||
		editor.selectedTriState(editor.stateBusy) != "true" {
		t.Fatalf("boolean matchers = cursor %q dirty %q busy %q",
			editor.selectedTriState(editor.cursor), editor.selectedTriState(editor.stateDirty), editor.selectedTriState(editor.stateBusy))
	}
	if editor.stateSelect.GetText() != "TSK-1" || editor.minEntities.GetText() != "3" {
		t.Fatalf("state matchers = selected %q min %q", editor.stateSelect.GetText(), editor.minEntities.GetText())
	}
	if index, _ := editor.statusLevel.GetCurrentOption(); index != 2 || editor.statusText.GetText() != "Error:" {
		t.Fatalf("status matchers = level index %d text %q", index, editor.statusText.GetText())
	}

	criterion, err := editor.candidate()
	if err != nil {
		t.Fatal(err)
	}
	if criterion.Page != "main" || criterion.Cursor == nil || !*criterion.Cursor || criterion.StateMinEntities != 3 ||
		criterion.StatusLevel != ux.StatusLevelError {
		t.Fatalf("candidate = %#v", criterion)
	}
}

func TestCriteriaFormAddUpdateAndSave(t *testing.T) {
	app, _ := newTestApp(t)
	form, editor := openCriteriaEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", criteriaScenario)

	editor.prepareNew()
	if editor.id.GetText() != "criterion-1" {
		t.Fatalf("suggested id = %q", editor.id.GetText())
	}
	editor.description.SetText("The cart is visible", true)
	editor.controlID.SetText("main.entities")
	editor.addCriterion()
	if editor.List.GetItemCount() != 3 {
		t.Fatalf("criterion was not added: %d items", editor.List.GetItemCount())
	}
	if hint := editor.hint.GetText(false); !strings.Contains(hint, "valid") {
		t.Fatalf("hint after compatible add = %q", hint)
	}

	editor.loadCriterion(0)
	editor.expected.SetText("Order confirmed now")
	editor.updateCriterion()
	if hint := editor.hint.GetText(false); !strings.Contains(hint, "version") {
		t.Fatalf("hint after incompatible update = %q", hint)
	}

	form.version.SetText("3")
	if hint := editor.hint.GetText(false); !strings.Contains(hint, "valid") {
		t.Fatalf("hint after version bump = %q", hint)
	}

	if got, _ := editor.List.GetItemText(0); !strings.Contains(got, `expected "Order confirmed now"`) {
		t.Fatalf("updated list item = %q", got)
	}

	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(".tasking/ux/scenarios/checkout.yaml")))
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	if !strings.Contains(saved, "- id: criterion-1") || !strings.Contains(saved, "control_id: main.entities") {
		t.Fatalf("saved criteria miss the new criterion:\n%s", saved)
	}
	if !strings.Contains(saved, "expected: Order confirmed now") {
		t.Fatalf("saved criteria miss the update:\n%s", saved)
	}
	if !strings.Contains(saved, "    - id: cart\n      kind: epic\n      title: Cart\n") {
		t.Fatalf("fixture block was damaged:\n%s", saved)
	}
	if !strings.Contains(saved, "goal: Finish the checkout flow\n") || !strings.Contains(saved, "max_steps: 12\n") {
		t.Fatalf("top-level fields were lost:\n%s", saved)
	}
}

func TestCriteriaFormUnchangedSavePreservesBlock(t *testing.T) {
	app, _ := newTestApp(t)
	form, editor := openCriteriaEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", criteriaScenario)

	if hint := editor.hint.GetText(false); !strings.Contains(hint, "valid") {
		t.Fatalf("hint for unchanged criteria = %q", hint)
	}
	form.title.SetText("Checkout flow v3")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(".tasking/ux/scenarios/checkout.yaml")))
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	if !strings.Contains(saved, "  - id: confirmed\n    description: The order is confirmed\n    expected: Order confirmed\n") {
		t.Fatalf("criteria block was rewritten:\n%s", saved)
	}
	if !strings.Contains(saved, "title: Checkout flow v3") {
		t.Fatalf("title was not saved:\n%s", saved)
	}
}

func TestCriteriaFormRejectsInvalidCriteria(t *testing.T) {
	app, _ := newTestApp(t)
	_, editor := openCriteriaEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", criteriaScenario)

	editor.prepareNew()
	editor.id.SetText("confirmed")
	editor.description.SetText("Duplicate", true)
	editor.controlID.SetText("main.entities")
	editor.addCriterion()
	if editor.List.GetItemCount() != 2 {
		t.Fatal("duplicate id was added")
	}
	if !strings.Contains(app.Status.GetText(false), "confirmed") {
		t.Fatalf("duplicate id status = %q", app.Status.GetText(false))
	}

	editor.id.SetText("")
	editor.description.SetText("No id", true)
	editor.addCriterion()
	if editor.List.GetItemCount() != 2 {
		t.Fatal("criterion without id was added")
	}

	editor.id.SetText("no-match")
	editor.description.SetText("Nothing observable", true)
	editor.controlID.SetText("")
	editor.addCriterion()
	if editor.List.GetItemCount() != 2 {
		t.Fatal("criterion without expectations was added")
	}
	if !strings.Contains(app.Status.GetText(false), "expectation") {
		t.Fatalf("unobservable criterion status = %q", app.Status.GetText(false))
	}

	editor.id.SetText("bad-count")
	editor.description.SetText("Too many entities", true)
	editor.expected.SetText("Cart")
	editor.minEntities.SetText("many")
	editor.addCriterion()
	if editor.List.GetItemCount() != 2 {
		t.Fatal("non-numeric min entities was accepted")
	}

	editor.minEntities.SetText("-2")
	editor.addCriterion()
	if editor.List.GetItemCount() != 2 {
		t.Fatal("negative min entities was accepted")
	}
}

func TestCriteriaFormDeleteDuplicateAndReorder(t *testing.T) {
	app, _ := newTestApp(t)
	form, editor := openCriteriaEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", criteriaScenario)

	editor.duplicateCriterion(0)
	if editor.List.GetItemCount() != 3 {
		t.Fatalf("duplicate was not inserted: %d items", editor.List.GetItemCount())
	}
	if copied := editor.scenario.criteria[1]; copied.ID != "confirmed-2" || copied.Expected != "Order confirmed" {
		t.Fatalf("copied criterion = %#v", copied)
	}

	editor.loadCriterion(2)
	editor.id.SetText("closed-2")
	editor.controlID.SetText("main.details")
	editor.updateCriterion()
	if editor.scenario.criteria[2].ID != "closed-2" || editor.scenario.criteria[2].ControlID != "main.details" {
		t.Fatalf("updated criterion = %#v", editor.scenario.criteria[2])
	}

	editor.moveCriterion(-1)
	if editor.scenario.criteria[1].ID != "closed-2" || editor.scenario.criteria[2].ID != "confirmed-2" {
		t.Fatalf("criteria order after move = %#v", editor.scenario.criteria)
	}
	if got, _ := editor.List.GetItemText(1); !strings.Contains(got, "closed-2") {
		t.Fatalf("list order after move = %q", got)
	}

	editor.deleteCriterion(1)
	if len(editor.scenario.criteria) != 2 || editor.scenario.criteria[1].ID != "confirmed-2" {
		t.Fatalf("criteria after delete = %#v", editor.scenario.criteria)
	}

	form.version.SetText("3")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(".tasking/ux/scenarios/checkout.yaml")))
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	if !strings.Contains(saved, "- id: confirmed-2") || strings.Contains(saved, "- id: closed\n") {
		t.Fatalf("saved criteria =\n%s", saved)
	}
}

func TestCriteriaFormCreateFromTemplate(t *testing.T) {
	app, _ := newTestApp(t)
	form, err := app.ShowScenarioCreate()
	if err != nil {
		t.Fatal(err)
	}
	form.showCriteriaEditor()
	editor := app.activeCriteriaForm
	if editor == nil {
		t.Fatal("criteria editor did not open")
	}
	if editor.List.GetItemCount() != 1 {
		t.Fatalf("template criteria = %d items", editor.List.GetItemCount())
	}
	editor.prepareNew()
	editor.id.SetText("empty-state")
	editor.description.SetText("The empty tree message is visible", true)
	editor.expected.SetText("No tasks yet")
	editor.addCriterion()
	if hint := editor.hint.GetText(false); !strings.Contains(hint, "valid") {
		t.Fatalf("hint after add = %q", hint)
	}
	editor.close()
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(form.path)))
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	if !strings.Contains(saved, "- id: empty-state") || !strings.Contains(saved, "No tasks yet") {
		t.Fatalf("saved criteria =\n%s", saved)
	}
	if !strings.Contains(saved, "control_id: main.entities") || !strings.Contains(saved, "Sample epic") {
		t.Fatalf("template criterion was lost:\n%s", saved)
	}
}

func TestCriteriaFormRendersOnNarrowScreen(t *testing.T) {
	app, _ := newTestApp(t)
	_, editor := openCriteriaEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", criteriaScenario)

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		screen.SetSize(size.width, size.height)
		app.Layout().SetRect(0, 0, size.width, size.height)
		app.Layout().Draw(screen)
		content := simulationText(screen, size.width, size.height)
		for _, wanted := range []string{"Criterion", "ID:", "Expected:", "Add", "Update"} {
			if !strings.Contains(content, wanted) {
				t.Fatalf("criteria editor at %dx%d misses %q:\n%s", size.width, size.height, wanted, content)
			}
		}
	}
	editor.close()
}
