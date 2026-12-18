package service

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/testutil"
)

func TestEntityOperationsProduceOneCanonicalCommitEach(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Unix(1, 0) }
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	secondStory, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Second story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	other, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Other", ParentID: story.ID})
	assertCommitOperation(t, fake, 4, "create")

	title := "Updated"
	if err := service.Update(t.Context(), other.ID, UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 5, "update")
	if err := service.Update(t.Context(), other.ID, UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 6)
	if err := service.Move(t.Context(), other.ID, secondStory.ID); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 6, "move")
	if err := service.SetDependencies(t.Context(), other.ID, []domain.ID{task.ID}); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 7, "dependencies")
	if err := service.SetDependencies(t.Context(), other.ID, []domain.ID{task.ID}); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 8)
	if err := service.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 8, "complete")
	if err := service.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 9)
	if err := service.Reopen(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 9, "reopen")
	if err := service.Delete(t.Context(), other.ID); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 10, "delete")
	if err := service.Reopen(t.Context(), other.ID); err != nil {
		t.Fatal(err)
	}
	deleted, _ := service.Get(other.ID)
	if deleted.ReopenedAt != nil {
		t.Fatalf("deleted entity acquired reopened_at = %#v", deleted)
	}
	assertCommitCount(t, fake, 11)
	if err := service.Delete(t.Context(), other.ID); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 11)
	if err := service.Restore(t.Context(), other.ID); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 11, "restore")

	before := len(fake.Requests())
	_, _ = service.Get(task.ID)
	_ = service.Tree("")
	_ = service.Ready()
	assertCommitCount(t, fake, before)
}

func TestAutomaticParentCompletionSharesSingleCommit(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Unix(1, 0) }
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	task, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	bug, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindBug, Title: "Bug", ParentID: task.ID})
	if err := service.Complete(t.Context(), bug.ID); err != nil {
		t.Fatal(err)
	}
	requests := fake.Requests()
	last := requests[len(requests)-1]
	if last.Operation != "complete" || len(last.Changes) != 4 {
		t.Fatalf("parent completion commit = %#v", last)
	}
	paths := make([]string, len(last.Changes))
	for i, change := range last.Changes {
		paths[i] = change.Path
	}
	for _, id := range []domain.ID{epic.ID, story.ID, task.ID, bug.ID} {
		want := ".tasking/entities/" + string(id) + ".md"
		found := false
		for _, path := range paths {
			found = found || path == want
		}
		if !found {
			t.Fatalf("parent completion paths %v do not contain %s", paths, want)
		}
	}
	if err := service.Reopen(t.Context(), bug.ID); err != nil {
		t.Fatal(err)
	}
	requests = fake.Requests()
	reopened := requests[len(requests)-1]
	if reopened.Operation != "reopen" || len(reopened.Changes) != 4 {
		t.Fatalf("parent reopen commit = %#v", reopened)
	}
	for _, change := range reopened.Changes {
		if !bytes.Contains(change.Content, []byte("reopened_at:")) || bytes.Contains(change.Content, []byte("reopened_at: null")) {
			t.Fatalf("reopened resource %s = %s", change.Path, change.Content)
		}
	}
	before := len(requests)
	if err := service.Reopen(t.Context(), bug.ID); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, before)
}

func TestEntityGitFailureReturnsStoredEntityAndDisabledSkipsCommit(t *testing.T) {
	base := newTestService(t)
	failure := errors.New("Git failed")
	fake := &testutil.FakeCommitter{Err: failure}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	entity, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Stored"})
	if entity == nil || !errors.Is(err, ErrGitCommit) || !errors.Is(err, failure) {
		t.Fatalf("Create() = %#v, %v", entity, err)
	}
	stored, getErr := service.Get(entity.ID)
	if getErr != nil || stored.Title != "Stored" {
		t.Fatalf("stored entity = %#v, %v", stored, getErr)
	}

	disabled := config.Default()
	disabled.Values["git"] = map[string]any{"auto_commit": map[string]any{
		"enabled": false, "author": map[string]any{"name": "", "email": ""},
		"committer": map[string]any{"name": "", "email": ""}, "templates": map[string]any{},
	}}
	other, err := OpenWithCommitter(base.Root(), fake, disabled)
	if err != nil {
		t.Fatal(err)
	}
	before := len(fake.Requests())
	if _, err := other.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "No commit"}); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, before)
}

func assertCommitOperation(t *testing.T, fake *testutil.FakeCommitter, index int, operation string) {
	t.Helper()
	requests := fake.Requests()
	if len(requests) <= index || requests[index].Operation != operation {
		t.Fatalf("commit %d = %#v, want %s", index, requests, operation)
	}
}

func assertCommitCount(t *testing.T, fake *testutil.FakeCommitter, count int) {
	t.Helper()
	if got := len(fake.Requests()); got != count {
		t.Fatalf("commit count = %d, want %d", got, count)
	}
}
