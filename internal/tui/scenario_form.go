package tui

import (
	"bytes"
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ScenarioForm is the structured editor for the scenario main parameters:
// id, version, title, goal, and max_steps. The id is stable after creation
// and matches the file name. Saving an existing scenario rewrites only the
// edited top-level fields and preserves the other blocks byte-for-byte; a
// modified fixture or criteria list is rewritten as a whole. Ctrl+P previews
// the goal, the fixture entities, and the criteria count, Ctrl+F opens the
// structured fixture editor, Ctrl+K opens the structured criteria editor,
// and Ctrl+D opens a duplicate with a fresh id.
type ScenarioForm struct {
	app      *App
	Form     *tview.Form
	id       *tview.InputField
	version  *tview.InputField
	title    *tview.InputField
	goal     *tview.TextArea
	maxSteps *tview.InputField

	creatingNow      bool
	path             string
	fileVersion      storage.Version
	original         []byte
	originalFixture  ux.Fixture
	originalCriteria []ux.SuccessCriteria
	originalVersion  int
	fixture          ux.Fixture
	criteria         []ux.SuccessCriteria
	smoke            *scenarioSmokeState
	smokePick        *scenarioSmokePick
}

func (a *App) ShowScenarioForm(name string) (*ScenarioForm, error) {
	snapshot, err := a.Service.ReadUXResource(name)
	if err != nil {
		return nil, err
	}
	if !snapshot.Version.Exists {
		return nil, fmt.Errorf("UX resource %q does not exist", name)
	}
	scenario, err := ux.ParseResource[ux.Scenario](name, bytes.NewReader(snapshot.Content))
	if err != nil {
		return nil, err
	}
	form := a.newScenarioForm(false)
	form.path = name
	form.fileVersion = snapshot.Version
	form.original = append([]byte(nil), snapshot.Content...)
	form.originalFixture = ux.CopyFixture(scenario.Fixture)
	form.originalCriteria = ux.CopyCriteria(scenario.SuccessCriteria)
	form.originalVersion = scenario.Version
	form.fixture = ux.CopyFixture(scenario.Fixture)
	form.criteria = ux.CopyCriteria(scenario.SuccessCriteria)
	form.id.SetText(scenario.ID)
	form.version.SetText(strconv.Itoa(scenario.Version))
	form.title.SetText(scenario.Title)
	form.goal.SetText(scenario.Goal, true)
	form.maxSteps.SetText(strconv.Itoa(scenario.MaxSteps))
	form.show(l10n.Tr("tui.scenario", form.path))
	return form, nil
}

func (a *App) ShowScenarioCreate() (*ScenarioForm, error) {
	id, err := ux.NewResourceID("scenario")
	if err != nil {
		return nil, err
	}
	content, err := ux.ScenarioTemplate(id, l10n.Tr("tui.resource_default_title"))
	if err != nil {
		return nil, err
	}
	template, err := ux.ParseResource[ux.Scenario](nameOfScenarioCreate(id), bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	form := a.newScenarioForm(true)
	form.originalFixture = ux.CopyFixture(template.Fixture)
	form.originalCriteria = ux.CopyCriteria(template.SuccessCriteria)
	form.fixture = ux.CopyFixture(template.Fixture)
	form.criteria = ux.CopyCriteria(template.SuccessCriteria)
	form.id.SetText(id)
	form.version.SetText(strconv.Itoa(ux.CurrentScenarioVersion))
	form.title.SetText(template.Title)
	form.goal.SetText(template.Goal, true)
	form.maxSteps.SetText(strconv.Itoa(template.MaxSteps))
	form.show(l10n.Tr("tui.scenario_create"))
	return form, nil
}

func nameOfScenarioCreate(id string) string {
	return ".tasking/ux/scenarios/" + id + ".yaml"
}

func (a *App) newScenarioForm(creating bool) *ScenarioForm {
	form := &ScenarioForm{
		app: a, Form: tview.NewForm(),
		id: tview.NewInputField(), version: tview.NewInputField(), title: tview.NewInputField(),
		goal: tview.NewTextArea(), maxSteps: tview.NewInputField(),
	}
	form.id.SetLabel(l10n.Tr("tui.scenario_id")).SetFieldWidth(40)
	form.version.SetLabel(l10n.Tr("tui.scenario_version")).SetFieldWidth(8)
	form.title.SetLabel(l10n.Tr("tui.title")).SetFieldWidth(40)
	form.goal.SetLabel(l10n.Tr("tui.scenario_goal"))
	form.maxSteps.SetLabel(l10n.Tr("tui.scenario_max_steps")).SetFieldWidth(8)
	if creating {
		form.creatingNow = true
	} else {
		readonlyInput(form.id)
	}
	form.Form.AddFormItem(form.id).
		AddFormItem(form.version).
		AddFormItem(form.title).
		AddFormItem(form.goal).
		AddFormItem(form.maxSteps)
	form.Form.AddButton(a.iconText(iconSave, l10n.Tr("tui.save")), func() {
		if err := form.save(); err != nil {
			a.setError(err)
		}
	}).
		AddButton(a.iconText(iconCancel, l10n.Tr("tui.cancel")), form.cancel)
	form.Form.SetButtonsAlign(tview.AlignCenter)
	form.Form.SetBorder(true)
	form.Form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			form.cancel()
			return nil
		case tcell.KeyCtrlP:
			form.showPreview()
			return nil
		case tcell.KeyCtrlF:
			form.showFixtureEditor()
			return nil
		case tcell.KeyCtrlK:
			form.showCriteriaEditor()
			return nil
		case tcell.KeyCtrlT:
			form.requestScenarioSmoke()
			return nil
		case tcell.KeyCtrlD:
			form.duplicate()
			return nil
		}
		return event
	})
	a.styleForm(form.Form)
	return form
}

func (f *ScenarioForm) scenario() (ux.Scenario, error) {
	version, err := strconv.Atoi(strings.TrimSpace(f.version.GetText()))
	if err != nil || version <= 0 {
		return ux.Scenario{}, fmt.Errorf("%s", l10n.Tr("error.scenario_version_invalid"))
	}
	maxSteps, err := strconv.Atoi(strings.TrimSpace(f.maxSteps.GetText()))
	if err != nil || maxSteps <= 0 || maxSteps > 1000 {
		return ux.Scenario{}, fmt.Errorf("%s", l10n.Tr("error.scenario_max_steps_invalid"))
	}
	goal := f.goal.GetText()
	if strings.TrimSpace(goal) == "" {
		return ux.Scenario{}, fmt.Errorf("%s", l10n.Tr("error.scenario_goal_required"))
	}
	scenario := ux.Scenario{
		Version: version, Title: f.title.GetText(), Goal: goal,
		Fixture: f.fixture, SuccessCriteria: append([]ux.SuccessCriteria(nil), f.criteria...),
		MaxSteps: maxSteps,
	}
	scenario.ID = strings.TrimSpace(f.id.GetText())
	if !ux.ValidResourceID(scenario.ID) {
		return ux.Scenario{}, fmt.Errorf("%s", l10n.Tr("error.persona_id_invalid"))
	}
	return scenario, nil
}

func (f *ScenarioForm) save() error {
	scenario, err := f.scenario()
	if err != nil {
		return err
	}
	var content []byte
	fields := ux.ScenarioFields{
		Version: scenario.Version, Title: scenario.Title, Goal: scenario.Goal, MaxSteps: scenario.MaxSteps,
	}
	if !reflect.DeepEqual(f.fixture, f.originalFixture) {
		fields.Fixture = &f.fixture
	}
	if !reflect.DeepEqual(f.criteria, f.originalCriteria) {
		fields.Criteria = &f.criteria
	}
	if f.creatingNow {
		if content, err = ux.MarshalScenario(scenario); err != nil {
			return err
		}
	} else {
		if content, err = ux.UpdateScenarioFields(f.original, fields); err != nil {
			return err
		}
	}
	path := f.path
	if f.creatingNow {
		path = ".tasking/ux/scenarios/" + scenario.ID + ".yaml"
	}
	if warnings := uxReferenceWarnings(f.app, path, content); len(warnings) > 0 {
		showSaveWarningsConfirm(f.app, "scenario-save-confirm", warnings,
			func() { _ = f.writeResource(content) }, nil)
		return nil
	}
	return f.writeResource(content)
}

// writeResource stores the scenario and finishes the form; the path is derived
// from the id for resources that do not exist yet.
func (f *ScenarioForm) writeResource(content []byte) error {
	ctx := context.Background()
	if f.creatingNow {
		f.path = ".tasking/ux/scenarios/" + strings.TrimSpace(f.id.GetText()) + ".yaml"
		if err := f.app.Service.CreateUXResource(ctx, f.path, content); err != nil {
			return err
		}
		f.creatingNow = false
		readonlyInput(f.id)
	} else {
		version := f.fileVersion
		if err := f.app.Service.WriteUXResources(ctx, []service.UXResourceInput{
			{Path: f.path, Content: content, ExpectedVersion: &version},
		}); err != nil {
			return err
		}
	}
	if snapshot, err := f.app.Service.ReadUXResource(f.path); err == nil {
		f.fileVersion = snapshot.Version
		f.original = append([]byte(nil), snapshot.Content...)
	}
	f.close()
	f.app.Refresh()
	if browser := f.app.activeUXResources; browser != nil {
		browser.Refresh()
	}
	f.app.Status.SetText(l10n.Tr("tui.resource_saved"))
	return nil
}

func (f *ScenarioForm) cancel() {
	f.close()
}

func (f *ScenarioForm) close() {
	f.shutdownScenarioSmoke()
	f.app.Pages.RemovePage("scenario-form")
	f.app.Pages.RemovePage("scenario-preview")
	f.app.activeScenarioForm = nil
	if browser := f.app.activeUXResources; browser != nil {
		f.app.Pages.SwitchToPage("ux-resources")
		f.app.Application.SetFocus(browser.Filter)
		return
	}
	f.app.Pages.SwitchToPage("main")
	f.app.Application.SetFocus(f.app.Tree)
}

func (f *ScenarioForm) show(title string) {
	f.Form.SetTitle(f.app.symbolTitle(iconForAction(ActionDocuments), title))
	f.app.activeScenarioForm = f
	f.app.Pages.AddAndSwitchToPage("scenario-form", f.Form, true)
	f.app.Application.SetFocus(f.Form)
}

func (f *ScenarioForm) showPreview() {
	view := tview.NewTextView().SetWrap(true).SetDynamicColors(true)
	view.SetBorder(true).SetTitle(f.app.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.resource_preview")))
	panel := &detailsPanel{TextView: view}
	panel.onResize = func() {
		view.SetText(renderMarkdown(f.previewText(), textViewWidth(view), f.app.ColorTheme))
	}
	panel.SetText(renderMarkdown(f.previewText(), textViewWidth(view), f.app.ColorTheme))
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyCtrlP {
			f.closePreview()
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("scenario-preview", panel, true)
	f.app.Application.SetFocus(view)
}

func (f *ScenarioForm) closePreview() {
	f.app.Pages.RemovePage("scenario-preview")
	f.app.Pages.SwitchToPage("scenario-form")
	f.app.Application.SetFocus(f.Form)
}

// duplicate opens a create form prefilled with the current parameter values
// and carried fixture and criteria under a fresh id.
func (f *ScenarioForm) duplicate() {
	id, err := ux.NewResourceID("scenario")
	if err != nil {
		f.app.setError(err)
		return
	}
	form := f.app.newScenarioForm(true)
	form.originalFixture = ux.CopyFixture(f.fixture)
	form.originalCriteria = ux.CopyCriteria(f.criteria)
	form.fixture = ux.CopyFixture(f.fixture)
	form.criteria = ux.CopyCriteria(f.criteria)
	form.id.SetText(id)
	form.version.SetText(f.version.GetText())
	form.title.SetText(f.title.GetText())
	form.goal.SetText(f.goal.GetText(), true)
	form.maxSteps.SetText(f.maxSteps.GetText())
	f.close()
	form.show(l10n.Tr("tui.scenario_create"))
}

// showFixtureEditor opens the structured fixture editor for the in-memory
// fixture of this scenario form.
func (f *ScenarioForm) showFixtureEditor() {
	editor := f.app.newFixtureForm(f)
	editor.show(l10n.Tr("tui.fixture", f.fixtureTitle()))
}

// showCriteriaEditor opens the structured success criteria editor for the
// in-memory criteria of this scenario form.
func (f *ScenarioForm) showCriteriaEditor() {
	editor := f.app.newCriteriaForm(f)
	editor.show(l10n.Tr("tui.criteria", f.fixtureTitle()))
}

// versionBumped reports whether the scenario version is already raised above
// the loaded file version, which makes incompatible edits storable.
func (f *ScenarioForm) versionBumped() bool {
	if f.creatingNow {
		return true
	}
	version, err := strconv.Atoi(strings.TrimSpace(f.version.GetText()))
	if err != nil {
		return false
	}
	return version > f.originalVersion
}

// fixtureTitle returns the scenario title or id for the fixture editor title.
func (f *ScenarioForm) fixtureTitle() string {
	if title := strings.TrimSpace(f.title.GetText()); title != "" {
		return title
	}
	return strings.TrimSpace(f.id.GetText())
}

// previewText renders the goal, the fixture entities, and the criteria count
// without YAML noise, warning when the step limit may be too small.
func (f *ScenarioForm) previewText() string {
	var b strings.Builder
	b.WriteString("# " + f.title.GetText() + "\n\n")
	b.WriteString("## " + strings.TrimSpace(l10n.Tr("tui.scenario_goal_heading")) + "\n\n")
	b.WriteString(f.goal.GetText() + "\n\n")
	b.WriteString(l10n.Tr("tui.scenario_preview_fixture", len(f.fixture.Entities), f.fixture.Version) + "\n\n")
	for _, entity := range f.fixture.Entities {
		b.WriteString("- " + ux.FormatFixtureEntityLabel(entity) + "\n")
	}
	if len(f.fixture.Entities) > 0 {
		b.WriteString("\n")
	}
	b.WriteString(l10n.Tr("tui.scenario_preview_criteria", len(f.criteria)) + "\n")
	if maxSteps, err := strconv.Atoi(strings.TrimSpace(f.maxSteps.GetText())); err == nil &&
		len(f.fixture.Entities)+len(f.criteria) > 0 && maxSteps < len(f.fixture.Entities)+len(f.criteria) {
		b.WriteString("\n" + l10n.Tr("tui.scenario_steps_warning",
			maxSteps, len(f.fixture.Entities), len(f.criteria)) + "\n")
	}
	return b.String()
}
