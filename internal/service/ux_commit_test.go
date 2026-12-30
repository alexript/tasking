package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
	"github.com/alexript/tasking/internal/ux"
)

func TestUXResourceWritesCommitOnlyManagedProjectFiles(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	resources := []UXResourceInput{
		{Path: ".tasking/ux/personas/newcomer.yaml", Content: []byte("id: newcomer\nversion: 1\nname: Newcomer\n")},
		{Path: ".tasking/ux/scenarios/explore.yaml", Content: []byte(scenarioTestYAML)},
		{Path: ".agents/skills/ux-researcher/SKILL.md", Content: []byte("# UX researcher\n")},
	}
	if err := service.WriteUXResources(t.Context(), resources); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 1)
	request := fake.Requests()[0]
	if request.Operation != "ux.update" || len(request.Changes) != 3 {
		t.Fatalf("UX commit = %#v", request)
	}
	for _, input := range resources {
		content, err := os.ReadFile(filepath.Join(service.Root(), filepath.FromSlash(input.Path)))
		if err != nil || !bytes.Equal(content, input.Content) {
			t.Fatalf("resource %s = %q, %v", input.Path, content, err)
		}
	}
	if err := service.WriteUXResources(t.Context(), resources); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 1)

	for _, invalid := range []string{
		"../outside.md", ".tasking/ux/runs/report.json", ".agents/skills/other/SKILL.md", "/tmp/persona.yaml",
	} {
		if err := service.WriteUXResources(t.Context(), []UXResourceInput{{Path: invalid, Content: []byte("invalid")}}); err == nil {
			t.Fatalf("unmanaged path %q was accepted", invalid)
		}
	}
	assertCommitCount(t, fake, 1)
	if _, err := ux.NewStore(service.Root()).Save(testUXCommitReport("RPT-XDG-ONLY")); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 1)
}

func TestUXBaselineCommitGroupsArtifactsAndSkipsNoOp(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	report := testUXCommitReport("RPT-BASELINE-COMMIT")
	report.InitialSnapshot = &ux.UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "initial"}
	report.FinalSnapshot = &ux.UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "final"}
	if _, err := ux.NewStore(service.Root()).Save(report); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 0)

	paths, err := service.SaveUXBaseline(t.Context(), "main", report.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 0, "ux.save_baseline")
	request := fake.Requests()[0]
	if len(request.Changes) != 2 {
		t.Fatalf("baseline changes = %#v", request.Changes)
	}
	for _, change := range request.Changes {
		if strings.Contains(change.Path, "ux/runs") || strings.Contains(change.Path, "screens/") {
			t.Fatalf("baseline commit includes run evidence: %#v", change)
		}
		var expected string
		switch change.Path {
		case ".tasking/ux/baselines/main.json":
			expected = paths.JSON
		case ".tasking/ux/baselines/main.md":
			expected = paths.Markdown
		default:
			t.Fatalf("unexpected baseline path %q", change.Path)
		}
		content, err := os.ReadFile(expected)
		if err != nil || !bytes.Equal(content, change.Content) {
			t.Fatalf("committed %s differs from disk: %v", change.Path, err)
		}
	}
	if _, err := service.SaveUXBaseline(t.Context(), "main", report.ID, false); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 1)

	if _, err := service.SaveUXBaseline(t.Context(), "full", report.ID, true); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 2)
	full := fake.Requests()[1]
	if full.Operation != "ux.save_baseline" || len(full.Changes) != 2 || !bytes.Contains(full.Changes[0].Content, []byte(`"initial_snapshot"`)) {
		t.Fatalf("snapshot baseline commit = %#v", full)
	}
}

func TestUXBaselineGitFailureKeepsSelectedProjectFiles(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	base := newTestService(t)
	failure := errors.New("commit failed")
	fake := &testutil.FakeCommitter{Err: failure}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	report := testUXCommitReport("RPT-BASELINE-FAILURE")
	if _, err := ux.NewStore(service.Root()).Save(report); err != nil {
		t.Fatal(err)
	}
	paths, err := service.SaveUXBaseline(t.Context(), "main", report.ID, false)
	if !errors.Is(err, ErrGitCommit) || !errors.Is(err, failure) {
		t.Fatalf("SaveUXBaseline() error = %v", err)
	}
	for _, name := range []string{paths.JSON, paths.Markdown} {
		if _, err := os.Stat(name); err != nil {
			t.Fatalf("baseline resource missing after Git failure: %v", err)
		}
	}
}

func TestUXResourceBatchPreflightsAllVersions(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	resources := []UXResourceInput{
		{Path: ".tasking/ux/personas/first.yaml", Content: []byte("first")},
		{Path: ".tasking/ux/personas/second.yaml", Content: []byte("second")},
	}
	if err := service.WriteUXResources(t.Context(), resources); err != nil {
		t.Fatal(err)
	}
	firstPath := filepath.Join(service.Root(), storage.ProjectDirName, storage.UXDirName, storage.PersonasDirName, "first.yaml")
	secondPath := filepath.Join(service.Root(), storage.ProjectDirName, storage.UXDirName, storage.PersonasDirName, "second.yaml")
	firstVersion, _ := storage.FileVersion(firstPath)
	secondVersion, _ := storage.FileVersion(secondPath)
	if err := os.WriteFile(secondPath, []byte("external"), 0o644); err != nil {
		t.Fatal(err)
	}
	err = service.WriteUXResources(t.Context(), []UXResourceInput{
		{Path: resources[0].Path, Content: []byte("updated"), ExpectedVersion: &firstVersion},
		{Path: resources[1].Path, Content: []byte("updated"), ExpectedVersion: &secondVersion},
	})
	if !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("batch error = %v", err)
	}
	content, _ := os.ReadFile(firstPath)
	if string(content) != "first" {
		t.Fatalf("first resource changed during failed preflight: %q", content)
	}
	assertCommitCount(t, fake, 1)
}

func TestUXBaselineRetryCommitsPreviouslyWrittenArtifact(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	report := testUXCommitReport("RPT-BASELINE-RETRY")
	store := ux.NewStore(service.Root())
	if _, err := store.Save(report); err != nil {
		t.Fatal(err)
	}
	paths, err := service.SaveUXBaseline(t.Context(), "main", report.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	report.Summary = "Recovered summary"
	if _, err := store.Save(report); err != nil {
		t.Fatal(err)
	}
	stored, err := store.Load(report.ID)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(ux.Baseline{Name: "main", SourceReportID: report.ID, Report: stored.Canonical()}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := storage.WriteFileAtomic(paths.JSON, append(data, '\n'), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveUXBaseline(t.Context(), "main", report.ID, false); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 2)
	if changes := fake.Requests()[1].Changes; len(changes) != 2 {
		t.Fatalf("retry omitted previously written baseline artifact: %#v", changes)
	}
}

func TestUXWritesRejectSymlinkedManagedRootsWithoutGit(t *testing.T) {
	for _, kind := range []string{"personas", "baselines"} {
		t.Run(kind, func(t *testing.T) {
			t.Setenv("XDG_STATE_HOME", t.TempDir())
			service := newTestService(t)
			uxRoot := filepath.Join(service.Root(), storage.ProjectDirName, storage.UXDirName)
			if err := os.MkdirAll(uxRoot, 0o755); err != nil {
				t.Fatal(err)
			}
			outside := t.TempDir()
			if err := os.Symlink(outside, filepath.Join(uxRoot, kind)); err != nil {
				t.Skipf("symlinks are unavailable: %v", err)
			}
			var err error
			var escaped string
			if kind == "personas" {
				escaped = "newcomer.yaml"
				err = service.WriteUXResources(t.Context(), []UXResourceInput{{
					Path: ".tasking/ux/personas/newcomer.yaml", Content: []byte("id: newcomer\n"),
				}})
			} else {
				escaped = "main.json"
				report := testUXCommitReport("RPT-SYMLINK-BASELINE")
				if _, saveErr := ux.NewStore(service.Root()).Save(report); saveErr != nil {
					t.Fatal(saveErr)
				}
				_, err = service.SaveUXBaseline(t.Context(), "main", report.ID, false)
			}
			if err == nil {
				t.Fatal("symlinked managed root was accepted")
			}
			if _, statErr := os.Stat(filepath.Join(outside, escaped)); !os.IsNotExist(statErr) {
				t.Fatalf("managed write escaped project root: %v", statErr)
			}
		})
	}
}

func testUXCommitReport(id string) ux.Report {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	return ux.Report{
		ID: id, ReportVersion: ux.CurrentReportVersion, PersonaID: "newcomer", ScenarioID: "scenario",
		ScenarioVersion: ux.CurrentScenarioVersion, FixtureVersion: ux.CurrentFixtureVersion, RulesVersion: ux.CurrentRulesVersion,
		StartedAt: now, FinishedAt: now, Summary: "Summary", GoalAchieved: true, EndReason: "finished",
		Steps: []ux.Step{}, Findings: []ux.Finding{}, Evidence: []ux.Evidence{{ID: "action-log", Kind: "steps"}},
		Events: []ux.ServiceEvent{}, Criteria: []ux.CriterionResult{},
	}
}
