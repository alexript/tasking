package mcpserver

import (
	"context"
	"fmt"

	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UXSaveBaselineInput struct {
	ReportID string `json:"report_id"`
	Name     string `json:"name"`
	// CopySnapshots embeds full before/after snapshots into the baseline.
	CopySnapshots bool `json:"copy_snapshots,omitempty"`
	// AllowStaleServer permits recording a baseline from a server binary that
	// predates the project git HEAD; without it the write is rejected so a
	// nondeterministic stale build cannot poison the regression detector.
	AllowStaleServer bool `json:"allow_stale_server,omitempty"`
}

type UXSaveBaselineOutput struct {
	Name           string           `json:"name"`
	SourceReportID string           `json:"source_report_id"`
	Paths          ux.BaselinePaths `json:"paths"`
	CopySnapshots  bool             `json:"copy_snapshots"`
	ServerStale    bool             `json:"server_stale"`
	Warning        string           `json:"warning,omitempty"`
}

func (s *Server) registerUXBaselineTool() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_save_baseline", Description: "Save a versioned UX baseline under .tasking/ux/baselines"}, s.uxSaveBaselineTool)
}

func (s *Server) uxSaveBaselineTool(ctx context.Context, _ *mcp.CallToolRequest, input UXSaveBaselineInput) (*mcp.CallToolResult, UXSaveBaselineOutput, error) {
	info := s.serverInfo()
	if info.ServerStale && !input.AllowStaleServer {
		return nil, UXSaveBaselineOutput{}, fmt.Errorf(
			"%s Rebuild and restart the MCP server, or pass allow_stale_server=true to record a baseline from this binary anyway", info.Hint)
	}
	paths, err := s.Service.SaveUXBaseline(ctx, input.Name, input.ReportID, input.CopySnapshots)
	if err != nil {
		return nil, UXSaveBaselineOutput{}, err
	}
	return nil, UXSaveBaselineOutput{
		Name: input.Name, SourceReportID: input.ReportID, Paths: paths, CopySnapshots: input.CopySnapshots,
		ServerStale: info.ServerStale, Warning: staleServerWarning(info),
	}, nil
}
