package service

import (
	"errors"
	"os"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestRecordRegressionRunAndSummary(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	disabled := domain.RegressionCase{Title: "Disabled", Enabled: false}
	plan, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{EntityID: task.ID, Title: "Plan", Cases: []domain.RegressionCase{
		regressionCaseInput("First"), regressionCaseInput("Second"), disabled,
	}})
	if err != nil {
		t.Fatal(err)
	}
	planVersion, _ := service.RegressionPlanVersion(plan.ID)
	started := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	finished := started.Add(time.Minute)
	recorded, err := service.RecordRegressionRun(t.Context(), plan.ID, RecordRegressionRunInput{
		ExpectedVersion: &planVersion, StartedAt: started, FinishedAt: finished, Summary: "One failure",
		Results: []domain.RegressionCaseResult{
			{CaseID: plan.Cases[1].ID, Status: domain.RunStatusFail, Note: "Broken"},
			{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if recorded.OverallStatus != domain.RunStatusFail || recorded.Counts != (RegressionRunCounts{Pass: 1, Fail: 1, Skipped: 1}) {
		t.Fatalf("recorded run = %#v", recorded)
	}
	if !recorded.Run.StartedAt.Equal(started) || !recorded.Run.FinishedAt.Equal(finished) || recorded.Run.PlanDigest == "" {
		t.Fatalf("run timestamps/digest = %#v", recorded.Run)
	}
	if len(recorded.Run.Results) != 3 || recorded.Run.Results[0].CaseID != plan.Cases[0].ID || recorded.Run.Results[1].CaseID != plan.Cases[1].ID || recorded.Run.Results[2].Status != domain.RunStatusSkipped {
		t.Fatalf("normalized results = %#v", recorded.Run.Results)
	}
	unchangedVersion, _ := service.RegressionPlanVersion(plan.ID)
	if unchangedVersion != planVersion {
		t.Fatal("recording run changed plan version")
	}
	firstRunPath := storage.RegressionRunPath(service.Root(), recorded.Run.ID)
	firstRunBefore, _ := os.ReadFile(firstRunPath)

	service.now = func() time.Time { return recorded.Run.CreatedAt.Add(time.Second) }
	newTitle := "New plan version"
	changed, err := service.UpdateRegressionPlan(t.Context(), plan.ID, UpdateRegressionPlanInput{Title: &newTitle, ExpectedVersion: &planVersion})
	if err != nil || !changed {
		t.Fatalf("plan update changed = %v, error = %v", changed, err)
	}
	secondVersion, _ := service.RegressionPlanVersion(plan.ID)
	second, err := service.RecordRegressionRun(t.Context(), plan.ID, RecordRegressionRunInput{
		ExpectedVersion: &secondVersion, StartedAt: started.Add(time.Hour), FinishedAt: finished.Add(time.Hour),
		Results: []domain.RegressionCaseResult{{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass}, {CaseID: plan.Cases[1].ID, Status: domain.RunStatusPass}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if second.Run.PlanDigest == recorded.Run.PlanDigest || second.OverallStatus != domain.RunStatusPass {
		t.Fatalf("second run = %#v", second)
	}
	firstRunAfter, _ := os.ReadFile(firstRunPath)
	if !reflect.DeepEqual(firstRunBefore, firstRunAfter) {
		t.Fatal("new plan version rewrote previous run")
	}
	runs := service.ListRegressionRuns(plan.ID)
	if len(runs) != 2 || runs[0].ID != recorded.Run.ID || runs[1].ID != second.Run.ID {
		t.Fatalf("run history = %#v", runs)
	}
	latest, ok := service.LatestRegressionRun(plan.ID)
	if !ok || latest.ID != second.Run.ID {
		t.Fatalf("latest = %#v, %v", latest, ok)
	}
}

func TestSummarizeRegressionRunCountsAndOverallStatus(t *testing.T) {
	all := []domain.RegressionCaseResult{
		{CaseID: "pass", Status: domain.RunStatusPass},
		{CaseID: "fail", Status: domain.RunStatusFail},
		{CaseID: "blocked", Status: domain.RunStatusBlocked},
		{CaseID: "skipped", Status: domain.RunStatusSkipped},
		{CaseID: "not-run", Status: domain.RunStatusNotRun},
	}
	tests := []struct {
		name    string
		run     *domain.RegressionRun
		counts  RegressionRunCounts
		overall domain.RegressionRunStatus
	}{
		{name: "nil run", overall: domain.RunStatusSkipped},
		{name: "all outcomes", run: &domain.RegressionRun{Results: all}, counts: RegressionRunCounts{Pass: 1, Fail: 1, Blocked: 1, Skipped: 1, NotRun: 1}, overall: domain.RunStatusFail},
		{name: "blocked outranks not run", run: &domain.RegressionRun{Results: []domain.RegressionCaseResult{all[0], all[2], all[4]}}, counts: RegressionRunCounts{Pass: 1, Blocked: 1, NotRun: 1}, overall: domain.RunStatusBlocked},
		{name: "not run outranks pass", run: &domain.RegressionRun{Results: []domain.RegressionCaseResult{all[0], all[3], all[4]}}, counts: RegressionRunCounts{Pass: 1, Skipped: 1, NotRun: 1}, overall: domain.RunStatusNotRun},
		{name: "pass outranks skipped", run: &domain.RegressionRun{Results: []domain.RegressionCaseResult{all[0], all[3]}}, counts: RegressionRunCounts{Pass: 1, Skipped: 1}, overall: domain.RunStatusPass},
		{name: "only skipped", run: &domain.RegressionRun{Results: []domain.RegressionCaseResult{all[3]}}, counts: RegressionRunCounts{Skipped: 1}, overall: domain.RunStatusSkipped},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			counts, overall := SummarizeRegressionRun(test.run)
			if counts != test.counts || overall != test.overall {
				t.Fatalf("counts = %#v, overall = %s", counts, overall)
			}
		})
	}
}

func TestRecordRegressionRunConcurrentPreservesWorkSelection(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	plan, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{EntityID: task.ID, Title: "Plan", Cases: []domain.RegressionCase{regressionCaseInput("Case")}})
	if err != nil {
		t.Fatal(err)
	}
	other, err := Open(service.Root())
	if err != nil {
		t.Fatal(err)
	}
	planVersion, err := service.RegressionPlanVersion(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	readyBefore := service.Ready()
	pickedBefore, err := service.PickWork(PickWorkInput{AncestorID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}

	const workers = 8
	start := make(chan struct{})
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for index := range workers {
		current := service
		if index%2 == 1 {
			current = other
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := current.RecordRegressionRun(t.Context(), plan.ID, RecordRegressionRunInput{
				Results: []domain.RegressionCaseResult{{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass}},
			})
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent RecordRegressionRun: %v", err)
		}
	}
	if err := service.Reload(); err != nil {
		t.Fatal(err)
	}
	runs := service.ListRegressionRuns(plan.ID)
	if len(runs) != workers {
		t.Fatalf("recorded runs = %d, want %d", len(runs), workers)
	}
	seen := map[domain.RegressionRunID]bool{}
	for _, run := range runs {
		if seen[run.ID] || run.PlanDigest == "" {
			t.Fatalf("invalid parallel run history: %#v", runs)
		}
		seen[run.ID] = true
		if run.PlanDigest != runs[0].PlanDigest {
			t.Fatalf("parallel run digest = %q, want %q", run.PlanDigest, runs[0].PlanDigest)
		}
	}
	currentVersion, err := service.RegressionPlanVersion(plan.ID)
	if err != nil || currentVersion != planVersion {
		t.Fatalf("plan version = %#v, %v", currentVersion, err)
	}
	if !reflect.DeepEqual(service.Ready(), readyBefore) {
		t.Fatalf("readiness changed: before = %#v, after = %#v", readyBefore, service.Ready())
	}
	pickedAfter, err := service.PickWork(PickWorkInput{AncestorID: epic.ID})
	if err != nil || !reflect.DeepEqual(pickedAfter, pickedBefore) {
		t.Fatalf("PickWork changed: before = %#v, after = %#v, error = %v", pickedBefore, pickedAfter, err)
	}
	issues, err := service.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after parallel runs: %#v, %v", issues, err)
	}
}

func TestRecordRegressionRunRejectsInvalidBatchWithoutPartialRun(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	plan, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{EntityID: task.ID, Title: "Plan", Cases: []domain.RegressionCase{regressionCaseInput("Enabled"), {Title: "Disabled", Enabled: false}}})
	if err != nil {
		t.Fatal(err)
	}
	version, _ := service.RegressionPlanVersion(plan.ID)
	stale := version
	stale.Digest = "stale"
	unknownCase := domain.RegressionCaseID("RLC-01JEXAMPLE0000000000000")
	valid := domain.RegressionCaseResult{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass}
	tests := []struct {
		name  string
		input RecordRegressionRunInput
		want  error
	}{
		{name: "unknown case", input: RecordRegressionRunInput{Results: []domain.RegressionCaseResult{valid, {CaseID: unknownCase, Status: domain.RunStatusPass}}}, want: domain.ErrRegressionCaseUnknown},
		{name: "duplicate", input: RecordRegressionRunInput{Results: []domain.RegressionCaseResult{valid, valid}}, want: domain.ErrInvalidRegressionPlan},
		{name: "missing enabled", input: RecordRegressionRunInput{}, want: domain.ErrInvalidRegressionPlan},
		{name: "disabled pass", input: RecordRegressionRunInput{Results: []domain.RegressionCaseResult{valid, {CaseID: plan.Cases[1].ID, Status: domain.RunStatusPass}}}, want: domain.ErrInvalidRegressionPlan},
		{name: "stale plan", input: RecordRegressionRunInput{ExpectedVersion: &stale, Results: []domain.RegressionCaseResult{valid}}, want: storage.ErrVersionConflict},
		{name: "invalid timestamps", input: RecordRegressionRunInput{StartedAt: time.Unix(20, 0), FinishedAt: time.Unix(10, 0), Results: []domain.RegressionCaseResult{valid}}, want: domain.ErrInvalidRegressionPlan},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := service.RecordRegressionRun(t.Context(), plan.ID, test.input); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
			if runs := service.ListRegressionRuns(plan.ID); len(runs) != 0 {
				t.Fatalf("partial runs = %#v", runs)
			}
		})
	}
	if err := service.DeleteRegressionPlanWithCurrentVersionForTest(t, plan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.RecordRegressionRun(t.Context(), plan.ID, RecordRegressionRunInput{Results: []domain.RegressionCaseResult{valid}}); !errors.Is(err, domain.ErrInvalidRegressionPlan) {
		t.Fatalf("deleted plan error = %v", err)
	}
}

func (s *Service) DeleteRegressionPlanWithCurrentVersionForTest(t *testing.T, id domain.RegressionPlanID) error {
	t.Helper()
	version, err := s.RegressionPlanVersion(id)
	if err != nil {
		return err
	}
	_, err = s.DeleteRegressionPlan(t.Context(), id, &version)
	return err
}
