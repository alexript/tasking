package mcpserver_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/buildinfo"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func TestServerInfoWithoutGitRepository(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()

	var info mcpserver.ServerInfoOutput
	callTestTool(t, session, "tasking_server_info", map[string]any{}, &info)
	if info.ServerVersion != "dev" {
		t.Fatalf("server version = %#v", info)
	}
	if info.ProjectGitHead != "" || info.ServerStale {
		t.Fatalf("non-git project must not be flagged stale: %#v", info)
	}
	if info.Hint == "" {
		t.Fatalf("hint = %#v", info)
	}
}

func TestServerInfoIgnoresDataOnlyCommits(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	repository, err := gogit.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := repository.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	commitFile := func(path, content, message string) plumbing.Hash {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := worktree.Add(path); err != nil {
			t.Fatal(err)
		}
		hash, err := worktree.Commit(message, &gogit.CommitOptions{Author: &object.Signature{Name: "test", Email: "test@example.com"}})
		if err != nil {
			t.Fatal(err)
		}
		return hash
	}
	base := commitFile("main.go", "package main\n", "code base")
	session := connectTestServer(t, root)
	defer session.Close()

	original := buildinfo.Commit
	t.Cleanup(func() { buildinfo.Commit = original })
	buildinfo.Commit = base.String()

	dataHead := commitFile(".tasking/entities/data.md", "data\n", "tasking: data only")
	var dataInfo mcpserver.ServerInfoOutput
	callTestTool(t, session, "tasking_server_info", map[string]any{}, &dataInfo)
	if dataInfo.ProjectGitHead != dataHead.String() {
		t.Fatalf("project head = %q, want %q", dataInfo.ProjectGitHead, dataHead.String())
	}
	if dataInfo.ServerStale {
		t.Fatalf("data-only commit under .tasking/ flagged the server stale: %#v", dataInfo)
	}

	codeHead := commitFile("feature.go", "package main\n", "code change")
	var codeInfo mcpserver.ServerInfoOutput
	callTestTool(t, session, "tasking_server_info", map[string]any{}, &codeInfo)
	if codeInfo.ProjectGitHead != codeHead.String() {
		t.Fatalf("project head = %q, want %q", codeInfo.ProjectGitHead, codeHead.String())
	}
	if !codeInfo.ServerStale {
		t.Fatalf("code change must flag the server stale: %#v", codeInfo)
	}
}

func TestServerInfoFlagsStaleBinary(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	repository, err := gogit.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := repository.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "seed.txt"), []byte("seed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("seed.txt"); err != nil {
		t.Fatal(err)
	}
	commit, err := worktree.Commit("seed", &gogit.CommitOptions{Author: &object.Signature{Name: "test", Email: "test@example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()

	original := buildinfo.Commit
	t.Cleanup(func() { buildinfo.Commit = original })

	buildinfo.Commit = "0ddf00d0ddf00d0ddf00d0ddf00d0ddf00d00000"
	var info mcpserver.ServerInfoOutput
	callTestTool(t, session, "tasking_server_info", map[string]any{}, &info)
	if info.ProjectGitHead != commit.String() {
		t.Fatalf("project head = %q, want %q", info.ProjectGitHead, commit.String())
	}
	if !info.ServerStale {
		t.Fatalf("mismatched commits must be flagged stale: %#v", info)
	}
	if info.Hint == "" {
		t.Fatalf("hint = %#v", info)
	}

	buildinfo.Commit = commit.String()
	var fresh mcpserver.ServerInfoOutput
	callTestTool(t, session, "tasking_server_info", map[string]any{}, &fresh)
	if fresh.ServerStale {
		t.Fatalf("matching commit must not be flagged stale: %#v", fresh)
	}
	if fresh.Hint != "" {
		t.Fatalf("hint = %q", fresh.Hint)
	}
}
