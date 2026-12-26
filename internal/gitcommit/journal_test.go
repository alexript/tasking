package gitcommit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func TestJournalPersistsDeduplicatesAndRetriesWithoutDuplicate(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	journal := NewJournal(root)
	journal.now = func() time.Time { return time.Unix(100, 0) }
	changes := storage.ChangeSet{Operation: "create", Entities: []domain.ID{"TSK-1"}}
	request := concurrencyRequest("tasking: create task TSK-1", ".tasking/entities/TSK-1.md", "resource")
	if err := changes.Add(storage.ResourceChange{Path: request.Changes[0].Path, Kind: storage.ChangeAdded, Content: request.Changes[0].Content}); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("read-only objects")
	fake := &testutil.FakeCommitter{Err: failure}
	first, err := journal.RecordFailure(changes, request, failure)
	if err != nil {
		t.Fatal(err)
	}
	second, err := journal.RecordFailure(changes, request, failure)
	if err != nil {
		t.Fatal(err)
	}
	if first.OperationID != second.OperationID || first.ResourceDigest == "" || first.Status != JournalPending {
		t.Fatalf("journal entries = %#v, %#v", first, second)
	}
	reopened := NewJournal(root)
	reopened.now = journal.now
	pending, err := reopened.Pending()
	if err != nil || len(pending) != 1 || pending[0].OperationID != first.OperationID {
		t.Fatalf("persisted pending = %#v, %v", pending, err)
	}
	if filepath.Dir(reopened.Directory()) != filepath.Join(state.ProjectDirectory(root)) {
		t.Fatalf("journal directory = %q", reopened.Directory())
	}

	fake.Err = nil
	fake.Result = domain.CommitResult{CommitHash: "abc", TreeHash: "tree", Created: true}
	result, err := reopened.Retry(t.Context(), first.OperationID, fake)
	if err != nil || result.CommitHash != "abc" || len(fake.Requests()) != 1 {
		t.Fatalf("retry = %#v, %v, calls %d", result, err, len(fake.Requests()))
	}
	if _, err := reopened.Retry(t.Context(), first.OperationID, fake); err != nil {
		t.Fatal(err)
	}
	if len(fake.Requests()) != 1 {
		t.Fatal("committed journal retry duplicated Git call")
	}
	entries, err := reopened.List()
	if err != nil || len(entries) != 1 || entries[0].Status != JournalCommitted || entries[0].CommitHash != "abc" {
		t.Fatalf("soft committed history = %#v, %v", entries, err)
	}
	pending, _ = reopened.Pending()
	if len(pending) != 0 {
		t.Fatalf("committed entry remains pending = %#v", pending)
	}
}

func TestJournalConflictRetryUsesCurrentHeadAndPreservesResources(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	repository, err := gogit.PlainInit(root, false)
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
	externalRequest := concurrencyRequest("external", "user.txt", "user")
	externalRequest.ExpectedHead = first.CommitHash
	external, err := committer.Commit(t.Context(), externalRequest)
	if err != nil {
		t.Fatal(err)
	}
	request := concurrencyRequest("tasking resource", ".tasking/resource.md", "resource")
	request.ExpectedHead = first.CommitHash
	_, commitErr := committer.Commit(t.Context(), request)
	if !errors.Is(commitErr, ErrHeadConflict) {
		t.Fatalf("expected HEAD conflict = %v", commitErr)
	}
	changes := storage.ChangeSet{Operation: "create", Entities: []domain.ID{"TSK-1"}}
	if err := changes.Add(storage.ResourceChange{Path: request.Changes[0].Path, Kind: storage.ChangeAdded, Content: request.Changes[0].Content}); err != nil {
		t.Fatal(err)
	}
	journal := NewJournal(root)
	entry, err := journal.RecordFailure(changes, request, commitErr)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Status != JournalConflict || entry.BaseHead != first.CommitHash {
		t.Fatalf("conflict entry = %#v", entry)
	}
	resourcePath := filepath.Join(root, storage.ProjectDirName, "resource.md")
	if err := os.MkdirAll(filepath.Dir(resourcePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(resourcePath, []byte("resource"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := NewJournal(root).Retry(t.Context(), entry.OperationID, committer)
	if err != nil {
		t.Fatal(err)
	}
	commit, err := repository.CommitObject(plumbing.NewHash(result.CommitHash))
	if err != nil || len(commit.ParentHashes) != 1 || commit.ParentHashes[0].String() != external.CommitHash {
		t.Fatalf("retried commit = %#v, %v", commit, err)
	}
	assertCommitContent(t, repository, result.CommitHash, "user.txt", "user")
	content, err := os.ReadFile(resourcePath)
	if err != nil || string(content) != "resource" {
		t.Fatalf("resource mutated during retry = %q, %v", content, err)
	}
	headBefore, _ := repository.Head()
	if _, err := journal.Retry(t.Context(), entry.OperationID, committer); err != nil {
		t.Fatal(err)
	}
	headAfter, _ := repository.Head()
	if headBefore.Hash() != headAfter.Hash() {
		t.Fatal("committed retry created a duplicate commit")
	}
}

func TestJournalRejectsDigestTampering(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	journal := NewJournal(root)
	request := concurrencyRequest("message", ".tasking/file.md", "original")
	entry, err := journal.RecordFailure(storage.ChangeSet{Operation: "update"}, request, errors.New("failure"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(journal.path(entry.OperationID))
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(data), "b3JpZ2luYWw=", "dGFtcGVyZWQ=", 1)
	if tampered == string(data) {
		t.Fatal("test journal does not contain encoded content")
	}
	if err := os.WriteFile(journal.path(entry.OperationID), []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := journal.Load(entry.OperationID); err == nil {
		t.Fatal("tampered journal digest was accepted")
	}
}
