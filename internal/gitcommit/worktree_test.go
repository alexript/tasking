package gitcommit

import (
	"errors"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	gogit "github.com/go-git/go-git/v5"
)

func TestDiscoverWorktreeNestedProjectAndPathPolicy(t *testing.T) {
	root := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := gogit.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(root, "nested", "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	worktree, err := DiscoverWorktree(project)
	if err != nil {
		t.Fatal(err)
	}
	if worktree.Root != root || worktree.ProjectRoot != project {
		t.Fatalf("worktree roots = %q, %q", worktree.Root, worktree.ProjectRoot)
	}
	result := worktree.ResolveResourcePath(".tasking/entities/TSK-1.md")
	if result.Status != PathResolved || result.Path != "nested/project/.tasking/entities/TSK-1.md" {
		t.Fatalf("resolved resource = %#v", result)
	}

	for _, resource := range []string{"", ".", "../outside.md", ".tasking/../outside.md", "/absolute.md", `.tasking\windows.md`, ".git/config"} {
		t.Run(resource, func(t *testing.T) {
			result := worktree.ResolveResourcePath(resource)
			if result.Status != PathConflict || result.Reason == "" {
				t.Fatalf("unsafe resource = %#v", result)
			}
		})
	}

	if err := os.MkdirAll(filepath.Join(project, "real"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(project, "alias")); err != nil {
		t.Fatal(err)
	}
	internal := worktree.ResolveResourcePath("alias/file.md")
	if internal.Status != PathResolved || internal.Path != "nested/project/real/file.md" {
		t.Fatalf("internal symlink = %#v", internal)
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("outside"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(project, "escape.md")); err != nil {
		t.Fatal(err)
	}
	escaped := worktree.ResolveResourcePath("escape.md")
	if escaped.Status != PathConflict || escaped.Reason == "" {
		t.Fatalf("escaping symlink = %#v", escaped)
	}
}

func TestDiscoverWorktreeProjectSymlink(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "target")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "alias")
	if err := os.Symlink(target, alias); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	assertWorktreeAlias(t, alias, target)
}

func assertWorktreeAlias(t *testing.T, alias, target string) {
	t.Helper()
	isolateGitConfig(t)
	if _, err := gogit.PlainInit(target, false); err != nil {
		t.Fatal(err)
	}
	worktree, err := DiscoverWorktree(alias)
	if err != nil {
		t.Fatalf("DiscoverWorktree(%s): %v", alias, err)
	}
	expectedRoot, err := canonicalDirectory(target)
	if err != nil {
		t.Fatal(err)
	}
	if worktree.Root != expectedRoot || worktree.ProjectRoot != expectedRoot {
		t.Fatalf("worktree roots = %q, %q, want %q", worktree.Root, worktree.ProjectRoot, expectedRoot)
	}
	const resource = ".tasking/entities/TSK-1.md"
	for _, created := range []bool{false, true} {
		if created {
			path := filepath.Join(alias, filepath.FromSlash(resource))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("task\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		resolved := worktree.ResolveResourcePath(resource)
		if resolved.Status != PathResolved || resolved.Path != resource {
			t.Fatalf("resource through alias (created=%v) = %#v", created, resolved)
		}
	}
	committer, err := NewWorktreeCommitter(worktree, Options{
		Author: domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := committer.Commit(t.Context(), domain.CommitRequest{
		Message: "tasking: create task TSK-1 through alias",
		Changes: []domain.CommitChange{{Path: resource, Content: []byte("task\n"), Mode: domain.CommitFileModeRegular}},
	})
	if err != nil {
		t.Fatalf("commit through alias: %v", err)
	}
	if !result.Created {
		t.Fatalf("alias commit = %#v", result)
	}
	assertCommitContent(t, worktree.Repository, result.CommitHash, resource, "task\n")
}

func TestDiscoverWorktreeDotGitFile(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "submodule")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := gogit.PlainInit(project, false); err != nil {
		t.Fatal(err)
	}
	metadata := filepath.Join(base, "metadata")
	if err := os.Rename(filepath.Join(project, ".git"), metadata); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".git"), []byte("gitdir: ../metadata\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	worktree, err := DiscoverWorktree(project)
	if err != nil {
		t.Fatal(err)
	}
	if worktree.Root != project {
		t.Fatalf("worktree root = %q, want %q", worktree.Root, project)
	}
	result := worktree.ResolveResourcePath(".tasking/config.yaml")
	if result.Status != PathResolved || result.Path != ".tasking/config.yaml" {
		t.Fatalf("resource = %#v", result)
	}
}

func TestDiscoverLinkedWorktree(t *testing.T) {
	base := t.TempDir()
	mainRoot := filepath.Join(base, "main")
	if err := os.MkdirAll(mainRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := gogit.PlainInit(mainRoot, false); err != nil {
		t.Fatal(err)
	}
	admin := filepath.Join(mainRoot, ".git", "worktrees", "linked")
	if err := os.MkdirAll(admin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(admin, "HEAD"), []byte("ref: refs/heads/linked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(admin, "commondir"), []byte("../..\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(base, "linked")
	if err := os.MkdirAll(linked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: "+admin+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	worktree, err := DiscoverWorktree(linked)
	if err != nil {
		t.Fatal(err)
	}
	if worktree.Root != linked {
		t.Fatalf("linked root = %q", worktree.Root)
	}
	result := worktree.ResolveResourcePath(".tasking/entities/TSK-1.md")
	if result.Status != PathResolved || result.Path != ".tasking/entities/TSK-1.md" {
		t.Fatalf("linked resource = %#v", result)
	}
}

func TestDiscoverWorktreeNoGitAndBareRepository(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := DiscoverWorktree(missing); err == nil || !strings.Contains(err.Error(), "canonicalize project root "+missing) {
		t.Fatalf("missing root error = %v", err)
	}
	if _, err := DiscoverWorktree(t.TempDir()); !errors.Is(err, ErrNoWorktree) {
		t.Fatalf("no-git error = %v", err)
	}
	bare := t.TempDir()
	if _, err := gogit.PlainInit(bare, true); err != nil {
		t.Fatal(err)
	}
	if _, err := DiscoverWorktree(bare); !errors.Is(err, ErrBareWorktree) {
		t.Fatalf("bare error = %v", err)
	}
}

func TestResourcePathIgnorePolicy(t *testing.T) {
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
		Message: "tasking: create tracked resource",
		Changes: []domain.CommitChange{{Path: ".tasking/tracked.md", Content: []byte("tracked\n")}},
		Author:  domain.CommitSignature{Name: "Tasking", Email: "tasking@example.test", When: time.Unix(1, 0)},
	}
	if _, err := committer.Commit(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".tasking/ignored.md\n.tasking/tracked.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, storage.ProjectDirName), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, storage.ProjectDirName, ".gitignore"), []byte("local*.md\n!local-keep.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".git", "info"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "info", "exclude"), []byte(".tasking/info-only.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	worktree, err := DiscoverWorktree(root)
	if err != nil {
		t.Fatal(err)
	}
	results := worktree.ResolveResourcePaths([]string{
		".tasking/ignored.md",
		".tasking/tracked.md",
		".tasking/local-drop.md",
		".tasking/local-keep.md",
		".tasking/info-only.md",
		".tasking/ordinary.md",
	})
	statuses := make([]PathStatus, len(results))
	for i, result := range results {
		statuses[i] = result.Status
		if result.Status != PathResolved && result.Reason == "" {
			t.Fatalf("result without reason = %#v", result)
		}
	}
	want := []PathStatus{PathSkipped, PathResolved, PathSkipped, PathResolved, PathSkipped, PathResolved}
	if !reflect.DeepEqual(statuses, want) {
		t.Fatalf("statuses = %v, want %v; results = %#v", statuses, want, results)
	}
}
