package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/ux"
)

func seedPolicyReport(t *testing.T, svc *Service, id string, goal bool, criteria []ux.CriterionResult, replayOf string) ux.Report {
	t.Helper()
	report := testUXCommitReport(id)
	report.ScenarioID = "explore"
	report.GoalAchieved = goal
	report.Criteria = criteria
	report.ReplayOfReportID = replayOf
	if _, err := ux.NewStore(svc.Root()).Save(report); err != nil {
		t.Fatal(err)
	}
	return report
}

func TestUXBaselineRejectsFailedGoalAcrossAllOperations(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedBaselineCreateProject(t, svc)
	criteria := []ux.CriterionResult{{CriterionID: "opened", Achieved: true}, {CriterionID: "saved", Achieved: false}}
	failed := seedPolicyReport(t, svc, "RPT-GOAL-FALSE", false, criteria, "")
	flagOnly := seedPolicyReport(t, svc, "RPT-GOAL-TRUE-FAILED", true, criteria, "")

	for _, tc := range []struct {
		name  string
		id    string
		goal  bool
		crits []string
	}{
		{name: "goal flag false", id: failed.ID, goal: false, crits: []string{"saved"}},
		{name: "flag true with failed criterion", id: flagOnly.ID, goal: true, crits: []string{"saved"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertGoalErr := func(err error) {
				t.Helper()
				var goalErr *UXBaselineGoalError
				if !errors.As(err, &goalErr) {
					t.Fatalf("expected UXBaselineGoalError, got %v", err)
				}
				if goalErr.ReportID != tc.id || goalErr.GoalAchieved != tc.goal {
					t.Fatalf("goal error fields = %+v", goalErr)
				}
				if !strings.Contains(err.Error(), "saved") || !strings.Contains(err.Error(), "cannot become a baseline") {
					t.Fatalf("goal error message = %q", err.Error())
				}
			}
			name := "reject-" + strings.ReplaceAll(tc.id, "-", "")
			_, err := svc.SaveUXBaseline(t.Context(), name, tc.id, false)
			assertGoalErr(err)
			if svc.UXBaselineExists(name) {
				t.Fatalf("SaveUXBaseline persisted baseline %s", name)
			}
			_, err = svc.CreateUXBaseline(t.Context(), name+"-c", tc.id, false)
			assertGoalErr(err)
			if svc.UXBaselineExists(name + "-c") {
				t.Fatalf("CreateUXBaseline persisted baseline %s-c", name)
			}
		})
	}

	cancelled := baselineCreateReport("RPT-POLICY-CANCELLED", "cancelled")
	if _, err := ux.NewStore(svc.Root()).Save(cancelled); err != nil {
		t.Fatal(err)
	}
	var unfinished *UXReportUnfinishedError
	if _, err := svc.SaveUXBaseline(t.Context(), "unfinished", cancelled.ID, false); !errors.As(err, &unfinished) {
		t.Fatalf("SaveUXBaseline unfinished error = %v", err)
	}
}

func TestUXBaselineReplayReportRequiresExplicitOptIn(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedBaselineCreateProject(t, svc)
	criteria := []ux.CriterionResult{{CriterionID: "opened", Achieved: true}}
	first := seedPolicyReport(t, svc, "RPT-POLICY-FIRST", true, criteria, "")
	second := seedPolicyReport(t, svc, "RPT-POLICY-SECOND", true, criteria, "")
	replay := seedPolicyReport(t, svc, "RPT-POLICY-REPLAY", true, criteria, first.ID)

	if _, err := svc.CreateUXBaseline(t.Context(), "main", first.ID, false); err != nil {
		t.Fatal(err)
	}

	assertReplayErr := func(err error) {
		t.Helper()
		var replayErr *UXBaselineReplayReportError
		if !errors.As(err, &replayErr) {
			t.Fatalf("expected UXBaselineReplayReportError, got %v", err)
		}
		if replayErr.ReportID != replay.ID || replayErr.ReplayOfReportID != first.ID {
			t.Fatalf("replay error fields = %+v", replayErr)
		}
		if !strings.Contains(err.Error(), "allow_replay_report=true") {
			t.Fatalf("replay error message = %q", err.Error())
		}
	}

	if _, err := svc.SaveUXBaseline(t.Context(), "replay-save", replay.ID, false); err != nil {
		assertReplayErr(err)
	} else {
		t.Fatal("SaveUXBaseline accepted replay report by default")
	}
	if svc.UXBaselineExists("replay-save") {
		t.Fatal("rejected replay baseline exists")
	}
	if _, err := svc.CreateUXBaseline(t.Context(), "replay-create", replay.ID, false); err == nil {
		t.Fatal("CreateUXBaseline accepted replay report by default")
	} else {
		assertReplayErr(err)
	}
	if _, err := svc.PreviewUXBaselineUpdate("main", replay.ID, false); err == nil {
		t.Fatal("PreviewUXBaselineUpdate accepted replay report by default")
	} else {
		assertReplayErr(err)
	}
	if _, err := svc.UpdateUXBaseline(t.Context(), "main", replay.ID, false); err == nil {
		t.Fatal("UpdateUXBaseline accepted replay report by default")
	} else {
		assertReplayErr(err)
	}
	stored, err := svc.LoadUXBaseline("main")
	if err != nil || stored.SourceReportID != first.ID {
		t.Fatalf("rejected update changed existing baseline: %v %+v", err, stored.SourceReportID)
	}

	if _, err := svc.PreviewUXBaselineUpdate("main", replay.ID, false, AllowUXBaselineReplayReport()); err != nil {
		t.Fatalf("PreviewUXBaselineUpdate with opt-in: %v", err)
	}
	if _, err := svc.SaveUXBaseline(t.Context(), "replay-save", replay.ID, false, AllowUXBaselineReplayReport()); err != nil {
		t.Fatalf("SaveUXBaseline with opt-in: %v", err)
	}
	if _, err := svc.CreateUXBaseline(t.Context(), "replay-create", replay.ID, false, AllowUXBaselineReplayReport()); err != nil {
		t.Fatalf("CreateUXBaseline with opt-in: %v", err)
	}
	if result, err := svc.UpdateUXBaseline(t.Context(), "main", second.ID, false); err != nil || !result.Changed {
		t.Fatalf("UpdateUXBaseline fresh goal=true report: result=%+v err=%v", result, err)
	}
	if result, err := svc.UpdateUXBaseline(t.Context(), "main", replay.ID, false, AllowUXBaselineReplayReport()); err != nil || result.Changed != true {
		t.Fatalf("UpdateUXBaseline with replay opt-in: result=%+v err=%v", result, err)
	}
}
