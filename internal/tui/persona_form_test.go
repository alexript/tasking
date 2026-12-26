package tui

import (
	"bytes"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const personaFixture = "id: newcomer\nversion: 1\nname: Newcomer\ndescription: First-time user\nexperience: No prior experience\ngoals:\n  - Open the app\n  - Create a task\n"

func TestPersonaFormCreateSavesStableID(t *testing.T) {
	app, _ := newTestApp(t)
	form, err := app.ShowPersonaCreate()
	if err != nil {
		t.Fatal(err)
	}
	if !form.creatingNow {
		t.Fatal("create form is not in creation state")
	}
	id := form.id.GetText()
	if !ux.ValidResourceID(id) {
		t.Fatalf("generated id = %q", id)
	}
	form.name.SetText("UX Researcher")
	form.description.SetText("Studies the interface as a professional researcher", true)
	form.experience.SetText("Ten years of usability research", true)
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	if form.creatingNow {
		t.Fatal("save did not finalize the creation")
	}
	path := ".tasking/ux/personas/" + id + ".yaml"
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "name: UX Researcher") || !strings.Contains(string(data), "experience: Ten years of usability research") {
		t.Fatalf("saved persona = %q", data)
	}
	if strings.Contains(string(data), "description: \"\"") || strings.Contains(string(data), "goals:") {
		t.Fatalf("empty fields leaked into YAML: %q", data)
	}

	editor, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}
	if editor.id.GetText() != id || editor.name.GetText() != "UX Researcher" {
		t.Fatalf("reopened form = id %q name %q", editor.id.GetText(), editor.name.GetText())
	}
	editor.name.SetText("Renamed")
	if err := editor.save(); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path))); err != nil || !strings.Contains(string(data), "name: Renamed") {
		t.Fatalf("second save = %q, %v", data, err)
	}
}

func TestPersonaFormEditPreservesGoals(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, personaFixture)

	form, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(form.goals) != 2 || form.goals[0] != "Open the app" {
		t.Fatalf("goals = %#v", form.goals)
	}
	form.name.SetText("Returning user")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "name: Returning user") || !strings.Contains(string(data), "- Open the app") || !strings.Contains(string(data), "- Create a task") {
		t.Fatalf("goals did not survive the edit: %q", data)
	}
}

func TestPersonaFormValidation(t *testing.T) {
	app, _ := newTestApp(t)
	form, err := app.ShowPersonaCreate()
	if err != nil {
		t.Fatal(err)
	}
	if err := form.save(); err == nil || !strings.Contains(err.Error(), "Name is required") {
		t.Fatalf("empty name error = %v", err)
	}
	form.name.SetText("Name")
	form.id.SetText("Bad ID!")
	if err := form.save(); err == nil || !strings.Contains(err.Error(), "ID may contain") {
		t.Fatalf("invalid id error = %v", err)
	}
	form.id.SetText("duplicate")
	seedPersona(t, app, ".tasking/ux/personas/duplicate.yaml", "id: duplicate\nversion: 1\nname: Taken\n")
	if err := form.save(); err == nil {
		t.Fatal("duplicate id was accepted")
	}
	form.id.SetText(strings.ToLower(form.id.GetText()))
	if err := form.save(); err == nil {
		t.Fatal("duplicate id was accepted after lowering case")
	}
	form.id.SetText("fresh-id")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
}

func TestPersonaFormDuplicate(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, personaFixture)

	form, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}
	form.duplicate()
	if app.activePersonaForm == form {
		t.Fatal("duplicate did not open a new form")
	}
	copy := app.activePersonaForm
	if !copy.creatingNow || copy.name.GetText() != "Newcomer" {
		t.Fatalf("copy form = creating %v name %q", copy.creatingNow, copy.name.GetText())
	}
	if len(copy.goals) != 2 {
		t.Fatalf("copy goals = %#v", copy.goals)
	}
	if copy.id.GetText() == "newcomer" {
		t.Fatal("copy kept the original id")
	}
	if err := copy.save(); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil || !strings.Contains(string(original), "name: Newcomer") || !strings.Contains(string(original), "- Open the app") {
		t.Fatalf("original persona changed: %q, %v", original, err)
	}
}

func TestPersonaFormPreviewWithoutYAMLNoise(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, personaFixture)

	form, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}
	form.showPreview()
	if page, _ := app.Pages.GetFrontPage(); page != "persona-preview" {
		t.Fatalf("front page = %s", page)
	}
	drawn := drawResourceScreen(t, app)
	for _, wanted := range []string{"Newcomer", "First-time", "Experience", "No prior experience", "Goals", "Open the app"} {
		if !strings.Contains(drawn, wanted) {
			t.Fatalf("preview misses %q:\n%s", wanted, drawn)
		}
	}
	if strings.Contains(drawn, "id: newcomer") || strings.Contains(drawn, "version: 1") {
		t.Fatalf("preview shows YAML noise:\n%s", drawn)
	}
	form.closePreview()
	if page, _ := app.Pages.GetFrontPage(); page != "persona-form" {
		t.Fatalf("front page after preview = %s", page)
	}
}

func TestUXResourcesBrowserOpensPersonaForm(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, personaFixture)

	browser := app.ShowUXResources()
	browser.OpenSelected()
	if app.activePersonaForm == nil {
		t.Fatal("persona did not open in the persona form")
	}
	app.activePersonaForm.cancel()

	browser.createSelected()
	if app.activePersonaForm == nil || !app.activePersonaForm.creatingNow {
		t.Fatal("Insert did not open the persona creation form")
	}
	app.activePersonaForm.cancel()

	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil || !strings.Contains(string(data), "name: Newcomer") {
		t.Fatalf("persona changed without saving: %q, %v", data, err)
	}
}

func TestPersonaGoalEditorOperations(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, personaFixture)

	form, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}
	if form.goalsList.GetItemCount() != 2 {
		t.Fatalf("list items = %d", form.goalsList.GetItemCount())
	}

	form.goalInput.SetText("Interview the researcher", true)
	form.addGoal()
	if len(form.goals) != 3 || form.goals[2] != "Interview the researcher" {
		t.Fatalf("goals after add = %#v", form.goals)
	}

	form.goalsList.SetCurrentItem(0)
	form.loadSelectedGoal()
	if form.goalInput.GetText() != "Open the app" {
		t.Fatalf("loaded input = %q", form.goalInput.GetText())
	}
	form.goalInput.SetText("Open the app quickly", true)
	form.updateGoal()
	if form.goals[0] != "Open the app quickly" {
		t.Fatalf("goals after update = %#v", form.goals)
	}

	form.duplicateGoal(0)
	if len(form.goals) != 4 || form.goals[1] != "Open the app quickly" || form.goalsList.GetCurrentItem() != 1 {
		t.Fatalf("goals after duplicate = %#v item %d", form.goals, form.goalsList.GetCurrentItem())
	}

	form.deleteGoal(1)
	if len(form.goals) != 3 {
		t.Fatalf("goals after delete = %#v", form.goals)
	}

	form.moveGoal(1)
	if form.goals[1] != "Interview the researcher" || form.goals[2] != "Create a task" || form.goalsList.GetCurrentItem() != 2 {
		t.Fatalf("goals after move = %#v item %d", form.goals, form.goalsList.GetCurrentItem())
	}

	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{"- Open the app quickly", "- Create a task", "- Interview the researcher"} {
		if !strings.Contains(string(data), wanted) {
			t.Fatalf("saved goals miss %q: %q", wanted, data)
		}
	}
}

func TestPersonaGoalMultilineUnicode(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/multilingual.yaml"
	seedPersona(t, app, path, "id: multilingual\nversion: 1\nname: Многоязычная\n")

	form, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}
	form.goalInput.SetText("Изучить меню 世界\n🚀 и подсказки", true)
	form.addGoal()
	label, _ := form.goalsList.GetItemText(0)
	if !strings.HasPrefix(label, "Изучить меню 世界") || !strings.Contains(label, "…") {
		t.Fatalf("multiline label = %q", label)
	}
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	saved, err := ux.ParseResource[ux.Persona](path, bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Goals) != 1 || saved.Goals[0] != "Изучить меню 世界\n🚀 и подсказки" {
		t.Fatalf("saved multiline goal = %#v, %v", saved.Goals, err)
	}
	reopened, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.goals) != 1 || reopened.goals[0] != saved.Goals[0] {
		t.Fatalf("reopened goals = %#v", reopened.goals)
	}
}

func TestPersonaGoalWarningsHint(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, personaFixture)

	form, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}
	form.goalInput.SetText("Press Ctrl+S to apply the theme", true)
	if !strings.Contains(form.goalsHint.GetText(true), "hotkeys") {
		t.Fatalf("hotkey warning hint = %q", form.goalsHint.GetText(true))
	}
	form.goalInput.SetText("The theme changes to dark", true)
	if !strings.Contains(form.goalsHint.GetText(true), "presumes a result") {
		t.Fatalf("result warning hint = %q", form.goalsHint.GetText(true))
	}
	form.goalInput.SetText("Explore the settings screen", true)
	if !strings.Contains(form.goalsHint.GetText(true), "reorder") {
		t.Fatalf("default hint = %q", form.goalsHint.GetText(true))
	}

	form2, err := app.ShowPersonaCreate()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(form2.goalsHint.GetText(true), "No goals yet") {
		t.Fatalf("empty goals hint = %q", form2.goalsHint.GetText(true))
	}
}

func TestPersonaGoalKeyboardCapture(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, personaFixture)

	form, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}
	app.Application.SetFocus(form.goalsList)
	form.inputCapture(tcell.NewEventKey(tcell.KeyCtrlD, 'd', tcell.ModNone))
	if len(form.goals) != 3 || form.goalsList.GetCurrentItem() != 1 {
		t.Fatalf("Ctrl+D duplicate = %#v item %d", form.goals, form.goalsList.GetCurrentItem())
	}
	form.inputCapture(tcell.NewEventKey(tcell.KeyDelete, 0, tcell.ModNone))
	if len(form.goals) != 2 {
		t.Fatalf("Delete goal = %#v", form.goals)
	}
	form.inputCapture(tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone))
	if app.Application.GetFocus() != form.goalInput || form.goalInput.GetText() != "" {
		t.Fatal("n did not focus the empty goal input")
	}
	form.goalInput.SetText("New goal", true)
	form.inputCapture(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
	if app.Application.GetFocus() != form.saveButton {
		t.Fatal("Tab from goal input did not reach the save button")
	}
	app.Application.SetFocus(form.cancelButton)
	form.inputCapture(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
	if app.Application.GetFocus() != form.goalsList {
		t.Fatal("Tab from cancel did not reach the goals list")
	}
}

const smokeScenarioFixture = `id: smoke-scenario
version: 1
goal: Smoke goal for the persona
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

func TestPersonaSmokeReadinessGate(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/minimal.yaml"
	seedPersona(t, app, path, "id: minimal\nversion: 1\nname: Minimal\n")

	form, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}
	form.requestSmoke()
	if page, _ := app.Pages.GetFrontPage(); page != "persona-smoke-issues" {
		t.Fatalf("front page = %s", page)
	}
	issues := app.activePersonaForm
	if issues == nil {
		t.Fatal("issues screen lost the form")
	}
	drawn := drawResourceScreen(t, app)
	for _, wanted := range []string{"description", "experience", "goals"} {
		if !strings.Contains(drawn, wanted) {
			t.Fatalf("issues screen misses %q:\n%s", wanted, drawn)
		}
	}

	_, panel := app.Pages.GetFrontPage()
	panel.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
	if page, _ := app.Pages.GetFrontPage(); page != "persona-form" {
		t.Fatalf("front page after close = %s", page)
	}
}

func TestPersonaSmokeIDTaken(t *testing.T) {
	app, _ := newTestApp(t)
	seedPersona(t, app, ".tasking/ux/personas/first.yaml", "id: first\nversion: 1\nname: First\ndescription: D\nexperience: E\ngoals:\n  - Explore the tree\n")
	seedPersona(t, app, ".tasking/ux/personas/second.yaml", "id: second\nversion: 1\nname: Second\ndescription: D\nexperience: E\ngoals:\n  - Explore the tree\n")

	form, err := app.ShowPersonaForm(".tasking/ux/personas/first.yaml")
	if err != nil {
		t.Fatal(err)
	}
	form.id.SetText("second")
	form.requestSmoke()
	if page, _ := app.Pages.GetFrontPage(); page != "persona-smoke-issues" {
		t.Fatalf("duplicate id was not flagged, front page = %s", page)
	}

	form.id.SetText("first")
	form.requestSmoke()
	if page, _ := app.Pages.GetFrontPage(); page != "persona-smoke-issues" {
		t.Fatalf("own id flagged as taken, front page = %s", page)
	}
	_, panel := app.Pages.GetFrontPage()
	panel.InputHandler()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), func(tview.Primitive) {})
}

func TestPersonaSmokePickerAndRun(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/researcher.yaml"
	seedPersona(t, app, path, "id: researcher\nversion: 1\nname: Researcher\ndescription: Studies the interface\nexperience: Expert researcher\ngoals:\n  - Explore the fixture tree\n")
	form, err := app.ShowPersonaForm(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName, "smoke-scenario.yaml"), []byte(smokeScenarioFixture), 0o644); err != nil {
		t.Fatal(err)
	}

	entitiesBefore := countProjectFiles(t, app.Service.Root())
	form.requestSmoke()
	if page, _ := app.Pages.GetFrontPage(); page != "persona-smoke-pick" {
		t.Fatalf("front page = %s", page)
	}
	if form.smokePick == nil || form.smokePick.width != 120 || form.smokePick.height != 40 {
		t.Fatalf("picker state = %+v", form.smokePick)
	}

	_, panel := app.Pages.GetFrontPage()
	panel.InputHandler()(tcell.NewEventKey(tcell.KeyRune, 's', tcell.ModNone), func(tview.Primitive) {})
	if form.smokePick.width != 80 || form.smokePick.height != 24 {
		t.Fatalf("size toggle = %dx%d", form.smokePick.width, form.smokePick.height)
	}
	if !strings.Contains(form.smokePick.hint.GetText(true), "80×24") {
		t.Fatalf("picker hint = %q", form.smokePick.hint.GetText(true))
	}

	form.startSmoke(form.smokePick.scenarios[0])
	if page, _ := app.Pages.GetFrontPage(); page != "persona-smoke" {
		t.Fatalf("smoke page = %s", page)
	}
	if form.smoke == nil || form.smoke.sessionID == "" {
		t.Fatal("smoke session was not started")
	}
	drawn := drawResourceScreen(t, app)
	for _, wanted := range []string{"Smoke goal for the persona", "Smoke fixture epic", "The smoke fixture epic is visible"} {
		if !strings.Contains(drawn, wanted) {
			t.Fatalf("smoke screen misses %q:\n%s", wanted, drawn)
		}
	}

	form.finishSmoke()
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

	form.closeSmokeScreen()
	if page, _ := app.Pages.GetFrontPage(); page != "persona-form" {
		t.Fatalf("front page after close = %s", page)
	}
	if _, err := app.ShowPersonaForm(path); err != nil {
		t.Fatal(err)
	}
	app.activePersonaForm.close()
}

func countProjectFiles(t *testing.T, root string) int {
	t.Helper()
	count := 0
	if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			count++
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return count
}
