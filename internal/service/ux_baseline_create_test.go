package service

import (
	"errors"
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
		if _, err := os.Stat(filepath.Join(svc.Root(), ".tasking", "ux", "baselines", name)); err != nil {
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
