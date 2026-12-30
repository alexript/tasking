package mcpserver_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/buildinfo"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// staleGitProject initializes a project storage and commits it so the server
// can compare the binary commit against a real git HEAD.
func staleGitProject(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	repository, err := gogit.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := repository.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "seed.txt"), []byte("seed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("seed.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Commit("seed", &gogit.CommitOptions{Author: &object.Signature{Name: "test", Email: "test@example.com"}}); err != nil {
		t.Fatal(err)
	}
	return root
}

func useMismatchedBinaryCommit(t *testing.T) {
	t.Helper()
	original := buildinfo.Commit
	t.Cleanup(func() { buildinfo.Commit = original })
	buildinfo.Commit = "0ddf00d0ddf00d0ddf00d0ddf00d0ddf00d00000"
}

func TestUXSaveBaselineRejectsStaleServerWithoutConfirmation(t *testing.T) {
	root := staleGitProject(t)
	report := uxCreateReport("RPT-STALE-SAVE", nil)
	report.GoalAchieved = true
	report.InitialSnapshot = &ux.UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "initial"}
	report.FinalSnapshot = &ux.UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "final"}
	if _, err := ux.NewStore(root).Save(report); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	useMismatchedBinaryCommit(t)

	rejected := callRawTool(t, session, "tasking_ux_save_baseline", map[string]any{"report_id": report.ID, "name": "stale-guard"})
	assertToolError(t, rejected, "invalid_argument", "")
	var structured mcpserver.ErrorOutput
	if err := json.Unmarshal([]byte(rejected.Content[0].(*mcp.TextContent).Text), &structured); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(structured.Message, "allow_stale_server=true") || !strings.Contains(structured.Message, "stale") {
		t.Fatalf("stale rejection message = %q", structured.Message)
	}
	if _, err := os.Stat(filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, "stale-guard.json")); !os.IsNotExist(err) {
		t.Fatalf("stale baseline was written: %v", err)
	}

	var saved mcpserver.UXSaveBaselineOutput
	callTestTool(t, session, "tasking_ux_save_baseline", map[string]any{
		"report_id": report.ID, "name": "stale-guard", "allow_stale_server": true,
	}, &saved)
	if !saved.ServerStale || saved.Warning == "" {
		t.Fatalf("confirmed stale save output = %#v", saved)
	}
	if _, err := os.Stat(saved.Paths.JSON); err != nil {
		t.Fatalf("confirmed stale save did not write the baseline: %v", err)
	}
}

func TestUXReplayWarnsAboutStaleServer(t *testing.T) {
	root := staleGitProject(t)
	writeUXDefinition(t, filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.PersonasDirName, "newcomer.yaml"), "id: newcomer\nversion: 1\nname: Newcomer\n")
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
	writeUXDefinition(t, filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName, "replay.yaml"), scenario)
	session := connectTestServer(t, root)
	defer session.Close()
	useMismatchedBinaryCommit(t)

	var started mcpserver.UXStartOutput
	callTestTool(t, session, "tasking_ux_start", map[string]any{"persona_id": "newcomer", "scenario_id": "replay", "width": 80, "height": 24}, &started)
	callTestTool(t, session, "tasking_ux_action", map[string]any{
		"session_id": started.SessionID, "expectation": "Open the form", "key": map[string]any{"key": "Insert"},
	}, &mcpserver.UXActionOutput{})
	var finished mcpserver.UXFinishOutput
	callTestTool(t, session, "tasking_ux_finish", map[string]any{
		"session_id": started.SessionID, "summary": "Baseline", "goal_achieved": false,
	}, &finished)

	var replayed mcpserver.UXReplayOutput
	callTestTool(t, session, "tasking_ux_replay", map[string]any{"report_id": finished.ReportID}, &replayed)
	if !replayed.ServerStale || !strings.Contains(replayed.Warning, "stale") {
		t.Fatalf("stale replay output = %#v", replayed)
	}
}
