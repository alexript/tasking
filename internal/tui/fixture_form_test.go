package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixtureScenario = `id: checkout
version: 2
title: Checkout flow
goal: Finish the checkout flow
fixture:
  version: 1
  entities:
    - id: cart
      kind: epic
      title: Cart
    - id: flow
      kind: story
      title: Flow
      parent_id: cart
    - id: pay
      kind: task
      title: Pay
      parent_id: flow
      priority: 20
    - id: refund
      kind: task
      title: Refund
      parent_id: flow
      priority: 10
success_criteria:
  - id: confirmed
    description: The order is confirmed
    expected: Order confirmed
max_steps: 12
`

func openFixtureEditor(t *testing.T, app *App, path, content string) (*ScenarioForm, *FixtureForm) {
	t.Helper()
	seedPersona(t, app, path, content)
	form, err := app.ShowScenarioForm(path)
	if err != nil {
		t.Fatal(err)
	}
	form.showFixtureEditor()
	editor := app.activeFixtureForm
	if editor == nil {
		t.Fatal("fixture editor did not open")
	}
	return form, editor
}

func TestFixtureFormOpensWithLoadedEntities(t *testing.T) {
	app, _ := newTestApp(t)
	_, editor := openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)

	if got := editor.List.GetItemCount(); got != 4 {
		t.Fatalf("list items = %d", got)
	}
	first, _ := editor.List.GetItemText(0)
	if !strings.Contains(first, "epic cart") || !strings.Contains(first, "Cart") {
		t.Fatalf("first list item = %q", first)
	}
	pay, _ := editor.List.GetItemText(2)
	if !strings.Contains(pay, "task pay") || !strings.Contains(pay, "p20") {
		t.Fatalf("pay list item = %q", pay)
	}
	if page, _ := app.Pages.GetFrontPage(); page != "fixture-form" {
		t.Fatalf("front page = %s", page)
	}

	editor.loadEntity(2)
	if editor.id.GetText() != "pay" || editor.title.GetText() != "Pay" {
		t.Fatalf("loaded entity = id %q title %q", editor.id.GetText(), editor.title.GetText())
	}
	if parent := editor.currentParent(); parent != "flow" {
		t.Fatalf("loaded parent = %q", parent)
	}
	if state := editor.currentState(); state != "" {
		t.Fatalf("loaded state = %q", state)
	}
	editor.close()
	if page, _ := app.Pages.GetFrontPage(); page != "scenario-form" {
		t.Fatalf("front page after close = %s", page)
	}
	if app.activeFixtureForm != nil {
		t.Fatal("fixture editor stayed active after close")
	}
}

func TestFixtureFormAddHierarchyAndSave(t *testing.T) {
	app, _ := newTestApp(t)
	form, editor := openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)

	editor.prepareNew()
	if editor.id.GetText() != "epic-2" {
		t.Fatalf("suggested id = %q", editor.id.GetText())
	}
	editor.title.SetText("Checkout")
	editor.addEntity()
	if editor.List.GetItemCount() != 5 {
		t.Fatalf("epic was not added: %d items", editor.List.GetItemCount())
	}

	editor.kind.SetCurrentOption(kindIndex("story"))
	editor.id.SetText("review")
	editor.title.SetText("Review")
	if !strings.Contains(editor.parentOptionLabel("cart"), "cart") {
		t.Fatalf("epic parent option missing: %#v", editor.parentIDs)
	}
	editor.selectParent("cart")
	editor.addEntity()
	if editor.List.GetItemCount() != 6 {
		t.Fatalf("story was not added: %d items", editor.List.GetItemCount())
	}
	if err := editor.scenario.fixture.Validate(); err != nil {
		t.Fatalf("fixture invalid after adds: %v", err)
	}

	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(".tasking/ux/scenarios/checkout.yaml")))
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	for _, wanted := range []string{"- id: epic-2", "- id: review", "kind: story", "parent_id: cart"} {
		if !strings.Contains(saved, wanted) {
			t.Fatalf("saved fixture misses %q:\n%s", wanted, saved)
		}
	}
	if !strings.Contains(saved, "The order is confirmed") {
		t.Fatalf("criteria block was lost:\n%s", saved)
	}
}

func TestFixtureFormRejectsDuplicateAndInvalidEntities(t *testing.T) {
	app, _ := newTestApp(t)
	_, editor := openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)

	editor.id.SetText("cart")
	editor.title.SetText("Again")
	editor.addEntity()
	if editor.List.GetItemCount() != 4 {
		t.Fatal("duplicate id was added")
	}
	if !strings.Contains(app.Status.GetText(false), "cart") {
		t.Fatalf("duplicate id status = %q", app.Status.GetText(false))
	}

	editor.id.SetText("")
	editor.title.SetText("No id")
	editor.addEntity()
	if editor.List.GetItemCount() != 4 {
		t.Fatal("entity without id was added")
	}

	editor.id.SetText("broken")
	editor.title.SetText("Broken")
	editor.priority.SetText("-3")
	editor.addEntity()
	if editor.List.GetItemCount() != 4 {
		t.Fatal("negative priority was accepted")
	}

	editor.priority.SetText("seven")
	editor.addEntity()
	if editor.List.GetItemCount() != 4 {
		t.Fatal("non-numeric priority was accepted")
	}
}

func TestFixtureFormUpdateDeleteAndReorder(t *testing.T) {
	app, _ := newTestApp(t)
	form, editor := openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)

	editor.loadEntity(2)
	editor.title.SetText("Pay online")
	editor.updateEntity()
	if got, _ := editor.List.GetItemText(2); !strings.Contains(got, "Pay online") {
		t.Fatalf("updated list item = %q", got)
	}

	editor.duplicateEntity(0)
	if editor.List.GetItemCount() != 5 {
		t.Fatalf("duplicate was not inserted: %d items", editor.List.GetItemCount())
	}
	if copied := editor.scenario.fixture.Entities[1]; copied.ID != "cart-2" || copied.Title != "Cart" {
		t.Fatalf("copied entity = %#v", copied)
	}

	editor.loadEntity(4)
	editor.dependsOn.SetText("pay")
	editor.updateEntity()
	if deps := editor.scenario.fixture.Entities[4].DependsOn; len(deps) != 1 || deps[0] != "pay" {
		t.Fatalf("dependencies = %#v", deps)
	}

	editor.deleteEntity(1)
	if editor.List.GetItemCount() != 4 || editor.scenario.fixture.Entities[0].ID != "cart" {
		t.Fatalf("delete left %d items", editor.List.GetItemCount())
	}

	editor.moveEntity(1)
	if editor.scenario.fixture.Entities[1].ID != "pay" || editor.scenario.fixture.Entities[2].ID != "flow" {
		t.Fatalf("move did not reorder: %#v", editor.scenario.fixture.Entities)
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
	if !strings.Contains(saved, "title: Pay online") || !strings.Contains(saved, "depends_on:") || !strings.Contains(saved, "- pay") {
		t.Fatalf("saved fixture misses updated entity:\n%s", saved)
	}
	if strings.Contains(saved, "cart-2") {
		t.Fatalf("deleted entity survived:\n%s", saved)
	}
	if !strings.Contains(saved, "version: 3") {
		t.Fatalf("version bump was not saved:\n%s", saved)
	}
}

func TestFixtureFormHintTracksValidation(t *testing.T) {
	app, _ := newTestApp(t)
	_, editor := openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)

	if hint := editor.hint.GetText(false); !strings.Contains(hint, "Fixture is valid") {
		t.Fatalf("initial hint = %q", hint)
	}

	editor.prepareNew()
	editor.kind.SetCurrentOption(kindIndex("story"))
	editor.id.SetText("orphan")
	editor.title.SetText("Orphan")
	editor.addEntity()
	if hint := editor.hint.GetText(false); !strings.Contains(hint, "parent") {
		t.Fatalf("hint after invalid add = %q", hint)
	}

	editor.loadEntity(4)
	editor.selectParent("cart")
	editor.updateEntity()
	if hint := editor.hint.GetText(false); !strings.Contains(hint, "Fixture is valid") {
		t.Fatalf("hint after fix = %q", hint)
	}
}

func TestFixtureFormHintDemandsVersionBump(t *testing.T) {
	app, _ := newTestApp(t)
	form, editor := openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)

	editor.loadEntity(2)
	editor.title.SetText("Renamed task")
	editor.updateEntity()
	if hint := editor.hint.GetText(false); !strings.Contains(hint, "scenario version") {
		t.Fatalf("hint after modification = %q", hint)
	}

	form.version.SetText("3")
	editor.refreshHint()
	if hint := editor.hint.GetText(false); strings.Contains(hint, "scenario version") {
		t.Fatalf("hint after version bump = %q", hint)
	}

	form.version.SetText("2")
	form.title.SetText("Renamed scenario")
	form.goal.SetText("Renamed goal", true)
	if err := form.save(); err == nil {
		t.Fatal("incompatible fixture saved without a version bump")
	} else if !strings.Contains(err.Error(), "version increase") {
		t.Fatalf("save error = %v", err)
	}
}

func TestFixtureFormSurvivesParentDeletion(t *testing.T) {
	app, _ := newTestApp(t)
	_, editor := openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)

	editor.deleteEntity(0)
	if hint := editor.hint.GetText(false); !strings.Contains(hint, "cart") {
		t.Fatalf("hint after parent deletion = %q", hint)
	}

	editor.loadEntity(0)
	if parent := editor.currentParent(); parent != "cart" {
		t.Fatalf("orphaned parent became %q", parent)
	}
	editor.updateEntity()
	if parent := editor.scenario.fixture.Entities[0].ParentID; parent != "cart" {
		t.Fatalf("update silently changed the parent to %q", parent)
	}
}

func TestFixtureFormPreviewListsEntities(t *testing.T) {
	app, _ := newTestApp(t)
	form, _ := openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)

	preview := form.previewText()
	if !strings.Contains(preview, "epic cart · Cart") || !strings.Contains(preview, "task pay · Pay · p20") {
		t.Fatalf("preview misses entity list: %q", preview)
	}
}

func TestScenarioDuplicateCarriesFixture(t *testing.T) {
	app, _ := newTestApp(t)
	form, _ := openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)

	form.duplicate()
	copied := app.activeScenarioForm
	if copied == nil || !copied.creatingNow {
		t.Fatal("duplicate did not open a creation form")
	}
	if len(copied.fixture.Entities) != 4 || copied.fixture.Entities[0].ID != "cart" {
		t.Fatalf("duplicated fixture = %#v", copied.fixture)
	}
	copied.title.SetText("Copy scenario")
	copied.goal.SetText("Copy goal", true)
	if err := copied.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), ".tasking/ux/scenarios", copied.id.GetText()+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "id: cart") || !strings.Contains(string(data), "parent_id: flow") {
		t.Fatalf("duplicated fixture lost entities:\n%s", data)
	}
}
