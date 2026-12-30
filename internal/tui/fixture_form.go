package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var fixtureKinds = []domain.Kind{domain.KindEpic, domain.KindStory, domain.KindTask, domain.KindSubtask, domain.KindBug}

var fixtureStates = []string{"", "open", "ready", "blocked", "done", "deleted"}

// FixtureForm is the structured editor for the scenario fixture: an ordered
// list of entities of every kind with id, kind, title, parent, priority,
// state, description, and dependencies. The editor mutates the owning
// scenario form in memory and shows the same hierarchy, reference, cycle,
// and duplicate id problems the UX harness reports before a session starts;
// saving the scenario persists the fixture through the service without any
// manual YAML editing.
type FixtureForm struct {
	resourceFormBase

	List *tview.List

	scenario *ScenarioForm

	kind        *tview.DropDown
	id          *tview.InputField
	title       *tview.InputField
	parent      *tview.DropDown
	priority    *tview.InputField
	state       *tview.DropDown
	description *scrollableTextArea
	dependsOn   *tview.InputField

	hint  *tview.TextView
	usage *tview.TextView

	listPanel    *tview.Flex
	buttons      []*tview.Button
	kindValues   []domain.Kind
	parentIDs    []string
	parentLabels []string
	stateValues  []string
}

func (a *App) newFixtureForm(scenario *ScenarioForm) *FixtureForm {
	form := &FixtureForm{
		resourceFormBase: newResourceFormBase(a),
		List:             tview.NewList(),
		scenario:         scenario,
		kind:             tview.NewDropDown(), id: tview.NewInputField(), title: tview.NewInputField(),
		parent: tview.NewDropDown(), priority: tview.NewInputField(), state: tview.NewDropDown(),
		description: newScrollableTextArea(a), dependsOn: tview.NewInputField(),
		hint: tview.NewTextView(), usage: tview.NewTextView(),
		kindValues:  append([]domain.Kind(nil), fixtureKinds...),
		stateValues: append([]string(nil), fixtureStates...),
	}
	form.configureEntityFields()
	form.configureEntityForm()
	form.configureList()
	buttonRow := form.buildButtonRow()
	form.assembleLayout(buttonRow)
	form.refreshParentOptions("")
	form.refreshList()
	form.refreshHint()
	return form
}

// configureEntityFields labels the per-entity inputs and selectors.
func (f *FixtureForm) configureEntityFields() {
	f.kind.SetLabel(selectorLabel(l10n.Tr("tui.fixture_kind"))).SetOptions(localizedKindOptions(), func(_ string, index int) {
		if index >= 0 && index < len(f.kindValues) {
			f.refreshParentOptions("")
		}
	})
	kindOption, _ := f.kind.GetCurrentOption()
	f.kind.SetCurrentOption(max(kindOption, 0))
	f.id.SetLabel(l10n.Tr("tui.fixture_id")).SetFieldWidth(24)
	f.title.SetLabel(l10n.Tr("tui.title")).SetFieldWidth(24)
	f.parent.SetLabel(selectorLabel(l10n.Tr("tui.fixture_parent")))
	f.priority.SetLabel(l10n.Tr("tui.priority") + " ").SetFieldWidth(8)
	f.state.SetLabel(selectorLabel(l10n.Tr("tui.fixture_state")))
	f.description.SetLabel(l10n.Tr("tui.description"))
	f.dependsOn.SetLabel(l10n.Tr("tui.fixture_dependencies")).SetFieldWidth(24)
}

// configureEntityForm adds the per-entity items to the form and decorates the
// border.
func (f *FixtureForm) configureEntityForm() {
	f.stateOptions()
	f.Form.AddFormItem(f.app.formItem(f.kind)).
		AddFormItem(f.id).
		AddFormItem(f.title).
		AddFormItem(f.app.formItem(f.parent)).
		AddFormItem(f.priority).
		AddFormItem(f.app.formItem(f.state)).
		AddFormItem(f.description).
		AddFormItem(f.dependsOn)
	f.setTitle(ActionDocuments, l10n.Tr("tui.fixture_entity_heading"))
}

// configureList wires the version-change hook that refreshes the hint and
// the list selection handler.
func (f *FixtureForm) configureList() {
	f.scenario.version.SetChangedFunc(func(_ string) { f.refreshHint() })
	f.List.SetBorder(false)
	f.List.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		f.loadEntity(index)
	})
}

// buildButtonRow builds the add/update/duplicate/delete/reorder button row.
func (f *FixtureForm) buildButtonRow() *tview.Flex {
	row, buttons := newButtonRow([]buttonSpec{
		{l10n.Tr("tui.goal_add"), f.addEntity},
		{l10n.Tr("tui.goal_update"), f.updateEntity},
		{l10n.Tr("tui.duplicate"), func() { f.duplicateEntity(f.selectedIndex()) }},
		{l10n.Tr("tui.delete"), func() { f.deleteEntity(f.selectedIndex()) }},
		{l10n.Tr("tui.goal_up"), func() { f.moveEntity(-1) }},
		{l10n.Tr("tui.goal_down"), func() { f.moveEntity(1) }},
	})
	f.buttons = buttons
	return row
}

// assembleLayout builds the list panel and the body, stacks the button row
// and the status/harness reference rows, and installs the input capture.
func (f *FixtureForm) assembleLayout(buttonRow *tview.Flex) {
	f.listPanel = newListPanel(f.List)
	body := tview.NewFlex().
		AddItem(f.listPanel, 36, 0, true).
		AddItem(f.Form, 0, 1, false)
	f.hint.SetDynamicColors(false).SetWrap(false)
	f.usage.SetDynamicColors(false).SetWrap(false)
	f.usage.SetText(l10n.Tr("tui.fixture_hint"))
	f.Layout.
		AddItem(body, 0, 1, true).
		AddItem(buttonRow, 1, 0, false).
		AddItem(f.hint, 1, 0, false).
		AddItem(f.usage, 1, 0, false)
	f.Layout.SetInputCapture(f.inputCapture)
}

func (f *FixtureForm) stateOptions() {
	options := make([]string, len(f.stateValues))
	for index, value := range f.stateValues {
		if value == "" {
			options[index] = l10n.Tr("tui.fixture_state_default")
			continue
		}
		options[index] = l10n.Tr("state." + value)
	}
	f.state.SetOptions(options, nil)
	index, _ := f.state.GetCurrentOption()
	f.state.SetCurrentOption(max(index, 0))
}

func (f *FixtureForm) currentKind() domain.Kind {
	index, _ := f.kind.GetCurrentOption()
	if index < 0 || index >= len(f.kindValues) {
		return f.kindValues[0]
	}
	return f.kindValues[index]
}

func (f *FixtureForm) currentState() string {
	index, _ := f.state.GetCurrentOption()
	if index < 0 || index >= len(f.stateValues) {
		return ""
	}
	return f.stateValues[index]
}

func (f *FixtureForm) currentParent() string {
	index, _ := f.parent.GetCurrentOption()
	if index < 0 || index >= len(f.parentIDs) {
		return ""
	}
	return f.parentIDs[index]
}

func indexOfValue(values []string, value string) int {
	for index, candidate := range values {
		if candidate == value {
			return index
		}
	}
	return -1
}

// parentOptionLabel returns the dropdown label of a parent id, empty when the
// id is not currently offered.
func (f *FixtureForm) parentOptionLabel(id string) string {
	index := indexOfValue(f.parentIDs, id)
	if index < 0 {
		return ""
	}
	return f.parentLabels[index]
}

// selectParent picks a parent id in the dropdown when it is offered.
func (f *FixtureForm) selectParent(id string) {
	if index := indexOfValue(f.parentIDs, id); index >= 0 {
		f.parent.SetCurrentOption(index)
	}
}

// refreshParentOptions lists the parent candidates for the selected kind: the
// empty choice first, then the fixture entities of the eligible parent kind.
// A parent id that no longer qualifies stays selectable so editing never
// silently drops the value.
func (f *FixtureForm) refreshParentOptions(selected string) {
	kind := f.currentKind()
	options := []string{l10n.Tr("tui.fixture_parent_none")}
	f.parentIDs = []string{""}
	f.parentLabels = []string{l10n.Tr("tui.fixture_parent_none")}
	if kind != domain.KindEpic {
		for _, entity := range f.scenario.fixture.Entities {
			if entity.ID == strings.TrimSpace(f.id.GetText()) {
				continue
			}
			candidate := &domain.Entity{Kind: kind}
			parent := &domain.Entity{ID: domain.ID(entity.ID), Kind: domain.Kind(entity.Kind)}
			if err := domain.ValidateParent(candidate, parent); err != nil {
				continue
			}
			option := entity.ID + " · " + firstLine(entity.Title)
			options = append(options, option)
			f.parentIDs = append(f.parentIDs, entity.ID)
			f.parentLabels = append(f.parentLabels, option)
		}
	}
	if selected != "" && indexOfValue(f.parentIDs, selected) < 0 {
		option := selected + l10n.Tr("tui.fixture_parent_unknown")
		options = append(options, option)
		f.parentIDs = append(f.parentIDs, selected)
		f.parentLabels = append(f.parentLabels, option)
	}
	f.parent.SetOptions(options, nil)
	f.parent.SetCurrentOption(max(0, indexOfValue(f.parentIDs, selected)))
}

func firstLine(text string) string {
	return strings.TrimSpace(strings.SplitN(strings.ReplaceAll(text, "\r\n", "\n"), "\n", 2)[0])
}

func (f *FixtureForm) selectedIndex() int {
	index := f.List.GetCurrentItem()
	if index < 0 || index >= len(f.scenario.fixture.Entities) {
		return -1
	}
	return index
}

func (f *FixtureForm) refreshList() {
	selected := f.selectedIndex()
	f.List.Clear()
	for _, entity := range f.scenario.fixture.Entities {
		f.List.AddItem(tview.Escape(ux.FormatFixtureEntityLabel(entity)), "", 0, nil)
	}
	count := len(f.scenario.fixture.Entities)
	if count == 0 {
		return
	}
	if selected < 0 || selected >= count {
		selected = 0
	}
	f.List.SetCurrentItem(selected)
}

func (f *FixtureForm) loadEntity(index int) {
	entities := f.scenario.fixture.Entities
	if index < 0 || index >= len(entities) {
		return
	}
	entity := entities[index]
	f.List.SetCurrentItem(index)
	f.kind.SetCurrentOption(kindIndex(domain.Kind(entity.Kind)))
	f.id.SetText(entity.ID)
	f.title.SetText(entity.Title)
	f.refreshParentOptions(entity.ParentID)
	if entity.Priority == 0 {
		f.priority.SetText("")
	} else {
		f.priority.SetText(strconv.Itoa(entity.Priority))
	}
	f.state.SetCurrentOption(max(0, indexOfValue(f.stateValues, entity.State)))
	f.description.SetText(entity.Description, false)
	f.dependsOn.SetText(strings.Join(entity.DependsOn, ", "))
}

// prepareNew clears the entity form for a fresh entity with a suggested id;
// the first entity of an empty fixture defaults to an epic.
func (f *FixtureForm) prepareNew() {
	if len(f.scenario.fixture.Entities) == 0 {
		f.kind.SetCurrentOption(kindIndex(domain.KindEpic))
	}
	f.id.SetText(f.suggestID(string(f.currentKind())))
	f.title.SetText("")
	f.refreshParentOptions("")
	f.priority.SetText("")
	f.state.SetCurrentOption(0)
	f.description.SetText("", false)
	f.dependsOn.SetText("")
	f.app.Application.SetFocus(f.Form)
}

func (f *FixtureForm) suggestID(kind string) string {
	taken := func(id string) bool {
		for _, entity := range f.scenario.fixture.Entities {
			if entity.ID == id {
				return true
			}
		}
		return false
	}
	hasKind := false
	for _, entity := range f.scenario.fixture.Entities {
		if entity.Kind == kind {
			hasKind = true
			break
		}
	}
	if !taken(kind) && !hasKind {
		return kind
	}
	for number := 2; ; number++ {
		candidate := fmt.Sprintf("%s-%d", kind, number)
		if !taken(candidate) {
			return candidate
		}
	}
}

func (f *FixtureForm) candidate() (ux.FixtureEntity, error) {
	entity := ux.FixtureEntity{
		Kind:        string(f.currentKind()),
		ID:          strings.TrimSpace(f.id.GetText()),
		Title:       f.title.GetText(),
		Description: f.description.GetText(),
		ParentID:    f.currentParent(),
		State:       f.currentState(),
	}
	if priority := strings.TrimSpace(f.priority.GetText()); priority != "" {
		value, err := strconv.Atoi(priority)
		if err != nil {
			return entity, fmt.Errorf("%s", l10n.Tr("tui.fixture_priority_invalid"))
		}
		entity.Priority = value
	}
	for _, id := range strings.FieldsFunc(f.dependsOn.GetText(), func(symbol rune) bool {
		return symbol == ',' || symbol == ' ' || symbol == '\n' || symbol == '\t'
	}) {
		entity.DependsOn = append(entity.DependsOn, id)
	}
	if entity.ID == "" {
		return entity, fmt.Errorf("%s", l10n.Tr("tui.fixture_id_required"))
	}
	if strings.TrimSpace(entity.Title) == "" {
		return entity, fmt.Errorf("%s", l10n.Tr("tui.fixture_title_required"))
	}
	if err := entity.Validate(); err != nil {
		return entity, fmt.Errorf("%s", l10n.Tr("tui.fixture_entity_invalid", err.Error()))
	}
	return entity, nil
}

func (f *FixtureForm) duplicateID(id string, skip int) bool {
	for index, entity := range f.scenario.fixture.Entities {
		if index != skip && entity.ID == id {
			return true
		}
	}
	return false
}

func (f *FixtureForm) addEntity() {
	entity, err := f.candidate()
	if err != nil {
		f.app.Status.SetText(err.Error())
		return
	}
	if f.duplicateID(entity.ID, -1) {
		f.app.Status.SetText(l10n.Tr("tui.fixture_duplicate_id", entity.ID))
		return
	}
	f.scenario.fixture.Entities = append(f.scenario.fixture.Entities, entity)
	f.afterMutation(len(f.scenario.fixture.Entities) - 1)
}

func (f *FixtureForm) updateEntity() {
	index := f.selectedIndex()
	entity, err := f.candidate()
	if err != nil {
		f.app.Status.SetText(err.Error())
		return
	}
	if index < 0 {
		f.addEntity()
		return
	}
	if f.duplicateID(entity.ID, index) {
		f.app.Status.SetText(l10n.Tr("tui.fixture_duplicate_id", entity.ID))
		return
	}
	f.scenario.fixture.Entities[index] = entity
	f.afterMutation(index)
}

func (f *FixtureForm) duplicateEntity(index int) {
	entities := f.scenario.fixture.Entities
	if index < 0 || index >= len(entities) {
		return
	}
	copied := entities[index]
	copied.ID = f.uniqueCopyID(copied.ID)
	copied.DependsOn = append([]string(nil), copied.DependsOn...)
	before := append([]ux.FixtureEntity(nil), entities[:index+1]...)
	after := append([]ux.FixtureEntity(nil), entities[index+1:]...)
	f.scenario.fixture.Entities = append(append(before, copied), after...)
	f.afterMutation(index + 1)
}

func (f *FixtureForm) uniqueCopyID(base string) string {
	taken := func(id string) bool {
		for _, entity := range f.scenario.fixture.Entities {
			if entity.ID == id {
				return true
			}
		}
		return false
	}
	for number := 2; ; number++ {
		candidate := fmt.Sprintf("%s-%d", base, number)
		if !taken(candidate) {
			return candidate
		}
	}
}

func (f *FixtureForm) deleteEntity(index int) {
	entities := f.scenario.fixture.Entities
	if index < 0 || index >= len(entities) {
		return
	}
	f.scenario.fixture.Entities = append(entities[:index:index], entities[index+1:]...)
	f.afterMutation(min(index, len(f.scenario.fixture.Entities)-1))
}

func (f *FixtureForm) moveEntity(delta int) {
	index := f.selectedIndex()
	target := index + delta
	entities := f.scenario.fixture.Entities
	if index < 0 || target < 0 || target >= len(entities) {
		return
	}
	entities[index], entities[target] = entities[target], entities[index]
	f.refreshList()
	f.List.SetCurrentItem(target)
	f.refreshHint()
}

// afterMutation refreshes the list and the validation hint and keeps the
// selection on the changed entity.
func (f *FixtureForm) afterMutation(index int) {
	f.refreshList()
	f.refreshParentOptions(f.currentParent())
	f.refreshHint()
	if index >= 0 && index < len(f.scenario.fixture.Entities) {
		f.List.SetCurrentItem(index)
	}
}

func (f *FixtureForm) refreshHint() {
	if err := f.scenario.fixture.Validate(); err != nil {
		f.setHint(l10n.Tr("tui.fixture_invalid", err.Error()), f.app.ColorTheme.Error)
		return
	}
	if !f.scenario.versionBumped() && len(ux.CompareFixtures(f.scenario.originalFixture, f.scenario.fixture)) > 0 {
		f.setHint(l10n.Tr("tui.fixture_version_bump"), f.app.ColorTheme.Highlight)
		return
	}
	if len(f.scenario.fixture.Entities) == 0 {
		f.setHint(l10n.Tr("tui.fixture_empty"), f.app.ColorTheme.Muted)
		return
	}
	f.setHint(l10n.Tr("tui.fixture_valid"), f.app.ColorTheme.Muted)
}

func (f *FixtureForm) setHint(message string, color tcell.Color) {
	f.hint.SetTextColor(color)
	f.hint.SetText(message)
}

func (f *FixtureForm) inputCapture(event *tcell.EventKey) *tcell.EventKey {
	focus := f.app.Application.GetFocus()
	switch event.Key() {
	case tcell.KeyEscape:
		if anyDropDownOpen(f.Form) {
			return event
		}
		f.close()
		return nil
	case tcell.KeyCtrlD:
		if focus == f.List {
			f.duplicateEntity(f.selectedIndex())
			return nil
		}
	case tcell.KeyTab:
		switch {
		case focus == f.dependsOn:
			f.app.Application.SetFocus(f.buttons[0])
			return nil
		case isFixtureButton(focus, f.buttons):
			next := f.nextButton(focus, 1)
			f.app.Application.SetFocus(next)
			return nil
		case focus == f.List:
			f.app.Application.SetFocus(f.Form)
			return nil
		}
	case tcell.KeyBacktab:
		switch {
		case focus == f.buttons[0]:
			f.app.Application.SetFocus(f.dependsOn)
			return nil
		case isFixtureButton(focus, f.buttons):
			f.app.Application.SetFocus(f.nextButton(focus, -1))
			return nil
		case focus == f.List:
			f.app.Application.SetFocus(f.buttons[len(f.buttons)-1])
			return nil
		}
	}
	if focus == f.List {
		switch {
		case event.Key() == tcell.KeyUp && event.Modifiers()&tcell.ModCtrl != 0:
			f.moveEntity(-1)
			return nil
		case event.Key() == tcell.KeyDown && event.Modifiers()&tcell.ModCtrl != 0:
			f.moveEntity(1)
			return nil
		case event.Key() == tcell.KeyDelete:
			f.deleteEntity(f.selectedIndex())
			return nil
		case event.Key() == tcell.KeyRune && event.Rune() == 'n':
			f.prepareNew()
			return nil
		}
	}
	return event
}

func isFixtureButton(focus tview.Primitive, buttons []*tview.Button) bool {
	for _, button := range buttons {
		if focus == button {
			return true
		}
	}
	return false
}

func (f *FixtureForm) nextButton(current tview.Primitive, delta int) tview.Primitive {
	for index, button := range f.buttons {
		if current != button {
			continue
		}
		target := index + delta
		if target < 0 || target >= len(f.buttons) {
			return f.List
		}
		return f.buttons[target]
	}
	return f.List
}

func (f *FixtureForm) show(title string) {
	f.app.activeFixtureForm = f
	f.listPanel.SetTitle(f.app.symbolTitle(iconForAction(ActionDocuments), title))
	focus := tview.Primitive(f.Form)
	if len(f.scenario.fixture.Entities) > 0 {
		focus = f.List
	}
	f.resourceFormBase.show("fixture-form", focus)
}

func (f *FixtureForm) close() {
	f.app.activeFixtureForm = nil
	if f.app.Pages.HasPage("scenario-form") {
		f.app.Pages.RemovePage("fixture-form")
		f.app.Pages.SwitchToPage("scenario-form")
		f.app.Application.SetFocus(f.scenario.Form)
		return
	}
	f.resourceFormBase.closeToMain("fixture-form")
}
