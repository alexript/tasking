package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
)

func TestServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	service := newTestService(t)
	priority := int64(10)
	epic, err := service.Create(ctx, CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Task", Description: "Body", Priority: &priority, ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	bug, err := service.Create(ctx, CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(service.Ready()); got != 1 {
		t.Fatalf("ready count = %d, want only bug; container task must be excluded", got)
	}

	version, err := service.Version(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	title := "Updated"
	description := "Updated body"
	if err := service.Update(ctx, task.ID, UpdateInput{Title: &title, Description: &description, ExpectedVersion: &version}); err != nil {
		t.Fatal(err)
	}
	if err := service.Update(ctx, task.ID, UpdateInput{Title: &title, ExpectedVersion: &version}); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale version error = %v", err)
	}
	loaded, _ := service.Get(task.ID)
	loaded.Title = "Local mutation"
	again, _ := service.Get(task.ID)
	if again.Title != "Updated" || again.Description != "Updated body" {
		t.Fatalf("stored entity = %#v", again)
	}

	secondStory, _ := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Second story", ParentID: epic.ID})
	if err := service.Move(ctx, task.ID, secondStory.ID); err != nil {
		t.Fatal(err)
	}
	secondTask, _ := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Second task", ParentID: secondStory.ID})
	if err := service.AddDependencies(ctx, secondTask.ID, []domain.ID{task.ID}); err != nil {
		t.Fatal(err)
	}
	cycleErr := service.AddDependencies(ctx, task.ID, []domain.ID{secondTask.ID})
	if !errors.Is(cycleErr, domain.ErrDependencyCycle) {
		t.Fatalf("cycle error = %v", cycleErr)
	}
	var entityError *domain.EntityError
	if !errors.As(cycleErr, &entityError) || entityError.ID != task.ID {
		t.Fatalf("machine-readable entity ID lost: %#v", cycleErr)
	}
	fresh, err := service.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cycleErr.Error(), fresh.Title) || strings.Contains(cycleErr.Error(), string(task.ID)) {
		t.Fatalf("cycle error message = %q, want title %q without raw ID", cycleErr.Error(), fresh.Title)
	}
	if err := service.RemoveDependencies(ctx, secondTask.ID, []domain.ID{task.ID}); err != nil {
		t.Fatal(err)
	}

	completeLeaf(t, service, bug.ID)
	loaded, _ = service.Get(task.ID)
	if !domain.IsDone(service.Entities(), loaded.ID) {
		t.Fatal("parent task did not complete after bug")
	}
	if err := service.Reopen(ctx, bug.ID); err != nil {
		t.Fatal(err)
	}
	if domain.IsDone(service.Entities(), task.ID) {
		t.Fatal("parent task stayed done after reopen")
	}
	if got := len(service.Ready()); got != 2 {
		t.Fatalf("ready count = %d, want bug and second task", got)
	}

	if err := service.Delete(ctx, secondStory.ID); err != nil {
		t.Fatal(err)
	}
	if len(service.Tree(secondStory.ID)) != 0 || len(service.Tree(task.ID)) != 0 {
		t.Fatal("deleted branch is visible")
	}
	if err := service.Restore(ctx, secondStory.ID); err != nil {
		t.Fatal(err)
	}
	if len(service.Tree(secondStory.ID)) != 1 {
		t.Fatal("restored branch is hidden")
	}
	if roots := service.Tree(""); len(roots) != 1 || roots[0].Entity.ID != epic.ID {
		t.Fatalf("roots = %#v", roots)
	}
}

func TestServiceIndexMatchesAfterEveryMutation(t *testing.T) {
	service := newTestService(t)
	assertIndex := func() { assertServiceIndexMatches(t, service) }
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	assertIndex()
	story, err := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	assertIndex()
	task, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	assertIndex()
	title := "Updated"
	if err := service.Update(t.Context(), task.ID, UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	assertIndex()
	secondStory, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Second story", ParentID: epic.ID})
	if err := service.Move(t.Context(), task.ID, secondStory.ID); err != nil {
		t.Fatal(err)
	}
	assertIndex()
	secondTask, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Second task", ParentID: secondStory.ID})
	if err := service.SetDependencies(t.Context(), secondTask.ID, []domain.ID{task.ID}); err != nil {
		t.Fatal(err)
	}
	assertIndex()
	if err := service.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	assertIndex()
	if err := service.Reopen(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	assertIndex()
	if err := service.Delete(t.Context(), secondTask.ID); err != nil {
		t.Fatal(err)
	}
	assertIndex()
	if err := service.Restore(t.Context(), secondTask.ID); err != nil {
		t.Fatal(err)
	}
	assertIndex()

	external, err := service.Get(secondTask.ID)
	if err != nil {
		t.Fatal(err)
	}
	external.Title = "External title"
	if _, err := storage.WriteEntityAtomic(service.Root(), external, nil); err != nil {
		t.Fatal(err)
	}
	if err := service.Reload(); err != nil {
		t.Fatal(err)
	}
	assertIndex()
	results := service.Search(SearchInput{Pattern: "External", Filter: query.Filter{Kinds: []domain.Kind{domain.KindTask}}})
	if len(results.Results) != 1 || results.Results[0].Entity.ID != secondTask.ID {
		t.Fatalf("external search = %#v", results.Results)
	}
	external.Title = "Watched title"
	service.ApplyExternal(storage.WatchEvent{Entity: external})
	assertIndex()
	if err := os.Remove(storage.EntityPath(service.Root(), secondTask.ID)); err != nil {
		t.Fatal(err)
	}
	service.ApplyExternal(storage.WatchEvent{Path: storage.EntityPath(service.Root(), secondTask.ID), Removed: true})
	assertIndex()
	if _, err := service.Get(secondTask.ID); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("removed entity error = %v", err)
	}
}

func TestServiceIndexedSearchMatchesFullScan(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	first, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "First fuzzy", ParentID: story.ID})
	second, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: story.ID})
	if err := service.SetDependencies(t.Context(), second.ID, []domain.ID{first.ID}); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		filter  query.Filter
		pattern string
	}{
		{name: "all"},
		{name: "kind and parent", filter: query.Filter{Kinds: []domain.Kind{domain.KindTask}, ParentID: story.ID}},
		{name: "ready state", filter: query.Filter{States: []domain.State{domain.StateReady}}},
		{name: "depends on", filter: query.Filter{DependsOn: first.ID}},
		{name: "blocks", filter: query.Filter{Blocks: second.ID}},
		{name: "text", filter: query.Filter{Kinds: []domain.Kind{domain.KindTask}}, pattern: "fuzzy"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			entities := service.Entities()
			expected := query.SortResults(query.Search(entities, test.filter, test.pattern), entities, query.SortSpec{Field: query.SortRelevance})
			actual := service.Search(SearchInput{Pattern: test.pattern, Filter: test.filter, Sort: query.SortSpec{Field: query.SortRelevance}})
			if !reflect.DeepEqual(actual.Results, expected) {
				t.Fatalf("service search = %#v, full scan = %#v", actual.Results, expected)
			}
		})
	}
}

func TestSearchLimitAppliesBeforeGrouping(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	for _, title := range []string{"Second", "First"} {
		if _, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: title, ParentID: story.ID}); err != nil {
			t.Fatal(err)
		}
	}
	result := service.Search(SearchInput{
		Filter: query.Filter{Kinds: []domain.Kind{domain.KindTask}},
		Sort:   query.SortSpec{Field: query.SortTitle}, Group: query.GroupOptions{Field: query.GroupKind}, Limit: 1,
	})
	if len(result.Results) != 1 || result.Results[0].Entity.Title != "First" || len(result.Groups) != 1 || len(result.Groups[0].Results) != 1 {
		t.Fatalf("limited result = %#v", result)
	}
	result = service.Search(SearchInput{Limit: 0})
	if len(result.Results) != 4 {
		t.Fatalf("unlimited result count = %d", len(result.Results))
	}
}

func TestCompletionMarkersFollowDescendantLifecycle(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	second, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: story.ID})
	assertCompletedMarkers := func(want bool, ids ...domain.ID) {
		t.Helper()
		for _, id := range ids {
			entity, err := service.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			if (entity.CompletedAt != nil) != want {
				t.Fatalf("entity %s completed_at = %v, want set = %t", id, entity.CompletedAt, want)
			}
		}
	}
	if err := service.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.Complete(t.Context(), second.ID); err != nil {
		t.Fatal(err)
	}
	assertCompletedMarkers(true, task.ID, second.ID, story.ID, epic.ID)
	for _, id := range []domain.ID{story.ID, epic.ID} {
		stored, err := storage.ReadEntityFile(storage.EntityPath(service.Root(), id))
		if err != nil || stored.CompletedAt == nil {
			t.Fatalf("stored ancestor %s = %#v, error = %v", id, stored, err)
		}
	}
	if err := service.Reopen(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	assertCompletedMarkers(false, task.ID, story.ID, epic.ID)
	if err := service.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.Reopen(t.Context(), second.ID); err != nil {
		t.Fatal(err)
	}
	assertCompletedMarkers(false, second.ID, story.ID, epic.ID)
	if err := service.Delete(t.Context(), second.ID); err != nil {
		t.Fatal(err)
	}
	assertCompletedMarkers(true, story.ID, epic.ID)
	if err := service.Restore(t.Context(), second.ID); err != nil {
		t.Fatal(err)
	}
	assertCompletedMarkers(false, story.ID, epic.ID)
	if err := service.Complete(t.Context(), second.ID); err != nil {
		t.Fatal(err)
	}
	assertCompletedMarkers(true, story.ID, epic.ID)
	if err := service.Reopen(t.Context(), second.ID); err != nil {
		t.Fatal(err)
	}
	newStory, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "New story", ParentID: epic.ID})
	if err := service.Move(t.Context(), second.ID, newStory.ID); err != nil {
		t.Fatal(err)
	}
	assertCompletedMarkers(true, story.ID)
	assertCompletedMarkers(false, newStory.ID, epic.ID)
}

func TestVersionedOperationsRejectStaleVersion(t *testing.T) {
	type fixture struct {
		service *Service
		task    *domain.Entity
		other   *domain.Entity
		parent  *domain.Entity
		version storage.Version
	}
	tests := []struct {
		name    string
		prepare func(*fixture)
		run     func(*fixture) error
	}{
		{name: "move", run: func(f *fixture) error {
			return f.service.MoveWithVersion(t.Context(), f.task.ID, f.parent.ID, &f.version)
		}},
		{name: "set dependencies", run: func(f *fixture) error {
			return f.service.SetDependenciesWithVersion(t.Context(), f.task.ID, []domain.ID{f.other.ID}, &f.version)
		}},
		{name: "add dependencies", run: func(f *fixture) error {
			return f.service.AddDependenciesWithVersion(t.Context(), f.task.ID, []domain.ID{f.other.ID}, &f.version)
		}},
		{name: "remove dependencies", prepare: func(f *fixture) {
			if err := f.service.SetDependencies(t.Context(), f.task.ID, []domain.ID{f.other.ID}); err != nil {
				t.Fatal(err)
			}
		}, run: func(f *fixture) error {
			return f.service.RemoveDependenciesWithVersion(t.Context(), f.task.ID, []domain.ID{f.other.ID}, &f.version)
		}},
		{name: "complete", run: func(f *fixture) error { return f.service.CompleteWithVersion(t.Context(), f.task.ID, &f.version) }},
		{name: "reopen", prepare: func(f *fixture) {
			if err := f.service.Complete(t.Context(), f.task.ID); err != nil {
				t.Fatal(err)
			}
		}, run: func(f *fixture) error { return f.service.ReopenWithVersion(t.Context(), f.task.ID, &f.version) }},
		{name: "delete", run: func(f *fixture) error { return f.service.DeleteWithVersion(t.Context(), f.task.ID, &f.version) }},
		{name: "restore", prepare: func(f *fixture) {
			if err := f.service.Delete(t.Context(), f.task.ID); err != nil {
				t.Fatal(err)
			}
		}, run: func(f *fixture) error { return f.service.RestoreWithVersion(t.Context(), f.task.ID, &f.version) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := newTestService(t)
			epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
			story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
			parent, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Other story", ParentID: epic.ID})
			task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
			other, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Other", ParentID: story.ID})
			f := &fixture{service: service, task: task, other: other, parent: parent}
			if test.prepare != nil {
				test.prepare(f)
			}
			f.version, _ = service.Version(task.ID)
			external, err := Open(service.Root())
			if err != nil {
				t.Fatal(err)
			}
			title := "External update"
			if err := external.Update(t.Context(), task.ID, UpdateInput{Title: &title}); err != nil {
				t.Fatal(err)
			}
			if err := test.run(f); !errors.Is(err, storage.ErrVersionConflict) {
				t.Fatalf("operation error = %v", err)
			}
			stored, err := storage.ReadEntityFile(storage.EntityPath(service.Root(), task.ID))
			if err != nil || stored.Title != title {
				t.Fatalf("stored task = %#v, error = %v", stored, err)
			}
		})
	}
}

func TestServiceIgnoresStaleExternalSnapshots(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Original", ParentID: story.ID})
	stale := task.Clone()
	stale.Title = "Stale watcher snapshot"
	stale.UpdatedAt = stale.UpdatedAt.Add(-time.Second)
	title := "Current"
	if err := service.Update(t.Context(), task.ID, UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	service.ApplyExternal(storage.WatchEvent{Path: storage.EntityPath(service.Root(), task.ID), Entity: stale})
	actual, err := service.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if actual.Title != title {
		t.Fatalf("stale watcher snapshot replaced current title = %q", actual.Title)
	}
}

func TestServiceConcurrentMutationsExternalEventsAndSearches(t *testing.T) {
	service := newTestService(t)
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	first, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "First", ParentID: story.ID})
	second, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: story.ID})
	const iterations = 30
	var wg sync.WaitGroup
	errorsCh := make(chan error, 2)
	wg.Add(3)
	go func() {
		defer wg.Done()
		for index := 0; index < iterations; index++ {
			title := fmt.Sprintf("First %d", index)
			if err := service.Update(t.Context(), first.ID, UpdateInput{Title: &title}); err != nil {
				errorsCh <- err
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		for index := 0; index < iterations; index++ {
			external := second.Clone()
			external.Title = fmt.Sprintf("External %d", index)
			service.ApplyExternal(storage.WatchEvent{Entity: external})
		}
	}()
	go func() {
		defer wg.Done()
		for index := 0; index < iterations; index++ {
			result := service.Search(SearchInput{Filter: query.Filter{Kinds: []domain.Kind{domain.KindTask}}})
			if len(result.Results) != 2 {
				errorsCh <- fmt.Errorf("search returned %d tasks", len(result.Results))
				return
			}
			if _, err := service.PickWork(PickWorkInput{}); err != nil {
				errorsCh <- err
				return
			}
		}
	}()
	wg.Wait()
	close(errorsCh)
	for err := range errorsCh {
		t.Fatal(err)
	}
	assertServiceIndexMatches(t, service)
	if err := service.Reload(); err != nil {
		t.Fatal(err)
	}
	assertServiceIndexMatches(t, service)
}

func assertServiceIndexMatches(t *testing.T, service *Service) {
	t.Helper()
	rebuilt := query.NewIndex(service.project.Entities)
	if !reflect.DeepEqual(service.index.Snapshot(), rebuilt.Snapshot()) ||
		!reflect.DeepEqual(service.index.ByParent, rebuilt.ByParent) ||
		!reflect.DeepEqual(service.index.ByKind, rebuilt.ByKind) ||
		!reflect.DeepEqual(service.index.ByDependency, rebuilt.ByDependency) ||
		!reflect.DeepEqual(service.index.Blocks, rebuilt.Blocks) ||
		!reflect.DeepEqual(service.index.ByState, rebuilt.ByState) ||
		!reflect.DeepEqual(service.index.NormalizedText, rebuilt.NormalizedText) {
		t.Fatal("service index differs from rebuild")
	}
}

func TestServiceRejectsInvalidHierarchyWithoutCreatingFile(t *testing.T) {
	service := newTestService(t)
	epic, err := service.Create(context.Background(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.Create(context.Background(), CreateInput{Kind: domain.KindTask, Title: "Wrong", ParentID: epic.ID})
	if err == nil {
		t.Fatal("expected parent validation error")
	}
	if got := len(service.Entities()); got != 1 {
		t.Fatalf("entity count = %d", got)
	}
}

func TestServiceValidateReportsExternalDamage(t *testing.T) {
	service := newTestService(t)
	epic, err := service.Create(context.Background(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storage.EntityPath(service.Root(), epic.ID), []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err := service.Validate()
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) == 0 || issues[0].Code != "parse" {
		t.Fatalf("issues = %#v", issues)
	}
	if err := service.Delete(context.Background(), epic.ID); !errors.Is(err, ErrInvalidProject) {
		t.Fatalf("write to invalid project error = %v", err)
	}
}

func newTestService(t *testing.T) *Service {
	t.Helper()
	testutil.IsolateConfigEnvironment(t)
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	service, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time {
		return time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	}
	return service
}

func TestCreateAppliesConfiguredDefaultPriority(t *testing.T) {
	base := newTestService(t)
	cfg, err := config.LoadIsolated(config.Default(), "", map[string]any{
		"default_priority": map[string]any{"task": 33},
	})
	if err != nil {
		t.Fatal(err)
	}
	service, err := OpenWithCommitter(base.Root(), nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	epicParent, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Holder"})
	if err != nil {
		t.Fatalf("create epic parent: %v", err)
	}
	storyParent, err := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Holder story", ParentID: epicParent.ID})
	if err != nil {
		t.Fatalf("create story parent: %v", err)
	}
	task, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Configured", ParentID: storyParent.ID})
	if err != nil {
		t.Fatalf("create with configured default: %v", err)
	}
	if task.Priority != 33 {
		t.Fatalf("configured default priority = %d, want 33", task.Priority)
	}
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Builtin default"})
	if err != nil {
		t.Fatalf("create with builtin default: %v", err)
	}
	if epic.Priority != 20 {
		t.Fatalf("builtin default priority = %d, want 20", epic.Priority)
	}
}

func TestCreateRejectsInvalidConfiguredDefaultPriority(t *testing.T) {
	base := newTestService(t)
	cfg, err := config.LoadIsolated(config.Default(), "", map[string]any{
		"default_priority": map[string]any{"task": "banana"},
	})
	if err != nil {
		t.Fatal(err)
	}
	service, err := OpenWithCommitter(base.Root(), nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Broken"}); err == nil {
		t.Fatal("invalid configured default priority was accepted")
	}
	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 0 {
		t.Fatalf("failed create wrote entities: %d", len(loaded.Entities()))
	}
}
