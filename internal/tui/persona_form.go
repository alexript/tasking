package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// PersonaForm is the structured editor for persona resources: the id, version,
// name, description, and experience fields of the persona schema plus the
// ordered goals editor. The id is stable after creation and matches the file
// name; Ctrl+P previews the persona without YAML noise and Ctrl+D opens a
// duplicate with a fresh id.
type PersonaForm struct {
	app    *App
	Form   *tview.Form
	Layout *tview.Flex

	id          *tview.InputField
	version     *tview.InputField
	name        *tview.InputField
	description *tview.TextArea
	experience  *tview.TextArea

	goalsList *tview.List
	goalInput *tview.TextArea
	goalsHint *tview.TextView

	saveButton   *tview.Button
	cancelButton *tview.Button

	creatingNow bool
	path        string
	fileVersion storage.Version
	goals       []string

	smoke     *personaSmokeState
	smokePick *personaSmokePick
}

type personaSmokeState struct {
	manager   *ux.SessionManager
	sessionID string
	width     int
	height    int
	finished  bool
	view      *tview.TextView
}

type personaSmokePick struct {
	scenarios []ux.Scenario
	width     int
	height    int
	hint      *tview.TextView
}

func (a *App) ShowPersonaForm(name string) (*PersonaForm, error) {
	snapshot, err := a.Service.ReadUXResource(name)
	if err != nil {
		return nil, err
	}
	if !snapshot.Version.Exists {
		return nil, fmt.Errorf("UX resource %q does not exist", name)
	}
	persona, err := ux.ParseResource[ux.Persona](name, bytes.NewReader(snapshot.Content))
	if err != nil {
		return nil, err
	}
	form := a.newPersonaForm(false)
	form.path = name
	form.fileVersion = snapshot.Version
	form.goals = append([]string(nil), persona.Goals...)
	form.id.SetText(persona.ID)
	form.version.SetText(strconv.Itoa(persona.Version))
	form.name.SetText(persona.Name)
	form.description.SetText(persona.Description, true)
	form.experience.SetText(persona.Experience, true)
	form.refreshGoals()
	form.show(l10n.Tr("tui.persona", form.path))
	return form, nil
}

func (a *App) ShowPersonaCreate() (*PersonaForm, error) {
	id, err := ux.NewResourceID("persona")
	if err != nil {
		return nil, err
	}
	form := a.newPersonaForm(true)
	form.id.SetText(id)
	form.version.SetText(strconv.Itoa(ux.CurrentPersonaVersion))
	form.show(l10n.Tr("tui.persona_create"))
	return form, nil
}

// readonlyInput blocks editing of a form input field while keeping form
// navigation keys working.
func readonlyInput(field *tview.InputField) {
	field.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyBacktab, tcell.KeyEnter, tcell.KeyEscape:
			return event
		}
		return nil
	})
}

func (a *App) newPersonaForm(creating bool) *PersonaForm {
	form := &PersonaForm{
		app: a, Form: tview.NewForm(), Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		id: tview.NewInputField(), version: tview.NewInputField(), name: tview.NewInputField(),
		description: tview.NewTextArea(), experience: tview.NewTextArea(),
		goalsList: tview.NewList(), goalInput: tview.NewTextArea(), goalsHint: tview.NewTextView(),
	}
	form.id.SetLabel(l10n.Tr("tui.persona_id")).SetFieldWidth(40)
	form.version.SetLabel(l10n.Tr("tui.persona_version")).SetFieldWidth(8)
	form.name.SetLabel(l10n.Tr("tui.persona_name")).SetFieldWidth(40)
	form.description.SetLabel(l10n.Tr("tui.description"))
	form.experience.SetLabel(l10n.Tr("tui.persona_experience_label"))
	if creating {
		form.creatingNow = true
	} else {
		readonlyInput(form.id)
	}
	readonlyInput(form.version)
	form.Form.AddFormItem(form.id).
		AddFormItem(form.version).
		AddFormItem(form.name).
		AddFormItem(form.description).
		AddFormItem(form.experience)
	form.Form.AddButton(a.iconText(iconSave, l10n.Tr("tui.save")), func() {
		if err := form.save(); err != nil {
			a.setError(err)
		}
	}).
		AddButton(a.iconText(iconCancel, l10n.Tr("tui.cancel")), form.cancel)
	form.Form.SetButtonsAlign(tview.AlignCenter)
	form.Form.SetBorder(true)
	form.saveButton = form.Form.GetButton(0)
	form.cancelButton = form.Form.GetButton(1)
	a.styleForm(form.Form)

	form.buildGoalsPanel()
	form.Layout.SetInputCapture(form.inputCapture)
	return form
}

func (f *PersonaForm) buildGoalsPanel() {
	f.goalsList.SetBorder(false)
	f.goalsList.SetSelectedFunc(func(int, string, string, rune) {
		f.loadSelectedGoal()
	})
	f.goalInput.SetLabel("")
	f.goalInput.SetPlaceholder(l10n.Tr("tui.persona_goals_empty"))
	f.goalInput.SetChangedFunc(func() { f.refreshGoalsHint() })
	f.goalsHint.SetDynamicColors(true).SetWrap(false)

	buttons := tview.NewFlex()
	for _, spec := range []struct {
		label string
		run   func()
	}{
		{l10n.Tr("tui.goal_add"), f.addGoal},
		{l10n.Tr("tui.goal_update"), f.updateGoal},
		{l10n.Tr("tui.duplicate"), func() { f.duplicateGoal(f.selectedGoalIndex()) }},
		{l10n.Tr("tui.delete"), func() { f.deleteGoal(f.selectedGoalIndex()) }},
		{l10n.Tr("tui.goal_up"), func() { f.moveGoal(-1) }},
		{l10n.Tr("tui.goal_down"), func() { f.moveGoal(1) }},
	} {
		button := tview.NewButton(spec.label).SetSelectedFunc(spec.run)
		buttons.AddItem(button, len([]rune(spec.label))+4, 0, false)
	}

	inner := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(f.goalsList, 0, 1, true).
		AddItem(f.goalInput, 3, 0, false).
		AddItem(f.goalsHint, 1, 0, false).
		AddItem(buttons, 1, 0, false)
	f.goalsHint.SetText(l10n.Tr("tui.persona_goals_hint"))
	inner.SetBorder(true).SetTitle(f.app.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.persona_goals_heading")))
	f.Layout.AddItem(f.Form, 0, 1, true).
		AddItem(inner, 10, 0, false)
	f.refreshGoalsHint()
}

// inputCapture owns focus traversal between the form fields, the goals
// editor, and the preview/duplicate/cancel shortcuts.
func (f *PersonaForm) inputCapture(event *tcell.EventKey) *tcell.EventKey {
	focus := f.app.Application.GetFocus()
	switch event.Key() {
	case tcell.KeyEscape:
		if focus == f.goalInput {
			f.app.Application.SetFocus(f.goalsList)
			return nil
		}
		f.cancel()
		return nil
	case tcell.KeyCtrlP:
		f.showPreview()
		return nil
	case tcell.KeyCtrlD:
		if focus == f.goalsList {
			f.duplicateGoal(f.selectedGoalIndex())
			return nil
		}
		f.duplicate()
		return nil
	case tcell.KeyCtrlT:
		f.requestSmoke()
		return nil
	case tcell.KeyTab:
		switch focus {
		case f.cancelButton:
			f.app.Application.SetFocus(f.goalsList)
			return nil
		case f.goalsList:
			f.app.Application.SetFocus(f.goalInput)
			return nil
		case f.goalInput:
			f.app.Application.SetFocus(f.saveButton)
			return nil
		}
	case tcell.KeyBacktab:
		switch focus {
		case f.goalsList:
			f.app.Application.SetFocus(f.cancelButton)
			return nil
		case f.goalInput:
			f.app.Application.SetFocus(f.goalsList)
			return nil
		}
	}
	if focus == f.goalsList {
		switch {
		case event.Key() == tcell.KeyUp && event.Modifiers()&tcell.ModCtrl != 0:
			f.moveGoal(-1)
			return nil
		case event.Key() == tcell.KeyDown && event.Modifiers()&tcell.ModCtrl != 0:
			f.moveGoal(1)
			return nil
		case event.Key() == tcell.KeyDelete:
			f.deleteGoal(f.selectedGoalIndex())
			return nil
		case event.Key() == tcell.KeyRune && event.Rune() == 'n':
			f.goalInput.SetText("", true)
			f.app.Application.SetFocus(f.goalInput)
			return nil
		}
	}
	return event
}

func (f *PersonaForm) selectedGoalIndex() int {
	index := f.goalsList.GetCurrentItem()
	if index < 0 || index >= len(f.goals) {
		return -1
	}
	return index
}

func (f *PersonaForm) refreshGoals() {
	selected := f.selectedGoalIndex()
	f.goalsList.Clear()
	for _, goal := range f.goals {
		f.goalsList.AddItem(tview.Escape(ux.FormatGoalLabel(goal)), "", 0, nil)
	}
	if len(f.goals) == 0 {
		f.refreshGoalsHint()
		return
	}
	if selected < 0 || selected >= len(f.goals) {
		selected = 0
	}
	f.goalsList.SetCurrentItem(selected)
	f.refreshGoalsHint()
}

func (f *PersonaForm) loadSelectedGoal() {
	index := f.selectedGoalIndex()
	if index < 0 {
		return
	}
	f.goalInput.SetText(f.goals[index], true)
	f.refreshGoalsHint()
}

func (f *PersonaForm) goalText() string {
	return strings.TrimRight(f.goalInput.GetText(), "\n")
}

func (f *PersonaForm) addGoal() {
	text := f.goalText()
	if strings.TrimSpace(text) == "" {
		f.app.Status.SetText(l10n.Tr("tui.goal_empty"))
		return
	}
	f.goals = append(f.goals, text)
	f.refreshGoals()
	f.goalsList.SetCurrentItem(len(f.goals) - 1)
	f.refreshGoalsHint()
}

func (f *PersonaForm) updateGoal() {
	index := f.selectedGoalIndex()
	text := f.goalText()
	if strings.TrimSpace(text) == "" {
		f.app.Status.SetText(l10n.Tr("tui.goal_empty"))
		return
	}
	if index < 0 {
		f.addGoal()
		return
	}
	f.goals[index] = text
	f.refreshGoals()
}

func (f *PersonaForm) duplicateGoal(index int) {
	if index < 0 || index >= len(f.goals) {
		return
	}
	copied := append([]string(nil), f.goals[:index+1]...)
	copied = append(copied, f.goals[index])
	f.goals = append(copied, f.goals[index+1:]...)
	f.refreshGoals()
	f.goalsList.SetCurrentItem(index + 1)
}

func (f *PersonaForm) deleteGoal(index int) {
	if index < 0 || index >= len(f.goals) {
		return
	}
	f.goals = append(f.goals[:index:index], f.goals[index+1:]...)
	f.refreshGoals()
	if len(f.goals) > 0 {
		f.goalsList.SetCurrentItem(min(index, len(f.goals)-1))
	}
	f.refreshGoalsHint()
}

func (f *PersonaForm) moveGoal(delta int) {
	index := f.selectedGoalIndex()
	if index < 0 {
		return
	}
	target := index + delta
	if target < 0 || target >= len(f.goals) {
		return
	}
	f.goals[index], f.goals[target] = f.goals[target], f.goals[index]
	f.refreshGoals()
	f.goalsList.SetCurrentItem(target)
}

func (f *PersonaForm) refreshGoalsHint() {
	if len(f.goals) == 0 && strings.TrimSpace(f.goalInput.GetText()) == "" {
		f.setGoalsHint(l10n.Tr("tui.persona_goals_empty"), f.app.ColorTheme.Muted)
		return
	}
	var messages []string
	for _, kind := range ux.GoalWarnings(f.goalText()) {
		switch kind {
		case ux.GoalWarningHotkey:
			messages = append(messages, l10n.Tr("tui.persona_goal_hotkey"))
		case ux.GoalWarningResult:
			messages = append(messages, l10n.Tr("tui.persona_goal_result"))
		}
	}
	if len(messages) > 0 {
		f.setGoalsHint(strings.Join(messages, " · "), f.app.ColorTheme.Error)
		return
	}
	f.setGoalsHint(l10n.Tr("tui.persona_goals_hint"), f.app.ColorTheme.Muted)
}

func (f *PersonaForm) setGoalsHint(message string, color tcell.Color) {
	f.goalsHint.SetTextColor(color)
	f.goalsHint.SetText(message)
}

func (f *PersonaForm) save() error {
	persona := ux.Persona{
		Version:     ux.CurrentPersonaVersion,
		Name:        f.name.GetText(),
		Description: f.description.GetText(),
		Experience:  f.experience.GetText(),
		Goals:       append([]string(nil), f.goals...),
	}
	if strings.TrimSpace(persona.Name) == "" {
		return fmt.Errorf("%s", l10n.Tr("error.persona_name_required"))
	}
	persona.ID = strings.TrimSpace(f.id.GetText())
	if !ux.ValidResourceID(persona.ID) {
		return fmt.Errorf("%s", l10n.Tr("error.persona_id_invalid"))
	}
	content, err := ux.MarshalPersona(persona)
	if err != nil {
		return err
	}
	path := f.path
	if f.creatingNow {
		path = ".tasking/ux/personas/" + persona.ID + ".yaml"
	}
	if warnings := uxReferenceWarnings(f.app, path, content); len(warnings) > 0 {
		showSaveWarningsConfirm(f.app, "persona-save-confirm", warnings,
			func() { _ = f.writeResource(content) }, nil)
		return nil
	}
	return f.writeResource(content)
}

// writeResource stores the persona and finishes the form; the path is derived
// from the id for resources that do not exist yet.
func (f *PersonaForm) writeResource(content []byte) error {
	ctx := context.Background()
	if f.creatingNow {
		f.path = ".tasking/ux/personas/" + strings.TrimSpace(f.id.GetText()) + ".yaml"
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
	}
	f.close()
	f.app.Refresh()
	if browser := f.app.activeUXResources; browser != nil {
		browser.Refresh()
	}
	f.app.Status.SetText(l10n.Tr("tui.resource_saved"))
	return nil
}

func (f *PersonaForm) cancel() {
	f.close()
}

func (f *PersonaForm) close() {
	if f.smoke != nil {
		_ = f.smoke.manager.Shutdown(context.Background())
		f.smoke = nil
	}
	f.app.Pages.RemovePage("persona-form")
	f.app.Pages.RemovePage("persona-preview")
	f.app.Pages.RemovePage("persona-smoke-pick")
	f.app.Pages.RemovePage("persona-smoke")
	f.app.Pages.RemovePage("persona-smoke-issues")
	f.app.activePersonaForm = nil
	if browser := f.app.activeUXResources; browser != nil {
		f.app.Pages.SwitchToPage("ux-resources")
		f.app.Application.SetFocus(browser.Filter)
		return
	}
	f.app.Pages.SwitchToPage("main")
	f.app.Application.SetFocus(f.app.Tree)
}

func (f *PersonaForm) show(title string) {
	f.Form.SetTitle(f.app.symbolTitle(iconForAction(ActionDocuments), title))
	f.app.activePersonaForm = f
	f.app.Pages.AddAndSwitchToPage("persona-form", f.Layout, true)
	f.app.Application.SetFocus(f.Form)
}

func (f *PersonaForm) showPreview() {
	view := tview.NewTextView().SetWrap(true).SetDynamicColors(true)
	view.SetBorder(true).SetTitle(f.app.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.resource_preview")))
	panel := &detailsPanel{TextView: view}
	panel.onResize = func() {
		view.SetText(renderMarkdown(personaPreviewMarkdown(f.persona()), textViewWidth(view), f.app.ColorTheme))
	}
	panel.SetText(renderMarkdown(personaPreviewMarkdown(f.persona()), textViewWidth(view), f.app.ColorTheme))
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyCtrlP {
			f.closePreview()
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("persona-preview", panel, true)
	f.app.Application.SetFocus(view)
}

func (f *PersonaForm) closePreview() {
	f.app.Pages.RemovePage("persona-preview")
	f.app.Pages.SwitchToPage("persona-form")
	f.app.Application.SetFocus(f.Form)
}

// duplicate opens a create form prefilled with the current field values and a
// fresh id; the original persona is unchanged until the copy is saved.
func (f *PersonaForm) duplicate() {
	id, err := ux.NewResourceID("persona")
	if err != nil {
		f.app.setError(err)
		return
	}
	form := f.app.newPersonaForm(true)
	form.id.SetText(id)
	form.version.SetText(strconv.Itoa(ux.CurrentPersonaVersion))
	form.name.SetText(f.name.GetText())
	form.description.SetText(f.description.GetText(), true)
	form.experience.SetText(f.experience.GetText(), true)
	form.goals = append([]string(nil), f.goals...)
	f.close()
	form.refreshGoals()
	form.show(l10n.Tr("tui.persona_create"))
}

func (f *PersonaForm) persona() ux.Persona {
	return ux.Persona{
		ID:          f.id.GetText(),
		Version:     ux.CurrentPersonaVersion,
		Name:        f.name.GetText(),
		Description: f.description.GetText(),
		Experience:  f.experience.GetText(),
		Goals:       append([]string(nil), f.goals...),
	}
}

// personaPreviewMarkdown renders the persona as plain Markdown without YAML
// front matter and keys.
func personaPreviewMarkdown(persona ux.Persona) string {
	var b strings.Builder
	b.WriteString("# " + persona.Name + "\n\n")
	if description := strings.TrimSpace(persona.Description); description != "" {
		b.WriteString(description + "\n\n")
	}
	if experience := strings.TrimSpace(persona.Experience); experience != "" {
		b.WriteString("## " + strings.TrimSpace(l10n.Tr("tui.persona_experience_heading")) + "\n\n")
		b.WriteString(experience + "\n\n")
	}
	if len(persona.Goals) > 0 {
		b.WriteString("## " + strings.TrimSpace(l10n.Tr("tui.persona_goals_heading")) + "\n\n")
		for _, goal := range persona.Goals {
			b.WriteString("- " + strings.TrimSpace(goal) + "\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// requestSmoke validates the persona readiness and opens the scenario picker
// for an isolated smoke run through the same machinery as tasking_ux_start.
func (f *PersonaForm) requestSmoke() {
	persona := f.persona()
	if issues := ux.PersonaSmokeIssues(persona, f.personaIDTaken(persona.ID)); len(issues) > 0 {
		f.showSmokeIssues(issues)
		return
	}
	scenarios, err := ux.LoadScenarios(f.app.Service.Root())
	if err != nil {
		f.app.setError(err)
		return
	}
	if len(scenarios) == 0 {
		f.app.Status.SetText(l10n.Tr("tui.persona_smoke_no_scenarios"))
		return
	}
	f.showSmokePicker(scenarios)
}

// personaIDTaken reports whether another persona file already uses the id.
func (f *PersonaForm) personaIDTaken(id string) bool {
	personas, err := ux.LoadPersonas(f.app.Service.Root())
	if err != nil {
		return false
	}
	for _, persona := range personas {
		if persona.ID != id {
			continue
		}
		if f.path == ".tasking/ux/personas/"+persona.ID+".yaml" {
			continue
		}
		return true
	}
	return false
}

func (f *PersonaForm) showSmokeIssues(issues []ux.ResourceIssue) {
	list := tview.NewList()
	for _, issue := range issues {
		list.AddItem(tview.Escape(issue.Field+": "+issue.Message), "", 0, nil)
	}
	panel := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.persona_smoke_issues")).SetTextAlign(tview.AlignCenter), 1, 0, false).
		AddItem(list, 0, 1, false)
	panel.SetBorder(true)
	panel.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyEnter {
			f.app.Pages.RemovePage("persona-smoke-issues")
			f.app.Pages.SwitchToPage("persona-form")
			f.app.Application.SetFocus(f.Form)
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("persona-smoke-issues", panel, true)
	f.app.Application.SetFocus(list)
}

func (f *PersonaForm) showSmokePicker(scenarios []ux.Scenario) {
	f.smokePick = &personaSmokePick{scenarios: scenarios, width: 120, height: 40}
	list := tview.NewList()
	for _, scenario := range scenarios {
		scenario := scenario
		list.AddItem(tview.Escape(scenario.ID+" · "+scenario.Title), tview.Escape(scenario.Goal), 0, func() {
			f.startSmoke(scenario)
		})
	}
	f.smokePick.hint = tview.NewTextView().SetTextAlign(tview.AlignCenter)
	f.refreshSmokePickHint()
	panel := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.persona_smoke")).SetTextAlign(tview.AlignCenter), 1, 0, false).
		AddItem(list, 0, 1, false).
		AddItem(f.smokePick.hint, 1, 0, false)
	panel.SetBorder(true)
	panel.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			f.closeSmokePick()
			return nil
		case tcell.KeyRune:
			if event.Rune() == 's' {
				if f.smokePick.width == 120 {
					f.smokePick.width, f.smokePick.height = 80, 24
				} else {
					f.smokePick.width, f.smokePick.height = 120, 40
				}
				f.refreshSmokePickHint()
				return nil
			}
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("persona-smoke-pick", panel, true)
	f.app.Application.SetFocus(list)
}

func (f *PersonaForm) refreshSmokePickHint() {
	if f.smokePick != nil && f.smokePick.hint != nil {
		f.smokePick.hint.SetText(fmt.Sprintf("%d×%d · %s", f.smokePick.width, f.smokePick.height, l10n.Tr("tui.persona_smoke_hint")))
	}
}

func (f *PersonaForm) closeSmokePick() {
	f.smokePick = nil
	f.app.Pages.RemovePage("persona-smoke-pick")
	f.app.Pages.SwitchToPage("persona-form")
	f.app.Application.SetFocus(f.Form)
}

// startSmoke launches an isolated session on the scenario fixture; loader
// errors surface without touching the original project.
func (f *PersonaForm) startSmoke(scenario ux.Scenario) {
	f.app.Pages.RemovePage("persona-smoke-pick")
	persona := f.persona()
	width, height := f.smokePick.width, f.smokePick.height
	f.smokePick = nil
	manager := ux.NewSessionManager(func(ctx context.Context, scenario ux.Scenario, _ ux.Persona, options ux.SessionOptions) (ux.SessionDriver, error) {
		driver, err := StartUXDriver(ctx, scenario.Fixture, UXDriverOptions{
			Width: options.Width, Height: options.Height, App: UXAppOptions{Config: f.app.Config},
		})
		if errors.Is(err, ErrUXSessionActive) {
			return nil, ux.ErrSessionActive
		}
		return driver, err
	})
	session, err := manager.Start(context.Background(), scenario, persona, ux.SessionOptions{Width: width, Height: height})
	if err != nil {
		f.app.setError(err)
		f.app.Pages.SwitchToPage("persona-form")
		f.app.Application.SetFocus(f.Form)
		return
	}
	f.smoke = &personaSmokeState{manager: manager, sessionID: session.ID, width: width, height: height}
	f.showSmokeScreen(session)
}

func (f *PersonaForm) showSmokeScreen(session ux.Session) {
	view := tview.NewTextView().SetWrap(false).SetDynamicColors(true)
	f.smoke.view = view
	view.SetText(f.smokeStartedText(session))
	footer := tview.NewTextView().SetText(l10n.Tr("tui.persona_smoke_finish_hint")).SetTextAlign(tview.AlignCenter)
	panel := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.persona_smoke", fmt.Sprintf("%d×%d", f.smoke.width, f.smoke.height))).SetTextAlign(tview.AlignCenter), 1, 0, false).
		AddItem(view, 0, 1, false).
		AddItem(footer, 1, 0, false)
	panel.SetBorder(true)
	panel.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEnter, tcell.KeyEscape:
			if f.smoke.finished {
				f.closeSmokeScreen()
				return nil
			}
			f.finishSmoke()
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("persona-smoke", panel, true)
	f.app.Application.SetFocus(panel)
}

func (f *PersonaForm) smokeStartedText(session ux.Session) string {
	var b strings.Builder
	b.WriteString(l10n.Tr("tui.persona") + " " + session.PersonaID + "\n")
	b.WriteString(session.Scenario.ID + " v" + strconv.Itoa(session.Scenario.Version) + "\n\n")
	b.WriteString(l10n.Tr("tui.persona_smoke_goal_label") + ": " + session.Scenario.Goal + "\n\n")
	b.WriteString(l10n.Tr("tui.persona_smoke_criteria_label") + ":\n")
	for _, criterion := range session.Scenario.SuccessCriteria {
		b.WriteString("• " + criterion.Description + "\n")
	}
	b.WriteString("\n" + session.Initial.Text)
	return b.String()
}

func (f *PersonaForm) finishSmoke() {
	session, err := f.smoke.manager.Finish(context.Background(), f.smoke.sessionID)
	if err != nil {
		f.app.setError(err)
		return
	}
	report := ux.BuildReport(session, l10n.Tr("tui.persona_smoke_summary"), false)
	if _, err := ux.NewStore(f.app.Service.Root()).Save(report); err != nil {
		f.app.setError(err)
		return
	}
	achieved := 0
	for _, criterion := range report.Criteria {
		if criterion.Achieved {
			achieved++
		}
	}
	f.smoke.finished = true
	f.smoke.view.SetText(f.smokeFinishedText(session, report, achieved))
	f.app.Status.SetText(l10n.Tr("tui.persona_smoke_done", report.ID, achieved, len(report.Criteria)))
}

func (f *PersonaForm) smokeFinishedText(session ux.Session, report ux.Report, achieved int) string {
	var b strings.Builder
	b.WriteString(l10n.Tr("tui.persona_smoke_done", report.ID, achieved, len(report.Criteria)) + "\n\n")
	for _, result := range report.Criteria {
		mark := "✗"
		if result.Achieved {
			mark = "✓"
		}
		b.WriteString(mark + " " + criterionDescription(session, result.CriterionID))
		if result.Actual != "" {
			b.WriteString(" · " + result.Actual)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n" + l10n.Tr("tui.persona_smoke_finish_hint") + "\n")
	return b.String()
}

func criterionDescription(session ux.Session, criterionID string) string {
	for _, criterion := range session.Scenario.SuccessCriteria {
		if criterion.ID == criterionID {
			return criterion.Description
		}
	}
	return criterionID
}

func (f *PersonaForm) closeSmokeScreen() {
	f.smoke = nil
	f.app.Pages.RemovePage("persona-smoke")
	f.app.Pages.SwitchToPage("persona-form")
	f.app.Application.SetFocus(f.Form)
}
