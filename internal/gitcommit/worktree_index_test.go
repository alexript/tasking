package gitcommit

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func TestWorktreeCommitterSynchronizesCleanIndex(t *testing.T) {
	root, _ := initIndexRepository(t, map[string]string{
		".tasking/entities/TSK-1.md": "old\n",
		"user.txt":                   "user\n",
	})
	for path, content := range map[string]string{
		".tasking/entities/TSK-1.md": "new\n",
		".tasking/entities/TSK-2.md": "created\n",
	} {
		writeIndexWorktreeFile(t, root, path, content)
	}
	worktree, err := DiscoverWorktree(root)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := NewWorktreeCommitter(worktree, Options{})
	if err != nil {
		t.Fatal(err)
	}
	result, err := committer.Commit(t.Context(), domain.CommitRequest{
		Message: "tasking: update resources",
		Changes: []domain.CommitChange{
			{Path: ".tasking/entities/TSK-1.md", Content: []byte("new\n"), Mode: domain.CommitFileModeRegular},
			{Path: ".tasking/entities/TSK-2.md", Content: []byte("created\n"), Mode: domain.CommitFileModeRegular},
		},
		Author: domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
	})
	if err != nil || !result.Created {
		t.Fatalf("commit = %#v, %v", result, err)
	}
	for _, path := range []string{".tasking/entities/TSK-1.md", ".tasking/entities/TSK-2.md"} {
		if status := gitIndexStatus(t, root, path); status != "" {
			t.Fatalf("status for %s = %q", path, status)
		}
	}
}

func TestWorktreeCommitterPreservesUserIndexAndWorktree(t *testing.T) {
	root, repository := initIndexRepository(t, map[string]string{
		".tasking/entities/TSK-1.md": "old\n",
		"other.txt":                  "base\n",
		"unstaged.txt":               "base\n",
	})
	writeIndexWorktreeFile(t, root, ".tasking/entities/TSK-1.md", "user staged\n")
	writeIndexWorktreeFile(t, root, "other.txt", "other staged\n")
	writeIndexWorktreeFile(t, root, "unstaged.txt", "user unstaged\n")
	writeIndexWorktreeFile(t, root, "untracked.txt", "leave untracked\n")
	native, err := repository.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := native.Add(".tasking/entities/TSK-1.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := native.Add("other.txt"); err != nil {
		t.Fatal(err)
	}
	idx, err := repository.Storer.Index()
	if err != nil {
		t.Fatal(err)
	}
	stagedResource, _ := idx.Entry(".tasking/entities/TSK-1.md")
	stagedOther, _ := idx.Entry("other.txt")
	stagedResourceHash := stagedResource.Hash
	stagedOtherHash := stagedOther.Hash
	writeIndexWorktreeFile(t, root, ".tasking/entities/TSK-1.md", "tasking\n")
	worktree, err := DiscoverWorktree(root)
	if err != nil {
		t.Fatal(err)
	}
	committer, _ := NewWorktreeCommitter(worktree, Options{})
	if _, err := committer.Commit(t.Context(), domain.CommitRequest{
		Message: "tasking: update resource",
		Changes: []domain.CommitChange{{Path: ".tasking/entities/TSK-1.md", Content: []byte("tasking\n"), Mode: domain.CommitFileModeRegular}},
		Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
	}); err != nil {
		t.Fatal(err)
	}
	idx, err = repository.Storer.Index()
	if err != nil {
		t.Fatal(err)
	}
	resourceEntry, _ := idx.Entry(".tasking/entities/TSK-1.md")
	otherEntry, _ := idx.Entry("other.txt")
	if resourceEntry.Hash != stagedResourceHash || otherEntry.Hash != stagedOtherHash {
		t.Fatalf("user index entries changed: resource=%s other=%s", resourceEntry.Hash, otherEntry.Hash)
	}
	if status := gitIndexStatus(t, root, ".tasking/entities/TSK-1.md"); !strings.HasPrefix(status, "MM ") {
		t.Fatalf("same-file staged status = %q", status)
	}
	for path, expected := range map[string]string{
		".tasking/entities/TSK-1.md": "tasking\n",
		"other.txt":                  "other staged\n",
		"unstaged.txt":               "user unstaged\n",
		"untracked.txt":              "leave untracked\n",
	} {
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil || string(content) != expected {
			t.Fatalf("worktree %s = %q, %v", path, content, err)
		}
	}
}

func TestWorktreeCommitterSynchronizesLinkedWorktreeIndex(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git executable is unavailable")
	}
	base := t.TempDir()
	root, _ := initIndexRepository(t, map[string]string{"base.txt": "base\n"})
	linked := filepath.Join(base, "linked")
	command := exec.Command("git", "worktree", "add", linked)
	command.Dir = root
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git worktree add: %v: %s", err, output)
	}
	mainIndexPath := filepath.Join(root, ".git", "index")
	mainIndexBefore, err := os.ReadFile(mainIndexPath)
	if err != nil {
		t.Fatal(err)
	}
	writeIndexWorktreeFile(t, linked, ".tasking/entities/TSK-1.md", "linked\n")
	worktree, err := DiscoverWorktree(linked)
	if err != nil {
		t.Fatal(err)
	}
	committer, _ := NewWorktreeCommitter(worktree, Options{})
	if _, err := committer.Commit(t.Context(), domain.CommitRequest{
		Message: "tasking: create linked resource",
		Changes: []domain.CommitChange{{Path: ".tasking/entities/TSK-1.md", Content: []byte("linked\n"), Mode: domain.CommitFileModeRegular}},
		Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
	}); err != nil {
		t.Fatal(err)
	}
	if status := gitIndexStatus(t, linked, ".tasking/entities/TSK-1.md"); status != "" {
		t.Fatalf("linked status = %q", status)
	}
	linkedIndexPath, err := committer.gitIndexPath()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(linkedIndexPath); err != nil {
		t.Fatalf("linked index = %s: %v", linkedIndexPath, err)
	}
	mainIndexAfter, err := os.ReadFile(mainIndexPath)
	if err != nil || !bytes.Equal(mainIndexBefore, mainIndexAfter) {
		t.Fatalf("main worktree index changed: %v", err)
	}
}

func initIndexRepository(t *testing.T, files map[string]string) (string, *gogit.Repository) {
	t.Helper()
	isolateGitConfig(t)
	root := filepath.Join(t.TempDir(), "repo")
	repository, err := gogit.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	worktree, err := repository.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		writeIndexWorktreeFile(t, root, path, files[path])
		if _, err := worktree.Add(path); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := worktree.Commit("initial", &gogit.CommitOptions{Author: &object.Signature{
		Name: "Tasking Test", Email: "tasking@example.test", When: time.Unix(1, 0),
	}}); err != nil {
		t.Fatal(err)
	}
	return root, repository
}

func writeIndexWorktreeFile(t *testing.T, root, path, content string) {
	t.Helper()
	absolute := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absolute, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func gitIndexStatus(t *testing.T, root, path string) string {
	t.Helper()
	command := exec.Command("git", "status", "--porcelain", "--", path)
	command.Dir = root
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git status: %v: %s", err, output)
	}
	return string(output)
}

func TestWorktreeCommitterRetriesIndexUpdateWithoutDuplicateCommit(t *testing.T) {
	root, repository := initIndexRepository(t, map[string]string{".tasking/entities/TSK-1.md": "old\n"})
	writeIndexWorktreeFile(t, root, ".tasking/entities/TSK-1.md", "new\n")
	worktree, err := DiscoverWorktree(root)
	if err != nil {
		t.Fatal(err)
	}
	committer, _ := NewWorktreeCommitter(worktree, Options{})
	indexPath, err := committer.gitIndexPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(indexPath+".lock", []byte("held by test"), 0o644); err != nil {
		t.Fatal(err)
	}
	request := domain.CommitRequest{
		Message: "tasking: update resource",
		Changes: []domain.CommitChange{{Path: ".tasking/entities/TSK-1.md", Content: []byte("new\n"), Mode: domain.CommitFileModeRegular}},
		Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
	}
	initialHead, err := repository.Head()
	if err != nil {
		t.Fatal(err)
	}
	first, err := committer.Commit(t.Context(), request)
	if first.Created || !errors.Is(err, ErrIndexUpdate) {
		t.Fatalf("locked commit = %#v, %v", first, err)
	}
	second, err := committer.Commit(t.Context(), request)
	if second.Created || !errors.Is(err, ErrIndexUpdate) {
		t.Fatalf("locked retry = %#v, %v", second, err)
	}
	if err := os.Remove(indexPath + ".lock"); err != nil {
		t.Fatal(err)
	}
	third, err := committer.Commit(t.Context(), request)
	if err != nil || !third.Created {
		t.Fatalf("recovered retry = %#v, %v", third, err)
	}
	fourth, err := committer.Commit(t.Context(), request)
	if err != nil || fourth.Created || fourth.CommitHash != third.CommitHash {
		t.Fatalf("idempotent retry = %#v, %v", fourth, err)
	}
	unchanged, err := repository.Head()
	if err != nil || unchanged.Hash().String() != third.CommitHash || unchanged.Hash() == initialHead.Hash() {
		t.Fatalf("retry changed HEAD incorrectly = %v, %v", unchanged, err)
	}
	if status := gitIndexStatus(t, root, ".tasking/entities/TSK-1.md"); status != "" {
		t.Fatalf("recovered status = %q", status)
	}
}

func TestWorktreeCommitterPreservesUnsupportedIndexFlags(t *testing.T) {
	root, _ := initIndexRepository(t, map[string]string{
		".tasking/entities/TSK-1.md": "old\n",
		"other.txt":                  "other\n",
	})
	runIndexGit(t, root, "update-index", "--assume-unchanged", "other.txt")
	indexPath := filepath.Join(root, ".git", "index")
	before, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	writeIndexWorktreeFile(t, root, ".tasking/entities/TSK-1.md", "new\n")
	worktree, err := DiscoverWorktree(root)
	if err != nil {
		t.Fatal(err)
	}
	committer, _ := NewWorktreeCommitter(worktree, Options{})
	request := domain.CommitRequest{
		Message: "tasking: update resource",
		Changes: []domain.CommitChange{{Path: ".tasking/entities/TSK-1.md", Content: []byte("new\n"), Mode: domain.CommitFileModeRegular}},
		Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
	}
	first, err := committer.Commit(t.Context(), request)
	if first.Created || !errors.Is(err, ErrIndexUpdate) {
		t.Fatalf("assume-valid commit = %#v, %v", first, err)
	}
	after, err := os.ReadFile(indexPath)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("unsupported index changed: %v", err)
	}
	if second, err := committer.Commit(t.Context(), request); second.Created || !errors.Is(err, ErrIndexUpdate) {
		t.Fatalf("assume-valid retry = %#v, %v", second, err)
	}
	runIndexGit(t, root, "update-index", "--no-assume-unchanged", "other.txt")
	third, err := committer.Commit(t.Context(), request)
	if err != nil || !third.Created {
		t.Fatalf("flag-cleared retry = %#v, %v", third, err)
	}
	if status := gitIndexStatus(t, root, ".tasking/entities/TSK-1.md"); status != "" {
		t.Fatalf("flag-cleared status = %q", status)
	}
}

func TestLosslessIndexValidationRejectsOptionalExtensions(t *testing.T) {
	root, _ := initIndexRepository(t, map[string]string{"file.txt": "content\n"})
	runIndexGit(t, root, "update-index", "--untracked-cache")
	data, err := os.ReadFile(filepath.Join(root, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateLosslessIndexUpdate(data); err == nil || !strings.Contains(err.Error(), "extension") {
		t.Fatalf("optional extension validation = %v", err)
	}
}

func runIndexGit(t *testing.T, root string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = root
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(arguments, " "), err, output)
	}
}

func TestWorktreeCommitterNoOpPreservesStagedParentVersion(t *testing.T) {
	const path = ".tasking/entities/TSK-1.md"
	root, repository := initIndexRepository(t, map[string]string{path: "old\n"})
	head, err := repository.Head()
	if err != nil {
		t.Fatal(err)
	}
	initial, err := repository.CommitObject(head.Hash())
	if err != nil {
		t.Fatal(err)
	}
	tree, err := initial.Tree()
	if err != nil {
		t.Fatal(err)
	}
	oldFile, err := tree.File(path)
	if err != nil {
		t.Fatal(err)
	}
	writeIndexWorktreeFile(t, root, path, "new\n")
	worktree, err := DiscoverWorktree(root)
	if err != nil {
		t.Fatal(err)
	}
	committer, _ := NewWorktreeCommitter(worktree, Options{})
	request := domain.CommitRequest{
		Message: "tasking: update resource",
		Changes: []domain.CommitChange{{Path: path, Content: []byte("new\n"), Mode: domain.CommitFileModeRegular}},
		Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
	}
	first, err := committer.Commit(t.Context(), request)
	if err != nil || !first.Created {
		t.Fatalf("initial update = %#v, %v", first, err)
	}
	runIndexGit(t, root, "update-index", "--cacheinfo", "100644,"+oldFile.Hash.String()+","+path)
	second, err := committer.Commit(t.Context(), request)
	if second.Created || !errors.Is(err, ErrIndexUpdate) {
		t.Fatalf("staged-parent no-op = %#v, %v", second, err)
	}
	idx, err := repository.Storer.Index()
	if err != nil {
		t.Fatal(err)
	}
	entry, err := idx.Entry(path)
	if err != nil || entry.Hash != oldFile.Hash {
		t.Fatalf("staged parent entry = %#v, %v", entry, err)
	}
	if status := gitIndexStatus(t, root, path); !strings.HasPrefix(status, "MM ") {
		t.Fatalf("staged parent status = %q", status)
	}
}
