package testutil

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestFakeCommitterCapturesIndependentRequest(t *testing.T) {
	var _ domain.Committer = (*FakeCommitter)(nil)
	expected := errors.New("commit failed")
	fake := &FakeCommitter{
		Result: domain.CommitResult{CommitHash: "abc", Created: true},
		Err:    expected,
	}
	request := domain.CommitRequest{
		Operation: "create",
		Message:   "tasking: create task",
		Changes: []domain.CommitChange{{
			Path:    ".tasking/entities/TSK-1.md",
			Content: []byte("original"),
		}},
		Author: domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
	}
	result, err := fake.Commit(context.Background(), request)
	if !errors.Is(err, expected) || result.CommitHash != "abc" {
		t.Fatalf("Commit() = %#v, %v", result, err)
	}
	request.Changes[0].Content[0] = 'X'
	captured := fake.Requests()
	if len(captured) != 1 || string(captured[0].Changes[0].Content) != "original" {
		t.Fatalf("captured requests = %#v", captured)
	}
	captured[0].Changes[0].Content[0] = 'Y'
	if string(fake.Requests()[0].Changes[0].Content) != "original" {
		t.Fatal("Requests returned mutable fake state")
	}
}

func TestFakeCommitterHonorsCancelledContext(t *testing.T) {
	fake := &FakeCommitter{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := fake.Commit(ctx, domain.CommitRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Commit() error = %v", err)
	}
	if len(fake.Requests()) != 0 {
		t.Fatal("cancelled call was captured")
	}
}
