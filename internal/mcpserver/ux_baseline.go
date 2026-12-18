package mcpserver

import (
	"context"

	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UXSaveBaselineInput struct {
	ReportID      string `json:"report_id"`
	Name          string `json:"name"`
	CopySnapshots bool   `json:"copy_snapshots,omitempty"`
}

type UXSaveBaselineOutput struct {
	Name           string           `json:"name"`
	SourceReportID string           `json:"source_report_id"`
	Paths          ux.BaselinePaths `json:"paths"`
	CopySnapshots  bool             `json:"copy_snapshots"`
}

func (s *Server) registerUXBaselineTool() {
	addTool(s.MCP, &mcp.Tool{Name: "tasking_ux_save_baseline", Description: "Save a versioned UX baseline under .tasking/ux/baselines"}, s.uxSaveBaselineTool)
}

func (s *Server) uxSaveBaselineTool(_ context.Context, _ *mcp.CallToolRequest, input UXSaveBaselineInput) (*mcp.CallToolResult, UXSaveBaselineOutput, error) {
	paths, err := ux.NewBaselineStore(s.Service.Root()).Save(input.Name, input.ReportID, input.CopySnapshots)
	if err != nil {
		return nil, UXSaveBaselineOutput{}, err
	}
	return nil, UXSaveBaselineOutput{Name: input.Name, SourceReportID: input.ReportID, Paths: paths, CopySnapshots: input.CopySnapshots}, nil
}
