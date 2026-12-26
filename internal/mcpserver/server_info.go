package mcpserver

import (
	"context"
	"fmt"
	"github.com/alexript/tasking/internal/storage"
	"strings"

	"github.com/alexript/tasking/internal/buildinfo"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// projectDataDir is the on-disk project data directory the MCP server commits
// itself (entities, configuration, UX resources). Data-only commits under it
// move HEAD without changing the code the running binary was built from.
const projectDataDir = storage.ProjectDirName

type ServerInfoOutput struct {
	ServerVersion  string `json:"server_version"`
	ServerCommit   string `json:"server_commit"`
	ProjectGitHead string `json:"project_git_head"`
	ServerStale    bool   `json:"server_stale"`
	Hint           string `json:"hint,omitempty"`
}

func (s *Server) registerServerInfoTool() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_server_info", Description: "Report server build identity (version and commit) and whether the server binary is stale relative to the project git HEAD. Staleness compares the code trees: data-only commits under .tasking/ (entities, configuration, UX resources committed by the server itself) do not flag the server as stale."}, s.serverInfoTool)
}

func (s *Server) serverInfoTool(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, ServerInfoOutput, error) {
	return nil, s.serverInfo(), nil
}

// serverInfo compares the commit baked into the server binary with the
// current git HEAD of the project root. A long-running MCP process keeps
// serving the code it was built from, so after source fixes land the binary
// becomes stale and the only remedy is restarting the process. The server
// itself commits project data (entities, configuration, UX resources) under
// .tasking/, and those data-only commits move HEAD without changing the
// running code, so staleness is decided by the tree diff outside .tasking/.
func (s *Server) serverInfo() ServerInfoOutput {
	output := ServerInfoOutput{
		ServerVersion: s.version,
		ServerCommit:  buildinfo.CommitDigest(),
	}
	head := projectGitHead(s.Service.Root())
	if head == "" {
		if output.ServerCommit == "" {
			output.Hint = "Server binary carries no commit information and the project git HEAD is unavailable; staleness cannot be determined."
		} else {
			output.Hint = "Project git HEAD is unavailable; staleness cannot be determined."
		}
		return output
	}
	output.ProjectGitHead = head
	if output.ServerCommit == "" {
		output.Hint = "Server binary carries no commit information; staleness cannot be determined."
		return output
	}
	if output.ServerCommit == head {
		return output
	}
	changed, comparable := codeChangedSince(s.Service.Root(), output.ServerCommit, head)
	if !comparable || changed {
		output.ServerStale = true
		output.Hint = fmt.Sprintf("Server binary is stale: built from commit %s, project HEAD is %s. Restart the MCP server with a fresh build (go build .).",
			buildinfo.Short(output.ServerCommit), buildinfo.Short(head))
	}
	return output
}

// codeChangedSince reports whether the git tree at to differs from the tree
// at from outside the .tasking/ data directory. comparable is false when
// either commit cannot be resolved in the repository (for example a binary
// built from an unpushed commit); callers must then fall back to comparing
// commit hashes.
func codeChangedSince(root, from, to string) (changed bool, comparable bool) {
	repository, err := gogit.PlainOpenWithOptions(root, &gogit.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		return false, false
	}
	fromCommit, err := repository.CommitObject(plumbing.NewHash(from))
	if err != nil {
		return false, false
	}
	toCommit, err := repository.CommitObject(plumbing.NewHash(to))
	if err != nil {
		return false, false
	}
	fromTree, err := fromCommit.Tree()
	if err != nil {
		return false, false
	}
	toTree, err := toCommit.Tree()
	if err != nil {
		return false, false
	}
	changes, err := object.DiffTree(fromTree, toTree)
	if err != nil {
		return false, false
	}
	for _, change := range changes {
		name := change.To.Name
		if name == "" {
			name = change.From.Name
		}
		if name != projectDataDir && !strings.HasPrefix(name, projectDataDir+"/") {
			return true, true
		}
	}
	return false, true
}

func projectGitHead(root string) string {
	repository, err := gogit.PlainOpenWithOptions(root, &gogit.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		return ""
	}
	head, err := repository.Head()
	if err != nil {
		return ""
	}
	return head.Hash().String()
}
