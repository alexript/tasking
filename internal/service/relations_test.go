package service

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func relationFixture(t *testing.T) (*Service, domain.ID, domain.ID, domain.ID) {
	t.Helper()
	service := newTestService(t)
	epic, err := service.Create(context.Background(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(context.Background(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	first, err := service.Create(context.Background(), CreateInput{Kind: domain.KindTask, Title: "First", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create(context.Background(), CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	return service, epic.ID, first.ID, second.ID
}

func TestServiceLinkRelatedRoundTrip(t *testing.T) {
	service, _, first, second := relationFixture(t)
	ctx := context.Background()

	created, err := service.LinkRelated(ctx, first, second)
	if err != nil || !created {
		t.Fatalf("created = %v, error = %v", created, err)
	}
	created, err = service.LinkRelated(ctx, first, second)
	if err != nil || created {
		t.Fatalf("repeated created = %v, error = %v", created, err)
	}
	created, err = service.LinkRelated(ctx, second, first)
	if err != nil || created {
		t.Fatalf("reversed created = %v, error = %v", created, err)
	}

	reopened, err := Open(service.Root())
	if err != nil {
		t.Fatal(err)
	}
	forward, err := reopened.Related(first)
	if err != nil || !reflect.DeepEqual(forward, []domain.ID{second}) {
		t.Fatalf("related first = %#v, error = %v", forward, err)
	}
	reverse, err := reopened.Related(second)
	if err != nil || !reflect.DeepEqual(reverse, []domain.ID{first}) {
		t.Fatalf("related second = %#v, error = %v", reverse, err)
	}
}

func TestServiceLinkRelatedVersionConflict(t *testing.T) {
	service, _, first, second := relationFixture(t)
	ctx := context.Background()
	version, err := service.Version(first)
	if err != nil {
		t.Fatal(err)
	}
	created, err := service.LinkRelatedWithVersion(ctx, first, second, &version)
	if err != nil || !created {
		t.Fatalf("created = %v, error = %v", created, err)
	}
	stale := version
	stale.Digest = "deadbeef"
	if _, err := service.LinkRelatedWithVersion(ctx, first, second, &stale); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale version error = %v", err)
	}
	current, err := service.Version(first)
	if err != nil {
		t.Fatal(err)
	}
	created, err = service.LinkRelatedWithVersion(ctx, first, second, &current)
	if err != nil || created {
		t.Fatalf("idempotent with version created = %v, error = %v", created, err)
	}
}

func TestServiceLinkRelatedValidation(t *testing.T) {
	service, epic, first, second := relationFixture(t)
	ctx := context.Background()
	if _, err := service.LinkRelated(ctx, first, first); err == nil {
		t.Fatal("self link accepted")
	}
	if _, err := service.LinkRelated(ctx, epic, first); err == nil {
		t.Fatal("epic link accepted")
	}
	if _, err := service.LinkRelated(ctx, first, "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV"); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown related error = %v", err)
	}
	created, err := service.LinkRelated(ctx, first, second)
	if err != nil || !created {
		t.Fatalf("created = %v, error = %v", created, err)
	}
	if err := service.Delete(ctx, second); err != nil {
		t.Fatal(err)
	}
	if _, err := service.LinkRelated(ctx, first, second); err == nil {
		t.Fatal("link to deleted accepted")
	}
	if err := service.Restore(ctx, second); err != nil {
		t.Fatal(err)
	}
	created, err = service.LinkRelated(ctx, first, second)
	if err != nil || created {
		t.Fatalf("link after restore created = %v, error = %v", created, err)
	}
}

func TestServiceUnlinkRelated(t *testing.T) {
	service, _, first, second := relationFixture(t)
	ctx := context.Background()
	if _, err := service.LinkRelated(ctx, first, second); err != nil {
		t.Fatal(err)
	}
	removed, err := service.UnlinkRelated(ctx, second, first)
	if err != nil || !removed {
		t.Fatalf("removed = %v, error = %v", removed, err)
	}
	removed, err = service.UnlinkRelated(ctx, first, second)
	if err != nil || removed {
		t.Fatalf("repeated removed = %v, error = %v", removed, err)
	}
	relations, err := service.Related(first)
	if err != nil || len(relations) != 0 {
		t.Fatalf("related = %#v, error = %v", relations, err)
	}
	if _, err := service.UnlinkRelated(ctx, first, "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAV"); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown unlink error = %v", err)
	}
}

func TestServiceRelatedUnknownEntity(t *testing.T) {
	service, _, _, _ := relationFixture(t)
	if _, err := service.Related("TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown related error = %v", err)
	}
}

func TestServiceRelationsSurviveLifecycle(t *testing.T) {
	service, epicID, first, second := relationFixture(t)
	ctx := context.Background()
	if _, err := service.LinkRelated(ctx, first, second); err != nil {
		t.Fatal(err)
	}
	if err := service.Update(ctx, first, UpdateInput{Title: pointer("Renamed")}); err != nil {
		t.Fatal(err)
	}
	otherStory, err := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Other", ParentID: epicID})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Move(ctx, first, otherStory.ID); err != nil {
		t.Fatal(err)
	}
	relations, err := service.Related(first)
	if err != nil || !reflect.DeepEqual(relations, []domain.ID{second}) {
		t.Fatalf("related after rename and move = %#v, error = %v", relations, err)
	}
	if err := service.Delete(ctx, first); err != nil {
		t.Fatal(err)
	}
	relations, err = service.Related(second)
	if err != nil || len(relations) != 1 {
		t.Fatalf("related while deleted = %#v, error = %v", relations, err)
	}
	if err := service.Restore(ctx, first); err != nil {
		t.Fatal(err)
	}
	relations, err = service.Related(first)
	if err != nil || !reflect.DeepEqual(relations, []domain.ID{second}) {
		t.Fatalf("related after restore = %#v, error = %v", relations, err)
	}
	created, err := service.LinkRelated(ctx, first, second)
	if err != nil || created {
		t.Fatalf("relink after restore created = %v, error = %v", created, err)
	}
}

func pointer(value string) *string {
	return &value
}

func TestServiceRelatedConcurrentBidirectionalWrites(t *testing.T) {
	service, _, first, second := relationFixture(t)
	other, err := Open(service.Root())
	if err != nil {
		t.Fatal(err)
	}
	for _, unlink := range []bool{false, true} {
		start := make(chan struct{})
		errorsCh := make(chan error, 16)
		var wg sync.WaitGroup
		for range 8 {
			wg.Add(2)
			go func() {
				defer wg.Done()
				<-start
				var operationErr error
				if unlink {
					_, operationErr = service.UnlinkRelated(context.Background(), first, second)
				} else {
					_, operationErr = service.LinkRelated(context.Background(), first, second)
				}
				errorsCh <- operationErr
			}()
			go func() {
				defer wg.Done()
				<-start
				var operationErr error
				if unlink {
					_, operationErr = other.UnlinkRelated(context.Background(), second, first)
				} else {
					_, operationErr = other.LinkRelated(context.Background(), second, first)
				}
				errorsCh <- operationErr
			}()
		}
		close(start)
		wg.Wait()
		close(errorsCh)
		for err := range errorsCh {
			if err != nil {
				t.Fatalf("concurrent operation (unlink=%v): %v", unlink, err)
			}
		}
		for _, relation := range []struct {
			service *Service
			id      domain.ID
			related domain.ID
		}{{service, first, second}, {other, second, first}} {
			if err := relation.service.Reload(); err != nil {
				t.Fatal(err)
			}
			related, err := relation.service.Related(relation.id)
			want := 1
			if unlink {
				want = 0
			}
			if err != nil || len(related) != want || want == 1 && related[0] != relation.related {
				t.Fatalf("related after concurrent unlink=%v: %#v, %v", unlink, related, err)
			}
		}
		issues, err := service.Validate()
		if err != nil || len(issues) != 0 {
			t.Fatalf("storage after concurrent unlink=%v: %#v, %v", unlink, issues, err)
		}
	}
}

func TestServiceUnlinkRelatedVersionConflictPreservesRelation(t *testing.T) {
	service, _, first, second := relationFixture(t)
	if _, err := service.LinkRelated(context.Background(), first, second); err != nil {
		t.Fatal(err)
	}
	version, err := service.Version(first)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Update(context.Background(), first, UpdateInput{Title: pointer("Externally changed")}); err != nil {
		t.Fatal(err)
	}
	removed, err := service.UnlinkRelatedWithVersion(context.Background(), first, second, &version)
	if removed || !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale unlink = %v, %v", removed, err)
	}
	related, err := service.Related(first)
	if err != nil || !reflect.DeepEqual(related, []domain.ID{second}) {
		t.Fatalf("related after rejected unlink = %#v, %v", related, err)
	}
}

func TestServiceRelatedExternalMarkdownUpdatesWatcherIndex(t *testing.T) {
	service, _, first, second := relationFixture(t)
	external, err := Open(service.Root())
	if err != nil {
		t.Fatal(err)
	}
	entity, err := external.Get(first)
	if err != nil {
		t.Fatal(err)
	}
	entity.Title = "External relation"
	entity.RelatedTo = []domain.ID{second}
	if _, err := storage.WriteEntityAtomic(external.Root(), entity, nil); err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(external.Root(), first)
	version, err := storage.FileVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := storage.ReadEntityFile(path)
	if err != nil {
		t.Fatal(err)
	}
	service.ApplyExternal(storage.WatchEvent{Path: path, Entity: parsed, Version: version})
	for id, want := range map[domain.ID]domain.ID{first: second, second: first} {
		related, err := service.Related(id)
		if err != nil || !reflect.DeepEqual(related, []domain.ID{want}) {
			t.Fatalf("external related %s = %#v, %v", id, related, err)
		}
	}
	if results := service.Search(SearchInput{Pattern: "External relation"}); len(results.Results) != 1 || results.Results[0].Entity.ID != first {
		t.Fatalf("external search index = %#v", results.Results)
	}
	entity.RelatedTo = nil
	if _, err := storage.WriteEntityAtomic(external.Root(), entity, nil); err != nil {
		t.Fatal(err)
	}
	version, err = storage.FileVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err = storage.ReadEntityFile(path)
	if err != nil {
		t.Fatal(err)
	}
	service.ApplyExternal(storage.WatchEvent{Path: path, Entity: parsed, Version: version})
	for _, id := range []domain.ID{first, second} {
		related, err := service.Related(id)
		if err != nil || len(related) != 0 {
			t.Fatalf("related after external unlink %s = %#v, %v", id, related, err)
		}
	}
}

func TestServiceRelatedLinksDoNotAffectReadinessOrPickWork(t *testing.T) {
	service, _, first, second := relationFixture(t)
	ctx := context.Background()
	if err := service.SetDependencies(ctx, second, []domain.ID{first}); err != nil {
		t.Fatal(err)
	}
	readyIDs := func() []domain.ID {
		work, err := service.ReadyWork()
		if err != nil {
			t.Fatal(err)
		}
		ids := make([]domain.ID, len(work))
		for index, entity := range work {
			ids[index] = entity.ID
		}
		return ids
	}
	assertSelection := func(want domain.ID) {
		t.Helper()
		selection, err := service.PickWork(PickWorkInput{})
		if err != nil || selection.Selected == nil || selection.Selected.ID != want {
			t.Fatalf("PickWork = %#v, %v; want %s", selection.Selected, err, want)
		}
	}
	before := readyIDs()
	assertSelection(first)
	for range 3 {
		if _, err := service.LinkRelated(ctx, first, second); err != nil {
			t.Fatal(err)
		}
		if _, err := service.UnlinkRelated(ctx, second, first); err != nil {
			t.Fatal(err)
		}
		entity, _ := service.Get(second)
		if !reflect.DeepEqual(entity.DependsOn, []domain.ID{first}) || domain.EntityState(service.Entities(), second) != domain.StateBlocked {
			t.Fatalf("dependency state changed by relation = %#v", entity)
		}
		if got := readyIDs(); !reflect.DeepEqual(got, before) {
			t.Fatalf("ready order changed = %#v, want %#v", got, before)
		}
		assertSelection(first)
	}
	if err := service.Complete(ctx, first); err != nil {
		t.Fatal(err)
	}
	completed, _ := service.Get(first)
	completedAt := *completed.CompletedAt
	assertSelection(second)
	if _, err := service.LinkRelated(ctx, first, second); err != nil {
		t.Fatal(err)
	}
	completed, _ = service.Get(first)
	if completed.CompletedAt == nil || !completed.CompletedAt.Equal(completedAt) || domain.EntityState(service.Entities(), second) != domain.StateReady {
		t.Fatalf("completion changed by link = %#v", completed)
	}
	assertSelection(second)
	if _, err := service.UnlinkRelated(ctx, first, second); err != nil {
		t.Fatal(err)
	}
	if err := service.Reopen(ctx, first); err != nil {
		t.Fatal(err)
	}
	if domain.EntityState(service.Entities(), second) != domain.StateBlocked {
		t.Fatal("reopened dependency did not restore blocked state")
	}
	assertSelection(first)
}
