package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/gitcommit"
	"github.com/alexript/tasking/internal/storage"
)

var ErrGitCommit = errors.New("git commit failed")

type GitCommitError struct {
	Operation string
	Err       error
}

func (e *GitCommitError) Error() string {
	return fmt.Sprintf("%s: %s: %v", ErrGitCommit, e.Operation, e.Err)
}

func (e *GitCommitError) Unwrap() []error { return []error{ErrGitCommit, e.Err} }

type CommitRequestBuilder func(storage.ChangeSet) (domain.CommitRequest, error)

type WriteDecorator struct {
	committer domain.Committer
	build     CommitRequestBuilder
	journal   *gitcommit.Journal
}

func NewWriteDecorator(committer domain.Committer, build CommitRequestBuilder, journals ...*gitcommit.Journal) *WriteDecorator {
	decorator := &WriteDecorator{committer: committer, build: build}
	if len(journals) > 0 {
		decorator.journal = journals[0]
	}
	return decorator
}

func (d *WriteDecorator) Commit(ctx context.Context, changes storage.ChangeSet) (domain.CommitResult, error) {
	if changes.Empty() || d == nil || d.committer == nil {
		return domain.CommitResult{}, nil
	}
	if d.build == nil {
		return domain.CommitResult{}, &GitCommitError{Operation: changes.Operation, Err: errors.New("commit request builder is not configured")}
	}
	request, err := d.build(changes.Clone())
	if err != nil {
		return domain.CommitResult{}, &GitCommitError{Operation: changes.Operation, Err: err}
	}
	request.Operation = changes.Operation
	request.Changes = changes.CommitChanges()
	result, err := d.committer.Commit(ctx, request)
	if err != nil {
		if d.journal != nil {
			// The resource write already landed; record the failure so a
			// later write retries the commit. A journal failure must not
			// mask the original commit error.
			_, _ = d.journal.RecordFailure(changes, request, err)
		}
		return domain.CommitResult{}, &GitCommitError{Operation: changes.Operation, Err: err}
	}
	return result, nil
}

func RunWrite[T any](ctx context.Context, decorator *WriteDecorator, write func() (T, storage.ChangeSet, error)) (T, domain.CommitResult, error) {
	value, changes, err := write()
	if err != nil {
		return value, domain.CommitResult{}, err
	}
	result, err := decorator.Commit(ctx, changes)
	return value, result, err
}
