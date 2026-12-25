package service

import (
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestRegressionPlanServiceCRUD(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	other, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Other", ParentID: story.ID})
	input := CreateRegressionPlanInput{EntityID: task.ID, Title: "Login regression", Description: "End to end", Cases: []domain.RegressionCase{
		regressionCaseInput("First"), regressionCaseInput("Second"),
	}}
	plan, err := service.CreateRegressionPlan(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if plan.ID == "" || plan.Cases[0].ID == "" || plan.Cases[1].ID == "" || plan.Cases[0].ID == plan.Cases[1].ID {
		t.Fatalf("created plan = %#v", plan)
	}
	version, err := service.RegressionPlanVersion(plan.ID)
	if err != nil || !version.Exists {
		t.Fatalf("version = %#v, error = %v", version, err)
	}
	if got := service.ListRegressionPlans(task.ID, false); len(got) != 1 || got[0].ID != plan.ID {
		t.Fatalf("list = %#v", got)
	}
	if got := service.ListRegressionPlans(other.ID, false); len(got) != 0 {
		t.Fatalf("other list = %#v", got)
	}
	loaded, err := service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	loaded.Title = "Changed clone"
	loadedAgain, _ := service.GetRegressionPlan(plan.ID)
	if loadedAgain.Title != plan.Title {
		t.Fatal("GetRegressionPlan returned shared data")
	}

	reversed := []domain.RegressionCase{plan.Cases[1], plan.Cases[0]}
	newTitle := "Updated regression"
	changed, err := service.UpdateRegressionPlan(t.Context(), plan.ID, UpdateRegressionPlanInput{Title: &newTitle, Cases: &reversed, ExpectedVersion: &version})
	if err != nil || !changed {
		t.Fatalf("update changed = %v, error = %v", changed, err)
	}
	updated, _ := service.GetRegressionPlan(plan.ID)
	if updated.Title != newTitle || updated.Cases[0].ID != plan.Cases[1].ID || updated.Cases[1].ID != plan.Cases[0].ID || updated.UpdatedAt.Before(plan.UpdatedAt) {
		t.Fatalf("updated plan = %#v", updated)
	}
	updatedVersion, _ := service.RegressionPlanVersion(plan.ID)
	path := storage.RegressionPlanPath(service.Root(), plan.ID)
	beforeNoOp, _ := os.ReadFile(path)
	changed, err = service.UpdateRegressionPlan(t.Context(), plan.ID, UpdateRegressionPlanInput{Title: &newTitle, Cases: &reversed, ExpectedVersion: &updatedVersion})
	if err != nil || changed {
		t.Fatalf("no-op update changed = %v, error = %v", changed, err)
	}
	afterNoOp, _ := os.ReadFile(path)
	noOpVersion, _ := service.RegressionPlanVersion(plan.ID)
	if !reflect.DeepEqual(beforeNoOp, afterNoOp) || noOpVersion != updatedVersion {
		t.Fatal("no-op update changed Markdown or version")
	}
	stale := updatedVersion
	stale.Digest = "stale"
	changed, err = service.UpdateRegressionPlan(t.Context(), plan.ID, UpdateRegressionPlanInput{Title: &newTitle, ExpectedVersion: &stale})
	if changed || !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale update changed = %v, error = %v", changed, err)
	}

	changed, err = service.DeleteRegressionPlan(t.Context(), plan.ID, &updatedVersion)
	if err != nil || !changed {
		t.Fatalf("delete changed = %v, error = %v", changed, err)
	}
	if got := service.ListRegressionPlans(task.ID, false); len(got) != 0 {
		t.Fatalf("deleted plan listed = %#v", got)
	}
	if got := service.ListRegressionPlans(task.ID, true); len(got) != 1 || got[0].DeletedAt == nil {
		t.Fatalf("include deleted = %#v", got)
	}
	deletedVersion, _ := service.RegressionPlanVersion(plan.ID)
	changed, err = service.DeleteRegressionPlan(t.Context(), plan.ID, &deletedVersion)
	if err != nil || changed {
		t.Fatalf("repeated delete changed = %v, error = %v", changed, err)
	}
	changed, err = service.RestoreRegressionPlan(t.Context(), plan.ID, &deletedVersion)
	if err != nil || !changed {
		t.Fatalf("restore changed = %v, error = %v", changed, err)
	}
	restored, _ := service.GetRegressionPlan(plan.ID)
	if restored.DeletedAt != nil || !reflect.DeepEqual(restored.Cases, updated.Cases) {
		t.Fatalf("restored plan = %#v", restored)
	}
	restoredVersion, _ := service.RegressionPlanVersion(plan.ID)
	changed, err = service.RestoreRegressionPlan(t.Context(), plan.ID, &restoredVersion)
	if err != nil || changed {
		t.Fatalf("repeated restore changed = %v, error = %v", changed, err)
	}
	if _, err := service.GetRegressionPlan("RPL-01JEXAMPLE0000000000000"); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown plan error = %v", err)
	}
}

func TestRegressionPlanServiceRejectsInvalidOperationsWithoutPartialWrites(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	if _, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{EntityID: epic.ID, Title: "Invalid"}); !errors.Is(err, domain.ErrInvalidRegressionTarget) {
		t.Fatalf("epic target error = %v", err)
	}
	if _, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{EntityID: "TSK-01JEXAMPLE0000000000000", Title: "Unknown"}); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown target error = %v", err)
	}
	invalid := regressionCaseInput("Invalid")
	invalid.Steps = nil
	if _, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{EntityID: task.ID, Title: "Invalid cases", Cases: []domain.RegressionCase{invalid}}); !errors.Is(err, domain.ErrInvalidRegressionPlan) {
		t.Fatalf("invalid case error = %v", err)
	}
	if got := service.ListRegressionPlans("", true); len(got) != 0 {
		t.Fatalf("partial plans = %#v", got)
	}
	subtask, err := service.Create(t.Context(), CreateInput{Kind: domain.KindSubtask, Title: "Subtask", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Delete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{EntityID: task.ID, Title: "Deleted"}); !errors.Is(err, domain.ErrInvalidRegressionTarget) {
		t.Fatalf("deleted target error = %v", err)
	}
	if _, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{EntityID: subtask.ID, Title: "Hidden"}); !errors.Is(err, domain.ErrInvalidRegressionTarget) {
		t.Fatalf("hidden target error = %v", err)
	}
	if got := service.ListRegressionPlans("", true); len(got) != 0 {
		t.Fatalf("plans after rejected hidden target = %#v", got)
	}
}

func TestRegressionPlanExternalEventsPreserveEntityStateAndRuns(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	plan, err := service.CreateRegressionPlan(t.Context(), CreateRegressionPlanInput{EntityID: task.ID, Title: "Plan", Cases: []domain.RegressionCase{regressionCaseInput("Case")}})
	if err != nil {
		t.Fatal(err)
	}
	stateBefore := domain.EntityState(service.Entities(), task.ID)
	external := plan.Clone()
	external.Title = "External"
	version, _ := service.RegressionPlanVersion(plan.ID)
	if _, err := storage.WriteRegressionPlanAtomic(service.Root(), external, &version); err != nil {
		t.Fatal(err)
	}
	fresh, _ := storage.FileVersion(storage.RegressionPlanPath(service.Root(), plan.ID))
	service.ApplyExternal(storage.WatchEvent{Path: storage.RegressionPlanPath(service.Root(), plan.ID), Resource: ".tasking/regressions/plans/" + string(plan.ID) + ".md", RegressionPlan: external, Version: fresh})
	loaded, _ := service.GetRegressionPlan(plan.ID)
	if loaded.Title != "External" || domain.EntityState(service.Entities(), task.ID) != stateBefore {
		t.Fatalf("external plan = %#v", loaded)
	}
	run, err := domain.NewRegressionRun(plan.ID, task.ID, "digest", []domain.RegressionCaseResult{{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass}}, "Passed", service.now())
	if err != nil {
		t.Fatal(err)
	}
	runEvent := storage.WatchEvent{Path: storage.RegressionRunPath(service.Root(), run.ID), Resource: ".tasking/regressions/runs/" + string(run.ID) + ".md", RegressionRun: run, Version: storage.Version{Digest: "run", Exists: true}}
	if !storage.IsRegressionRunWatchEvent(runEvent) || storage.IsRegressionPlanWatchEvent(runEvent) {
		t.Fatalf("wrong run event classification: %#v", runEvent)
	}
	service.ApplyExternal(runEvent)
	if service.project.Runs[run.ID] == nil || !reflect.DeepEqual(service.project.RunsByPlan[plan.ID], []domain.RegressionRunID{run.ID}) {
		t.Fatalf("external run was not indexed: run=%s runs=%#v byPlan=%#v", run.ID, service.project.Runs, service.project.RunsByPlan)
	}
	service.ApplyExternal(storage.WatchEvent{Path: storage.RegressionPlanPath(service.Root(), plan.ID), Resource: ".tasking/regressions/plans/" + string(plan.ID) + ".md", Removed: true})
	if _, err := service.GetRegressionPlan(plan.ID); !errors.Is(err, domain.ErrEntityNotFound) || service.project.Runs[run.ID] == nil {
		t.Fatal("plan removal did not preserve run history")
	}
}

func regressionCaseInput(title string) domain.RegressionCase {
	return domain.RegressionCase{Title: title, Steps: []string{"Run " + title}, Expected: title + " succeeds", Priority: 10, Enabled: true}
}
