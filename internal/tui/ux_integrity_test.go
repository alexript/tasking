package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func confirmPage(t *testing.T, app *App, name string) tview.Primitive {
	t.Helper()
	if page, _ := app.Pages.GetFrontPage(); page != name {
		t.Fatalf("front page = %s, want %s", page, name)
	}
	_, panel := app.Pages.GetFrontPage()
	return panel
}

func TestPersonaRenameShowsReferenceConfirm(t *testing.T) {
	app, _ := newTestApp(t)
	seedRelationsSet(t, app)

	form, err := app.ShowPersonaForm(".tasking/ux/personas/researcher.yaml")
	if err != nil {
		t.Fatal(err)
	}
	form.id.SetText("renamed")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	panel := confirmPage(t, app, "persona-save-confirm")
	drawn := drawResourceScreen(t, app)
	if !strings.Contains(drawn, "Saving may break existing references") || !strings.Contains(drawn, "renaming persona") {
		t.Fatalf("confirm modal misses the reference warning:\n%s", drawn)
	}
	panel.InputHandler()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), func(tview.Primitive) {})
	if app.Pages.HasPage("persona-save-confirm") {
		t.Fatal("cancelling must remove the confirm")
	}
	snapshot, err := app.Service.ReadUXResource(".tasking/ux/personas/researcher.yaml")
	if err != nil || strings.Contains(string(snapshot.Content), "id: renamed") {
		t.Fatalf("cancelled save must not write: %v %s", err, snapshot.Content)
	}

	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	panel = confirmPage(t, app, "persona-save-confirm")
	panel.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
	snapshot, err = app.Service.ReadUXResource(".tasking/ux/personas/researcher.yaml")
	if err != nil || !strings.Contains(string(snapshot.Content), "id: renamed") {
		t.Fatalf("confirmed save must write the new id: %v %s", err, snapshot.Content)
	}
	if app.Pages.HasPage("persona-save-confirm") {
		t.Fatal("confirmed save must remove the confirm")
	}
}

func TestScenarioSaveShowsReferenceConfirm(t *testing.T) {
	app, _ := newTestApp(t)
	seedRelationsSet(t, app)

	form, err := app.ShowScenarioForm(".tasking/ux/scenarios/checkout.yaml")
	if err != nil {
		t.Fatal(err)
	}
	form.version.SetText("3")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	panel := confirmPage(t, app, "scenario-save-confirm")
	drawn := drawResourceScreen(t, app)
	if !strings.Contains(drawn, "Saving may break existing references") || !strings.Contains(drawn, "leaves references pinned") || !strings.Contains(drawn, "fixture version 3") {
		t.Fatalf("confirm modal misses the version warnings:\n%s", drawn)
	}
	panel.InputHandler()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), func(tview.Primitive) {})
	if app.Pages.HasPage("scenario-save-confirm") {
		t.Fatal("cancelling must remove the confirm")
	}
	snapshot, err := app.Service.ReadUXResource(".tasking/ux/scenarios/checkout.yaml")
	if err != nil || !strings.Contains(string(snapshot.Content), "version: 1") {
		t.Fatalf("cancelled save must keep version 1: %v %s", err, snapshot.Content)
	}

	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	panel = confirmPage(t, app, "scenario-save-confirm")
	panel.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
	snapshot, err = app.Service.ReadUXResource(".tasking/ux/scenarios/checkout.yaml")
	if err != nil || !strings.Contains(string(snapshot.Content), "version: 3") {
		t.Fatalf("confirmed save must write version 3: %v %s", err, snapshot.Content)
	}
}

func TestResourceEditorConfirmsShowReferenceWarnings(t *testing.T) {
	app, _ := newTestApp(t)
	seedRelationsSet(t, app)

	editor, err := app.ShowResourceEditor(".tasking/ux/scenarios/checkout.yaml")
	if err != nil {
		t.Fatal(err)
	}
	editor.Editor.SetText(strings.Replace(string(editor.saved), "version: 1", "version: 3", 1), true)
	editor.showSaveConfirm()
	drawn := drawResourceScreen(t, app)
	if !strings.Contains(drawn, "pinned on version 2") {
		t.Fatalf("save confirm misses the version warning:\n%s", drawn)
	}
	editor.hideSaveConfirm()

	editor2, err := app.ShowResourceEditor(".tasking/ux/scenarios/checkout.yaml")
	if err != nil {
		t.Fatal(err)
	}
	editor2.requestArchive()
	drawn = drawResourceScreen(t, app)
	if !strings.Contains(drawn, "archiving scenario") || !strings.Contains(drawn, "relying on the archived copy") {
		t.Fatalf("archive confirm misses the reference warning:\n%s", drawn)
	}
	editor2.finishArchive(false)
	if _, err := app.Service.ReadUXResource(".tasking/ux/scenarios/checkout.yaml"); err != nil {
		t.Fatalf("cancelled archive must keep the resource: %v", err)
	}
}

func TestSaveWarningsConfirmWithoutReferencesSkipped(t *testing.T) {
	app, _ := newTestApp(t)
	persona, err := ux.PersonaTemplate("lonely", "Lonely")
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, app, ".tasking/ux/personas/lonely.yaml", string(persona))
	form, err := app.ShowPersonaForm(".tasking/ux/personas/lonely.yaml")
	if err != nil {
		t.Fatal(err)
	}
	form.name.SetText("Renamed")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	if app.Pages.HasPage("persona-save-confirm") {
		t.Fatal("unreferenced persona must save without confirm")
	}
}
