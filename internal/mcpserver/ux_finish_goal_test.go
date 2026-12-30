package mcpserver_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

func TestUXFinishComputesGoalFromCriteriaAndAgreesWithReplay(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	writeUXDefinition(t, filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.PersonasDirName, "newcomer.yaml"), "id: newcomer\nversion: 1\nname: Newcomer\n")
	scenarioDir := filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName)
	writeUXDefinition(t, filepath.Join(scenarioDir, "partial.yaml"), `id: partial
version: 1
goal: Partial route
max_steps: 5
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Fixture epic
success_criteria:
  - id: tree_available
    description: Tree visible
    control_id: main.entities
  - id: never_there
    description: Unreachable title
    control_id: main.details
    expected: Nonexistent title ZZZ
`)
	writeUXDefinition(t, filepath.Join(scenarioDir, "passing.yaml"), `id: passing
version: 1
goal: Passing route
max_steps: 5
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Fixture epic
success_criteria:
  - id: tree_available
    description: Tree visible
    control_id: main.entities
`)

	session := connectTestServer(t, root)
	defer session.Close()

	// Over-claiming goal_achieved=true must not produce goal_achieved=true.
	var started mcpserver.UXStartOutput
	callTestTool(t, session, "tasking_ux_start", map[string]any{"persona_id": "newcomer", "scenario_id": "partial", "locale": "en-US"}, &started)
	callTestTool(t, session, "tasking_ux_action", map[string]any{
		"session_id": started.SessionID, "expectation": "Move tree cursor", "key": map[string]any{"key": "Down"},
	}, &mcpserver.UXActionOutput{})
	var overClaim mcpserver.UXFinishOutput
	callTestTool(t, session, "tasking_ux_finish", map[string]any{
		"session_id": started.SessionID, "summary": "Over-claimed finish", "goal_achieved": true,
	}, &overClaim)
	if overClaim.GoalAchieved || overClaim.Counters.FailedCriteria != 1 || overClaim.Warning == "" {
		t.Fatalf("over-claim finish output = %+v", overClaim)
	}
	storedFailed, err := ux.NewStore(root).Load(overClaim.ReportID)
	if err != nil || storedFailed.GoalAchieved {
		t.Fatalf("stored over-claimed report = %+v err=%v", storedFailed.GoalAchieved, err)
	}
	var replayFailed mcpserver.UXReplayOutput
	callTestTool(t, session, "tasking_ux_replay", map[string]any{"report_id": overClaim.ReportID}, &replayFailed)
	if replayFailed.GoalAchieved || replayFailed.SourceGoalAchieved || replayFailed.GoalAchieved != overClaim.GoalAchieved {
		t.Fatalf("replay of over-claimed report = %+v", replayFailed)
	}

	// Passing route finished with under-claiming false still stores computed true, matching replay.
	var startedPass mcpserver.UXStartOutput
	callTestTool(t, session, "tasking_ux_start", map[string]any{"persona_id": "newcomer", "scenario_id": "passing", "locale": "en-US"}, &startedPass)
	callTestTool(t, session, "tasking_ux_action", map[string]any{
		"session_id": startedPass.SessionID, "expectation": "Move tree cursor", "key": map[string]any{"key": "Down"},
	}, &mcpserver.UXActionOutput{})
	var underClaim mcpserver.UXFinishOutput
	callTestTool(t, session, "tasking_ux_finish", map[string]any{
		"session_id": startedPass.SessionID, "summary": "Passing finish with false claim", "goal_achieved": false,
	}, &underClaim)
	if !underClaim.GoalAchieved || underClaim.Counters.FailedCriteria != 0 || underClaim.Warning == "" {
		t.Fatalf("under-claim finish output = %+v", underClaim)
	}
	var replayPass mcpserver.UXReplayOutput
	callTestTool(t, session, "tasking_ux_replay", map[string]any{"report_id": underClaim.ReportID}, &replayPass)
	if !replayPass.GoalAchieved || !replayPass.SourceGoalAchieved || replayPass.GoalAchieved != underClaim.GoalAchieved {
		t.Fatalf("replay of passing report disagrees: %+v vs %+v", replayPass, underClaim)
	}
	for _, cr := range replayPass.Criteria {
		if !cr.Same || !cr.CurrentAchieved {
			t.Fatalf("replay criterion mismatch: %+v", cr)
		}
	}
	if !strings.Contains(underClaim.Warning, "false") {
		t.Fatalf("warning does not describe claim mismatch: %q", underClaim.Warning)
	}
}
