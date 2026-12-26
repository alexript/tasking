package gitcommit

import (
	"bytes"
	"errors"
	"github.com/alexript/tasking/internal/storage"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// TestWorktreeMatrixIntegrationScenarios walks the temporary-repository
// integration matrix: unborn HEAD, a regular feature branch, a detached HEAD,
// a nested project root, a `.git` file repository, a linked worktree, one
// batch commit with mixed changes, and the no-git typed errors. Every scenario
// asserts the commit message, parents, exact committed path set, tree content,
// and that user staged, unstaged, and untracked files survive untouched.
func TestWorktreeMatrixIntegrationScenarios(t *testing.T) {
	t.Run("unborn head", func(t *testing.T) {
		isolateGitConfig(t)
		root := t.TempDir()
		if _, err := gogit.PlainInit(root, false); err != nil {
			t.Fatal(err)
		}
		staged, unstaged, untracked := seedUserFiles(t, root)
		result := matrixCommit(t, root, "tasking: create task TSK-1", []domain.CommitChange{
			{Path: ".tasking/entities/TSK-1.md", Content: []byte("task\n")},
			{Path: ".tasking/documents/DOC-1.md", Content: []byte("document\n")},
		})
		assertMatrixCommit(t, repositoryAt(t, root), result, "tasking: create task TSK-1", nil,
			[]string{".tasking/documents/DOC-1.md", ".tasking/entities/TSK-1.md"}, map[string]string{
				".tasking/entities/TSK-1.md":  "task\n",
				".tasking/documents/DOC-1.md": "document\n",
			}, nil)
		assertUserFilesSurvived(t, repositoryAt(t, root), staged, unstaged, untracked)
	})

	t.Run("feature branch", func(t *testing.T) {
		repository, root := initMatrixRepository(t, map[string]string{".tasking/entities/TSK-0.md": "base\n"})
		base := matrixHeadHash(t, repository)
		branch := plumbing.NewBranchReferenceName("feature/work")
		if err := repository.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, branch)); err != nil {
			t.Fatal(err)
		}
		if err := repository.Storer.SetReference(plumbing.NewHashReference(branch, base)); err != nil {
			t.Fatal(err)
		}
		staged, unstaged, untracked := seedUserFiles(t, root)
		result := matrixCommit(t, root, "tasking: update task TSK-0", []domain.CommitChange{
			{Path: ".tasking/entities/TSK-0.md", Content: []byte("updated\n")},
			{Path: ".tasking/entities/TSK-1.md", Content: []byte("created\n")},
		})
		assertMatrixCommit(t, repository, result, "tasking: update task TSK-0", []plumbing.Hash{base},
			[]string{".tasking/entities/TSK-0.md", ".tasking/entities/TSK-1.md"}, map[string]string{
				".tasking/entities/TSK-0.md": "updated\n",
				".tasking/entities/TSK-1.md": "created\n",
			}, nil)
		master, ok := matrixBranchHash(t, repository, "master")
		if !ok || master != base {
			t.Fatalf("master ref changed during a feature branch commit: %s (%v)", master, ok)
		}
		if head, err := repository.Head(); err != nil || head.Name() != branch {
			t.Fatalf("HEAD = %v, %v", head, err)
		}
		assertUserFilesSurvived(t, repository, staged, unstaged, untracked)
	})

	t.Run("detached head", func(t *testing.T) {
		repository, root := initMatrixRepository(t, map[string]string{".tasking/entities/TSK-0.md": "base\n"})
		base := matrixHeadHash(t, repository)
		if err := repository.Storer.SetReference(plumbing.NewHashReference(plumbing.HEAD, base)); err != nil {
			t.Fatal(err)
		}
		staged, unstaged, untracked := seedUserFiles(t, root)
		result := matrixCommit(t, root, "tasking: update task TSK-0", []domain.CommitChange{
			{Path: ".tasking/entities/TSK-0.md", Content: []byte("detached\n")},
		})
		assertMatrixCommit(t, repository, result, "tasking: update task TSK-0", []plumbing.Hash{base},
			[]string{".tasking/entities/TSK-0.md"}, map[string]string{".tasking/entities/TSK-0.md": "detached\n"}, nil)
		if head, err := repository.Head(); err != nil || head.Hash().String() != result.CommitHash || head.Name() != plumbing.HEAD {
			t.Fatalf("detached HEAD = %v, %v", head, err)
		}
		if master, ok := matrixBranchHash(t, repository, "master"); !ok || master != base {
			t.Fatalf("master ref changed during a detached HEAD commit: %s", master)
		}
		assertUserFilesSurvived(t, repository, staged, unstaged, untracked)
	})

	t.Run("nested project root", func(t *testing.T) {
		repository, root := initMatrixRepository(t, map[string]string{".tasking/entities/TSK-0.md": "base\n"})
		base := matrixHeadHash(t, repository)
		project := filepath.Join(root, "nested", "project")
		if err := os.MkdirAll(project, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "outside.txt"), []byte("outside\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		resource := filepath.Join(project, storage.ProjectDirName, storage.EntitiesDirName, "TSK-1.md")
		if err := os.MkdirAll(filepath.Dir(resource), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(resource, []byte("nested task\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		worktree, err := DiscoverWorktree(project)
		if err != nil {
			t.Fatal(err)
		}
		if worktree.Root != root || worktree.ProjectRoot != project {
			t.Fatalf("worktree roots = %q, %q", worktree.Root, worktree.ProjectRoot)
		}
		committer, err := NewWorktreeCommitter(worktree, Options{})
		if err != nil {
			t.Fatal(err)
		}
		result, err := committer.Commit(t.Context(), domain.CommitRequest{
			Message: "tasking: create task TSK-1 in nested project",
			Changes: []domain.CommitChange{{Path: ".tasking/entities/TSK-1.md", Content: []byte("nested task\n")}},
			Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(2, 0)},
		})
		if err != nil {
			t.Fatal(err)
		}
		assertMatrixCommit(t, repository, result, "tasking: create task TSK-1 in nested project", []plumbing.Hash{base},
			[]string{".tasking/entities/TSK-0.md", "nested/project/.tasking/entities/TSK-1.md"}, map[string]string{
				"nested/project/.tasking/entities/TSK-1.md": "nested task\n",
			}, []string{"nested/project/.tasking/entities/TSK-1.md"})
		outside, err := os.ReadFile(filepath.Join(root, "outside.txt"))
		if err != nil || string(outside) != "outside\n" {
			t.Fatalf("outside file = %q, %v", outside, err)
		}
	})

	t.Run("dot git file", func(t *testing.T) {
		repository, project := initMatrixRepository(t, map[string]string{".tasking/entities/TSK-0.md": "base\n"})
		base := matrixHeadHash(t, repository)
		base2 := t.TempDir()
		metadata := filepath.Join(base2, "metadata")
		if err := os.Rename(filepath.Join(project, ".git"), metadata); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(project, ".git"), []byte("gitdir: "+metadata+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		repository = repositoryAt(t, project)
		if err := os.WriteFile(filepath.Join(project, "untracked.txt"), []byte("leave untracked\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		result := matrixCommit(t, project, "tasking: create task TSK-1", []domain.CommitChange{
			{Path: ".tasking/entities/TSK-1.md", Content: []byte("dot git file\n")},
		})
		assertMatrixCommit(t, repository, result, "tasking: create task TSK-1", []plumbing.Hash{base},
			[]string{".tasking/entities/TSK-0.md", ".tasking/entities/TSK-1.md"}, map[string]string{".tasking/entities/TSK-1.md": "dot git file\n"}, []string{".tasking/entities/TSK-1.md"})
		untracked, err := os.ReadFile(filepath.Join(project, "untracked.txt"))
		if err != nil || string(untracked) != "leave untracked\n" {
			t.Fatalf("untracked file = %q, %v", untracked, err)
		}
	})

	t.Run("linked worktree", func(t *testing.T) {
		if _, err := exec.LookPath("git"); err != nil {
			t.Skip("Git executable is unavailable")
		}
		repository, mainRoot := initMatrixRepository(t, map[string]string{".tasking/entities/TSK-0.md": "base\n"})
		base := matrixHeadHash(t, repository)
		mainIndexPath := filepath.Join(mainRoot, ".git", "index")
		mainIndexBefore, err := os.ReadFile(mainIndexPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(mainRoot, "main-user.txt"), []byte("main user file\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		linked := filepath.Join(t.TempDir(), "linked")
		command := exec.Command("git", "worktree", "add", linked)
		command.Dir = mainRoot
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git worktree add: %v: %s", err, output)
		}
		if err := os.WriteFile(filepath.Join(linked, "linked-user.txt"), []byte("linked user file\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		result := matrixCommit(t, linked, "tasking: create task TSK-1 in linked worktree", []domain.CommitChange{
			{Path: ".tasking/entities/TSK-1.md", Content: []byte("linked\n")},
		})
		linkedRepository := repositoryAt(t, linked)
		assertMatrixCommit(t, linkedRepository, result, "tasking: create task TSK-1 in linked worktree", []plumbing.Hash{base},
			[]string{".tasking/entities/TSK-0.md", ".tasking/entities/TSK-1.md"}, map[string]string{".tasking/entities/TSK-1.md": "linked\n"}, []string{".tasking/entities/TSK-1.md"})
		if master, ok := matrixBranchHash(t, repository, "master"); !ok || master != base {
			t.Fatalf("main worktree ref changed during a linked worktree commit: %s", master)
		}
		if linkedBranch, ok := matrixBranchHash(t, linkedRepository, "linked"); !ok || linkedBranch.String() != result.CommitHash {
			t.Fatalf("linked branch = %s (%v), want %s", linkedBranch, ok, result.CommitHash)
		}
		mainIndexAfter, err := os.ReadFile(mainIndexPath)
		if err != nil || !bytes.Equal(mainIndexBefore, mainIndexAfter) {
			t.Fatalf("main worktree index changed: %v", err)
		}
		main, err := os.ReadFile(filepath.Join(mainRoot, "main-user.txt"))
		if err != nil || string(main) != "main user file\n" {
			t.Fatalf("main worktree user file = %q, %v", main, err)
		}
		linkedUser, err := os.ReadFile(filepath.Join(linked, "linked-user.txt"))
		if err != nil || string(linkedUser) != "linked user file\n" {
			t.Fatalf("linked user file = %q, %v", linkedUser, err)
		}
	})

	t.Run("batch commit", func(t *testing.T) {
		repository, root := initMatrixRepository(t, map[string]string{
			".tasking/entities/TSK-0.md":  "base\n",
			".tasking/documents/DOC-1.md": "obsolete\n",
		})
		base := matrixHeadHash(t, repository)
		staged, unstaged, untracked := seedUserFiles(t, root)
		result := matrixCommit(t, root, "tasking: batch 3 resources", []domain.CommitChange{
			{Path: ".tasking/entities/TSK-0.md", Content: []byte("rewritten\n")},
			{Path: ".tasking/documents/DOC-1.md", Remove: true},
			{Path: ".tasking/entities/TSK-1.md", Content: []byte("added\n")},
		})
		assertMatrixCommit(t, repository, result, "tasking: batch 3 resources", []plumbing.Hash{base},
			[]string{".tasking/entities/TSK-0.md", ".tasking/entities/TSK-1.md"}, map[string]string{
				".tasking/entities/TSK-0.md": "rewritten\n",
				".tasking/entities/TSK-1.md": "added\n",
			}, []string{".tasking/documents/DOC-1.md", ".tasking/entities/TSK-0.md", ".tasking/entities/TSK-1.md"})
		tree, err := commitTreeOf(t, repository, result.CommitHash)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tree.File(".tasking/documents/DOC-1.md"); err == nil {
			t.Fatal("removed document is still present in the tree")
		}
		assertUserFilesSurvived(t, repository, staged, unstaged, untracked)
	})

	t.Run("no git", func(t *testing.T) {
		empty := t.TempDir()
		if _, err := DiscoverWorktree(empty); !errors.Is(err, ErrNoWorktree) {
			t.Fatalf("no-git error = %v", err)
		}
		bare := t.TempDir()
		if _, err := gogit.PlainInit(bare, true); err != nil {
			t.Fatal(err)
		}
		if _, err := DiscoverWorktree(bare); !errors.Is(err, ErrBareWorktree) {
			t.Fatalf("bare error = %v", err)
		}
	})
}

func initMatrixRepository(t *testing.T, files map[string]string) (*gogit.Repository, string) {
	t.Helper()
	isolateGitConfig(t)
	root := t.TempDir()
	repository, err := gogit.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := repository.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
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
	return repository, root
}

func matrixCommit(t *testing.T, root, message string, changes []domain.CommitChange) domain.CommitResult {
	t.Helper()
	worktree, err := DiscoverWorktree(root)
	if err != nil {
		t.Fatal(err)
	}
	committer, err := NewWorktreeCommitter(worktree, Options{})
	if err != nil {
		t.Fatal(err)
	}
	result, err := committer.Commit(t.Context(), domain.CommitRequest{
		Message: message,
		Changes: changes,
		Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(2, 0)},
	})
	if err != nil {
		t.Fatalf("commit %q: %v", message, err)
	}
	if !result.Created {
		t.Fatalf("commit %q was not created: %#v", message, result)
	}
	return result
}

func repositoryAt(t *testing.T, root string) *gogit.Repository {
	t.Helper()
	repository, err := openRepository(root)
	if err != nil {
		t.Fatal(err)
	}
	return repository
}

func matrixHeadHash(t *testing.T, repository *gogit.Repository) plumbing.Hash {
	t.Helper()
	head, err := repository.Head()
	if err != nil {
		t.Fatal(err)
	}
	return head.Hash()
}

func matrixBranchHash(t *testing.T, repository *gogit.Repository, branch string) (plumbing.Hash, bool) {
	t.Helper()
	reference, err := repository.Reference(plumbing.NewBranchReferenceName(branch), true)
	if err != nil {
		return plumbing.ZeroHash, false
	}
	return reference.Hash(), true
}

func commitTreeOf(t *testing.T, repository *gogit.Repository, hash string) (*object.Tree, error) {
	commit, err := repository.CommitObject(plumbing.NewHash(hash))
	if err != nil {
		return nil, err
	}
	return commit.Tree()
}

func matrixCommitParents(t *testing.T, repository *gogit.Repository, hash string) []plumbing.Hash {
	t.Helper()
	commit, err := repository.CommitObject(plumbing.NewHash(hash))
	if err != nil {
		t.Fatal(err)
	}
	return commit.ParentHashes
}

func matrixTreePaths(t *testing.T, repository *gogit.Repository, hash string) []string {
	t.Helper()
	commit, err := repository.CommitObject(plumbing.NewHash(hash))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := commit.Tree()
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	if err := tree.Files().ForEach(func(file *object.File) error {
		paths = append(paths, file.Name)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	sort.Strings(paths)
	return paths
}

// assertMatrixCommit verifies the message, parent list, exact tree contents,
// and the exact committed path set reported by the result; resultPaths keeps
// removed resources that are no longer part of the final tree.
func assertMatrixCommit(t *testing.T, repository *gogit.Repository, result domain.CommitResult, message string, parents []plumbing.Hash, wantTreePaths []string, contents map[string]string, wantResultPaths []string) {
	t.Helper()
	if result.Message != message {
		t.Fatalf("commit message = %q, want %q", result.Message, message)
	}
	gotParents := matrixCommitParents(t, repository, result.CommitHash)
	if len(parents) == 0 {
		if len(gotParents) != 0 {
			t.Fatalf("commit parents = %v, want none", gotParents)
		}
	} else if !reflect.DeepEqual(gotParents, parents) {
		t.Fatalf("commit parents = %v, want %v", gotParents, parents)
	}
	treePaths := matrixTreePaths(t, repository, result.CommitHash)
	if !reflect.DeepEqual(treePaths, wantTreePaths) {
		t.Fatalf("tree paths = %v, want %v", treePaths, wantTreePaths)
	}
	if wantResultPaths == nil {
		wantResultPaths = wantTreePaths
	}
	if !reflect.DeepEqual(result.Paths, wantResultPaths) {
		t.Fatalf("result paths = %v, want %v", result.Paths, wantResultPaths)
	}
	for name, expected := range contents {
		assertCommitContent(t, repository, result.CommitHash, name, expected)
	}
}

// seedUserFiles stages a user file, leaves an unstaged change in the worktree,
// and writes an untracked file, returning their paths.
func seedUserFiles(t *testing.T, root string) (staged, unstaged, untracked string) {
	t.Helper()
	repository, err := gogit.PlainOpenWithOptions(root, &gogit.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := repository.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	staged = filepath.Join(root, "user-staged.txt")
	if err := os.WriteFile(staged, []byte("staged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("user-staged.txt"); err != nil {
		t.Fatal(err)
	}
	unstaged = staged
	if err := os.WriteFile(staged, []byte("unstaged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	untracked = filepath.Join(root, "user-untracked.txt")
	if err := os.WriteFile(untracked, []byte("leave untracked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return staged, unstaged, untracked
}

func assertUserFilesSurvived(t *testing.T, repository *gogit.Repository, staged, unstaged, untracked string) {
	t.Helper()
	index, err := repository.Storer.Index()
	if err != nil {
		t.Fatal(err)
	}
	entry, err := index.Entry("user-staged.txt")
	if err != nil {
		t.Fatalf("user staged entry missing: %v", err)
	}
	if content := matrixBlobContent(t, repository, entry.Hash); content != "staged\n" {
		t.Fatalf("user staged blob changed: %q", content)
	}
	if worktree, err := os.ReadFile(staged); err != nil || string(worktree) != "unstaged\n" {
		t.Fatalf("user unstaged worktree change = %q, %v", worktree, err)
	}
	untrackedContent, err := os.ReadFile(untracked)
	if err != nil || string(untrackedContent) != "leave untracked\n" {
		t.Fatalf("untracked file = %q, %v", untrackedContent, err)
	}
}

func matrixBlobContent(t *testing.T, repository *gogit.Repository, hash plumbing.Hash) string {
	t.Helper()
	blob, err := object.GetBlob(repository.Storer, hash)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := blob.Reader()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	content, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
