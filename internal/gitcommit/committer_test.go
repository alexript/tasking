package gitcommit

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func TestCommitterCreatesCommitWithoutTouchingIndex(t *testing.T) {
	root := t.TempDir()
	repository, err := gogit.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := New(repository)
	if err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 12, 18, 12, 0, 0, 0, time.FixedZone("MSK", 3*60*60))
	request := domain.CommitRequest{
		Operation: "create",
		Message:   "tasking: create task TSK-1",
		Changes: []domain.CommitChange{
			{Path: ".tasking/entities/TSK-1.md", Content: []byte("task\n")},
			{Path: ".tasking/documents/DOC-1.md", Content: []byte("document\n"), Mode: domain.CommitFileModeExecutable},
			{Path: "docs/keep.txt", Content: []byte("committed original\n")},
		},
		Author: domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: when},
	}
	first, err := committer.Commit(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	if !first.Created || first.CommitHash == "" || first.TreeHash == "" {
		t.Fatalf("first result = %#v", first)
	}
	if want := []string{".tasking/documents/DOC-1.md", ".tasking/entities/TSK-1.md", "docs/keep.txt"}; !reflect.DeepEqual(first.Paths, want) {
		t.Fatalf("paths = %v, want %v", first.Paths, want)
	}
	assertCommitContent(t, repository, first.CommitHash, ".tasking/entities/TSK-1.md", "task\n")
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	committedUserPath := filepath.Join(root, "docs", "keep.txt")
	if err := os.WriteFile(committedUserPath, []byte("user unstaged change\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	untrackedPath := filepath.Join(root, "untracked.txt")
	if err := os.WriteFile(untrackedPath, []byte("leave untracked\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	worktree, err := repository.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	userPath := filepath.Join(root, "user.txt")
	if err := os.WriteFile(userPath, []byte("staged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("user.txt"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(userPath, []byte("unstaged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	indexPath := filepath.Join(root, ".git", "index")
	indexBefore, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}

	secondRequest := request
	secondRequest.Message = "tasking: update task TSK-1"
	secondRequest.ExpectedHead = first.CommitHash
	secondRequest.Changes = []domain.CommitChange{
		{Path: ".tasking/entities/TSK-1.md", Content: []byte("updated\n")},
		{Path: ".tasking/documents/DOC-1.md", Remove: true},
	}
	second, err := committer.Commit(t.Context(), secondRequest)
	if err != nil {
		t.Fatal(err)
	}
	if !second.Created || second.CommitHash == first.CommitHash {
		t.Fatalf("second result = %#v", second)
	}
	commit, err := repository.CommitObject(plumbing.NewHash(second.CommitHash))
	if err != nil {
		t.Fatal(err)
	}
	if len(commit.ParentHashes) != 1 || commit.ParentHashes[0].String() != first.CommitHash {
		t.Fatalf("parents = %v", commit.ParentHashes)
	}
	if commit.Message != secondRequest.Message || !commit.Author.When.Equal(when) {
		t.Fatalf("commit metadata = %#v", commit)
	}
	assertCommitContent(t, repository, second.CommitHash, ".tasking/entities/TSK-1.md", "updated\n")
	assertCommitContent(t, repository, second.CommitHash, "docs/keep.txt", "committed original\n")
	tree, err := commit.Tree()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tree.File(".tasking/documents/DOC-1.md"); !errors.Is(err, object.ErrFileNotFound) {
		t.Fatalf("removed file error = %v", err)
	}
	if _, err := tree.File("user.txt"); !errors.Is(err, object.ErrFileNotFound) {
		t.Fatalf("staged user file entered commit: %v", err)
	}
	if _, err := tree.File("untracked.txt"); !errors.Is(err, object.ErrFileNotFound) {
		t.Fatalf("untracked user file entered commit: %v", err)
	}
	indexAfter, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(indexAfter, indexBefore) {
		t.Fatal("user index changed")
	}
	userContent, err := os.ReadFile(userPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(userContent) != "unstaged\n" {
		t.Fatalf("user worktree content = %q", userContent)
	}
	for path, expected := range map[string]string{
		committedUserPath: "user unstaged change\n",
		untrackedPath:     "leave untracked\n",
	} {
		content, err := os.ReadFile(path)
		if err != nil || string(content) != expected {
			t.Fatalf("worktree file %s = %q, %v", path, content, err)
		}
	}

	secondRequest.ExpectedHead = second.CommitHash
	third, err := committer.Commit(t.Context(), secondRequest)
	if err != nil {
		t.Fatal(err)
	}
	if third.Created || third.CommitHash != second.CommitHash {
		t.Fatalf("idempotent result = %#v", third)
	}
}

func TestCommitterRejectsInvalidRequests(t *testing.T) {
	repository, err := gogit.PlainInit(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := New(repository)
	if err != nil {
		t.Fatal(err)
	}
	valid := domain.CommitRequest{
		Message: "tasking: update",
		Changes: []domain.CommitChange{{Path: ".tasking/config.yaml", Content: []byte("schema_version: 1\n")}},
		Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
	}
	tests := []struct {
		name   string
		mutate func(*domain.CommitRequest)
	}{
		{name: "empty message", mutate: func(r *domain.CommitRequest) { r.Message = " " }},
		{name: "no changes", mutate: func(r *domain.CommitRequest) { r.Changes = nil }},
		{name: "absolute path", mutate: func(r *domain.CommitRequest) { r.Changes[0].Path = "/tmp/file" }},
		{name: "parent path", mutate: func(r *domain.CommitRequest) { r.Changes[0].Path = "../file" }},
		{name: "unclean path", mutate: func(r *domain.CommitRequest) { r.Changes[0].Path = ".tasking/../file" }},
		{name: "backslash", mutate: func(r *domain.CommitRequest) { r.Changes[0].Path = `.tasking\file` }},
		{name: "duplicate", mutate: func(r *domain.CommitRequest) { r.Changes = append(r.Changes, r.Changes[0]) }},
		{name: "mode", mutate: func(r *domain.CommitRequest) { r.Changes[0].Mode = 0777 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := valid
			request.Changes = append([]domain.CommitChange(nil), valid.Changes...)
			test.mutate(&request)
			if _, err := committer.Commit(t.Context(), request); !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("Commit() error = %v", err)
			}
		})
	}
	if _, err := repository.Head(); !errors.Is(err, plumbing.ErrReferenceNotFound) {
		t.Fatalf("HEAD changed after invalid requests: %v", err)
	}
}

func TestCommitterDetectsHeadConflictAndBareRepository(t *testing.T) {
	root := t.TempDir()
	repository, err := gogit.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := New(repository)
	if err != nil {
		t.Fatal(err)
	}
	request := domain.CommitRequest{
		Message:      "tasking: create",
		Changes:      []domain.CommitChange{{Path: ".tasking/config.yaml", Content: []byte("schema_version: 1\n")}},
		Author:       domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
		ExpectedHead: "0000000000000000000000000000000000000001",
	}
	if _, err := committer.Commit(t.Context(), request); !errors.Is(err, ErrHeadConflict) {
		t.Fatalf("unborn HEAD conflict = %v", err)
	}
	bare, err := gogit.PlainInit(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(bare); !errors.Is(err, gogit.ErrIsBareRepository) {
		t.Fatalf("bare repository error = %v", err)
	}
}

func assertCommitContent(t *testing.T, repository *gogit.Repository, hash, name, expected string) {
	t.Helper()
	commit, err := repository.CommitObject(plumbing.NewHash(hash))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := commit.Tree()
	if err != nil {
		t.Fatal(err)
	}
	file, err := tree.File(name)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := file.Reader()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	content, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != expected {
		t.Fatalf("%s content = %q, want %q", name, content, expected)
	}
}

func TestCommitterReadsTreesAfterExternalRepack(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git binary not available")
	}
	root := t.TempDir()
	repository, err := gogit.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := New(repository)
	if err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	first, err := committer.Commit(t.Context(), domain.CommitRequest{
		Operation: "create",
		Message:   "tasking: create TSK-1",
		Changes: []domain.CommitChange{
			{Path: ".tasking/entities/TSK-1.md", Content: []byte("task\n")},
			{Path: "docs/keep.txt", Content: []byte("keep\n")},
		},
		Author: domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: when},
	})
	if err != nil {
		t.Fatal(err)
	}

	// An external git process repacks the repository: the objects of the
	// base tree move into a pack the open storer has not seen yet.
	runIndexGit(t, root, "repack", "-ad")

	second, err := committer.Commit(t.Context(), domain.CommitRequest{
		Operation:    "update",
		Message:      "tasking: update TSK-1",
		ExpectedHead: first.CommitHash,
		Changes:      []domain.CommitChange{{Path: ".tasking/entities/TSK-1.md", Content: []byte("task updated\n")}},
		Author:       domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: when},
	})
	if err != nil {
		t.Fatalf("commit after external repack: %v", err)
	}
	assertCommitContent(t, repository, second.CommitHash, ".tasking/entities/TSK-1.md", "task updated\n")
}
