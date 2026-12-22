package query

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

type complexTasksFixture struct {
	epic        domain.ID
	story       domain.ID
	otherStory  domain.ID
	complex     domain.ID
	simple      domain.ID
	otherTask   domain.ID
	doneTask    domain.ID
	deletedTask domain.ID
}

func fillComplexTask(entity *domain.Entity) {
	entity.Description = "- Update internal/service/service.go\n- Add internal/query/complexity.go\n- Update CLI documentation in README.md\n" + strings.Repeat("Контекст решения с подробным описанием. ", 8)
	entity.Result = "- Return deterministic assessment"
}

func complexTasksProject(t *testing.T) (*Index, complexTasksFixture) {
	t.Helper()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Backend", epic.ID, 40, now)
	otherStory := priorityTestEntity(t, entities, domain.KindStory, "Frontend", epic.ID, 40, now)

	complexTask := priorityTestEntity(t, entities, domain.KindTask, "Implement services and queries", story.ID, 20, now)
	fillComplexTask(complexTask)
	simpleTask := priorityTestEntity(t, entities, domain.KindTask, "Bump dependency", story.ID, 20, now)
	otherTask := priorityTestEntity(t, entities, domain.KindTask, "Rework interface and storage", otherStory.ID, 20, now)
	fillComplexTask(otherTask)
	doneTask := priorityTestEntity(t, entities, domain.KindTask, "Completed rework of search", story.ID, 20, now)
	fillComplexTask(doneTask)
	doneTask.CompletedAt = &now
	deletedTask := priorityTestEntity(t, entities, domain.KindTask, "Deleted rework of storage", story.ID, 20, now)
	fillComplexTask(deletedTask)
	deletedTask.DeletedAt = &now

	index := NewIndex(entities)
	return index, complexTasksFixture{
		epic: epic.ID, story: story.ID, otherStory: otherStory.ID,
		complex: complexTask.ID, simple: simpleTask.ID, otherTask: otherTask.ID,
		doneTask: doneTask.ID, deletedTask: deletedTask.ID,
	}
}

func complexTaskIDs(candidates []ComplexTaskCandidate) []string {
	ids := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		ids = append(ids, string(candidate.Entity.ID))
	}
	return ids
}

func TestFindComplexTasksRanksTasksAndExcludesState(t *testing.T) {
	index, fixture := complexTasksProject(t)
	candidates, err := FindComplexTasks(index, ComplexTasksOptions{})
	if err != nil {
		t.Fatalf("FindComplexTasks: %v", err)
	}
	if ids := complexTaskIDs(candidates); len(ids) != 3 || ids[0] != string(fixture.complex) || ids[1] != string(fixture.otherTask) || ids[2] != string(fixture.simple) {
		t.Fatalf("candidates = %v", ids)
	}
	if candidates[0].Assessment.Score <= candidates[1].Assessment.Score {
		t.Fatalf("scores not descending: %f <= %f", candidates[0].Assessment.Score, candidates[1].Assessment.Score)
	}
	if candidates[2].Assessment.Score != 0 {
		t.Fatalf("simple task score = %f, want 0", candidates[2].Assessment.Score)
	}
	first := candidates[0]
	if first.State != domain.StateReady || !first.Assessment.Applicable {
		t.Fatalf("candidate state = %s, applicable = %v", first.State, first.Assessment.Applicable)
	}
	if first.Assessment.AlgorithmVersion != ComplexityAlgorithmVersion || len(first.Assessment.Signals) == 0 {
		t.Fatalf("assessment = %#v", first.Assessment)
	}
	for _, candidate := range candidates {
		if candidate.Entity.Kind != domain.KindTask {
			t.Fatalf("non-task candidate: %#v", candidate.Entity)
		}
		if len(candidate.Children) != 0 || len(candidate.BlockedBy) != 0 {
			t.Fatalf("unexpected children or blockers: %#v", candidate)
		}
	}

	included, err := FindComplexTasks(index, ComplexTasksOptions{IncludeDone: true})
	if err != nil {
		t.Fatalf("FindComplexTasks include done: %v", err)
	}
	seenDone, seenDeleted := false, false
	for _, candidate := range included {
		switch candidate.Entity.ID {
		case fixture.deletedTask:
			seenDeleted = true
		case fixture.doneTask:
			seenDone = true
			if candidate.State != domain.StateDone {
				t.Fatalf("done candidate state = %s", candidate.State)
			}
		}
	}
	if seenDeleted {
		t.Fatal("deleted task was included")
	}
	if !seenDone {
		t.Fatal("done task was not included with IncludeDone")
	}
}

func TestFindComplexTasksReportsChildrenAndBlockers(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Backend", epic.ID, 40, now)
	dependency := priorityTestEntity(t, entities, domain.KindTask, "Dependency work", story.ID, 20, now)
	dependency.CompletedAt = &now
	blocker := priorityTestEntity(t, entities, domain.KindTask, "Blocking work", story.ID, 20, now)
	task := priorityTestEntity(t, entities, domain.KindTask, "Implement services and queries", story.ID, 20, now)
	fillComplexTask(task)
	task.DependsOn = []domain.ID{dependency.ID, blocker.ID}
	bug := priorityTestEntity(t, entities, domain.KindBug, "Child bug", task.ID, 20, now)
	subtask := priorityTestEntity(t, entities, domain.KindSubtask, "Child subtask", task.ID, 20, now)
	index := NewIndex(entities)

	candidates, err := FindComplexTasks(index, ComplexTasksOptions{})
	if err != nil {
		t.Fatalf("FindComplexTasks: %v", err)
	}
	var candidate *ComplexTaskCandidate
	for index := range candidates {
		if candidates[index].Entity.ID == task.ID {
			candidate = &candidates[index]
		}
	}
	if candidate == nil {
		t.Fatalf("task candidate missing: %v", complexTaskIDs(candidates))
	}
	if candidate.State != domain.StateBlocked {
		t.Fatalf("state = %s, want blocked", candidate.State)
	}
	if len(candidate.Children) != 2 || candidate.Children[0] != bug.ID || candidate.Children[1] != subtask.ID {
		t.Fatalf("children = %v", candidate.Children)
	}
	if len(candidate.BlockedBy) != 1 || candidate.BlockedBy[0] != blocker.ID {
		t.Fatalf("blockedBy = %v, want only the unfinished dependency", candidate.BlockedBy)
	}
	if candidate.Assessment.Context.Children != 2 || candidate.Assessment.Context.Dependencies != 2 {
		t.Fatalf("context = %#v", candidate.Assessment.Context)
	}
}

func TestFindComplexTasksAncestorLimitAndMinScore(t *testing.T) {
	index, fixture := complexTasksProject(t)
	candidates, err := FindComplexTasks(index, ComplexTasksOptions{AncestorID: fixture.story})
	if err != nil {
		t.Fatalf("FindComplexTasks: %v", err)
	}
	for _, candidate := range candidates {
		if candidate.Entity.ID == fixture.otherTask {
			t.Fatal("candidate outside the ancestor branch")
		}
	}
	if empty, err := FindComplexTasks(index, ComplexTasksOptions{AncestorID: "EPI-9"}); err != nil || len(empty) != 0 {
		t.Fatalf("unknown ancestor = %v, %v", empty, err)
	}
	limited, err := FindComplexTasks(index, ComplexTasksOptions{Limit: 1})
	if err != nil || len(limited) != 1 {
		t.Fatalf("limited = %v, %v", limited, err)
	}
	filtered, err := FindComplexTasks(index, ComplexTasksOptions{MinScore: 0.95})
	if err != nil || len(filtered) != 0 {
		t.Fatalf("strict min_score = %v, %v", filtered, err)
	}
	loose, err := FindComplexTasks(index, ComplexTasksOptions{MinScore: 0.3})
	if err != nil || len(loose) == 0 {
		t.Fatalf("loose min_score = %v, %v", loose, err)
	}
	for _, candidate := range loose {
		if candidate.Assessment.Score < 0.3 {
			t.Fatalf("candidate below min_score: %f", candidate.Assessment.Score)
		}
	}
}

func TestFindComplexTasksTieBreakersAreDeterministic(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Backend", epic.ID, 40, now)
	third := priorityTestEntity(t, entities, domain.KindTask, "Bump dependency", story.ID, 10, now)
	third.CreatedAt = now.Add(-2 * time.Hour)
	first := priorityTestEntity(t, entities, domain.KindTask, "Bump dependency", story.ID, 20, now)
	first.CreatedAt = now.Add(-time.Hour)
	second := priorityTestEntity(t, entities, domain.KindTask, "Bump dependency", story.ID, 20, now)
	index := NewIndex(entities)

	candidates, err := FindComplexTasks(index, ComplexTasksOptions{})
	if err != nil {
		t.Fatalf("FindComplexTasks: %v", err)
	}
	if ids := complexTaskIDs(candidates); len(ids) != 3 || ids[0] != string(third.ID) || ids[1] != string(first.ID) || ids[2] != string(second.ID) {
		t.Fatalf("tie-broken candidates = %v", ids)
	}
	repeat, err := FindComplexTasks(index, ComplexTasksOptions{})
	if err != nil {
		t.Fatalf("FindComplexTasks repeat: %v", err)
	}
	for index := range candidates {
		if candidates[index].Entity.ID != repeat[index].Entity.ID || candidates[index].Assessment.Score != repeat[index].Assessment.Score {
			t.Fatalf("repeat changed order: %v vs %v", candidates, repeat)
		}
	}
	if repeat[0].Assessment.Score != 0 {
		t.Fatalf("simple task score = %f, want 0", repeat[0].Assessment.Score)
	}
}

func TestEffectiveComplexTasksOptions(t *testing.T) {
	effective := EffectiveComplexTasksOptions(ComplexTasksOptions{})
	if effective.Limit != DefaultComplexTasksLimit || effective.MinScore != 0 || effective.AncestorID != "" || effective.IncludeDone {
		t.Fatalf("defaults = %#v", effective)
	}
	effective = EffectiveComplexTasksOptions(ComplexTasksOptions{Limit: 2, MinScore: 1.5, IncludeDone: true, AncestorID: "STO-1"})
	if effective.Limit != 2 || effective.MinScore != 1 || !effective.IncludeDone || effective.AncestorID != "STO-1" {
		t.Fatalf("clamped options = %#v", effective)
	}
	effective = EffectiveComplexTasksOptions(ComplexTasksOptions{Limit: -1, MinScore: -0.5})
	if effective.Limit != DefaultComplexTasksLimit || effective.MinScore != 0 {
		t.Fatalf("clamped options = %#v", effective)
	}
	if _, err := FindComplexTasks(nil, ComplexTasksOptions{}); err == nil {
		t.Fatal("nil index was accepted")
	}
}
