package gitcommit

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/gofrs/flock"
)

func TestHeadConflictRetryPreservesExternalCommit(t *testing.T) {
	repository, err := gogit.PlainInit(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := New(repository)
	if err != nil {
		t.Fatal(err)
	}
	first, err := committer.Commit(t.Context(), concurrencyRequest("first", ".tasking/base.md", "base"))
	if err != nil {
		t.Fatal(err)
	}
	external, err := New(repository)
	if err != nil {
		t.Fatal(err)
	}
	externalRequest := concurrencyRequest("external user commit", "user.txt", "user")
	externalRequest.ExpectedHead = first.CommitHash
	externalResult, err := external.Commit(t.Context(), externalRequest)
	if err != nil {
		t.Fatal(err)
	}
	conflicting := concurrencyRequest("tasking resource", ".tasking/resource.md", "resource")
	conflicting.ExpectedHead = first.CommitHash
	if _, err := committer.Commit(t.Context(), conflicting); !errors.Is(err, ErrHeadConflict) {
		t.Fatalf("conflict error = %v", err)
	}
	head, err := repository.Head()
	if err != nil || head.Hash().String() != externalResult.CommitHash {
		t.Fatalf("HEAD after conflict = %v, %v", head, err)
	}
	conflicting.ExpectedHead = externalResult.CommitHash
	retry, err := committer.Commit(t.Context(), conflicting)
	if err != nil {
		t.Fatal(err)
	}
	commit, err := repository.CommitObject(plumbing.NewHash(retry.CommitHash))
	if err != nil {
		t.Fatal(err)
	}
	if len(commit.ParentHashes) != 1 || commit.ParentHashes[0].String() != externalResult.CommitHash {
		t.Fatalf("retry parents = %v", commit.ParentHashes)
	}
	assertCommitContent(t, repository, retry.CommitHash, "user.txt", "user")
	assertCommitContent(t, repository, retry.CommitHash, ".tasking/resource.md", "resource")
}

func TestDetachedHeadUpdatesOnlyHead(t *testing.T) {
	repository, err := gogit.PlainInit(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := New(repository)
	if err != nil {
		t.Fatal(err)
	}
	first, err := committer.Commit(t.Context(), concurrencyRequest("first", ".tasking/base.md", "base"))
	if err != nil {
		t.Fatal(err)
	}
	branch, err := repository.Reference(plumbing.Master, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Storer.SetReference(plumbing.NewHashReference(plumbing.HEAD, plumbing.NewHash(first.CommitHash))); err != nil {
		t.Fatal(err)
	}
	request := concurrencyRequest("detached", ".tasking/detached.md", "detached")
	request.ExpectedHead = first.CommitHash
	second, err := committer.Commit(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	head, err := repository.Reference(plumbing.HEAD, false)
	if err != nil || head.Type() != plumbing.HashReference || head.Hash().String() != second.CommitHash {
		t.Fatalf("detached HEAD = %v, %v", head, err)
	}
	unchangedBranch, err := repository.Reference(plumbing.Master, false)
	if err != nil || unchangedBranch.Hash() != branch.Hash() {
		t.Fatalf("branch changed = %v, %v", unchangedBranch, err)
	}
	commit, err := repository.CommitObject(plumbing.NewHash(second.CommitHash))
	if err != nil || len(commit.ParentHashes) != 1 || commit.ParentHashes[0].String() != first.CommitHash {
		t.Fatalf("detached commit = %#v, %v", commit, err)
	}
}

func TestRepositoryLockSerializesIndependentCommitters(t *testing.T) {
	repository, err := gogit.PlainInit(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	committers := []*Committer{}
	for range 2 {
		committer, err := New(repository)
		if err != nil {
			t.Fatal(err)
		}
		committers = append(committers, committer)
	}
	const count = 8
	start := make(chan struct{})
	errorsChannel := make(chan error, count)
	var wait sync.WaitGroup
	for i := range count {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			_, err := committers[i%len(committers)].Commit(t.Context(), concurrencyRequest(
				fmt.Sprintf("commit %d", i), fmt.Sprintf(".tasking/%d.md", i), fmt.Sprintf("content %d", i),
			))
			errorsChannel <- err
		}()
	}
	close(start)
	wait.Wait()
	close(errorsChannel)
	for err := range errorsChannel {
		if err != nil {
			t.Fatal(err)
		}
	}
	head, err := repository.Head()
	if err != nil {
		t.Fatal(err)
	}
	finalHash := head.Hash().String()
	commits := 0
	for !head.Hash().IsZero() {
		commits++
		commit, err := repository.CommitObject(head.Hash())
		if err != nil {
			t.Fatal(err)
		}
		if len(commit.ParentHashes) == 0 {
			break
		}
		if len(commit.ParentHashes) != 1 {
			t.Fatalf("unexpected merge commit = %#v", commit)
		}
		head = plumbing.NewHashReference(head.Name(), commit.ParentHashes[0])
	}
	if commits != count {
		t.Fatalf("commit chain length = %d, want %d", commits, count)
	}
	for i := range count {
		assertCommitContent(t, repository, finalHash, fmt.Sprintf(".tasking/%d.md", i), fmt.Sprintf("content %d", i))
	}
}

func TestRepositoryLockHonorsContext(t *testing.T) {
	repository, err := gogit.PlainInit(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := New(repository)
	if err != nil {
		t.Fatal(err)
	}
	held := flock.New(committer.lockPath)
	locked, err := held.TryLock()
	if err != nil || !locked {
		t.Fatalf("lock test repository = %v, %v", locked, err)
	}
	defer held.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := committer.Commit(ctx, concurrencyRequest("blocked", ".tasking/blocked.md", "blocked")); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("lock wait error = %v", err)
	}
	if _, err := repository.Head(); !errors.Is(err, plumbing.ErrReferenceNotFound) {
		t.Fatalf("blocked commit changed HEAD: %v", err)
	}
}

func concurrencyRequest(message, path, content string) domain.CommitRequest {
	return domain.CommitRequest{
		Message: message,
		Changes: []domain.CommitChange{{Path: path, Content: []byte(content)}},
		Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
	}
}
