package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
)

func seedUXResource(t *testing.T, app *App, path, content string) {
	t.Helper()
	if err := app.Service.CreateUXResource(t.Context(), path, []byte(content)); err != nil {
		t.Fatal(err)
	}
}

func seedUXResourceSet(t *testing.T, app *App) {
	t.Helper()
	persona, err := ux.PersonaTemplate("researcher", "Researcher")
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, app, ".tasking/ux/personas/researcher.yaml", string(persona))
	scenario, err := ux.ScenarioTemplate("checkout", "Checkout flow")
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, app, ".tasking/ux/scenarios/checkout.yaml", string(scenario))
	seedUXResource(t, app, ".agents/skills/ux-researcher/loop.md", "# Session loop\n\nStart, act, observe, finish.\n")
	baseline := fmt.Sprintf(`{"name":"checkout-baseline","source_report_id":"rep-1","report":{"id":"rep-1","persona_id":"researcher","scenario_id":"checkout"}}` + "\n")
	seedUXResource(t, app, ".tasking/ux/baselines/checkout-baseline.json", baseline)
}

func TestUXResourcesBrowserGroupsPreviewAndFilter(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	if err := app.Service.ArchiveUXResource(context.Background(), ".tasking/ux/personas/researcher.yaml"); err != nil {
		t.Fatal(err)
	}

	screen := app.ShowUXResources()
	if screen.List.GetItemCount() != 4 {
		t.Fatalf("items = %d", screen.List.GetItemCount())
	}
	drawn := drawResourceScreen(t, app)
	for _, wanted := range []string{"UX resources", "Personas", "Scenarios", "Skills", "Baselines", "Insert create", "Esc close"} {
		if !strings.Contains(drawn, wanted) {
			t.Fatalf("browser screen does not contain %q:\n%s", wanted, drawn)
		}
	}
	app.Application.SetFocus(screen.List)
	drawn = drawResourceScreen(t, app)
	if !strings.Contains(drawn, "Enter open") {
		t.Fatalf("list focus hints do not contain Enter open:\n%s", drawn)
	}
	first, firstSecondary := screen.List.GetItemText(0)
	if !strings.HasPrefix(first, "researcher") || !strings.Contains(firstSecondary, "Personas") || !strings.Contains(firstSecondary, ".tasking/ux/archive/personas/researcher.yaml") {
		t.Fatalf("first item = %q, %q", first, firstSecondary)
	}
	if !strings.Contains(first, "archived") {
		t.Fatalf("archived marker missing: %q", first)
	}
	second, secondSecondary := screen.List.GetItemText(1)
	if second != "checkout" || !strings.Contains(secondSecondary, ".tasking/ux/scenarios/checkout.yaml") {
		t.Fatalf("second item = %q, %q", second, secondSecondary)
	}
	third, thirdSecondary := screen.List.GetItemText(2)
	if third != "loop" || !strings.Contains(thirdSecondary, ".agents/skills/ux-researcher/loop.md") {
		t.Fatalf("third item = %q, %q", third, thirdSecondary)
	}
	fourth, fourthSecondary := screen.List.GetItemText(3)
	if fourth != "checkout-baseline" || !strings.Contains(fourthSecondary, ".tasking/ux/baselines/checkout-baseline.json") {
		t.Fatalf("fourth item = %q, %q", fourth, fourthSecondary)
	}

	// the archived persona preview reports its baseline usage
	personaPreview := screen.Preview.GetText(true)
	if !strings.Contains(personaPreview, "ID: researcher") || !strings.Contains(personaPreview, "Related:") || !strings.Contains(personaPreview, "checkout-baseline") {
		t.Fatalf("persona preview = %s", personaPreview)
	}

	// the scenario preview also reports the baseline that used it
	screen.List.SetCurrentItem(1)
	screen.preview()
	scenarioPreview := screen.Preview.GetText(true)
	if !strings.Contains(scenarioPreview, "ID: checkout") || !strings.Contains(scenarioPreview, "checkout-baseline") {
		t.Fatalf("scenario preview = %s", scenarioPreview)
	}

	// the skill has no persisted relations
	screen.List.SetCurrentItem(2)
	screen.preview()
	skillPreview := screen.Preview.GetText(true)
	if !strings.Contains(skillPreview, "ID: loop") || !strings.Contains(skillPreview, "none") {
		t.Fatalf("skill preview = %s", skillPreview)
	}

	screen.List.SetCurrentItem(3)
	screen.preview()
	baselinePreview := screen.Preview.GetText(true)
	for _, wanted := range []string{"ID: checkout-baseline", "checkout-baseline.json", "Related:", "Personas researcher", "Scenarios checkout"} {
		if !strings.Contains(baselinePreview, wanted) {
			t.Fatalf("baseline preview misses %q:\n%s", wanted, baselinePreview)
		}
	}

	// fuzzy filtering keeps groups and drops non-matching entries
	screen.Filter.SetText("checkout")
	if screen.List.GetItemCount() != 2 {
		t.Fatalf("filtered items = %d", screen.List.GetItemCount())
	}
	if name, _ := screen.List.GetItemText(0); name != "checkout" {
		t.Fatalf("filtered first = %q", name)
	}
	if name, _ := screen.List.GetItemText(1); name != "checkout-baseline" {
		t.Fatalf("filtered second = %q", name)
	}
	screen.Filter.SetText("zzz-none")
	if screen.List.GetItemCount() != 0 || !strings.Contains(screen.Preview.GetText(true), "No UX resources") {
		t.Fatalf("empty filter state = %d, %s", screen.List.GetItemCount(), screen.Preview.GetText(true))
	}
	screen.Filter.SetText("")
	if screen.List.GetItemCount() != 4 {
		t.Fatalf("cleared filter items = %d", screen.List.GetItemCount())
	}

	// refreshing keeps the deterministic order
	before := make([]string, 0, screen.List.GetItemCount())
	for index := range screen.List.GetItemCount() {
		text, _ := screen.List.GetItemText(index)
		before = append(before, text)
	}
	screen.Refresh()
	for index, wanted := range before {
		text, _ := screen.List.GetItemText(index)
		if text != wanted {
			t.Fatalf("refresh changed order: %q vs %q", text, wanted)
		}
	}

	screen.OpenSelected()
	form := app.activePersonaForm
	if form == nil || !strings.Contains(form.path, "archive/personas/researcher.yaml") {
		t.Fatalf("persona form = %#v", form)
	}
	app.activePersonaForm.cancel()
	screen.Close()
	if app.activeUXResources != nil {
		t.Fatal("close did not reset the active screen")
	}
}

func TestUXResourcesBrowserEmptyProject(t *testing.T) {
	app, _ := newTestApp(t)
	screen := app.ShowUXResources()
	if screen.List.GetItemCount() != 0 || !strings.Contains(screen.Preview.GetText(true), "No UX resources") {
		t.Fatalf("empty browser = %d, %s", screen.List.GetItemCount(), screen.Preview.GetText(true))
	}
	screen.OpenSelected()
	if editor := app.activeResource; editor != nil {
		t.Fatalf("empty browser opened an editor: %#v", editor)
	}
}

func TestUXResourcesBrowserKeyBinding(t *testing.T) {
	app, _ := newTestApp(t)
	seedUXResourceSet(t, app)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'U', tcell.ModNone))
	screen := app.activeUXResources
	if screen == nil || screen.List.GetItemCount() != 4 {
		t.Fatalf("browser after key press = %#v", screen)
	}
	if page, _ := app.Pages.GetFrontPage(); page != "ux-resources" {
		t.Fatalf("front page = %s", page)
	}
	screen.Close()
	if page, _ := app.Pages.GetFrontPage(); page != "main" {
		t.Fatalf("front page after close = %s", page)
	}
}
