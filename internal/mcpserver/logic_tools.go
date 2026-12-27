package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// LogicListInput lists the logic source files and definitions of the
// layers; the layer filter restricts the listing to one layer.
type LogicListInput struct {
	Layer string `json:"layer,omitempty" jsonschema:"optional layer filter: builtin, personal, or project"`
}

type LogicFileView struct {
	Layer     string `json:"layer"`
	Name      string `json:"name"`
	LineCount int    `json:"line_count"`
}

type LogicDefinitionView struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Layer  string `json:"layer"`
	File   string `json:"file"`
	Line   int    `json:"line"`
	Winner bool   `json:"winner" jsonschema:"true when this occurrence supplies the effective definition of the name"`
}

type LogicLoadIssueView struct {
	Layer    string `json:"layer,omitempty"`
	File     string `json:"file,omitempty"`
	Position string `json:"position,omitempty"`
	Message  string `json:"message"`
}

type LogicListOutput struct {
	Files       []LogicFileView       `json:"files"`
	Definitions []LogicDefinitionView `json:"definitions"`
	Issues      []LogicLoadIssueView  `json:"issues"`
}

// LogicReadInput reads one logic source file of one layer.
type LogicReadInput struct {
	Layer string `json:"layer" jsonschema:"source layer: builtin, personal, or project"`
	File  string `json:"file" jsonschema:"source file name"`
}

type LogicReadOutput struct {
	Layer     string `json:"layer"`
	File      string `json:"file"`
	LineCount int    `json:"line_count"`
	Content   string `json:"content"`
}

type LogicValidateInput struct {
	Layer string `json:"layer" jsonschema:"source layer: builtin, personal, or project"`
	File  string `json:"file" jsonschema:"source file name to validate in an isolated interpreter"`
}

type LogicValidateOutput struct {
	Layer string              `json:"layer"`
	File  string              `json:"file"`
	Valid bool                `json:"valid"`
	Issue *LogicLoadIssueView `json:"issue,omitempty"`
}

type LogicReloadInput struct{}

type LogicReloadOutput struct {
	Diagnostics []service.LogicDiagnostic  `json:"diagnostics"`
	Layers      []service.LogicLayerReport `json:"layers"`
	HooksBefore []string                   `json:"hooks_before"`
	HooksAfter  []string                   `json:"hooks_after"`
}

// LogicDiagnosticsInput reads the unified logic diagnostics journal; the
// layer filter keeps only the entries of one layer (load entries carry a
// layer, runtime entries do not and are dropped by the filter).
type LogicDiagnosticsInput struct {
	Layer string `json:"layer,omitempty" jsonschema:"optional layer filter: builtin, personal, or project"`
}

type LogicDiagnosticsOutput struct {
	Diagnostics []service.LogicDiagnostic `json:"diagnostics"`
}

func (s *Server) registerLogicTools() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_logic_list", Description: "List the business-logic source files and definitions of every layer, with the winning origin of every definition and the layer load issues"}, s.logicListTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_logic_read", Description: "Read one logic source file of one layer (built-in, personal, or project) with its content"}, s.logicReadTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_logic_diagnostics", Description: "Read the unified logic diagnostics journal: load errors of the layers and runtime errors of the rule hooks, with file, layer, position, and reason"}, s.logicDiagnosticsTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_logic_validate", Description: "Validate one logic source file in an isolated interpreter without changing the active engine or diagnostics journal"}, s.logicValidateTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_logic_reload", Description: "Reload every business-logic layer through the application service and return the active sources, definitions, diagnostics, and hook changes"}, s.logicReloadTool)
}

// parseLogicLayer resolves one layer name, or an error naming the allowed
// values.
func parseLogicLayer(value string) (logic.Layer, error) {
	switch value {
	case logic.LayerBuiltin.String():
		return logic.LayerBuiltin, nil
	case logic.LayerPersonal.String():
		return logic.LayerPersonal, nil
	case logic.LayerProject.String():
		return logic.LayerProject, nil
	}
	return logic.LayerBuiltin, fmt.Errorf("invalid layer %q; allowed: builtin, personal, project", value)
}

func (s *Server) logicListTool(_ context.Context, _ *mcp.CallToolRequest, input LogicListInput) (*mcp.CallToolResult, LogicListOutput, error) {
	filter, err := optionalLogicLayer(input.Layer)
	if err != nil {
		return nil, LogicListOutput{}, err
	}
	report := s.Service.LogicSources()
	output := LogicListOutput{Files: []LogicFileView{}, Definitions: []LogicDefinitionView{}, Issues: []LogicLoadIssueView{}}
	for _, group := range report.Groups {
		if filter >= 0 && group.Layer != filter {
			continue
		}
		for _, file := range group.Files {
			output.Files = append(output.Files, LogicFileView{Layer: group.Layer.String(), Name: file.Name, LineCount: file.LineCount})
		}
	}
	for _, origin := range s.Service.LogicDefinitions() {
		if filter >= 0 && origin.Layer != filter {
			continue
		}
		output.Definitions = append(output.Definitions, LogicDefinitionView{
			Name: origin.Name, Kind: origin.Kind, Layer: origin.Layer.String(),
			File: origin.File, Line: origin.Line, Winner: origin.Winner,
		})
	}
	for _, issue := range report.Issues {
		if filter >= 0 && issue.Layer != filter {
			continue
		}
		output.Issues = append(output.Issues, LogicLoadIssueView{
			Layer: issue.Layer.String(), File: issue.File, Position: issue.Position, Message: issue.Message,
		})
	}
	return nil, output, nil
}

// optionalLogicLayer resolves an optional layer filter; -1 means no filter.
func optionalLogicLayer(value string) (logic.Layer, error) {
	if value == "" {
		return logic.Layer(-1), nil
	}
	return parseLogicLayer(value)
}

func (s *Server) logicReadTool(_ context.Context, _ *mcp.CallToolRequest, input LogicReadInput) (*mcp.CallToolResult, LogicReadOutput, error) {
	layer, err := parseLogicLayer(input.Layer)
	if err != nil {
		return nil, LogicReadOutput{}, err
	}
	file, err := s.Service.ReadLogicSource(layer, input.File)
	if err != nil {
		return nil, LogicReadOutput{}, err
	}
	return nil, LogicReadOutput{
		Layer: layer.String(), File: file.Name, LineCount: file.LineCount, Content: file.Content,
	}, nil
}

func (s *Server) logicValidateTool(_ context.Context, _ *mcp.CallToolRequest, input LogicValidateInput) (*mcp.CallToolResult, LogicValidateOutput, error) {
	layer, err := parseLogicLayer(input.Layer)
	if err != nil {
		return nil, LogicValidateOutput{}, err
	}
	report, err := s.Service.ValidateLogicSource(layer, input.File)
	if err != nil {
		return nil, LogicValidateOutput{}, err
	}
	output := LogicValidateOutput{Layer: layer.String(), File: report.File, Valid: report.Valid}
	if report.Issue != nil {
		output.Issue = &LogicLoadIssueView{
			Layer: report.Issue.Layer.String(), File: report.Issue.File,
			Position: report.Issue.Position, Message: report.Issue.Message,
		}
	}
	return nil, output, nil
}

func (s *Server) logicReloadTool(_ context.Context, _ *mcp.CallToolRequest, _ LogicReloadInput) (*mcp.CallToolResult, LogicReloadOutput, error) {
	report := s.Service.ReloadLogic()
	return nil, LogicReloadOutput{
		Diagnostics: report.Diagnostics, Layers: report.Layers,
		HooksBefore: report.HooksBefore, HooksAfter: report.HooksAfter,
	}, nil
}

func (s *Server) logicDiagnosticsTool(_ context.Context, _ *mcp.CallToolRequest, input LogicDiagnosticsInput) (*mcp.CallToolResult, LogicDiagnosticsOutput, error) {
	filter, err := optionalLogicLayer(input.Layer)
	if err != nil {
		return nil, LogicDiagnosticsOutput{}, err
	}
	diagnostics := s.Service.LogicDiagnostics()
	output := LogicDiagnosticsOutput{Diagnostics: []service.LogicDiagnostic{}}
	for _, diagnostic := range diagnostics {
		if filter >= 0 && !strings.EqualFold(diagnostic.Layer, filter.String()) {
			continue
		}
		output.Diagnostics = append(output.Diagnostics, diagnostic)
	}
	return nil, output, nil
}
