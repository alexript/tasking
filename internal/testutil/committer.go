package testutil

import (
	"context"
	"sync"

	"github.com/alexript/tasking/internal/domain"
)

type FakeCommitter struct {
	mu       sync.Mutex
	requests []domain.CommitRequest
	Result   domain.CommitResult
	Err      error
}

func (f *FakeCommitter) Commit(ctx context.Context, request domain.CommitRequest) (domain.CommitResult, error) {
	if err := ctx.Err(); err != nil {
		return domain.CommitResult{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, CloneCommitRequest(request))
	return f.Result, f.Err
}

func (f *FakeCommitter) Requests() []domain.CommitRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	result := make([]domain.CommitRequest, len(f.requests))
	for i, request := range f.requests {
		result[i] = CloneCommitRequest(request)
	}
	return result
}

func CloneCommitRequest(request domain.CommitRequest) domain.CommitRequest {
	clone := request
	clone.Changes = make([]domain.CommitChange, len(request.Changes))
	for i, change := range request.Changes {
		clone.Changes[i] = change
		clone.Changes[i].Content = append([]byte(nil), change.Content...)
	}
	return clone
}
