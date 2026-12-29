package tui

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"gopkg.in/yaml.v3"
)

const ActionSettings ActionID = "settings.open"

var defaultPriorityKinds = []domain.Kind{
	domain.KindEpic, domain.KindStory, domain.KindTask, domain.KindSubtask, domain.KindBug,
}

var gitTemplateOperations = []string{
	"create", "update", "move", "complete", "reopen", "delete", "restore", "dependencies",
	"document.create", "document.update", "document.delete", "config", "ux.update", "ux.save_baseline", "ux.update_baseline", "batch",
}

var settingsResetKeys = []string{"theme", "nerdfont", "scrollbars", "git.auto_commit", "default_priority", "search.sort", "search.group", "search.limit", "work.selection_mode", "agents", "keys", "locale"}

type settingsFormPanel struct {
	*focusedForm
	scrollbars bool
}

func (p *settingsFormPanel) Draw(screen tcell.Screen) {
	p.focusedForm.Draw(screen)
	offset, thumbHeight, visible := p.verticalScrollbar()
	if !visible {
		return
	}
	x, y, width, _ := p.GetRect()
	_, _, _, height := p.GetInnerRect()
	_, _, style, _ := screen.GetContent(x+width-1, y+1)
	maxOffset := p.contentHeight() - height
	trackHeight := height
	thumbOffset := 0
	if maxOffset > 0 && trackHeight > thumbHeight {
		thumbOffset = (trackHeight - thumbHeight) * offset / maxOffset
	}
	for index := 0; index < thumbHeight; index++ {
		screen.SetContent(x+width-2, y+1+thumbOffset+index, '┃', nil, style)
	}
}

func (p *settingsFormPanel) verticalScrollbar() (int, int, bool) {
	_, _, _, height := p.GetInnerRect()
	totalHeight := p.contentHeight()
	if !p.scrollbars || totalHeight <= height || height <= 0 {
		return 0, 0, false
	}
	offset := p.focusOffset(height)
	thumbHeight := height * height / totalHeight
	if thumbHeight < 1 {
		thumbHeight = 1
	}
	return offset, thumbHeight, true
}

func (p *settingsFormPanel) contentHeight() int {
	total := 0
	for index := 0; index < p.GetFormItemCount(); index++ {
		height := p.GetFormItem(index).GetFieldHeight()
		if height <= 0 {
			height = tview.DefaultFormFieldHeight
		}
		total += height
	}
	return total
}

func (p *settingsFormPanel) focusOffset(viewportHeight int) int {
	y := 0
	for index := 0; index < p.GetFormItemCount(); index++ {
		item := p.GetFormItem(index)
		height := item.GetFieldHeight()
		if height <= 0 {
			height = tview.DefaultFormFieldHeight
		}
		if item.HasFocus() {
			offset := max(0, y+height-viewportHeight)
			return min(offset, y)
		}
		y += height
	}
	return 0
}

type SettingsScreen struct {
	app                  *App
	Layout               *tview.Flex
	Form                 *focusedForm
	formPanel            *settingsFormPanel
	ButtonBar            *focusedForm
	Scope                *tview.DropDown
	Locale               *tview.DropDown
	Theme                *tview.DropDown
	NerdFont             *tview.DropDown
	Scrollbars           *tview.Checkbox
	GitAutoCommit        *tview.Checkbox
	GitAuthorName        *tview.InputField
	GitAuthorEmail       *tview.InputField
	GitCommitterName     *tview.InputField
	GitCommitterEmail    *tview.InputField
	GitTemplates         *scrollableTextArea
	GitTemplateOperation *tview.DropDown
	GitTemplatePreview   *tview.TextView
	SearchSort           *tview.InputField
	SearchGroup          *tview.InputField
	SearchLimit          *tview.InputField
	WorkSelectionMode    *tview.DropDown
	DefaultPriorities    map[domain.Kind]*tview.InputField
	Agents               *scrollableTextArea
	AgentsList           *tview.DropDown
	agentNames           []string
	refreshingAgents     bool
	agentEditor          *AgentEditorScreen
	Keys                 *scrollableTextArea
	ResetKey             *tview.DropDown
	Sources              *tview.TextView
	Footer               *tview.TextView
	saveButton           *tview.Button
	applySessionButton   *tview.Button
	resetButton          *tview.Button
	cancelButton         *tview.Button
	previewButton        *tview.Button
	themes               []theme.Theme
	initial              map[string]any
}

func (a *App) registerSettingsAction() {
	if err := a.Actions.Register(Action{
		ID: ActionSettings, Label: l10n.Tr("action.settings"), Keys: []KeyBinding{runeBinding('s')}, Run: func() { a.ShowSettings() },
	}); err != nil {
		panic(err)
	}
}

func (a *App) ShowSettings() *SettingsScreen {
	screen := a.newSettingsScreen()
	screen.buildSettingsForm()
	screen.buildSettingsButtons()
	screen.buildSettingsLayout()
	screen.Layout.SetInputCapture(screen.inputCapture)
	screen.refreshAgents()
	screen.refreshSources()
	screen.initial, _ = screen.values()
	a.activeSettings = screen
	a.Pages.AddAndSwitchToPage("settings", screen.Layout, true)
	a.Application.SetFocus(screen.Form)
	return screen
}

func (a *App) newSettingsScreen() *SettingsScreen {
	languages := l10n.Languages()
	languageNames := make([]string, len(languages))
	currentLanguage := 0
	for index, language := range languages {
		languageNames[index] = language.Name
		if language.Code == a.Config.String("locale") {
			currentLanguage = index
		}
	}
	availableThemes := a.Themes.List()
	themeLabels := make([]string, len(availableThemes))
	currentTheme := 0
	for index, available := range availableThemes {
		themeLabels[index] = tview.Escape(available.DisplayName())
		if available.Name == a.Config.String("theme") {
			currentTheme = index
		}
	}
	priorityFields := make(map[domain.Kind]*tview.InputField, len(defaultPriorityKinds))
	for _, kind := range defaultPriorityKinds {
		priorityFields[kind] = tview.NewInputField()
	}
	screen := &SettingsScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow), Form: newFocusedForm(a), ButtonBar: newFocusedForm(a),
		Scope: tview.NewDropDown(), Locale: tview.NewDropDown(), Theme: tview.NewDropDown(), NerdFont: tview.NewDropDown(),
		Scrollbars: tview.NewCheckbox(), GitAutoCommit: tview.NewCheckbox(),
		GitAuthorName: tview.NewInputField(), GitAuthorEmail: tview.NewInputField(),
		GitCommitterName: tview.NewInputField(), GitCommitterEmail: tview.NewInputField(), GitTemplates: newScrollableTextArea(a),
		GitTemplateOperation: tview.NewDropDown(), GitTemplatePreview: tview.NewTextView(),
		SearchSort: tview.NewInputField(), SearchGroup: tview.NewInputField(), SearchLimit: tview.NewInputField(),
		WorkSelectionMode: tview.NewDropDown(),
		Agents:            newScrollableTextArea(a), AgentsList: tview.NewDropDown(), Keys: newScrollableTextArea(a), ResetKey: tview.NewDropDown(), Sources: tview.NewTextView(),
		DefaultPriorities: priorityFields,
		themes:            availableThemes,
	}
	screen.configureGeneral(languageNames, themeLabels, currentLanguage, currentTheme)
	screen.configureGit()
	screen.configureSearch()
	screen.configurePriorities()
	screen.configureAgentsAndKeys()
	return screen
}

// configureGeneral wires the appearance widgets: save scope, locale, theme,
// nerd font glyphs, and form scrollbars.
func (s *SettingsScreen) configureGeneral(languageNames, themeLabels []string, currentLanguage, currentTheme int) {
	s.Scope.SetLabel(l10n.Tr("tui.save_scope")).SetOptions([]string{l10n.Tr("tui.scope_user"), l10n.Tr("tui.scope_project")}, nil)
	s.Locale.SetLabel(l10n.Tr("tui.language")).SetOptions(languageNames, nil).SetCurrentOption(currentLanguage)
	s.Theme.SetLabel(l10n.Tr("tui.theme")).SetOptions(themeLabels, nil).SetCurrentOption(currentTheme)
	s.NerdFont.SetLabel(l10n.Tr("tui.nerdfont")).SetOptions([]string{l10n.Tr("tui.nerdfont_auto"), l10n.Tr("tui.nerdfont_never"), l10n.Tr("tui.nerdfont_always")}, nil)
	s.NerdFont.SetCurrentOption(max(indexOf([]string{"auto", "never", "always"}, s.app.Config.String("nerdfont")), 0))
	s.Scrollbars.SetLabel(l10n.Tr("tui.scrollbars")).SetChecked(s.app.Config.Bool("scrollbars"))
}

// configureGit wires the git auto-commit widgets: the toggle, author and
// committer fields, the template editor with its operation selector, and the
// template preview pane.
func (s *SettingsScreen) configureGit() {
	gitSettings, _ := s.app.Config.GitAutoCommit()
	s.GitAutoCommit.SetLabel(l10n.Tr("tui.git_auto_commit")).SetChecked(gitSettings.Enabled)
	s.GitAuthorName.SetLabel(l10n.Tr("tui.git_author_name")).SetText(gitSettings.Author.Name)
	s.GitAuthorEmail.SetLabel(l10n.Tr("tui.git_author_email")).SetText(gitSettings.Author.Email)
	s.GitCommitterName.SetLabel(l10n.Tr("tui.git_committer_name")).SetText(gitSettings.Committer.Name)
	s.GitCommitterEmail.SetLabel(l10n.Tr("tui.git_committer_email")).SetText(gitSettings.Committer.Email)
	templateData, _ := yaml.Marshal(gitSettings.Templates)
	s.GitTemplates.SetLabel(l10n.Tr("tui.git_templates")).SetText(string(templateData), false)
	s.GitTemplateOperation.SetLabel(l10n.Tr("tui.git_templates")).SetOptions(gitTemplateOperations, nil).SetCurrentOption(0)
	s.GitTemplatePreview.SetBorder(true).SetTitle(l10n.Tr("tui.preview"))
}

// configureSearch wires the search defaults (sort, group, limit) and the work
// selection mode selector.
func (s *SettingsScreen) configureSearch() {
	s.SearchSort.SetLabel(l10n.Tr("tui.search_sort")).SetText(s.app.Config.String("search.sort"))
	s.SearchGroup.SetLabel(l10n.Tr("tui.search_group")).SetText(s.app.Config.String("search.group"))
	s.SearchLimit.SetLabel(l10n.Tr("tui.search_limit")).SetText(strconv.Itoa(s.app.configInt("search.limit")))
	s.WorkSelectionMode.SetLabel(l10n.Tr("tui.work_selection_mode")).SetOptions([]string{l10n.Tr("tui.work_selection_mode_default"), l10n.Tr("tui.work_selection_mode_bugs_first")}, nil)
	s.WorkSelectionMode.SetCurrentOption(max(indexOf([]string{"default", "bugs-first"}, s.app.Config.String("work.selection_mode")), 0))
}

// configurePriorities fills the per-kind default priority inputs from the
// effective configuration.
func (s *SettingsScreen) configurePriorities() {
	for _, kind := range defaultPriorityKinds {
		key := "default_priority." + string(kind)
		s.DefaultPriorities[kind].SetLabel(l10n.Tr("tui.default_priority", kindLabel(kind))).SetText(strconv.Itoa(s.app.configInt(key)))
	}
}

// configureAgentsAndKeys fills the agents and key bindings YAML editors and the
// reset-key selector.
func (s *SettingsScreen) configureAgentsAndKeys() {
	agents, _ := s.app.Config.Value("agents")
	agentData, _ := yaml.Marshal(agents)
	s.Agents.SetText(string(agentData), false)
	s.AgentsList.SetLabel(l10n.Tr("tui.agents"))
	keys, _ := s.app.Config.Value("keys")
	keyData, _ := yaml.Marshal(keys)
	s.Keys.SetLabel(l10n.Tr("tui.key_bindings")).SetText(string(keyData), false)
	s.ResetKey.SetLabel(l10n.Tr("tui.project_reset_key")).SetOptions(settingsResetKeys, nil)
}

// buildSettingsForm assembles the scrollable settings form in display order:
// general and search fields, per-kind priorities, then the YAML editors and
// the reset-key selector.
func (s *SettingsScreen) buildSettingsForm() {
	s.Form.SetItemPadding(0)
	s.Form.SetBorderPadding(1, 1, 1, 2)
	s.formPanel = &settingsFormPanel{focusedForm: s.Form, scrollbars: s.app.Config.Bool("scrollbars")}
	for _, item := range []tview.FormItem{s.Scope, s.Locale, s.Theme, s.NerdFont, s.Scrollbars, s.GitAutoCommit, s.GitAuthorName, s.GitAuthorEmail, s.GitCommitterName, s.GitCommitterEmail, s.SearchSort, s.SearchGroup, s.SearchLimit, s.WorkSelectionMode} {
		s.Form.AddFormItem(s.app.formItem(item))
	}
	for _, kind := range defaultPriorityKinds {
		s.Form.AddFormItem(s.DefaultPriorities[kind])
	}
	for _, item := range []tview.FormItem{s.GitTemplateOperation, s.GitTemplates, s.AgentsList, s.Keys, s.ResetKey} {
		s.Form.AddFormItem(s.app.formItem(item))
	}
}

// buildSettingsButtons wires the button bar: save, apply session, reset,
// cancel, and template preview.
func (s *SettingsScreen) buildSettingsButtons() {
	s.ButtonBar.SetHorizontal(true)
	s.ButtonBar.AddButton(s.app.iconText(iconSave, l10n.Tr("tui.save")), func() {
		if err := s.Save(); err != nil {
			s.app.setError(err)
		}
	}).AddButton(s.app.iconText(iconApply, l10n.Tr("tui.apply_session")), func() {
		if err := s.ApplySession(); err != nil {
			s.app.setError(err)
		}
	}).AddButton(s.app.iconText(iconReset, l10n.Tr("tui.reset_project_key")), func() {
		if err := s.Reset(); err != nil {
			s.app.setError(err)
		}
	}).AddButton(s.app.iconText(iconCancel, l10n.Tr("tui.cancel")), s.Close).
		AddButton(l10n.Tr("tui.preview"), func() {
			if err := s.Preview(); err != nil {
				s.app.setError(err)
			}
		})
	s.saveButton = s.ButtonBar.GetButton(0)
	s.applySessionButton = s.ButtonBar.GetButton(1)
	s.resetButton = s.ButtonBar.GetButton(2)
	s.cancelButton = s.ButtonBar.GetButton(3)
	s.previewButton = s.ButtonBar.GetButton(4)
	s.ButtonBar.SetBorderPadding(0, 0, 0, 0)
}

// buildSettingsLayout arranges the form, the sources/template preview column,
// the button bar, and the footer into the screen layout.
func (s *SettingsScreen) buildSettingsLayout() {
	s.Form.SetBorder(true)
	s.Form.SetTitle(s.app.symbolTitle(iconForAction(ActionSettings), l10n.Tr("tui.settings")))
	s.Sources.SetBorder(true)
	s.Sources.SetTitle(l10n.Tr("tui.sources"))
	right := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(s.Sources, 0, 2, false).
		AddItem(s.GitTemplatePreview, 0, 1, false)
	body := tview.NewFlex().AddItem(s.formPanel, 0, 1, true).AddItem(right, 55, 0, false)
	s.Footer = tview.NewTextView().SetText(l10n.Tr("tui.esc_cancel"))
	s.Layout.AddItem(body, 0, 1, true).AddItem(s.ButtonBar, 1, 0, false).AddItem(s.Footer, 1, 0, false)
}

// inputCapture owns focus traversal between the form fields and the button
// bar: Tab/Shift-Tab cycle in display order, arrows jump between the last form
// field and the first button, and Esc closes the screen.
func (s *SettingsScreen) inputCapture(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyEscape && !anyDropDownOpen(s.Form, s.ButtonBar) {
		s.Close()
		return nil
	}
	focus := baseFormPrimitive(s.app.Application.GetFocus())
	buttons := s.buttons()
	buttonIndex := s.buttonIndex(focus)
	switch event.Key() {
	case tcell.KeyTab, tcell.KeyDown:
		if focus == s.ResetKey {
			s.app.Application.SetFocus(s.saveButton)
			return nil
		}
		if buttonIndex >= 0 {
			if buttonIndex == len(buttons)-1 {
				s.app.Application.SetFocus(s.Scope)
			} else {
				s.app.Application.SetFocus(buttons[buttonIndex+1])
			}
			return nil
		}
	case tcell.KeyBacktab:
		if focus == s.Scope {
			s.app.Application.SetFocus(s.previewButton)
			return nil
		}
		if buttonIndex >= 0 {
			if buttonIndex == 0 {
				s.app.Application.SetFocus(s.ResetKey)
			} else {
				s.app.Application.SetFocus(buttons[buttonIndex-1])
			}
			return nil
		}
	case tcell.KeyUp:
		if buttonIndex >= 0 {
			s.app.Application.SetFocus(s.ResetKey)
			return nil
		}
	}
	return event
}

func (s *SettingsScreen) ApplySession() error {
	patch, err := s.values()
	if err != nil {
		return err
	}
	patch = changedValues(patch, s.initial)
	s.app.configOptions.Session = mergeSessionValues(s.app.configOptions.Session, patch)
	return s.reloadWithMessage("tui.session_applied")
}

func mergeSessionValues(base, patch map[string]any) map[string]any {
	result := map[string]any{}
	for key, value := range base {
		result[key] = value
	}
	for key, value := range patch {
		if value == nil {
			delete(result, key)
			continue
		}
		patchMap, patchIsMap := value.(map[string]any)
		baseMap, baseIsMap := result[key].(map[string]any)
		if patchIsMap && baseIsMap && len(patchMap) > 0 {
			result[key] = mergeSessionValues(baseMap, patchMap)
		} else {
			result[key] = value
		}
	}
	return result
}

func removeSessionValues(base, patch map[string]any) map[string]any {
	result := map[string]any{}
	for key, value := range base {
		result[key] = value
	}
	for key, value := range patch {
		patchMap, patchIsMap := value.(map[string]any)
		baseMap, baseIsMap := result[key].(map[string]any)
		if patchIsMap && baseIsMap && len(patchMap) > 0 {
			result[key] = removeSessionValues(baseMap, patchMap)
		} else {
			delete(result, key)
		}
	}
	return result
}

func removeSessionKey(base map[string]any, key string) map[string]any {
	parts := strings.Split(key, ".")
	patch := map[string]any{}
	current := patch
	for _, part := range parts[:len(parts)-1] {
		nested := map[string]any{}
		current[part] = nested
		current = nested
	}
	current[parts[len(parts)-1]] = nil
	return removeSessionValues(base, patch)
}

func (s *SettingsScreen) Save() error {
	patch, err := s.values()
	if err != nil {
		return err
	}
	scope := config.ScopeUser
	if index, _ := s.Scope.GetCurrentOption(); index == 1 {
		scope = config.ScopeProject
	}
	patch = changedValues(patch, s.initial)
	if _, err := s.app.saveConfig(scope, s.app.Service.Root(), patch); err != nil {
		return err
	}
	s.app.configOptions.Session = removeSessionValues(s.app.configOptions.Session, patch)
	return s.reload()
}

func (s *SettingsScreen) values() (map[string]any, error) {
	languageIndex, _ := s.Locale.GetCurrentOption()
	languages := l10n.Languages()
	if languageIndex < 0 || languageIndex >= len(languages) {
		return nil, fmt.Errorf("%s", l10n.Tr("error.select_locale"))
	}
	themeIndex, _ := s.Theme.GetCurrentOption()
	if themeIndex < 0 || themeIndex >= len(s.themes) {
		return nil, fmt.Errorf("%s", l10n.Tr("error.select_theme"))
	}
	agents := map[string]any{}
	if err := yaml.Unmarshal([]byte(s.Agents.GetText()), &agents); err != nil {
		return nil, fmt.Errorf("%s: %w", l10n.Tr("error.decode_agents"), err)
	}
	keys := map[string]any{}
	if err := yaml.Unmarshal([]byte(s.Keys.GetText()), &keys); err != nil {
		return nil, fmt.Errorf("%s: %w", l10n.Tr("error.decode_keys"), err)
	}
	templates := map[string]any{}
	if err := yaml.Unmarshal([]byte(s.GitTemplates.GetText()), &templates); err != nil {
		return nil, fmt.Errorf("decode Git templates YAML: %w", err)
	}
	priorities := map[string]any{}
	for _, kind := range defaultPriorityKinds {
		priority, err := strconv.Atoi(strings.TrimSpace(s.DefaultPriorities[kind].GetText()))
		if err != nil || priority < 0 {
			return nil, fmt.Errorf("%s", l10n.Tr("error.default_priority", kindLabel(kind)))
		}
		priorities[string(kind)] = priority
	}
	sortField := strings.TrimSpace(s.SearchSort.GetText())
	if !slices.Contains([]string{"relevance", "priority", "title", "id", "created", "updated", "dependencies"}, sortField) {
		return nil, fmt.Errorf("%s", l10n.Tr("error.invalid_search_sort", sortField))
	}
	groupField := strings.TrimSpace(s.SearchGroup.GetText())
	if !slices.Contains([]string{"none", "parent", "kind", "state", "priority"}, groupField) {
		return nil, fmt.Errorf("%s", l10n.Tr("error.invalid_search_group", groupField))
	}
	limit, err := strconv.Atoi(strings.TrimSpace(s.SearchLimit.GetText()))
	if err != nil || limit < 0 {
		return nil, fmt.Errorf("%s", l10n.Tr("error.search_limit"))
	}
	selectionIndex, _ := s.WorkSelectionMode.GetCurrentOption()
	if selectionIndex < 0 || selectionIndex > 1 {
		return nil, fmt.Errorf("unknown work.selection_mode")
	}
	selectionMode := []string{"default", "bugs-first"}[selectionIndex]
	return map[string]any{
		"locale":     languages[languageIndex].Code,
		"theme":      s.themes[themeIndex].Name,
		"nerdfont":   []string{"auto", "never", "always"}[max(currentKindIndex(s.NerdFont), 0)],
		"scrollbars": s.Scrollbars.IsChecked(),
		"git": map[string]any{
			"auto_commit": map[string]any{
				"enabled": s.GitAutoCommit.IsChecked(),
				"author": map[string]any{
					"name": strings.TrimSpace(s.GitAuthorName.GetText()), "email": strings.TrimSpace(s.GitAuthorEmail.GetText()),
				},
				"committer": map[string]any{
					"name": strings.TrimSpace(s.GitCommitterName.GetText()), "email": strings.TrimSpace(s.GitCommitterEmail.GetText()),
				},
				"templates": templates,
			},
		},
		"default_priority": priorities,
		"search":           map[string]any{"sort": sortField, "group": groupField, "limit": limit},
		"work":             map[string]any{"selection_mode": selectionMode},
		"agents":           agents,
		"keys":             keys,
	}, nil
}

func (s *SettingsScreen) Preview() error {
	index, _ := s.GitTemplateOperation.GetCurrentOption()
	if index < 0 || index >= len(gitTemplateOperations) {
		return nil
	}
	operation := gitTemplateOperations[index]
	templates := map[string]any{}
	if err := yaml.Unmarshal([]byte(s.GitTemplates.GetText()), &templates); err != nil {
		return fmt.Errorf("decode Git templates YAML: %w", err)
	}
	var preview service.MessagePreview
	if override, exists := templates[operation]; exists {
		text, ok := override.(string)
		if !ok {
			return fmt.Errorf("Git template %s must be a string", operation)
		}
		context := config.PreviewMessageTemplateContext(operation)
		message, err := service.RenderMessage(context, map[string]string{operation: text})
		if err != nil {
			return err
		}
		preview = service.MessagePreview{Operation: operation, Source: "editor", Template: text, Message: message}
	} else {
		loaded, err := service.PreviewMessage(s.app.Config, operation)
		if err != nil {
			return err
		}
		preview = loaded
	}
	s.GitTemplatePreview.SetText(fmt.Sprintf("Operation: %s\nSource: %s\nTemplate: %s\n\n%s", preview.Operation, preview.Source, preview.Template, preview.Message))
	return nil
}

func changedValues(current, initial map[string]any) map[string]any {
	changed := map[string]any{}
	for key, value := range current {
		currentMap, currentIsMap := value.(map[string]any)
		initialMap, initialIsMap := initial[key].(map[string]any)
		if currentIsMap && initialIsMap {
			if len(currentMap) == 0 && len(initialMap) > 0 {
				changed[key] = nil
			} else if nested := changedValues(currentMap, initialMap); len(nested) > 0 {
				changed[key] = nested
			}
			continue
		}
		if !reflect.DeepEqual(value, initial[key]) {
			changed[key] = value
		}
	}
	for key := range initial {
		if _, exists := current[key]; !exists {
			changed[key] = nil
		}
	}
	return changed
}

func (s *SettingsScreen) Reset() error {
	index, _ := s.ResetKey.GetCurrentOption()
	keys := settingsResetKeys
	if index < 0 || index >= len(keys) {
		return nil
	}
	if err := s.app.Service.ResetConfiguration(context.Background(), keys[index]); err != nil {
		return err
	}
	s.app.configOptions.Session = removeSessionKey(s.app.configOptions.Session, keys[index])
	return s.reload()
}

func (s *SettingsScreen) reload() error {
	return s.reloadWithMessage("tui.settings_saved")
}

func (s *SettingsScreen) reloadWithMessage(messageKey string) error {
	options := s.app.configOptions
	options.ProjectRoot = s.app.Service.Root()
	loaded, err := s.app.loadConfig(options)
	if err != nil {
		return err
	}
	if err := s.app.Service.ApplyConfig(loaded); err != nil {
		return err
	}
	s.app.Config = loaded
	if err := s.app.applyConfiguredKeys(); err != nil {
		return err
	}
	s.app.ApplyPreferences()
	gitSettings, _ := s.app.Config.GitAutoCommit()
	s.GitAutoCommit.SetChecked(gitSettings.Enabled)
	s.GitAuthorName.SetText(gitSettings.Author.Name)
	s.GitAuthorEmail.SetText(gitSettings.Author.Email)
	s.GitCommitterName.SetText(gitSettings.Committer.Name)
	s.GitCommitterEmail.SetText(gitSettings.Committer.Email)
	templateData, _ := yaml.Marshal(gitSettings.Templates)
	s.GitTemplates.SetText(string(templateData), false)
	agents, _ := s.app.Config.Value("agents")
	agentData, _ := yaml.Marshal(agents)
	s.Agents.SetText(string(agentData), false)
	s.refreshAgents()
	s.app.applyLocalizedText()
	s.selectLocale(s.app.Config.String("locale"))
	s.selectTheme(s.app.Config.String("theme"))
	s.SearchLimit.SetText(strconv.Itoa(s.app.configInt("search.limit")))
	s.WorkSelectionMode.SetCurrentOption(max(indexOf([]string{"default", "bugs-first"}, s.app.Config.String("work.selection_mode")), 0))
	for _, kind := range defaultPriorityKinds {
		key := "default_priority." + string(kind)
		s.DefaultPriorities[kind].SetText(strconv.Itoa(s.app.configInt(key)))
	}
	s.refreshSources()
	s.initial, err = s.values()
	if err != nil {
		return err
	}
	if s.app.activeReady != nil {
		s.app.activeReady.Refresh()
	}
	s.app.Status.SetText(l10n.Tr(messageKey))
	return nil
}

func (s *SettingsScreen) refreshSources() {
	keys := []string{"locale", "theme", "nerdfont", "scrollbars", "git.auto_commit.enabled", "git.auto_commit.author.name", "git.auto_commit.author.email", "git.auto_commit.committer.name", "git.auto_commit.committer.email", "git.auto_commit.templates", "search.sort", "search.group", "search.limit", "work.selection_mode"}
	for _, kind := range defaultPriorityKinds {
		keys = append(keys, "default_priority."+string(kind))
	}
	keys = append(keys, "agents", "keys")
	var text strings.Builder
	for _, key := range keys {
		value, _ := s.app.Config.Value(key)
		fmt.Fprintf(&text, "%s\n  %s: %v\n  %s: %s\n", key, l10n.Tr("tui.source_value"), value, l10n.Tr("tui.source_name"), s.app.Config.Source(key))
	}
	s.Sources.SetText(text.String())
}

func (s *SettingsScreen) localize() {
	scopeIndex, _ := s.Scope.GetCurrentOption()
	s.Scope.SetLabel(l10n.Tr("tui.save_scope")).SetOptions([]string{l10n.Tr("tui.scope_user"), l10n.Tr("tui.scope_project")}, nil).SetCurrentOption(max(scopeIndex, 0))
	s.Locale.SetLabel(l10n.Tr("tui.language"))
	s.Theme.SetLabel(l10n.Tr("tui.theme"))
	nerdFontIndex, _ := s.NerdFont.GetCurrentOption()
	s.NerdFont.SetLabel(l10n.Tr("tui.nerdfont")).SetOptions([]string{l10n.Tr("tui.nerdfont_auto"), l10n.Tr("tui.nerdfont_never"), l10n.Tr("tui.nerdfont_always")}, nil).SetCurrentOption(max(nerdFontIndex, 0))
	s.Scrollbars.SetLabel(l10n.Tr("tui.scrollbars"))
	s.GitAutoCommit.SetLabel(l10n.Tr("tui.git_auto_commit"))
	s.GitAuthorName.SetLabel(l10n.Tr("tui.git_author_name"))
	s.GitAuthorEmail.SetLabel(l10n.Tr("tui.git_author_email"))
	s.GitCommitterName.SetLabel(l10n.Tr("tui.git_committer_name"))
	s.GitCommitterEmail.SetLabel(l10n.Tr("tui.git_committer_email"))
	s.GitTemplates.SetLabel(l10n.Tr("tui.git_templates"))
	s.GitTemplateOperation.SetLabel(l10n.Tr("tui.git_templates"))
	s.AgentsList.SetLabel(l10n.Tr("tui.agents"))
	s.GitTemplatePreview.SetTitle(l10n.Tr("tui.preview"))
	s.SearchSort.SetLabel(l10n.Tr("tui.search_sort"))
	s.SearchGroup.SetLabel(l10n.Tr("tui.search_group"))
	s.SearchLimit.SetLabel(l10n.Tr("tui.search_limit"))
	s.WorkSelectionMode.SetLabel(l10n.Tr("tui.work_selection_mode"))
	s.WorkSelectionMode.SetOptions([]string{l10n.Tr("tui.work_selection_mode_default"), l10n.Tr("tui.work_selection_mode_bugs_first")}, nil)
	for _, kind := range defaultPriorityKinds {
		s.DefaultPriorities[kind].SetLabel(l10n.Tr("tui.default_priority", kindLabel(kind)))
	}
	s.ResetKey.SetLabel(l10n.Tr("tui.project_reset_key"))
	s.saveButton.SetLabel(s.app.iconText(iconSave, l10n.Tr("tui.save")))
	s.applySessionButton.SetLabel(s.app.iconText(iconApply, l10n.Tr("tui.apply_session")))
	s.resetButton.SetLabel(s.app.iconText(iconReset, l10n.Tr("tui.reset_project_key")))
	s.cancelButton.SetLabel(s.app.iconText(iconCancel, l10n.Tr("tui.cancel")))
	s.previewButton.SetLabel(l10n.Tr("tui.preview"))
	s.Form.SetTitle(s.app.symbolTitle(iconForAction(ActionSettings), l10n.Tr("tui.settings")))
	s.Sources.SetTitle(l10n.Tr("tui.sources"))
	s.Footer.SetText(l10n.Tr("tui.esc_cancel"))
	s.refreshSources()
}

func (s *SettingsScreen) selectLocale(name string) {
	for index, language := range l10n.Languages() {
		if language.Code == name {
			s.Locale.SetCurrentOption(index)
			return
		}
	}
}

func (s *SettingsScreen) selectTheme(name string) {
	for index, available := range s.themes {
		if available.Name == name {
			s.Theme.SetCurrentOption(index)
			return
		}
	}
}

func (s *SettingsScreen) buttons() []*tview.Button {
	return []*tview.Button{s.saveButton, s.applySessionButton, s.resetButton, s.cancelButton, s.previewButton}
}

func (s *SettingsScreen) buttonIndex(focus tview.Primitive) int {
	for index, button := range s.buttons() {
		if focus == button {
			return index
		}
	}
	return -1
}

func (s *SettingsScreen) Close() {
	s.app.activeSettings = nil
	s.app.Pages.RemovePage("settings")
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}

func indexOf(values []string, wanted string) int {
	for index, value := range values {
		if value == wanted {
			return index
		}
	}
	return 0
}
