package service

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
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
	})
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
	})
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
	})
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
	})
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
