package service

import (
	"bytes"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/testutil"
)

func TestRegressionOperationsProduceCanonicalCommits(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	plan, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Plan", Cases: []domain.RegressionCase{regressionCaseInput("Case")},
	})
	if err != nil {
		t.Fatal(err)
	}
	planPath := ".tasking/regressions/plans/" + string(plan.ID) + ".md"
	request := fake.Requests()[3]
	assertRegressionCommit(t, request, "regression_plan_create", planPath)
	if !bytes.Contains(request.Changes[0].Content, []byte("id: "+string(plan.ID))) || !bytes.Contains(request.Changes[0].Content, []byte("entity_id: "+string(task.ID))) {
		t.Fatalf("create content = %s", request.Changes[0].Content)
	}

	title := "Updated plan"
	changed, err := service.UpdateRegressionPlan(t.Context(), plan.ID, UpdateRegressionPlanInput{Title: &title})
	if err != nil || !changed {
		t.Fatalf("update changed = %v, error = %v", changed, err)
	}
	request = fake.Requests()[4]
	assertRegressionCommit(t, request, "regression_plan_update", planPath)
	if !bytes.Contains(request.Changes[0].Content, []byte("title: Updated plan")) {
		t.Fatalf("update content = %s", request.Changes[0].Content)
	}
	changed, err = service.UpdateRegressionPlan(t.Context(), plan.ID, UpdateRegressionPlanInput{Title: &title})
	if err != nil || changed {
		t.Fatalf("no-op update changed = %v, error = %v", changed, err)
	}
	assertCommitCount(t, fake, 5)

	changed, err = service.DeleteRegressionPlan(t.Context(), plan.ID, nil)
	if err != nil || !changed {
		t.Fatalf("delete changed = %v, error = %v", changed, err)
	}
	request = fake.Requests()[5]
	assertRegressionCommit(t, request, "regression_plan_delete", planPath)
	if request.Changes[0].Remove || !bytes.Contains(request.Changes[0].Content, []byte("deleted_at: 20")) {
		t.Fatalf("delete change = %#v", request.Changes[0])
	}
	changed, err = service.DeleteRegressionPlan(t.Context(), plan.ID, nil)
	if err != nil || changed {
		t.Fatalf("no-op delete changed = %v, error = %v", changed, err)
	}
	assertCommitCount(t, fake, 6)

	changed, err = service.RestoreRegressionPlan(t.Context(), plan.ID, nil)
	if err != nil || !changed {
		t.Fatalf("restore changed = %v, error = %v", changed, err)
	}
	request = fake.Requests()[6]
	assertRegressionCommit(t, request, "regression_plan_restore", planPath)
	if request.Changes[0].Remove || !bytes.Contains(request.Changes[0].Content, []byte("deleted_at: null")) {
		t.Fatalf("restore change = %#v", request.Changes[0])
	}
	changed, err = service.RestoreRegressionPlan(t.Context(), plan.ID, nil)
	if err != nil || changed {
		t.Fatalf("no-op restore changed = %v, error = %v", changed, err)
	}
	assertCommitCount(t, fake, 7)

	recorded, err := service.RecordRegressionRun(t.Context(), plan.ID, RecordRegressionRunInput{
		Results: []domain.RegressionCaseResult{{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass}},
	})
	if err != nil {
		t.Fatal(err)
	}
	runPath := ".tasking/regressions/runs/" + string(recorded.Run.ID) + ".md"
	request = fake.Requests()[7]
	assertRegressionCommit(t, request, "regression_run_record", runPath)
	if !bytes.Contains(request.Changes[0].Content, []byte("plan_id: "+string(plan.ID))) || !bytes.Contains(request.Changes[0].Content, []byte("plan_digest: "+recorded.Run.PlanDigest)) {
		t.Fatalf("run content = %s", request.Changes[0].Content)
	}

	_ = service.ListRegressionPlans(task.ID, true)
	_ = service.ListRegressionRuns(plan.ID)
	_, _ = service.LatestRegressionRun(plan.ID)
	assertCommitCount(t, fake, 8)
}

func assertRegressionCommit(t *testing.T, request domain.CommitRequest, operation, path string) {
	t.Helper()
	if request.Operation != operation || len(request.Changes) != 1 || request.Changes[0].Path != path || request.Changes[0].Mode != domain.CommitFileModeRegular {
		t.Fatalf("commit request = %#v, want operation %s and path %s", request, operation, path)
	}
}
