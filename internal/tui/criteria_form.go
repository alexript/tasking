package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// triStateValues are the dropdown values of an optional boolean criterion
// matcher: unset, true, and false.
var triStateValues = []string{"", "true", "false"}

// statusLevelValues are the dropdown values of the optional status level
// matcher: unset, info, and error.
var statusLevelValues = []string{"", ux.StatusLevelInfo, ux.StatusLevelError}

// CriteriaForm is the structured editor for the scenario success criteria:
// an ordered list of criteria with a unique id, a description, and observable
// expectations over the final and transient snapshots: a control, expected
// text, the page, the focused control, the cursor, the application state, and
// the status line. Criteria that cannot fail are rejected, and saving the
// owning scenario persists the criteria through the service without manual
// YAML editing.
type CriteriaForm struct {
	resourceFormBase

	List *tview.List

	scenario *ScenarioForm

	id          *tview.InputField
	description *scrollableTextArea
	controlID   *tview.InputField
	expected    *tview.InputField
	page        *tview.InputField
	focus       *tview.InputField
	cursor      *tview.DropDown
	stateDirty  *tview.DropDown
	stateBusy   *tview.DropDown
	stateSelect *tview.InputField
	minEntities *tview.InputField
	statusLevel *tview.DropDown
	statusText  *tview.InputField

	hint  *tview.TextView
	usage *tview.TextView

	listPanel *tview.Flex
	buttons   []*tview.Button
}

func (a *App) newCriteriaForm(scenario *ScenarioForm) *CriteriaForm {
	form := &CriteriaForm{
		resourceFormBase: newResourceFormBase(a),
		List:             tview.NewList(),
		scenario:         scenario,
		id:               tview.NewInputField(), description: newScrollableTextArea(a),
		controlID: tview.NewInputField(), expected: tview.NewInputField(),
		page: tview.NewInputField(), focus: tview.NewInputField(),
		cursor: tview.NewDropDown(), stateDirty: tview.NewDropDown(), stateBusy: tview.NewDropDown(),
		stateSelect: tview.NewInputField(), minEntities: tview.NewInputField(),
		statusLevel: tview.NewDropDown(), statusText: tview.NewInputField(),
		hint: tview.NewTextView(), usage: tview.NewTextView(),
	}
	form.configureCriterionFields()
	form.configureCriterionForm()
	form.configureList()
	buttonRow := form.buildButtonRow()
	form.assembleLayout(buttonRow)
	form.refreshList()
	form.refreshHint()
	return form
}

// configureCriterionFields labels the per-criterion inputs and selectors and
// fills the tri-state option lists.
func (f *CriteriaForm) configureCriterionFields() {
	f.id.SetLabel(l10n.Tr("tui.criteria_id")).SetFieldWidth(24)
	f.description.SetLabel(l10n.Tr("tui.description"))
	f.controlID.SetLabel(l10n.Tr("tui.criteria_control")).SetFieldWidth(24)
	f.expected.SetLabel(l10n.Tr("tui.criteria_expected")).SetFieldWidth(24)
	f.page.SetLabel(l10n.Tr("tui.criteria_page")).SetFieldWidth(24)
	f.focus.SetLabel(l10n.Tr("tui.criteria_focus")).SetFieldWidth(24)
	f.cursor.SetLabel(selectorLabel(l10n.Tr("tui.criteria_cursor")))
	f.stateDirty.SetLabel(selectorLabel(l10n.Tr("tui.criteria_state_dirty")))
	f.stateBusy.SetLabel(selectorLabel(l10n.Tr("tui.criteria_state_busy")))
	f.stateSelect.SetLabel(l10n.Tr("tui.criteria_state_selected")).SetFieldWidth(24)
	f.minEntities.SetLabel(l10n.Tr("tui.criteria_min_entities")).SetFieldWidth(8)
	f.statusLevel.SetLabel(selectorLabel(l10n.Tr("tui.criteria_status_level")))
	f.statusText.SetLabel(l10n.Tr("tui.criteria_status_contains")).SetFieldWidth(24)

	f.setTriStateOptions(f.cursor, []string{l10n.Tr("tui.fixture_state_default"), l10n.Tr("tui.criteria_cursor_visible"), l10n.Tr("tui.criteria_cursor_hidden")})
	f.setTriStateOptions(f.stateDirty, []string{l10n.Tr("tui.fixture_state_default"), l10n.Tr("tui.criteria_state_dirty_on"), l10n.Tr("tui.criteria_state_dirty_off")})
	f.setTriStateOptions(f.stateBusy, []string{l10n.Tr("tui.fixture_state_default"), l10n.Tr("tui.criteria_state_busy_on"), l10n.Tr("tui.criteria_state_busy_off")})
	f.setTriStateOptions(f.statusLevel, []string{l10n.Tr("tui.fixture_state_default"), l10n.Tr("tui.criteria_status_info"), l10n.Tr("tui.criteria_status_error")})
}

// configureCriterionForm adds the per-criterion items to the form and
// decorates the border.
func (f *CriteriaForm) configureCriterionForm() {
	f.Form.AddFormItem(f.id).
		AddFormItem(f.description).
		AddFormItem(f.controlID).
		AddFormItem(f.expected).
		AddFormItem(f.page).
		AddFormItem(f.focus).
		AddFormItem(f.app.formItem(f.cursor)).
		AddFormItem(f.app.formItem(f.stateDirty)).
		AddFormItem(f.app.formItem(f.stateBusy)).
		AddFormItem(f.stateSelect).
		AddFormItem(f.minEntities).
		AddFormItem(f.app.formItem(f.statusLevel)).
		AddFormItem(f.statusText)
	f.setTitle(ActionDocuments, l10n.Tr("tui.criteria_heading"))
}

// configureList wires the version-change hook that refreshes the hint and
// the list selection handler.
func (f *CriteriaForm) configureList() {
	f.scenario.version.SetChangedFunc(func(_ string) { f.refreshHint() })
	f.List.SetBorder(false)
	f.List.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		f.loadCriterion(index)
	})
}

// buildButtonRow builds the add/update/duplicate/delete/reorder button row.
func (f *CriteriaForm) buildButtonRow() *tview.Flex {
	row, buttons := newButtonRow([]buttonSpec{
		{l10n.Tr("tui.goal_add"), f.addCriterion},
		{l10n.Tr("tui.goal_update"), f.updateCriterion},
		{l10n.Tr("tui.duplicate"), func() { f.duplicateCriterion(f.selectedIndex()) }},
		{l10n.Tr("tui.delete"), func() { f.deleteCriterion(f.selectedIndex()) }},
		{l10n.Tr("tui.goal_up"), func() { f.moveCriterion(-1) }},
		{l10n.Tr("tui.goal_down"), func() { f.moveCriterion(1) }},
	})
	f.buttons = buttons
	return row
}

// assembleLayout builds the list panel and the body, stacks the button row
// and the status/matcher reference rows, and installs the input capture.
func (f *CriteriaForm) assembleLayout(buttonRow *tview.Flex) {
	f.listPanel = newListPanel(f.List)
	body := tview.NewFlex().
		AddItem(f.listPanel, 36, 0, true).
		AddItem(f.Form, 0, 1, false)
	f.hint.SetDynamicColors(false).SetWrap(false)
	f.usage.SetDynamicColors(false).SetWrap(false)
	f.usage.SetText(l10n.Tr("tui.criteria_hint"))
	f.Layout.
		AddItem(body, 0, 1, true).
		AddItem(buttonRow, 1, 0, false).
		AddItem(f.hint, 1, 0, false).
		AddItem(f.usage, 1, 0, false)
	f.Layout.SetInputCapture(f.inputCapture)
}

// setTriStateOptions wires a dropdown to the unset/true/false values with
// localized labels.
func (f *CriteriaForm) setTriStateOptions(dropdown *tview.DropDown, labels []string) {
	dropdown.SetOptions(labels, nil)
	index, _ := dropdown.GetCurrentOption()
	dropdown.SetCurrentOption(max(index, 0))
}

func (f *CriteriaForm) selectedIndex() int {
	index := f.List.GetCurrentItem()
	if index < 0 || index >= len(f.scenario.criteria) {
		return -1
	}
	return index
}

func (f *CriteriaForm) refreshList() {
	selected := f.selectedIndex()
	f.List.Clear()
	for _, criterion := range f.scenario.criteria {
		f.List.AddItem(tview.Escape(ux.FormatCriteriaLabel(criterion)), "", 0, nil)
	}
	count := len(f.scenario.criteria)
	if count == 0 {
		return
	}
	if selected < 0 || selected >= count {
		selected = 0
	}
	f.List.SetCurrentItem(selected)
}

func (f *CriteriaForm) loadCriterion(index int) {
	criteria := f.scenario.criteria
	if index < 0 || index >= len(criteria) {
		return
	}
	criterion := criteria[index]
	f.List.SetCurrentItem(index)
	f.id.SetText(criterion.ID)
	f.description.SetText(criterion.Description, false)
	f.controlID.SetText(criterion.ControlID)
	f.expected.SetText(criterion.Expected)
	f.page.SetText(criterion.Page)
	f.focus.SetText(criterion.Focus)
	f.setTriState(f.cursor, criterion.Cursor)
	f.setTriState(f.stateDirty, criterion.StateDirty)
	f.setTriState(f.stateBusy, criterion.StateBusy)
	f.stateSelect.SetText(criterion.StateSelected)
	if criterion.StateMinEntities == 0 {
		f.minEntities.SetText("")
	} else {
		f.minEntities.SetText(strconv.Itoa(criterion.StateMinEntities))
	}
	switch criterion.StatusLevel {
	case "":
		f.statusLevel.SetCurrentOption(0)
	case ux.StatusLevelError:
		f.statusLevel.SetCurrentOption(2)
	default:
		f.statusLevel.SetCurrentOption(1)
	}
	f.statusText.SetText(criterion.StatusText)
}

// setTriState selects the dropdown entry matching an optional boolean: unset
// when the pointer is nil, true, or false otherwise.
func (f *CriteriaForm) setTriState(dropdown *tview.DropDown, value *bool) {
	switch {
	case value == nil:
		dropdown.SetCurrentOption(0)
	case *value:
		dropdown.SetCurrentOption(1)
	default:
		dropdown.SetCurrentOption(2)
	}
}

// selectedTriState reads the unset/true/false value of a tristate dropdown.
func (f *CriteriaForm) selectedTriState(dropdown *tview.DropDown) string {
	index, _ := dropdown.GetCurrentOption()
	if index < 0 || index >= len(triStateValues) {
		return ""
	}
	return triStateValues[index]
}

// prepareNew clears the criterion form for a fresh criterion with a suggested
// id.
func (f *CriteriaForm) prepareNew() {
	f.id.SetText(f.suggestID())
	f.description.SetText("", false)
	f.controlID.SetText("")
	f.expected.SetText("")
	f.page.SetText("")
	f.focus.SetText("")
	f.cursor.SetCurrentOption(0)
	f.stateDirty.SetCurrentOption(0)
	f.stateBusy.SetCurrentOption(0)
	f.stateSelect.SetText("")
	f.minEntities.SetText("")
	f.statusLevel.SetCurrentOption(0)
	f.statusText.SetText("")
	f.app.Application.SetFocus(f.Form)
}

func (f *CriteriaForm) suggestID() string {
	taken := func(id string) bool {
		for _, criterion := range f.scenario.criteria {
			if criterion.ID == id {
				return true
			}
		}
		return false
	}
	for number := 1; ; number++ {
		candidate := fmt.Sprintf("criterion-%d", number)
		if !taken(candidate) {
			return candidate
		}
	}
}

func (f *CriteriaForm) candidate() (ux.SuccessCriteria, error) {
	criterion := ux.SuccessCriteria{
		ID:            strings.TrimSpace(f.id.GetText()),
		Description:   strings.TrimSpace(f.description.GetText()),
		ControlID:     strings.TrimSpace(f.controlID.GetText()),
		Expected:      strings.TrimSpace(f.expected.GetText()),
		Page:          strings.TrimSpace(f.page.GetText()),
		Focus:         strings.TrimSpace(f.focus.GetText()),
		StateSelected: strings.TrimSpace(f.stateSelect.GetText()),
		StatusText:    strings.TrimSpace(f.statusText.GetText()),
	}
	if value := f.selectedTriState(f.cursor); value != "" {
		criterion.Cursor = ux.OptionalBool(value == "true")
	}
	if value := f.selectedTriState(f.stateDirty); value != "" {
		criterion.StateDirty = ux.OptionalBool(value == "true")
	}
	if value := f.selectedTriState(f.stateBusy); value != "" {
		criterion.StateBusy = ux.OptionalBool(value == "true")
	}
	if index, _ := f.statusLevel.GetCurrentOption(); index > 0 && index < len(statusLevelValues) {
		criterion.StatusLevel = statusLevelValues[index]
	}
	if text := strings.TrimSpace(f.minEntities.GetText()); text != "" {
		count, err := strconv.Atoi(text)
		if err != nil || count < 0 {
			return criterion, fmt.Errorf("%s", l10n.Tr("tui.criteria_min_entities_invalid"))
		}
		criterion.StateMinEntities = count
	}
	if criterion.ID == "" {
		return criterion, fmt.Errorf("%s", l10n.Tr("tui.criteria_id_required"))
	}
	if criterion.Description == "" {
		return criterion, fmt.Errorf("%s", l10n.Tr("tui.criteria_description_required"))
	}
	if err := criterion.Validate(); err != nil {
		return criterion, fmt.Errorf("%s", l10n.Tr("tui.criteria_invalid", err.Error()))
	}
	return criterion, nil
}

func (f *CriteriaForm) duplicateID(id string, skip int) bool {
	for index, criterion := range f.scenario.criteria {
		if index != skip && criterion.ID == id {
			return true
		}
	}
	return false
}

func (f *CriteriaForm) addCriterion() {
	criterion, err := f.candidate()
	if err != nil {
		f.app.Status.SetText(err.Error())
		return
	}
	if f.duplicateID(criterion.ID, -1) {
		f.app.Status.SetText(l10n.Tr("tui.criteria_duplicate_id", criterion.ID))
		return
	}
	f.scenario.criteria = append(f.scenario.criteria, criterion)
	f.afterMutation(len(f.scenario.criteria) - 1)
}

func (f *CriteriaForm) updateCriterion() {
	index := f.selectedIndex()
	criterion, err := f.candidate()
	if err != nil {
		f.app.Status.SetText(err.Error())
		return
	}
	if index < 0 {
		f.addCriterion()
		return
	}
	if f.duplicateID(criterion.ID, index) {
		f.app.Status.SetText(l10n.Tr("tui.criteria_duplicate_id", criterion.ID))
		return
	}
	f.scenario.criteria[index] = criterion
	f.afterMutation(index)
}

func (f *CriteriaForm) duplicateCriterion(index int) {
	criteria := f.scenario.criteria
	if index < 0 || index >= len(criteria) {
		return
	}
	copied := ux.CopyCriteria([]ux.SuccessCriteria{criteria[index]})[0]
	copied.ID = f.uniqueCopyID(copied.ID)
	before := append([]ux.SuccessCriteria(nil), criteria[:index+1]...)
	after := append([]ux.SuccessCriteria(nil), criteria[index+1:]...)
	f.scenario.criteria = append(append(before, copied), after...)
	f.afterMutation(index + 1)
}

func (f *CriteriaForm) uniqueCopyID(base string) string {
	taken := func(id string) bool {
		for _, criterion := range f.scenario.criteria {
			if criterion.ID == id {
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

func (f *CriteriaForm) deleteCriterion(index int) {
	criteria := f.scenario.criteria
	if index < 0 || index >= len(criteria) {
		return
	}
	f.scenario.criteria = append(criteria[:index:index], criteria[index+1:]...)
	f.afterMutation(min(index, len(f.scenario.criteria)-1))
}

func (f *CriteriaForm) moveCriterion(delta int) {
	index := f.selectedIndex()
	target := index + delta
	criteria := f.scenario.criteria
	if index < 0 || target < 0 || target >= len(criteria) {
		return
	}
	criteria[index], criteria[target] = criteria[target], criteria[index]
	f.refreshList()
	f.List.SetCurrentItem(target)
	f.refreshHint()
}

// afterMutation refreshes the list and the validation hint and keeps the
// selection on the changed criterion.
func (f *CriteriaForm) afterMutation(index int) {
	f.refreshList()
	f.refreshHint()
	if index >= 0 && index < len(f.scenario.criteria) {
		f.List.SetCurrentItem(index)
	}
}

func (f *CriteriaForm) refreshHint() {
	for _, criterion := range f.scenario.criteria {
		if err := criterion.Validate(); err != nil {
			f.setHint(l10n.Tr("tui.criteria_invalid", err.Error()), f.app.ColorTheme.Error)
			return
		}
	}
	if !f.scenario.versionBumped() && len(ux.CompareCriteria(f.scenario.originalCriteria, f.scenario.criteria)) > 0 {
		f.setHint(l10n.Tr("tui.criteria_version_bump"), f.app.ColorTheme.Highlight)
		return
	}
	if len(f.scenario.criteria) == 0 {
		f.setHint(l10n.Tr("tui.criteria_empty"), f.app.ColorTheme.Muted)
		return
	}
	f.setHint(l10n.Tr("tui.criteria_valid"), f.app.ColorTheme.Muted)
}

func (f *CriteriaForm) setHint(message string, color tcell.Color) {
	f.hint.SetTextColor(color)
	f.hint.SetText(message)
}

func (f *CriteriaForm) inputCapture(event *tcell.EventKey) *tcell.EventKey {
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
			f.duplicateCriterion(f.selectedIndex())
			return nil
		}
	case tcell.KeyTab:
		switch {
		case focus == f.statusText:
			f.app.Application.SetFocus(f.buttons[0])
			return nil
		case isCriteriaButton(focus, f.buttons):
			f.app.Application.SetFocus(f.nextButton(focus, 1))
			return nil
		case focus == f.List:
			f.app.Application.SetFocus(f.Form)
			return nil
		}
	case tcell.KeyBacktab:
		switch {
		case focus == f.buttons[0]:
			f.app.Application.SetFocus(f.statusText)
			return nil
		case isCriteriaButton(focus, f.buttons):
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
			f.moveCriterion(-1)
			return nil
		case event.Key() == tcell.KeyDown && event.Modifiers()&tcell.ModCtrl != 0:
			f.moveCriterion(1)
			return nil
		case event.Key() == tcell.KeyDelete:
			f.deleteCriterion(f.selectedIndex())
			return nil
		case event.Key() == tcell.KeyRune && event.Rune() == 'n':
			f.prepareNew()
			return nil
		}
	}
	return event
}

func isCriteriaButton(focus tview.Primitive, buttons []*tview.Button) bool {
	for _, button := range buttons {
		if focus == button {
			return true
		}
	}
	return false
}

func (f *CriteriaForm) nextButton(current tview.Primitive, delta int) tview.Primitive {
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

func (f *CriteriaForm) show(title string) {
	f.app.activeCriteriaForm = f
	f.listPanel.SetTitle(f.app.symbolTitle(iconForAction(ActionDocuments), title))
	focus := tview.Primitive(f.Form)
	if len(f.scenario.criteria) > 0 {
		focus = f.List
	}
	f.resourceFormBase.show("criteria-form", focus)
}

func (f *CriteriaForm) close() {
	f.app.activeCriteriaForm = nil
	if f.app.Pages.HasPage("scenario-form") {
		f.app.Pages.RemovePage("criteria-form")
		f.app.Pages.SwitchToPage("scenario-form")
		f.app.Application.SetFocus(f.scenario.Form)
		return
	}
	f.resourceFormBase.closeToMain("criteria-form")
}
