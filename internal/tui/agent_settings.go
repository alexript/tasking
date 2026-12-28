package tui

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"gopkg.in/yaml.v3"
)

var agentEnvironmentKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type AgentEditorScreen struct {
	app           *App
	settings      *SettingsScreen
	Layout        *tview.Flex
	Form          *focusedForm
	name          *tview.InputField
	command       *tview.InputField
	args          *scrollableTextArea
	cwd           *tview.InputField
	env           *scrollableTextArea
	allowRead     *tview.Checkbox
	allowWrite    *tview.Checkbox
	allowTerminal *tview.Checkbox
	original      string
}

func (s *SettingsScreen) agentConfigs() (map[string]acpclient.AgentConfig, error) {
	raw := map[string]any{}
	if err := yaml.Unmarshal([]byte(s.Agents.GetText()), &raw); err != nil {
		return nil, err
	}
	cfg := config.Default()
	cfg.Values["agents"] = raw
	return acpclient.AgentsFromConfig(cfg)
}

func (s *SettingsScreen) refreshAgents() {
	configs, err := s.agentConfigs()
	if err != nil {
		configs = map[string]acpclient.AgentConfig{}
	}
	s.agentNames = make([]string, 0, len(configs))
	for name := range configs {
		s.agentNames = append(s.agentNames, name)
	}
	sort.Strings(s.agentNames)
	options := []string{l10n.Tr("tui.add_agent")}
	for _, name := range s.agentNames {
		agent := configs[name]
		options = append(options, fmt.Sprintf("%s · %s · %s", tview.Escape(name), tview.Escape(agent.Command), s.app.Config.Source("agents."+name)))
	}
	s.AgentsList.SetOptions(options, func(_ string, index int) {
		if s.refreshingAgents {
			return
		}
		if index == 0 {
			s.showAgentEditor("", acpclient.AgentConfig{})
			return
		}
		if index > 0 && index <= len(s.agentNames) {
			s.showAgentEditor(s.agentNames[index-1], acpclient.AgentConfig{})
		}
	})
	s.refreshingAgents = true
	s.AgentsList.SetCurrentOption(0)
	s.refreshingAgents = false
}

func (s *SettingsScreen) showAgentEditor(name string, agent acpclient.AgentConfig) *AgentEditorScreen {
	if name != "" {
		if configs, err := s.agentConfigs(); err == nil {
			agent = configs[name]
		}
	}
	editor := &AgentEditorScreen{
		app: s.app, settings: s, Layout: tview.NewFlex().SetDirection(tview.FlexRow), Form: newFocusedForm(s.app),
		name: tview.NewInputField(), command: tview.NewInputField(), args: newScrollableTextArea(s.app), cwd: tview.NewInputField(), env: newScrollableTextArea(s.app),
		allowRead: tview.NewCheckbox(), allowWrite: tview.NewCheckbox(), allowTerminal: tview.NewCheckbox(), original: name,
	}
	editor.name.SetLabel(l10n.Tr("tui.agent_name")).SetText(agent.Name)
	editor.command.SetLabel(l10n.Tr("tui.agent_command")).SetText(agent.Command)
	editor.args.SetLabel(l10n.Tr("tui.agent_args")).SetText(strings.Join(agent.Args, "\n"), false)
	editor.cwd.SetLabel(l10n.Tr("tui.agent_cwd")).SetText(agent.WorkingDir)
	editor.env.SetLabel(l10n.Tr("tui.agent_env"))
	environment := make([]string, 0, len(agent.Env))
	for key, value := range agent.Env {
		environment = append(environment, key+"="+value)
	}
	sort.Strings(environment)
	editor.env.SetText(strings.Join(environment, "\n"), false)
	editor.allowRead.SetLabel(l10n.Tr("tui.agent_allow_read")).SetChecked(agent.AllowRead)
	editor.allowWrite.SetLabel(l10n.Tr("tui.agent_allow_write")).SetChecked(agent.AllowWrite)
	editor.allowTerminal.SetLabel(l10n.Tr("tui.agent_allow_terminal")).SetChecked(agent.AllowTerminal)
	for _, item := range []tview.FormItem{editor.name, editor.command, editor.args, editor.cwd, editor.env, editor.allowRead, editor.allowWrite, editor.allowTerminal} {
		editor.Form.AddFormItem(item)
	}
	editor.Form.SetItemPadding(0)
	editor.Form.AddButton(l10n.Tr("tui.save"), func() { editor.apply(false) }).
		AddButton(l10n.Tr("tui.duplicate"), func() { editor.apply(true) }).
		AddButton(l10n.Tr("tui.delete"), editor.remove).
		AddButton(l10n.Tr("tui.cancel"), editor.Close)
	editor.Form.SetBorder(true).SetTitle(l10n.Tr("tui.add_agent"))
	if name != "" {
		editor.Form.SetTitle(l10n.Tr("tui.agent_named_title", name))
	}
	editor.Layout.AddItem(editor.Form, 0, 1, true)
	editor.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			editor.Close()
			return nil
		}
		return event
	})
	s.agentEditor = editor
	s.app.Pages.AddAndSwitchToPage("agent-editor", editor.Layout, true)
	s.app.Application.SetFocus(editor.name)
	return editor
}

func (s *AgentEditorScreen) value() (string, acpclient.AgentConfig, tview.Primitive, error) {
	name := strings.TrimSpace(s.name.GetText())
	if name == "" {
		return "", acpclient.AgentConfig{}, s.name, fmt.Errorf("%s", l10n.Tr("error.agent_name_required"))
	}
	agent := acpclient.AgentConfig{
		Name: name, Command: strings.TrimSpace(s.command.GetText()), WorkingDir: strings.TrimSpace(s.cwd.GetText()), Env: map[string]string{},
		AllowRead: s.allowRead.IsChecked(), AllowWrite: s.allowWrite.IsChecked(), AllowTerminal: s.allowTerminal.IsChecked(),
	}
	if agent.Command == "" {
		return "", acpclient.AgentConfig{}, s.command, fmt.Errorf("%s", l10n.Tr("error.agent_command_required"))
	}
	for _, argument := range strings.Split(strings.ReplaceAll(s.args.GetText(), "\r\n", "\n"), "\n") {
		if argument = strings.TrimSpace(argument); argument != "" {
			agent.Args = append(agent.Args, argument)
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(s.env.GetText(), "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !found || !agentEnvironmentKey.MatchString(key) {
			return "", acpclient.AgentConfig{}, s.env, fmt.Errorf("%s", l10n.Tr("error.agent_env_format"))
		}
		if _, exists := agent.Env[key]; exists {
			return "", acpclient.AgentConfig{}, s.env, fmt.Errorf("%s", l10n.Tr("error.agent_env_duplicate", key))
		}
		agent.Env[key] = value
	}
	return name, agent, nil, nil
}

func (s *AgentEditorScreen) apply(duplicate bool) {
	name, agent, field, err := s.value()
	if err != nil {
		s.fail(field, err)
		return
	}
	configs, err := s.settings.agentConfigs()
	if err != nil {
		s.fail(s.env, err)
		return
	}
	if _, exists := configs[name]; exists && (duplicate || name != s.original) {
		s.fail(s.name, fmt.Errorf("%s", l10n.Tr("error.agent_duplicate", name)))
		return
	}
	if scope, _ := s.settings.Scope.GetCurrentOption(); scope == 1 {
		if err := config.ValidateProjectValues(map[string]any{"schema_version": 1, "agents": map[string]any{name: agentConfigValues(agent)}}); err != nil {
			s.fail(s.env, err)
			return
		}
	}
	if !duplicate && s.original != "" && s.original != name {
		delete(configs, s.original)
	}
	configs[name] = agent
	raw := map[string]any{}
	for key, value := range configs {
		raw[key] = agentConfigValues(value)
	}
	data, err := yaml.Marshal(raw)
	if err != nil {
		s.fail(s.name, err)
		return
	}
	s.settings.Agents.SetText(string(data), false)
	s.settings.refreshAgents()
	s.Close()
}

func (s *AgentEditorScreen) remove() {
	if s.original == "" {
		s.Close()
		return
	}
	configs, err := s.settings.agentConfigs()
	if err != nil {
		s.fail(s.name, err)
		return
	}
	delete(configs, s.original)
	raw := map[string]any{}
	for key, value := range configs {
		raw[key] = agentConfigValues(value)
	}
	data, _ := yaml.Marshal(raw)
	s.settings.Agents.SetText(string(data), false)
	s.settings.refreshAgents()
	s.Close()
}

func (s *AgentEditorScreen) fail(field tview.Primitive, err error) {
	s.app.Application.SetFocus(field)
	s.app.setError(err)
}

func (s *AgentEditorScreen) Close() {
	s.settings.agentEditor = nil
	s.app.Pages.RemovePage("agent-editor")
	s.app.Pages.SwitchToPage("settings")
	s.app.Application.SetFocus(s.settings.AgentsList)
}

func agentConfigValues(agent acpclient.AgentConfig) map[string]any {
	environment := map[string]any{}
	for key, value := range agent.Env {
		environment[key] = value
	}
	return map[string]any{
		"command": agent.Command, "args": agent.Args, "cwd": agent.WorkingDir, "env": environment,
		"allow_read": agent.AllowRead, "allow_write": agent.AllowWrite, "allow_terminal": agent.AllowTerminal,
	}
}
