package mcpserver

import (
	"context"
	"fmt"

	"github.com/alexript/tasking/internal/buildinfo"
	gogit "github.com/go-git/go-git/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ServerInfoOutput struct {
	ServerVersion  string `json:"server_version"`
	ServerCommit   string `json:"server_commit"`
	ProjectGitHead string `json:"project_git_head"`
	ServerStale    bool   `json:"server_stale"`
	Hint           string `json:"hint,omitempty"`
}

func (s *Server) registerServerInfoTool() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_server_info", Description: "Report server build identity (version and commit) and whether the server binary is stale relative to the project git HEAD"}, s.serverInfoTool)
}

func (s *Server) serverInfoTool(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, ServerInfoOutput, error) {
	return nil, s.serverInfo(), nil
}

// serverInfo compares the commit baked into the server binary with the
// current git HEAD of the project root. A long-running MCP process keeps
// serving the code it was built from, so after source fixes land the binary
// becomes stale and the only remedy is restarting the process.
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
	if output.ServerCommit != head {
		output.ServerStale = true
		output.Hint = fmt.Sprintf("Server binary is stale: built from commit %s, project HEAD is %s. Restart the MCP server with a fresh build (go build .).",
			buildinfo.Short(output.ServerCommit), buildinfo.Short(head))
	}
	return output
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
