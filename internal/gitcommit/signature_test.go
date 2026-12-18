package gitcommit

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func TestGitConfigSignaturesAreReproducibleWithFixedClock(t *testing.T) {
	isolateGitConfig(t)
	fixed := time.Date(2026, 12, 18, 15, 0, 0, 0, time.FixedZone("MSK", 3*60*60))
	var hashes []string
	for range 2 {
		repository, err := gogit.PlainInit(t.TempDir(), false)
		if err != nil {
			t.Fatal(err)
		}
		setGitUser(t, repository, "Git User", "git@example.test")
		committer, err := NewWithOptions(repository, Options{Now: func() time.Time { return fixed }})
		if err != nil {
			t.Fatal(err)
		}
		request := concurrencyRequest("tasking: reproducible", ".tasking/file.md", "content")
		request.Author = domain.CommitSignature{}
		result, err := committer.Commit(t.Context(), request)
		if err != nil {
			t.Fatal(err)
		}
		if result.CommitHash == "" || result.TreeHash == "" || result.Message != request.Message || len(result.Paths) != 1 || result.Paths[0] != ".tasking/file.md" {
			t.Fatalf("result metadata = %#v", result)
		}
		commit, err := repository.CommitObject(plumbing.NewHash(result.CommitHash))
		if err != nil {
			t.Fatal(err)
		}
		if commit.Author.Name != "Git User" || commit.Author.Email != "git@example.test" || !commit.Author.When.Equal(fixed) ||
			commit.Committer.Name != "Git User" || !commit.Committer.When.Equal(fixed) {
			t.Fatalf("signatures = %#v, %#v", commit.Author, commit.Committer)
		}
		hashes = append(hashes, result.CommitHash)
	}
	if hashes[0] != hashes[1] {
		t.Fatalf("fixed-input hashes differ = %v", hashes)
	}
}

func TestTaskingAndRequestSignatureOverridesAffectOnlyNewCommits(t *testing.T) {
	isolateGitConfig(t)
	repository, err := gogit.PlainInit(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	setGitUser(t, repository, "Git User", "git@example.test")
	fixed := time.Unix(100, 0)
	committer, err := NewWithOptions(repository, Options{
		Author:    domain.CommitSignature{Name: "Tasking Author", Email: "author@tasking.test"},
		Committer: domain.CommitSignature{Name: "Tasking Committer", Email: "committer@tasking.test"},
		Now:       func() time.Time { return fixed },
	})
	if err != nil {
		t.Fatal(err)
	}
	request := concurrencyRequest("first", ".tasking/file.md", "first")
	request.Author = domain.CommitSignature{}
	first, err := committer.Commit(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	firstCommit, _ := repository.CommitObject(plumbing.NewHash(first.CommitHash))
	if firstCommit.Author.Name != "Tasking Author" || firstCommit.Committer.Name != "Tasking Committer" {
		t.Fatalf("Tasking overrides = %#v, %#v", firstCommit.Author, firstCommit.Committer)
	}
	secondRequest := concurrencyRequest("second", ".tasking/file.md", "second")
	secondRequest.Author = domain.CommitSignature{Name: "Request Author", Email: "request@example.test", When: time.Unix(200, 0)}
	secondRequest.ExpectedHead = first.CommitHash
	second, err := committer.Commit(t.Context(), secondRequest)
	if err != nil {
		t.Fatal(err)
	}
	secondCommit, _ := repository.CommitObject(plumbing.NewHash(second.CommitHash))
	if secondCommit.Author.Name != "Request Author" || !secondCommit.Author.When.Equal(time.Unix(200, 0)) || secondCommit.Committer.Name != "Tasking Committer" {
		t.Fatalf("request override = %#v, %#v", secondCommit.Author, secondCommit.Committer)
	}
	unchangedFirst, _ := repository.CommitObject(plumbing.NewHash(first.CommitHash))
	if unchangedFirst.Author.Name != "Tasking Author" || unchangedFirst.Author.When.Equal(secondCommit.Author.When) {
		t.Fatalf("old commit changed = %#v", unchangedFirst.Author)
	}
}

func TestMissingAuthorConfigReturnsTypedPendingError(t *testing.T) {
	isolateGitConfig(t)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	repository, err := gogit.PlainInit(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := NewWithOptions(repository, Options{Now: func() time.Time { return time.Unix(1, 0) }})
	if err != nil {
		t.Fatal(err)
	}
	request := concurrencyRequest("missing signature", ".tasking/file.md", "content")
	request.Author = domain.CommitSignature{}
	_, err = committer.Commit(t.Context(), request)
	if !errors.Is(err, ErrAuthorNotConfigured) {
		t.Fatalf("missing author error = %v", err)
	}
	if _, headErr := repository.Head(); !errors.Is(headErr, plumbing.ErrReferenceNotFound) {
		t.Fatalf("missing author changed HEAD = %v", headErr)
	}
	entry, journalErr := NewJournal(t.TempDir()).RecordFailure(storage.ChangeSet{Operation: "create"}, request, err)
	if journalErr != nil || entry.Status != JournalPending {
		t.Fatalf("pending entry = %#v, %v", entry, journalErr)
	}
}

func TestNoOpCommitDoesNotRequireAuthorConfig(t *testing.T) {
	isolateGitConfig(t)
	repository, err := gogit.PlainInit(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := New(repository)
	if err != nil {
		t.Fatal(err)
	}
	request := concurrencyRequest("first", ".tasking/file.md", "content")
	first, err := committer.Commit(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	request.Author = domain.CommitSignature{}
	request.ExpectedHead = first.CommitHash
	result, err := committer.Commit(t.Context(), request)
	if err != nil || result.Created || result.CommitHash != first.CommitHash {
		t.Fatalf("no-op = %#v, %v", result, err)
	}
}

func isolateGitConfig(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
}

func setGitUser(t *testing.T, repository *gogit.Repository, name, email string) {
	t.Helper()
	config, err := repository.Config()
	if err != nil {
		t.Fatal(err)
	}
	config.User.Name = name
	config.User.Email = email
	if err := repository.SetConfig(config); err != nil {
		t.Fatal(err)
	}
}
