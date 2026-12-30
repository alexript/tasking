package mcpserver_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPUxSessionConfigIsolatedFromServerConfig(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	t.Setenv("NERDFONT", "1")
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	uxDir := filepath.Join(root, storage.ProjectDirName, storage.UXDirName)
	writeUXDefinition(t, filepath.Join(uxDir, storage.PersonasDirName, "newcomer.yaml"), "id: newcomer\nversion: 1\nname: Newcomer\n")
	baseScenario := `id: %s
version: 1
goal: Inspect starting configuration
max_steps: 10
fixture:
  version: 1
%s  entities:
    - id: epic
      kind: epic
      title: Config epic
success_criteria:
  - id: main_visible
    description: Main tree is visible
    control_id: main.entities
`
	writeUXDefinition(t, filepath.Join(uxDir, storage.ScenariosDirName, "plain.yaml"), fmt.Sprintf(baseScenario, "plain", ""))
	fixtureLayer := "  configuration:\n    user: |\n      theme: dark\n      nerdfont: always\n      default_priority:\n        bug: 10\n"
	writeUXDefinition(t, filepath.Join(uxDir, storage.ScenariosDirName, "layered.yaml"), fmt.Sprintf(baseScenario, "layered", fixtureLayer))

	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	previousLocale := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previousLocale) })
	serverCfg := config.Default()
	serverCfg.Values["theme"] = "light"
	serverCfg.Values["nerdfont"] = "always"
	serverCfg.Values["default_priority"] = map[string]any{"bug": 10}
	serverCfg.Values["scrollbars"] = false
	serverCfg.Values["locale"] = "ru-RU"
	server := mcpserver.NewWithConfig(entityService, "dev", serverCfg)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	serverSession, err := server.MCP.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	t.Cleanup(func() { _ = server.UXSessions.Shutdown(context.Background()) })
	client := mcp.NewClient(&mcp.Implementation{Name: "ux-config-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	checkSession := func(scenarioID, wantTheme, wantNerdFont string, wantIcons bool) {
		t.Helper()
		var started mcpserver.UXStartOutput
		callTestTool(t, session, "tasking_ux_start", map[string]any{
			"persona_id": "newcomer", "scenario_id": scenarioID, "locale": "en-US", "width": 120, "height": 40,
		}, &started)
		if !wantIcons {
			for _, r := range started.Snapshot.Text {
				if (r >= 0xE000 && r <= 0xF8FF) || r >= 0xF0000 {
					t.Fatalf("%s initial snapshot contains Nerd Font glyph %U despite nerdfont=never", scenarioID, r)
				}
			}
		}
		var action mcpserver.UXActionOutput
		callTestTool(t, session, "tasking_ux_action", map[string]any{
			"session_id": started.SessionID, "expectation": "Settings opens", "key": map[string]any{"key": "s"},
		}, &action)
		values := map[string]string{}
		for _, control := range action.Snapshot.Controls {
			values[control.ControlID] = control.Value
		}
		if values["settings.theme"] != wantTheme || values["settings.nerdfont"] != wantNerdFont {
			t.Fatalf("%s settings theme/nerdfont = %q/%q, want %q/%q", scenarioID, values["settings.theme"], values["settings.nerdfont"], wantTheme, wantNerdFont)
		}
		var finished mcpserver.UXFinishOutput
		callTestTool(t, session, "tasking_ux_finish", map[string]any{
			"session_id": started.SessionID, "summary": "Checked starting configuration", "goal_achieved": false,
		}, &finished)
	}

	checkSession("plain", "Tasking Default", "never", false)
	checkSession("layered", "Dark", "always", true)
}
