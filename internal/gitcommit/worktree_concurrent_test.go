package gitcommit

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/gofrs/flock"
)

func TestWorktreeCommitterConcurrentProcessesKeepIndexConsistent(t *testing.T) {
	root, _ := initIndexRepository(t, map[string]string{".tasking/entities/TSK-0.md": "base\n"})
	command := exec.Command(os.Args[0], "-test.run=^TestWorktreeIndexHelperProcess$")
	command.Env = append(os.Environ(), "TASKING_INDEX_HELPER=1", "TASKING_INDEX_ROOT="+root)
	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := command.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	helperOutput := make(chan string, 1)
	go func() {
		data := &bytes.Buffer{}
		_, _ = data.ReadFrom(stdout)
		_, _ = data.ReadFrom(stderr)
		helperOutput <- data.String()
	}()
	for index := 1; index <= 6; index++ {
		time.Sleep(3 * time.Millisecond)
		path := fmt.Sprintf(".tasking/entities/TSK-P%d.md", index)
		content := fmt.Sprintf("parent %d\n", index)
		writeIndexWorktreeFile(t, root, path, content)
		commitConcurrentResource(t, root, path, content, fmt.Sprintf("tasking: create parent %d", index))
		assertTaskingIndexMatchesHead(t, root)
	}
	select {
	case output := <-helperOutput:
		if !strings.Contains(output, "helper-done") {
			t.Fatalf("helper output = %q", output)
		}
	case <-time.After(30 * time.Second):
		_ = command.Process.Kill()
		t.Fatal("helper process did not finish")
	}
	if err := command.Wait(); err != nil {
		t.Fatal(err)
	}
	assertTaskingIndexMatchesHead(t, root)
	assertConcurrentHistoryComplete(t, root, 13)
}

func TestWorktreeIndexHelperProcess(t *testing.T) {
	if os.Getenv("TASKING_INDEX_HELPER") != "1" {
		return
	}
	root := os.Getenv("TASKING_INDEX_ROOT")
	for index := 1; index <= 6; index++ {
		time.Sleep(3 * time.Millisecond)
		path := fmt.Sprintf(".tasking/entities/TSK-H%d.md", index)
		content := fmt.Sprintf("helper %d\n", index)
		absolute := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(absolute, []byte(content), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := commitConcurrentResourceExit(root, path, content, fmt.Sprintf("tasking: create helper %d", index)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Println("helper-done")
	os.Exit(0)
}

func commitConcurrentResource(t *testing.T, root, path, content, message string) {
	t.Helper()
	if err := commitConcurrentResourceExit(root, path, content, message); err != nil {
		t.Fatal(err)
	}
}

func commitConcurrentResourceExit(root, path, content, message string) error {
	worktree, err := DiscoverWorktree(root)
	if err != nil {
		return err
	}
	committer, err := NewWorktreeCommitter(worktree, Options{})
	if err != nil {
		return err
	}
	result, err := committer.Commit(context.Background(), domain.CommitRequest{
		Message: message,
		Changes: []domain.CommitChange{{Path: path, Content: []byte(content), Mode: domain.CommitFileModeRegular}},
		Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(2, 0)},
	})
	if err != nil {
		return err
	}
	if !result.Created {
		return fmt.Errorf("commit %s was not created", path)
	}
	return nil
}

// assertTaskingIndexMatchesHead holds the repository lock and verifies that
// the index never contradicts HEAD and the worktree for Tasking resources:
// every HEAD path has a stage-0 index entry with the same blob whose content
// matches the worktree, and no Tasking index entry points to a missing path.
func assertTaskingIndexMatchesHead(t *testing.T, root string) {
	t.Helper()
	repository, err := gogit.PlainOpenWithOptions(root, &gogit.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		t.Fatal(err)
	}
	lock := flock.New(filepath.Join(root, ".git", "tasking.lock"))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	locked, err := lock.TryLockContext(ctx, 10*time.Millisecond)
	if err != nil || !locked {
		t.Fatalf("repository lock = %v, %v", locked, err)
	}
	defer func() { _ = lock.Unlock() }()
	head, err := repository.Head()
	if err != nil {
		t.Fatal(err)
	}
	commit, err := repository.CommitObject(head.Hash())
	if err != nil {
		t.Fatal(err)
	}
	tree, err := commit.Tree()
	if err != nil {
		t.Fatal(err)
	}
	index, err := repository.Storer.Index()
	if err != nil {
		t.Fatal(err)
	}
	headPaths := map[string]bool{}
	checked := 0
	if err := tree.Files().ForEach(func(file *object.File) error {
		checked++
		headPaths[file.Name] = true
		entry, err := index.Entry(file.Name)
		if err != nil {
			t.Fatalf("HEAD path %s is missing from the index: %v", file.Name, err)
		}
		if entry.Hash != file.Hash || entry.Stage != 0 {
			t.Fatalf("index entry for %s = hash %s stage %d, HEAD blob = %s", file.Name, entry.Hash, entry.Stage, file.Hash)
		}
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file.Name)))
		if err != nil || !bytes.Equal(content, []byte(mustFileContent(t, file))) {
			t.Fatalf("worktree content for %s diverges from HEAD: %v", file.Name, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("HEAD tree is empty")
	}
	for _, entry := range index.Entries {
		if !strings.HasPrefix(entry.Name, ".tasking/") || headPaths[entry.Name] {
			continue
		}
		t.Fatalf(".tasking entry %s is in the index but missing from HEAD", entry.Name)
	}
}

func mustFileContent(t *testing.T, file *object.File) string {
	t.Helper()
	content, err := file.Contents()
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func assertConcurrentHistoryComplete(t *testing.T, root string, wantCommits int) {
	t.Helper()
	repository, err := gogit.PlainOpenWithOptions(root, &gogit.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		t.Fatal(err)
	}
	head, err := repository.Head()
	if err != nil {
		t.Fatal(err)
	}
	commits := 0
	for hash := head.Hash(); ; {
		commit, err := repository.CommitObject(hash)
		if err != nil {
			t.Fatal(err)
		}
		commits++
		if commit.NumParents() == 0 {
			break
		}
		hash = commit.ParentHashes[0]
	}
	if commits != wantCommits {
		t.Fatalf("commit history has %d commits, want %d", commits, wantCommits)
	}
}
