package tui

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"gopkg.in/yaml.v3"
)

const ActionSettings ActionID = "settings.open"

var defaultPriorityKinds = []domain.Kind{
	domain.KindEpic, domain.KindStory, domain.KindTask, domain.KindSubtask, domain.KindBug,
}

type SettingsScreen struct {
	app                *App
	Layout             *tview.Flex
	Form               *tview.Form
	Scope              *tview.DropDown
	Theme              *tview.DropDown
	NerdFont           *tview.DropDown
	Scrollbars         *tview.Checkbox
	SearchSort         *tview.InputField
	SearchGroup        *tview.InputField
	SearchLimit        *tview.InputField
	DefaultPriorities  map[domain.Kind]*tview.InputField
	Agents             *tview.TextArea
	Keys               *tview.TextArea
	ResetKey           *tview.DropDown
	Sources            *tview.TextView
	saveButton         *tview.Button
	applySessionButton *tview.Button
	resetButton        *tview.Button
	cancelButton       *tview.Button
	themes             []theme.Theme
	initial            map[string]any
}

func (a *App) registerSettingsAction() {
	if err := a.Actions.Register(Action{
		ID: ActionSettings, Label: "settings", Keys: []KeyBinding{runeBinding('s')}, Run: func() { a.ShowSettings() },
	}); err != nil {
		panic(err)
	}
}

func (a *App) ShowSettings() *SettingsScreen {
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
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow), Form: tview.NewForm(),
		Scope: tview.NewDropDown(), Theme: tview.NewDropDown(), NerdFont: tview.NewDropDown(),
		Scrollbars: tview.NewCheckbox(), SearchSort: tview.NewInputField(), SearchGroup: tview.NewInputField(), SearchLimit: tview.NewInputField(),
		Agents: tview.NewTextArea(), Keys: tview.NewTextArea(), ResetKey: tview.NewDropDown(), Sources: tview.NewTextView(),
		DefaultPriorities: priorityFields,
		themes:            availableThemes,
	}
	screen.Scope.SetLabel("Save scope: ").SetOptions([]string{"user", "project"}, nil)
	screen.Theme.SetLabel("Theme: ").SetOptions(themeLabels, nil).SetCurrentOption(currentTheme)
	screen.NerdFont.SetLabel("Nerd Font: ").SetOptions([]string{"auto", "never", "always"}, nil)
	screen.NerdFont.SetCurrentOption(max(indexOf([]string{"auto", "never", "always"}, a.Config.String("nerdfont")), 0))
	screen.Scrollbars.SetLabel("Scrollbars: ").SetChecked(a.Config.Bool("scrollbars"))
	screen.SearchSort.SetLabel("Search sort: ").SetText(a.Config.String("search.sort"))
	screen.SearchGroup.SetLabel("Search group: ").SetText(a.Config.String("search.group"))
	screen.SearchLimit.SetLabel("Search limit: ").SetText(strconv.Itoa(a.configInt("search.limit")))
	for _, kind := range defaultPriorityKinds {
		key := "default_priority." + string(kind)
		screen.DefaultPriorities[kind].SetLabel(fmt.Sprintf("%s default priority: ", kind)).SetText(strconv.Itoa(a.configInt(key)))
	}
	agents, _ := a.Config.Value("agents")
	agentData, _ := yaml.Marshal(agents)
	screen.Agents.SetText(string(agentData), true)
	keys, _ := a.Config.Value("keys")
	keyData, _ := yaml.Marshal(keys)
	screen.Keys.SetText(string(keyData), true)
	screen.ResetKey.SetLabel("Project key to reset: ").SetOptions([]string{"theme", "nerdfont", "scrollbars", "default_priority", "search.sort", "search.group", "search.limit", "agents", "keys"}, nil)
	for _, item := range []tview.FormItem{screen.Scope, screen.Theme, screen.NerdFont, screen.Scrollbars, screen.SearchSort, screen.SearchGroup, screen.SearchLimit} {
		screen.Form.AddFormItem(item)
	}
	for _, kind := range defaultPriorityKinds {
		screen.Form.AddFormItem(screen.DefaultPriorities[kind])
	}
	for _, item := range []tview.FormItem{screen.Agents, screen.Keys, screen.ResetKey} {
		screen.Form.AddFormItem(item)
	}
	screen.Form.AddButton("Save", func() {
		if err := screen.Save(); err != nil {
			a.setError(err)
		}
	}).AddButton("Apply session", func() {
		if err := screen.ApplySession(); err != nil {
			a.setError(err)
		}
	}).AddButton("Reset project key", func() {
		if err := screen.Reset(); err != nil {
			a.setError(err)
		}
	}).AddButton("Cancel", screen.Close)
	screen.saveButton = screen.Form.GetButton(0)
	screen.applySessionButton = screen.Form.GetButton(1)
	screen.resetButton = screen.Form.GetButton(2)
	screen.cancelButton = screen.Form.GetButton(3)
	screen.Form.SetBorder(true)
	screen.Form.SetTitle(" Settings ")
	a.styleForm(screen.Form)
	screen.Sources.SetBorder(true)
	screen.Sources.SetTitle(" Effective values and sources ")
	body := tview.NewFlex().AddItem(screen.Form, 0, 1, true).AddItem(screen.Sources, 55, 0, false)
	screen.Layout.AddItem(body, 0, 1, true).AddItem(tview.NewTextView().SetText(" Esc cancel "), 1, 0, false)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
		}
		return event
	})
	screen.refreshSources()
	screen.initial, _ = screen.values()
	a.activeSettings = screen
	a.Pages.AddAndSwitchToPage("settings", screen.Layout, true)
	a.Application.SetFocus(screen.Form)
	return screen
}

func (s *SettingsScreen) ApplySession() error {
	patch, err := s.values()
	if err != nil {
		return err
	}
	patch = changedValues(patch, s.initial)
	s.app.configOptions.Session = mergeSessionValues(s.app.configOptions.Session, patch)
	return s.reloadWithMessage("Session settings applied (temporary)")
}

func mergeSessionValues(base, patch map[string]any) map[string]any {
	result := map[string]any{}
	for key, value := range base {
		result[key] = value
	}
	for key, value := range patch {
		patchMap, patchIsMap := value.(map[string]any)
		baseMap, baseIsMap := result[key].(map[string]any)
		if patchIsMap && baseIsMap {
			result[key] = mergeSessionValues(baseMap, patchMap)
		} else {
			result[key] = value
		}
	}
	return result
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
	return s.reload()
}

func (s *SettingsScreen) values() (map[string]any, error) {
	themeIndex, _ := s.Theme.GetCurrentOption()
	if themeIndex < 0 || themeIndex >= len(s.themes) {
		return nil, fmt.Errorf("select a valid theme")
	}
	agents := map[string]any{}
	if err := yaml.Unmarshal([]byte(s.Agents.GetText()), &agents); err != nil {
		return nil, fmt.Errorf("decode agents YAML: %w", err)
	}
	keys := map[string]any{}
	if err := yaml.Unmarshal([]byte(s.Keys.GetText()), &keys); err != nil {
		return nil, fmt.Errorf("decode keys YAML: %w", err)
	}
	priorities := map[string]any{}
	for _, kind := range defaultPriorityKinds {
		priority, err := strconv.Atoi(strings.TrimSpace(s.DefaultPriorities[kind].GetText()))
		if err != nil || priority < 0 {
			return nil, fmt.Errorf("%s default priority must be a non-negative integer", kind)
		}
		priorities[string(kind)] = priority
	}
	sortField := strings.TrimSpace(s.SearchSort.GetText())
	if !slices.Contains([]string{"relevance", "priority", "title", "id", "created", "updated", "dependencies"}, sortField) {
		return nil, fmt.Errorf("invalid search sort %q", sortField)
	}
	groupField := strings.TrimSpace(s.SearchGroup.GetText())
	if !slices.Contains([]string{"none", "parent", "kind", "state", "priority"}, groupField) {
		return nil, fmt.Errorf("invalid search group %q", groupField)
	}
	limit, err := strconv.Atoi(strings.TrimSpace(s.SearchLimit.GetText()))
	if err != nil || limit < 0 {
		return nil, fmt.Errorf("search limit must be a non-negative integer")
	}
	return map[string]any{
		"theme":            s.themes[themeIndex].Name,
		"nerdfont":         []string{"auto", "never", "always"}[max(currentKindIndex(s.NerdFont), 0)],
		"scrollbars":       s.Scrollbars.IsChecked(),
		"default_priority": priorities,
		"search":           map[string]any{"sort": sortField, "group": groupField, "limit": limit},
		"agents":           agents,
		"keys":             keys,
	}, nil
}

func changedValues(current, initial map[string]any) map[string]any {
	changed := map[string]any{}
	for key, value := range current {
		currentMap, currentIsMap := value.(map[string]any)
		initialMap, initialIsMap := initial[key].(map[string]any)
		if currentIsMap && initialIsMap {
			if nested := changedValues(currentMap, initialMap); len(nested) > 0 {
				changed[key] = nested
			}
			continue
		}
		if !reflect.DeepEqual(value, initial[key]) {
			changed[key] = value
		}
	}
	return changed
}

func (s *SettingsScreen) Reset() error {
	index, _ := s.ResetKey.GetCurrentOption()
	keys := []string{"theme", "nerdfont", "scrollbars", "default_priority", "search.sort", "search.group", "search.limit", "agents", "keys"}
	if index < 0 || index >= len(keys) {
		return nil
	}
	if err := config.ResetProjectOverride(s.app.Service.Root(), keys[index]); err != nil {
		return err
	}
	return s.reload()
}

func (s *SettingsScreen) reload() error {
	return s.reloadWithMessage("Settings saved")
}

func (s *SettingsScreen) reloadWithMessage(message string) error {
	options := s.app.configOptions
	options.ProjectRoot = s.app.Service.Root()
	loaded, err := s.app.loadConfig(options)
	if err != nil {
		return err
	}
	s.app.Config = loaded
	if err := s.app.applyConfiguredKeys(); err != nil {
		return err
	}
	s.app.ApplyPreferences()
	s.selectTheme(s.app.Config.String("theme"))
	s.SearchLimit.SetText(strconv.Itoa(s.app.configInt("search.limit")))
	for _, kind := range defaultPriorityKinds {
		key := "default_priority." + string(kind)
		s.DefaultPriorities[kind].SetText(strconv.Itoa(s.app.configInt(key)))
	}
	s.refreshSources()
	s.initial, err = s.values()
	if err != nil {
		return err
	}
	s.app.Status.SetText(message)
	return nil
}

func (s *SettingsScreen) refreshSources() {
	keys := []string{"theme", "nerdfont", "scrollbars", "search.sort", "search.group", "search.limit"}
	for _, kind := range defaultPriorityKinds {
		keys = append(keys, "default_priority."+string(kind))
	}
	keys = append(keys, "agents", "keys")
	var text strings.Builder
	for _, key := range keys {
		value, _ := s.app.Config.Value(key)
		fmt.Fprintf(&text, "%s\n  value: %v\n  source: %s\n", key, value, s.app.Config.Source(key))
	}
	s.Sources.SetText(text.String())
}

func (s *SettingsScreen) selectTheme(name string) {
	for index, available := range s.themes {
		if available.Name == name {
			s.Theme.SetCurrentOption(index)
			return
		}
	}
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
