package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestAgentSettingsAddSaveAndRoundTrip(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 24)
	app.Layout().SetRect(0, 0, 80, 24)
	app.Layout().Draw(screen)
	app.Application.SetFocus(settings.AgentsList)
	handler := settings.AgentsList.InputHandler()
	handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(p tview.Primitive) {})
	handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(p tview.Primitive) {})
	editor := settings.agentEditor
	if editor == nil {
		t.Fatal("Add agent did not open the structured editor")
	}
	app.Layout().Draw(screen)
	if content := simulationText(screen, 80, 24); !strings.Contains(content, "Command:") || !strings.Contains(content, "Allow read") {
		t.Fatalf("agent editor is incomplete:\n%s", content)
	}
	editor.name.SetText("test")
	editor.command.SetText("agent")
	editor.args.SetText("--verbose\n--local", true)
	editor.cwd.SetText(".")
	editor.env.SetText("FOO=bar", true)
	editor.allowRead.SetChecked(true)
	editor.apply(false)
	if settings.agentEditor != nil {
		t.Fatal("valid agent editor did not close")
	}
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	agents, err := acpclient.AgentsFromConfig(app.Config)
	if err != nil {
		t.Fatal(err)
	}
	agent := agents["test"]
	if agent.Command != "agent" || len(agent.Args) != 2 || agent.WorkingDir != "." || agent.Env["FOO"] != "bar" || !agent.AllowRead {
		t.Fatalf("saved agent = %#v", agent)
	}
	settings.Close()

	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	reopenedSettings := reopened.ShowSettings()
	defer reopenedSettings.Close()
	if len(reopenedSettings.agentNames) != 1 || reopenedSettings.agentNames[0] != "test" {
		t.Fatalf("round-trip agent names = %#v", reopenedSettings.agentNames)
	}
	before := reopenedSettings.Agents.GetText()
	reopenedEditor := reopenedSettings.showAgentEditor("test", acpclient.AgentConfig{})
	if reopenedEditor.command.GetText() != "agent" || reopenedEditor.args.GetText() != "--verbose\n--local" || reopenedEditor.env.GetText() != "FOO=bar" || !reopenedEditor.allowRead.IsChecked() {
		t.Fatalf("round-trip editor did not restore the agent")
	}
	reopenedEditor.Close()
	if after := reopenedSettings.Agents.GetText(); after != before {
		t.Fatal("opening the structured editor changed existing YAML")
	}
}

func TestAgentSettingsDeleteRemovesFromUserConfigFile(t *testing.T) {
	app, _ := newTestApp(t)
	userPath := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "tasking", storage.ConfigFileName)
	if _, err := config.Save(config.ScopeUser, "", map[string]any{
		"agents": map[string]any{
			"keep": map[string]any{"command": "agent-keep"},
			"gone": map[string]any{"command": "agent-gone", "args": []string{"--run"}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	app.Config = loaded
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(120, 40)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(screen)
	settings := app.ShowSettings()
	app.Layout().Draw(screen)
	if len(settings.agentNames) != 2 {
		t.Fatalf("agent names = %#v", settings.agentNames)
	}
	editor := settings.showAgentEditor("gone", acpclient.AgentConfig{})
	if editor.command.GetText() != "agent-gone" {
		t.Fatalf("editor did not load the agent: %q", editor.command.GetText())
	}
	app.Layout().Draw(screen)
	editor.remove()
	if len(settings.agentNames) != 1 || settings.agentNames[0] != "keep" {
		t.Fatalf("agent names after delete = %#v", settings.agentNames)
	}
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	values := readProjectSettings(t, userPath)
	agents, _ := values["agents"].(map[string]any)
	if _, exists := agents["gone"]; exists {
		t.Fatalf("deleted agent survived the save: %#v", values)
	}
	if agents["keep"] == nil {
		t.Fatalf("unrelated keys were rewritten: %#v", values)
	}
	if len(settings.agentNames) != 1 || settings.agentNames[0] != "keep" {
		t.Fatalf("agent names after reload = %#v", settings.agentNames)
	}

	editor = settings.showAgentEditor("keep", acpclient.AgentConfig{})
	editor.remove()
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	values = readProjectSettings(t, userPath)
	if agents, _ := values["agents"].(map[string]any); len(agents) != 0 {
		t.Fatalf("last deleted agent survived the save: %#v", values)
	}
	if len(settings.agentNames) != 0 {
		t.Fatalf("agent names after removing the last agent = %#v", settings.agentNames)
	}
	settings.Close()

	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	reopenedSettings := reopened.ShowSettings()
	defer reopenedSettings.Close()
	if len(reopenedSettings.agentNames) != 0 {
		t.Fatalf("deleted agents survived restart: %#v", reopenedSettings.agentNames)
	}
}

func TestAgentSettingsDeleteProjectScopeKeepsUserLayer(t *testing.T) {
	app, _ := newTestApp(t)
	if _, err := config.Save(config.ScopeUser, "", map[string]any{
		"agents": map[string]any{"user-agent": map[string]any{"command": "agent-user"}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Save(config.ScopeProject, app.Service.Root(), map[string]any{
		"agents": map[string]any{"project-agent": map[string]any{"command": "agent-project"}},
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	app.Config = loaded
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(120, 40)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(screen)
	settings := app.ShowSettings()
	app.Layout().Draw(screen)
	if len(settings.agentNames) != 2 {
		t.Fatalf("agent names = %#v", settings.agentNames)
	}
	settings.Scope.SetCurrentOption(1)
	editor := settings.showAgentEditor("project-agent", acpclient.AgentConfig{})
	editor.remove()
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	projectPath := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.ConfigFileName)
	projectValues := readProjectSettings(t, projectPath)
	if projectValues["schema_version"] != 1 {
		t.Fatalf("project schema version was lost: %#v", projectValues)
	}
	projectAgents, _ := projectValues["agents"].(map[string]any)
	if _, exists := projectAgents["project-agent"]; exists {
		t.Fatalf("deleted project agent survived the save: %#v", projectValues)
	}
	userPath := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "tasking", storage.ConfigFileName)
	userValues := readProjectSettings(t, userPath)
	userAgents, _ := userValues["agents"].(map[string]any)
	if userAgents["user-agent"] == nil {
		t.Fatalf("user layer was rewritten by the project save: %#v", userValues)
	}
	if len(settings.agentNames) != 1 || settings.agentNames[0] != "user-agent" {
		t.Fatalf("agent names after reload = %#v", settings.agentNames)
	}
	settings.Close()
}

func TestAgentSettingsValidationAndActions(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	defer settings.Close()
	settings.Agents.SetText("existing:\n  command: agent\n", true)
	settings.refreshAgents()
	editor := settings.showAgentEditor("", acpclient.AgentConfig{})
	editor.name.SetText("new")
	editor.apply(false)
	if settings.agentEditor == nil || app.Application.GetFocus() != editor.command {
		t.Fatal("empty command was accepted or did not focus Command")
	}
	editor.command.SetText("agent")
	editor.name.SetText("existing")
	editor.apply(false)
	if settings.agentEditor == nil || app.Application.GetFocus() != editor.name {
		t.Fatal("duplicate agent name was accepted")
	}
	editor.name.SetText("new")
	editor.env.SetText("BROKEN", true)
	editor.apply(false)
	if settings.agentEditor == nil || app.Application.GetFocus() != editor.env {
		t.Fatal("invalid environment was accepted")
	}
	editor.env.SetText("FOO=one\nFOO=two", true)
	editor.apply(false)
	if settings.agentEditor == nil || app.Application.GetFocus() != editor.env {
		t.Fatal("duplicate environment key was accepted")
	}
	settings.Scope.SetCurrentOption(1)
	editor.env.SetText("API_TOKEN=literal", true)
	editor.apply(false)
	if settings.agentEditor == nil || app.Application.GetFocus() != editor.env {
		t.Fatal("project secret literal was accepted")
	}
	editor.env.SetText("API_TOKEN=$API_TOKEN", true)
	editor.apply(false)
	if settings.agentEditor != nil {
		t.Fatalf("environment reference was rejected: %s", app.Status.GetText(false))
	}

	editor = settings.showAgentEditor("existing", acpclient.AgentConfig{})
	editor.name.SetText("copy")
	editor.apply(true)
	configs, err := settings.agentConfigs()
	if err != nil || configs["existing"].Name == "" || configs["copy"].Name != "copy" {
		t.Fatalf("duplicate action = %#v, %v", configs, err)
	}
	editor = settings.showAgentEditor("existing", acpclient.AgentConfig{})
	editor.remove()
	configs, _ = settings.agentConfigs()
	if _, exists := configs["existing"]; exists || configs["copy"].Name != "copy" {
		t.Fatalf("delete action = %#v", configs)
	}
}
