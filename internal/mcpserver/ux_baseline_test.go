package mcpserver_test

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
	"github.com/alexript/tasking/internal/ux"
)

func TestUXBaselinePersistenceAndCompareAfterXDGCleanup(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	report := uxCreateReport("RPT-BASELINE-SAVE", []ux.Finding{uxFinding("FND-BASELINE", "high", "fp-baseline")})
	report.GoalAchieved = true
	report.InitialSnapshot = &ux.UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "initial"}
	report.FinalSnapshot = &ux.UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "final"}
	report.Steps = []ux.Step{comparisonStep(1, "Down", true)}
	report.Steps[0].StateChanges = append(report.Steps[0].StateChanges, ux.StateChange{Path: "text", Before: "/tmp/tasking-ux-123 before", After: "/tmp/tasking-ux-123 after"})
	if _, err := ux.NewStore(root).Save(report); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	var saved mcpserver.UXSaveBaselineOutput
	callTestTool(t, session, "tasking_ux_save_baseline", map[string]any{"report_id": report.ID, "name": "main"}, &saved)
	if saved.SourceReportID != report.ID || saved.CopySnapshots {
		t.Fatalf("baseline output = %#v", saved)
	}
	data, err := os.ReadFile(saved.Paths.JSON)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("tasking-ux-")) || !strings.Contains(string(data), "fp-baseline") {
		t.Fatalf("baseline contains temporary artifacts or misses findings: %s", data)
	}
	baseline, err := ux.NewBaselineStore(root).Load("main")
	if err != nil || baseline.Report.InitialSnapshot == nil || baseline.Report.FinalSnapshot != nil || baseline.Report.Steps[0].After != nil {
		t.Fatalf("default save must keep the replayable snapshots and drop the rest: %#v, %v", baseline, err)
	}
	markdown, err := os.ReadFile(saved.Paths.Markdown)
	if err != nil || !bytes.Contains(markdown, []byte("UX report RPT-BASELINE-SAVE")) {
		t.Fatalf("baseline Markdown = %q, %v", markdown, err)
	}
	callTestTool(t, session, "tasking_ux_save_baseline", map[string]any{"report_id": report.ID, "name": "main"}, &saved)
	after, _ := os.ReadFile(saved.Paths.JSON)
	if !bytes.Equal(data, after) {
		t.Fatal("unchanged baseline was rewritten with different content")
	}

	var full mcpserver.UXSaveBaselineOutput
	callTestTool(t, session, "tasking_ux_save_baseline", map[string]any{"report_id": report.ID, "name": "full", "copy_snapshots": true}, &full)
	fullBaseline, err := ux.NewBaselineStore(root).Load("full")
	if err != nil || fullBaseline.Report.InitialSnapshot == nil || fullBaseline.Report.Steps[0].After == nil {
		t.Fatalf("explicit snapshot copy = %#v, %v", fullBaseline, err)
	}

	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if _, err := ux.NewStore(root).Save(report); err != nil {
		t.Fatal(err)
	}
	var compared mcpserver.UXCompareOutput
	callTestTool(t, session, "tasking_ux_compare", map[string]any{"baseline_report_id": "main", "current_report_id": report.ID}, &compared)
	if len(compared.Unchanged) != 1 || compared.Unchanged[0].Fingerprint != "fp-baseline" || len(compared.Incompatibilities) != 0 {
		t.Fatalf("compare after XDG cleanup = %#v", compared)
	}
	invalid := callRawTool(t, session, "tasking_ux_save_baseline", map[string]any{"report_id": report.ID, "name": "../invalid"})
	assertToolError(t, invalid, "invalid_argument", "")
}

func TestUXBaselineToolCommitsThroughService(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	report := uxCreateReport("RPT-BASELINE-MCP-COMMIT", nil)
	report.GoalAchieved = true
	if _, err := ux.NewStore(root).Save(report); err != nil {
		t.Fatal(err)
	}
	fake := &testutil.FakeCommitter{}
	entityService, err := service.OpenWithCommitter(root, fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	session := connectTestServerWithService(t, entityService, config.Default())
	defer session.Close()

	var saved mcpserver.UXSaveBaselineOutput
	arguments := map[string]any{"report_id": report.ID, "name": "main"}
	callTestTool(t, session, "tasking_ux_save_baseline", arguments, &saved)
	requests := fake.Requests()
	if len(requests) != 1 || requests[0].Operation != "ux.save_baseline" || len(requests[0].Changes) != 2 {
		t.Fatalf("MCP baseline commits = %#v", requests)
	}
	callTestTool(t, session, "tasking_ux_save_baseline", arguments, &saved)
	if requests := fake.Requests(); len(requests) != 1 {
		t.Fatalf("unchanged MCP baseline created commits: %#v", requests)
	}
}

func TestUXBaselineToolClassifiesGitFailure(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	report := uxCreateReport("RPT-BASELINE-MCP-GIT-FAILURE", nil)
	report.GoalAchieved = true
	if _, err := ux.NewStore(root).Save(report); err != nil {
		t.Fatal(err)
	}
	fake := &testutil.FakeCommitter{Err: errors.New("Git objects are read-only")}
	entityService, err := service.OpenWithCommitter(root, fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	session := connectTestServerWithService(t, entityService, config.Default())
	defer session.Close()
	result := callRawTool(t, session, "tasking_ux_save_baseline", map[string]any{"report_id": report.ID, "name": "main"})
	assertToolError(t, result, "git_commit_failed", "")
}
