package mcpserver_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type pinnedSessionDriver struct {
	closed atomic.Int32
}

func (d *pinnedSessionDriver) Perform(context.Context, ux.Action) error { return nil }
func (d *pinnedSessionDriver) Snapshot(context.Context) (ux.UXSnapshot, error) {
	return ux.UXSnapshot{Page: "main", Width: 80, Height: 24}, nil
}
func (d *pinnedSessionDriver) Close(context.Context) error {
	d.closed.Add(1)
	return nil
}

type capturedSession struct {
	scenario ux.Scenario
	persona  ux.Persona
	driver   *pinnedSessionDriver
}

type capturingFactory struct {
	mu       sync.Mutex
	sessions []capturedSession
}

func (f *capturingFactory) create(_ context.Context, scenario ux.Scenario, persona ux.Persona, _ ux.SessionOptions) (ux.SessionDriver, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	driver := &pinnedSessionDriver{}
	f.sessions = append(f.sessions, capturedSession{scenario: scenario, persona: persona, driver: driver})
	return driver, nil
}

func (f *capturingFactory) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sessions)
}

func (f *capturingFactory) last() capturedSession {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sessions[len(f.sessions)-1]
}

func connectServerWithFactory(t *testing.T, entityService *service.Service, factory *capturingFactory) (*mcpserver.Server, *mcp.ClientSession) {
	t.Helper()
	server := mcpserver.NewWithConfig(entityService, "dev", nil)
	server.UXSessions = ux.NewSessionManager(factory.create)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	serverSession, err := server.MCP.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "ux-version-test-client", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	return server, session
}

const uxVersionScenarioV1 = `id: create
version: 1
goal: Original goal
max_steps: 8
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Fixture epic
    - id: story
      kind: story
      title: Fixture story
      parent_id: epic
success_criteria:
  - id: created
    description: The created task is visible
    expected: Created through MCP
`

const uxVersionScenarioV1Edited = `id: create
version: 1
goal: Updated goal
max_steps: 8
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Fixture epic
    - id: story
      kind: story
      title: Fixture story
      parent_id: epic
success_criteria:
  - id: created
    description: The created task is visible
    expected: Created through MCP
  - id: visible
    description: The story stays visible
    expected: Fixture story
`

func TestUXSessionDefinitionsPinnedWhileEditorsWrite(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	writeUXDefinition(t, filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.PersonasDirName, "newcomer.yaml"), "id: newcomer\nversion: 1\nname: Newcomer\n")
	writeUXDefinition(t, filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName, "create.yaml"), uxVersionScenarioV1)
	if err := os.MkdirAll(filepath.Join(root, ".agents", "skills", "ux-researcher"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".agents", "skills", "ux-researcher", "SKILL.md"), []byte("Original skill instructions\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	factory := &capturingFactory{}
	server, session := connectServerWithFactory(t, entityService, factory)
	defer session.Close()

	var started mcpserver.UXStartOutput
	callTestTool(t, session, "tasking_ux_start", map[string]any{
		"persona_id": "newcomer", "scenario_id": "create", "width": 100, "height": 30,
	}, &started)
	if started.SessionID == "" || started.Goal != "Original goal" || len(started.SuccessCriteria) != 1 {
		t.Fatalf("start = %#v", started)
	}
	if factory.count() != 1 {
		t.Fatalf("factory invocations = %d", factory.count())
	}
	original := factory.last()
	if original.scenario.Goal != "Original goal" || original.scenario.Version != 1 || original.persona.Name != "Newcomer" {
		t.Fatalf("captured definitions = %#v %#v", original.scenario, original.persona)
	}

	conflict := callRawTool(t, session, "tasking_ux_start", map[string]any{
		"persona_id": "newcomer", "scenario_id": "create",
	})
	if !conflict.IsError {
		t.Fatal("second session was accepted")
	}
	var conflictError mcpserver.ErrorOutput
	if err := json.Unmarshal([]byte(conflict.Content[0].(*mcp.TextContent).Text), &conflictError); err != nil {
		t.Fatal(err)
	}
	if conflictError.Code != "session_active" || conflictError.SessionID != started.SessionID {
		t.Fatalf("conflict error = %#v", conflictError)
	}

	if err := entityService.WriteUXResources(t.Context(), []service.UXResourceInput{
		{Path: ".tasking/ux/scenarios/create.yaml", Content: []byte(uxVersionScenarioV1Edited)},
		{Path: ".tasking/ux/personas/newcomer.yaml", Content: []byte("id: newcomer\nversion: 1\nname: Renamed\n")},
		{Path: ".agents/skills/ux-researcher/SKILL.md", Content: []byte("Updated skill instructions\n")},
	}); err != nil {
		t.Fatalf("editors must not be blocked by an active session: %v", err)
	}
	updatedSkill, err := entityService.ReadUXResource(".agents/skills/ux-researcher/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if !updatedSkill.Version.Exists || string(updatedSkill.Content) != "Updated skill instructions\n" {
		t.Fatalf("new research runs must read the updated skill: %q, %v", updatedSkill.Content, err)
	}
	if factory.count() != 1 {
		t.Fatal("editing definitions touched the active session driver")
	}
	active, ok := server.UXSessions.Active()
	if !ok || active.ID != started.SessionID || active.Scenario.Goal != "Original goal" || len(active.Scenario.SuccessCriteria) != 1 {
		t.Fatalf("active session drifted with edited definitions: %#v", active)
	}

	var action mcpserver.UXActionOutput
	callTestTool(t, session, "tasking_ux_action", map[string]any{
		"session_id": started.SessionID, "expectation": "Select the fixture story", "key": map[string]any{"key": "Down"},
	}, &action)
	if action.Number != 1 {
		t.Fatalf("action = %#v", action)
	}

	var finished mcpserver.UXFinishOutput
	callTestTool(t, session, "tasking_ux_finish", map[string]any{
		"session_id": started.SessionID, "summary": "Original definitions used", "goal_achieved": true,
	}, &finished)
	if finished.EndReason != "finished" || original.driver.closed.Load() != 1 {
		t.Fatalf("finish = %#v, closed = %d", finished, original.driver.closed.Load())
	}
	report, err := ux.NewStore(root).Load(finished.ReportID)
	if err != nil {
		t.Fatal(err)
	}
	if report.ScenarioVersion != 1 || len(report.Criteria) != 1 {
		t.Fatalf("report must keep the original pinned scenario: version=%d criteria=%d", report.ScenarioVersion, len(report.Criteria))
	}

	var restarted mcpserver.UXStartOutput
	callTestTool(t, session, "tasking_ux_start", map[string]any{
		"persona_id": "newcomer", "scenario_id": "create",
	}, &restarted)
	if restarted.SessionID == started.SessionID || restarted.Goal != "Updated goal" || len(restarted.SuccessCriteria) != 2 {
		t.Fatalf("new session = %#v", restarted)
	}
	if factory.count() != 2 {
		t.Fatalf("factory invocations = %d", factory.count())
	}
	updated := factory.last()
	if updated.scenario.Goal != "Updated goal" || updated.persona.Name != "Renamed" {
		t.Fatalf("new session definitions = %#v %#v", updated.scenario, updated.persona)
	}
	if _, err := server.UXSessions.Finish(t.Context(), restarted.SessionID); err != nil {
		t.Fatal(err)
	}

	after, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if entities := len(after.Entities()); entities != 0 {
		t.Fatalf("source project changed: %d entities", entities)
	}
	issues, err := after.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("source project issues: %#v, %v", issues, err)
	}
	content, err := os.ReadFile(filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName, "create.yaml"))
	if err != nil || string(content) != uxVersionScenarioV1Edited {
		t.Fatalf("scenario file damaged: %q, %v", content, err)
	}
	skill, err := os.ReadFile(filepath.Join(root, ".agents", "skills", "ux-researcher", "SKILL.md"))
	if err != nil || string(skill) != "Updated skill instructions\n" {
		t.Fatalf("skill file damaged: %q, %v", skill, err)
	}
}
