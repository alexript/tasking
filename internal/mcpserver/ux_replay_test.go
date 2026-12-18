package mcpserver_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

func TestUXReplayProtocolAndCompatibility(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	writeUXDefinition(t, filepath.Join(root, ".tasking", "ux", "personas", "newcomer.yaml"), "id: newcomer\nversion: 1\nname: Newcomer\n")
	scenarioPath := filepath.Join(root, ".tasking", "ux", "scenarios", "replay.yaml")
	scenario := `id: replay
version: 1
goal: Replay a form action
max_steps: 4
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Fixture epic
success_criteria:
  - id: tree_available
    description: The tree is visible
    control_id: main.entities
`
	writeUXDefinition(t, scenarioPath, scenario)
	session := connectTestServer(t, root)
	defer session.Close()
	var started mcpserver.UXStartOutput
	callTestTool(t, session, "tasking_ux_start", map[string]any{"persona_id": "newcomer", "scenario_id": "replay", "width": 80, "height": 24}, &started)
	var action mcpserver.UXActionOutput
	callTestTool(t, session, "tasking_ux_action", map[string]any{
		"session_id": started.SessionID, "expectation": "Open the form", "key": map[string]any{"key": "Insert"},
	}, &action)
	var baseline mcpserver.UXFinishOutput
	callTestTool(t, session, "tasking_ux_finish", map[string]any{
		"session_id": started.SessionID, "summary": "Baseline", "goal_achieved": false,
	}, &baseline)
	baselineData, err := os.ReadFile(baseline.Paths.ReportJSON)
	if err != nil {
		t.Fatal(err)
	}

	var replayed mcpserver.UXReplayOutput
	callTestTool(t, session, "tasking_ux_replay", map[string]any{"report_id": baseline.ReportID}, &replayed)
	if replayed.ReportID == baseline.ReportID || replayed.ReplayOfReportID != baseline.ReportID || replayed.Steps != 1 || len(replayed.Criteria) != 1 || !replayed.Criteria[0].Same {
		t.Fatalf("replay = %#v", replayed)
	}
	current, err := ux.NewStore(root).Load(replayed.ReportID)
	if err != nil || current.ReplayOfReportID != baseline.ReportID || len(current.Steps) != 1 || current.Steps[0].Action.Key == nil {
		t.Fatalf("replayed report = %#v, %v", current, err)
	}
	afterReplay, _ := os.ReadFile(baseline.Paths.ReportJSON)
	if !bytes.Equal(baselineData, afterReplay) {
		t.Fatal("replay changed the baseline report")
	}

	writeUXDefinition(t, scenarioPath, strings.Replace(scenario, "version: 1", "version: 2", 1))
	incompatible := callRawTool(t, session, "tasking_ux_replay", map[string]any{"report_id": baseline.ReportID})
	assertToolError(t, incompatible, "invalid_argument", "")
	writeUXDefinition(t, scenarioPath, scenario)

	corruptReport, err := ux.NewStore(root).Load(baseline.ReportID)
	if err != nil {
		t.Fatal(err)
	}
	corruptReport.ID = "RPT-CORRUPT"
	paths, err := ux.NewStore(root).Save(corruptReport)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(paths.ReportJSON)
	if err != nil {
		t.Fatal(err)
	}
	var changed ux.Report
	if err := json.Unmarshal(data, &changed); err != nil {
		t.Fatal(err)
	}
	changed.Steps[0].Action.Key.Key = "UnknownKey"
	data, _ = json.MarshalIndent(changed, "", "  ")
	data = append(data, '\n')
	if err := os.WriteFile(paths.ReportJSON, data, 0o644); err != nil {
		t.Fatal(err)
	}
	markdown, err := os.ReadFile(paths.ReportMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	markdown = bytes.Replace(markdown, []byte("key `Insert`"), []byte("key `UnknownKey`"), 1)
	if err := os.WriteFile(paths.ReportMarkdown, markdown, 0o644); err != nil {
		t.Fatal(err)
	}
	stepData, _ := json.Marshal(changed.Steps[0])
	stepData = append(stepData, '\n')
	digest := sha256.Sum256(stepData)
	for index := range changed.Evidence {
		if changed.Evidence[index].ID == "action-log" {
			changed.Evidence[index].SHA256 = fmt.Sprintf("%x", digest)
		}
	}
	data, _ = json.MarshalIndent(changed, "", "  ")
	data = append(data, '\n')
	if err := os.WriteFile(paths.ReportJSON, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.StepsJSONL, stepData, 0o644); err != nil {
		t.Fatal(err)
	}
	corrupted := callRawTool(t, session, "tasking_ux_replay", map[string]any{"report_id": corruptReport.ID})
	assertToolError(t, corrupted, "tui_failure", "")
	verified, err := service.Open(root)
	if err != nil || len(verified.Entities()) != 0 {
		t.Fatalf("source project changed: %v", err)
	}
}
