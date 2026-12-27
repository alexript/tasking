package service

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/gitcommit"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
)

func TestWriteDecoratorCommitsWholeChangeSetOnce(t *testing.T) {
	fake := &testutil.FakeCommitter{Result: domain.CommitResult{CommitHash: "abc", Created: true}}
	builderCalls := 0
	decorator := NewWriteDecorator(fake, func(changes storage.ChangeSet) (domain.CommitRequest, error) {
		builderCalls++
		return domain.CommitRequest{
			Message:      "tasking: batch",
			Author:       domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
			ExpectedHead: "head",
		}, nil
	}, nil)
	changes := storage.ChangeSet{Operation: "batch", Entities: []domain.ID{"TSK-1", "TSK-2"}}
	for _, change := range []storage.ResourceChange{
		{Path: ".tasking/entities/TSK-2.md", Kind: storage.ChangeModified, Content: []byte("second")},
		{Path: ".tasking/entities/TSK-1.md", Kind: storage.ChangeAdded, Content: []byte("first")},
	} {
		if err := changes.Add(change); err != nil {
			t.Fatal(err)
		}
	}
	value, result, err := RunWrite(t.Context(), decorator, func() (string, storage.ChangeSet, error) {
		return "written entity", changes, nil
	})
	if err != nil || value != "written entity" || result.CommitHash != "abc" {
		t.Fatalf("RunWrite() = %q, %#v, %v", value, result, err)
	}
	if builderCalls != 1 || len(fake.Requests()) != 1 {
		t.Fatalf("builder calls = %d, commits = %d", builderCalls, len(fake.Requests()))
	}
	request := fake.Requests()[0]
	if request.Operation != "batch" || request.Message != "tasking: batch" || request.ExpectedHead != "head" {
		t.Fatalf("commit request = %#v", request)
	}
	paths := []string{request.Changes[0].Path, request.Changes[1].Path}
	if !reflect.DeepEqual(paths, []string{".tasking/entities/TSK-1.md", ".tasking/entities/TSK-2.md"}) {
		t.Fatalf("commit paths = %v", paths)
	}
}

func TestWriteDecoratorSkipsNoOpAndStorageFailure(t *testing.T) {
	fake := &testutil.FakeCommitter{}
	builderCalls := 0
	decorator := NewWriteDecorator(fake, func(storage.ChangeSet) (domain.CommitRequest, error) {
		builderCalls++
		return domain.CommitRequest{}, nil
	}, nil)
	if _, _, err := RunWrite(t.Context(), decorator, func() (string, storage.ChangeSet, error) {
		return "unchanged", storage.ChangeSet{}, nil
	}); err != nil {
		t.Fatal(err)
	}
	storageFailure := errors.New("storage write failed")
	if _, _, err := RunWrite(t.Context(), decorator, func() (string, storage.ChangeSet, error) {
		return "", storage.ChangeSet{}, storageFailure
	}); !errors.Is(err, storageFailure) || errors.Is(err, ErrGitCommit) {
		t.Fatalf("storage failure = %v", err)
	}
	if builderCalls != 0 || len(fake.Requests()) != 0 {
		t.Fatalf("no-op created commits: builder=%d, commit=%d", builderCalls, len(fake.Requests()))
	}
	if _, _, err := RunWrite(t.Context(), nil, func() (string, storage.ChangeSet, error) {
		return "no git", storage.ChangeSet{Operation: "update"}, nil
	}); err != nil {
		t.Fatalf("nil decorator error = %v", err)
	}
}

func TestWriteDecoratorGitFailureDoesNotRollBackResource(t *testing.T) {
	commitFailure := errors.New("objects are read-only")
	fake := &testutil.FakeCommitter{Err: commitFailure}
	decorator := NewWriteDecorator(fake, func(storage.ChangeSet) (domain.CommitRequest, error) {
		return domain.CommitRequest{Message: "tasking: create"}, nil
	}, nil)
	root := t.TempDir()
	path := filepath.Join(root, storage.ProjectDirName, storage.EntitiesDirName, "TSK-1.md")
	changes := storage.ChangeSet{Operation: "create", Entities: []domain.ID{"TSK-1"}}
	if err := changes.Add(storage.ResourceChange{Path: ".tasking/entities/TSK-1.md", Kind: storage.ChangeAdded, Content: []byte("entity")}); err != nil {
		t.Fatal(err)
	}
	value, _, err := RunWrite(t.Context(), decorator, func() (string, storage.ChangeSet, error) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", storage.ChangeSet{}, err
		}
		if err := os.WriteFile(path, []byte("entity"), 0o644); err != nil {
			return "", storage.ChangeSet{}, err
		}
		return "stored entity", changes, nil
	})
	if value != "stored entity" || !errors.Is(err, ErrGitCommit) || !errors.Is(err, commitFailure) {
		t.Fatalf("Git failure = %q, %v", value, err)
	}
	var commitError *GitCommitError
	if !errors.As(err, &commitError) || commitError.Operation != "create" {
		t.Fatalf("typed Git error = %#v", commitError)
	}
	content, readErr := os.ReadFile(path)
	if readErr != nil || string(content) != "entity" {
		t.Fatalf("resource was rolled back: %q, %v", content, readErr)
	}
}

func TestWriteDecoratorClassifiesRequestBuildFailure(t *testing.T) {
	fake := &testutil.FakeCommitter{}
	buildFailure := errors.New("invalid template")
	decorator := NewWriteDecorator(fake, func(storage.ChangeSet) (domain.CommitRequest, error) {
		return domain.CommitRequest{}, buildFailure
	}, nil)
	changes := storage.ChangeSet{Operation: "update"}
	if err := changes.Add(storage.ResourceChange{Path: ".tasking/config.yaml", Kind: storage.ChangeModified}); err != nil {
		t.Fatal(err)
	}
	if _, err := decorator.Commit(t.Context(), changes); !errors.Is(err, ErrGitCommit) || !errors.Is(err, buildFailure) {
		t.Fatalf("builder failure = %v", err)
	}
	if len(fake.Requests()) != 0 {
		t.Fatal("builder failure invoked Git committer")
	}
}

func TestWriteDecoratorRecordsFailureInJournal(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	fake := &testutil.FakeCommitter{Err: errors.New("boom")}
	journal := gitcommit.NewJournal(t.TempDir())
	decorator := NewWriteDecorator(fake, func(storage.ChangeSet) (domain.CommitRequest, error) {
		return domain.CommitRequest{Message: "tasking: create"}, nil
	}, journal)
	changes := storage.ChangeSet{Operation: "create"}
	if err := changes.Add(storage.ResourceChange{Path: ".tasking/entities/TSK-1.md", Kind: storage.ChangeAdded, Content: []byte("task\n")}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RunWrite(t.Context(), decorator, func() (string, storage.ChangeSet, error) {
		return "written", changes, nil
	}); err == nil {
		t.Fatal("RunWrite: expected a commit error")
	}
	pending, err := journal.Pending()
	if err != nil || len(pending) != 1 {
		t.Fatalf("journal pending = %v, %v; want one entry", pending, err)
	}
}

func TestServiceRetriesPendingJournalEntriesOnNextWrite(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	base := newTestService(t)
	fake := &testutil.FakeCommitter{Err: errors.New("boom")}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	first := []UXResourceInput{{Path: ".tasking/ux/personas/newcomer.yaml", Content: []byte("id: newcomer\nversion: 1\nname: Newcomer\n")}}
	if err := service.WriteUXResources(t.Context(), first); err == nil {
		t.Fatal("WriteUXResources: expected a commit error")
	}
	journal := gitcommit.NewJournal(service.Root())
	pending, err := journal.Pending()
	if err != nil || len(pending) != 1 {
		t.Fatalf("journal pending after failure = %v, %v; want one entry", pending, err)
	}

	fake.Err = nil
	second := []UXResourceInput{{Path: ".tasking/ux/personas/newcomer.yaml", Content: []byte("id: newcomer\nversion: 1\nname: Newcomer Updated\n")}}
	if err := service.WriteUXResources(t.Context(), second); err != nil {
		t.Fatal(err)
	}
	pending, err = journal.Pending()
	if err != nil || len(pending) != 0 {
		t.Fatalf("journal pending after retry = %v, %v; want none", pending, err)
	}
	requests := fake.Requests()
	if len(requests) != 3 {
		t.Fatalf("commit requests = %d, want 3 (failed write + retried pending + new write)", len(requests))
	}
	if string(requests[1].Changes[0].Content) != string(requests[0].Changes[0].Content) {
		t.Fatalf("retried request content = %q, want the pending change %q", requests[1].Changes[0].Content, requests[0].Changes[0].Content)
	}
	content, err := os.ReadFile(filepath.Join(service.Root(), ".tasking", "ux", "personas", "newcomer.yaml"))
	if err != nil || !bytes.Contains(content, []byte("Updated")) {
		t.Fatalf("resource content = %q, %v; want the second write applied", content, err)
	}
}
