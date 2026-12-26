package service

import (
	"errors"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/ux"
)

func seedBaselineCreateProject(t *testing.T, svc *Service) {
	t.Helper()
	if err := svc.CreateUXResource(t.Context(), ".tasking/ux/personas/newcomer.yaml", []byte("id: newcomer\nversion: 1\nname: Newcomer\n")); err != nil {
		t.Fatal(err)
	}
	seedScenario(t, svc, scenarioTestYAML)
}

func baselineCreateReport(id, endReason string) ux.Report {
	report := testUXCommitReport(id)
	report.ScenarioID = "explore"
	report.EndReason = endReason
	return report
}

func TestCreateUXBaselineSavesFilesAndRejectsReuse(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedBaselineCreateProject(t, svc)
	report := baselineCreateReport("RPT-CREATE", "finished")
	if _, err := ux.NewStore(svc.Root()).Save(report); err != nil {
		t.Fatal(err)
	}

	if svc.UXBaselineExists("main") {
		t.Fatal("baseline exists before creation")
	}
	if _, err := svc.CreateUXBaseline(t.Context(), "main", report.ID, false); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"main.json", "main.md"} {
		if _, err := os.Stat(filepath.Join(svc.Root(), storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, name)); err != nil {
			t.Fatalf("baseline %s missing: %v", name, err)
		}
	}
	if !svc.UXBaselineExists("main") {
		t.Fatal("baseline existence not reported")
	}

	var exists *UXBaselineExistsError
	if _, err := svc.CreateUXBaseline(t.Context(), "main", report.ID, false); !errors.As(err, &exists) || exists.Name != "main" {
		t.Fatalf("duplicate creation error = %v", err)
	}
	if _, err := svc.CreateUXBaseline(t.Context(), "../escape", report.ID, false); err == nil || errors.As(err, &exists) {
		t.Fatalf("unsafe name handling = %v", err)
	}
}

func TestCreateUXBaselineRejectsUnfinishedAndIncompatibleReports(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedBaselineCreateProject(t, svc)
	cancelled := baselineCreateReport("RPT-CANCELLED", "cancelled")
	if _, err := ux.NewStore(svc.Root()).Save(cancelled); err != nil {
		t.Fatal(err)
	}
	missing := baselineCreateReport("RPT-MISSING", "finished")
	missing.ScenarioID = "ghost"
	if _, err := ux.NewStore(svc.Root()).Save(missing); err != nil {
		t.Fatal(err)
	}

	var unfinished *UXReportUnfinishedError
	if _, err := svc.CreateUXBaseline(t.Context(), "cancelled", cancelled.ID, false); !errors.As(err, &unfinished) || unfinished.EndReason != "cancelled" {
		t.Fatalf("unfinished error = %v", err)
	}
	var source *UXBaselineSourceError
	if _, err := svc.CreateUXBaseline(t.Context(), "ghost", missing.ID, false); !errors.As(err, &source) {
		t.Fatalf("incompatible error = %v", err)
	}
	if !strings.Contains(source.Error(), "scenario") {
		t.Fatalf("source error = %v", source)
	}
}

func TestListUXReportsOrdersAndFlagsBrokenReports(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	if len(svc.ListUXReports()) != 0 {
		t.Fatal("empty runs store returned reports")
	}
	newest := baselineCreateReport("RPT-NEW", "finished")
	newest.StartedAt = time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	newest.FinishedAt = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	oldest := baselineCreateReport("RPT-OLD", "finished")
	oldest.StartedAt = time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	oldest.FinishedAt = time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	for _, report := range []ux.Report{oldest, newest} {
		if _, err := ux.NewStore(svc.Root()).Save(report); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(state.UXRunsDirectory(svc.Root()), "RPT-BROKEN.zip"), []byte("garbage"), 0o644); err != nil {
		t.Fatal(err)
	}
	listed := svc.ListUXReports()
	if len(listed) != 3 {
		t.Fatalf("listed = %d reports", len(listed))
	}
	if listed[0].ID != "RPT-NEW" || listed[1].ID != "RPT-OLD" {
		t.Fatalf("order = %s, %s", listed[0].ID, listed[1].ID)
	}
	if listed[2].ID != "RPT-BROKEN" || listed[2].Error == nil {
		t.Fatalf("broken entry = %#v", listed[2])
	}
}

func TestUpdateUXBaselineReplacesContentAndSkipsNoOp(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedBaselineCreateProject(t, svc)
	first := baselineCreateReport("RPT-FIRST", "finished")
	if _, err := ux.NewStore(svc.Root()).Save(first); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateUXBaseline(t.Context(), "main", first.ID, false); err != nil {
		t.Fatal(err)
	}
	jsonPath := filepath.Join(svc.Root(), storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, "main.json")
	markdownPath := filepath.Join(svc.Root(), storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, "main.md")
	beforeJSON, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}

	// the same report changes nothing and creates no commit
	result, err := svc.UpdateUXBaseline(t.Context(), "main", first.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Changed || result.PreviousID != first.ID || !result.Diff.Empty() {
		t.Fatalf("no-op update = %#v", result)
	}
	afterJSON, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(beforeJSON) != string(afterJSON) {
		t.Fatal("no-op update rewrote the JSON file")
	}

	// a different report replaces source, versions, and evidence wholesale
	second := baselineCreateReport("RPT-SECOND", "finished")
	second.ScenarioVersion = ux.CurrentScenarioVersion + 1
	if _, err := ux.NewStore(svc.Root()).Save(second); err != nil {
		t.Fatal(err)
	}
	result, err = svc.UpdateUXBaseline(t.Context(), "main", second.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed || result.PreviousID != first.ID || result.ReportID != second.ID {
		t.Fatalf("update result = %#v", result)
	}
	if !result.Diff.Source.Changed || !result.Diff.Scenario.Changed {
		t.Fatalf("update diff = %+v", result.Diff)
	}
	updatedJSON, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	updatedMarkdown, err := os.ReadFile(markdownPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(updatedJSON), "RPT-FIRST") || !strings.Contains(string(updatedJSON), "RPT-SECOND") {
		t.Fatal("updated JSON still mixes the old source")
	}
	if strings.Contains(string(updatedMarkdown), "RPT-FIRST") || !strings.Contains(string(updatedMarkdown), "RPT-SECOND") {
		t.Fatal("updated Markdown still mixes the old source")
	}
}

func TestUpdateUXBaselineValidatesBaselineAndSource(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedBaselineCreateProject(t, svc)
	report := baselineCreateReport("RPT-OK", "finished")
	if _, err := ux.NewStore(svc.Root()).Save(report); err != nil {
		t.Fatal(err)
	}

	var missing *UXBaselineMissingError
	if _, err := svc.UpdateUXBaseline(t.Context(), "ghost", report.ID, false); !errors.As(err, &missing) || missing.Name != "ghost" {
		t.Fatalf("missing baseline error = %v", err)
	}
	var unfinished *UXReportUnfinishedError
	cancelled := baselineCreateReport("RPT-CANCELLED", "cancelled")
	if _, err := ux.NewStore(svc.Root()).Save(cancelled); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateUXBaseline(t.Context(), "main", report.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateUXBaseline(t.Context(), "main", cancelled.ID, false); !errors.As(err, &unfinished) {
		t.Fatalf("unfinished source error = %v", err)
	}
	var source *UXBaselineSourceError
	ghostReport := baselineCreateReport("RPT-GHOST", "finished")
	ghostReport.ScenarioID = "ghost"
	if _, err := ux.NewStore(svc.Root()).Save(ghostReport); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateUXBaseline(t.Context(), "main", ghostReport.ID, false); !errors.As(err, &source) {
		t.Fatalf("incompatible source error = %v", err)
	}

	// the preview rejects the same sources without touching the filesystem
	if _, err := svc.PreviewUXBaselineUpdate("ghost", report.ID, false); !errors.As(err, &missing) {
		t.Fatalf("preview missing error = %v", err)
	}
	diff, err := svc.PreviewUXBaselineUpdate("main", report.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if !diff.Empty() {
		t.Fatalf("preview diff for the same report = %+v", diff)
	}
}
