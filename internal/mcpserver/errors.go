package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Violation struct {
	Rule   string `json:"rule"`
	Detail string `json:"detail"`
	Field  string `json:"field,omitempty"`
}

type ErrorOutput struct {
	Code                  string      `json:"code"`
	Message               string      `json:"message"`
	EntityID              string      `json:"entity_id,omitempty"`
	SessionID             string      `json:"session_id,omitempty"`
	EndReason             string      `json:"end_reason,omitempty"`
	ReportID              string      `json:"report_id,omitempty"`
	Field                 string      `json:"field,omitempty"`
	StorageSchema         int         `json:"storage_schema"`
	SupportedSchema       int         `json:"supported_schema"`
	RequiredCapabilities  []string    `json:"required_capabilities"`
	SupportedCapabilities []string    `json:"supported_capabilities"`
	ServerVersion         string      `json:"server_version,omitempty"`
	Action                string      `json:"action,omitempty"`
	Violations            []Violation `json:"violations"`
}

func addTool[In, Out any](server *mcp.Server, version string, tool *mcp.Tool, handler mcp.ToolHandlerFor[In, Out]) {
	mcp.AddTool(server, tool, func(ctx context.Context, request *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error) {
		result, output, err := handler(ctx, request, input)
		if err == nil {
			return result, output, nil
		}
		structured := classifyError(err, version)
		data, _ := json.Marshal(structured)
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
		}, output, nil
	})
}

func classifyError(err error, versions ...string) ErrorOutput {
	var compatibility *storage.CompatibilityError
	if errors.As(err, &compatibility) {
		version := ""
		if len(versions) > 0 {
			version = versions[0]
		}
		action := "Restart or update the MCP process with a Tasking version that supports the required storage capabilities."
		message := fmt.Sprintf("%s. %s", compatibility.Error(), action)
		return ErrorOutput{
			Code: "storage_incompatible", Message: message, StorageSchema: compatibility.Schema,
			SupportedSchema: compatibility.SupportedSchema, RequiredCapabilities: append([]string{}, compatibility.RequiredCapabilities...),
			SupportedCapabilities: append([]string{}, compatibility.SupportedCapabilities...),
			ServerVersion:         version, Action: action,
			Violations: []Violation{{Rule: "storage_incompatible", Detail: message}},
		}
	}
	code := "invalid_argument"
	for _, candidate := range []struct {
		target error
		code   string
	}{
		{domain.ErrEntityNotFound, "not_found"},
		{domain.ErrDocumentNotFound, "not_found"},
		{domain.ErrInvalidParent, "invalid_parent"},
		{domain.ErrDependencyCycle, "dependency_cycle"},
		{domain.ErrInvalidDependency, "invalid_dependency"},
		{storage.ErrVersionConflict, "version_conflict"},
		{service.ErrGitCommit, "git_commit_failed"},
		{domain.ErrEntityBlocked, "entity_blocked"},
		{domain.ErrNotManuallyCompletable, "not_manually_completable"},
		{service.ErrInvalidProject, "invalid_project"},
		{storage.ErrLockBusy, "lock_busy"},
	} {
		if errors.Is(err, candidate.target) {
			code = candidate.code
			break
		}
	}
	sessionID := ""
	endReason := ""
	reportID := ""
	var sessionErr *ux.SessionError
	if errors.As(err, &sessionErr) {
		code = sessionErr.Code
		sessionID = sessionErr.SessionID
		endReason = sessionErr.EndReason
		reportID = sessionErr.ReportID
	}
	entityID := ""
	var entityError *domain.EntityError
	if errors.As(err, &entityError) {
		entityID = string(entityError.ID)
	}
	field := ""
	if errors.Is(err, domain.ErrResultRequired) {
		field = "result"
	}
	violations := []Violation{{Rule: code, Detail: err.Error(), Field: field}}
	action := ""
	var goalErr *service.UXBaselineGoalError
	var replayErr *service.UXBaselineReplayReportError
	if errors.As(err, &goalErr) {
		reportID = goalErr.ReportID
		action = "Record a fresh interactive UX run that achieves all success criteria and pass its report_id."
	} else if errors.As(err, &replayErr) {
		reportID = replayErr.ReportID
		action = "Record a fresh interactive UX run, or pass allow_replay_report=true to explicitly save this replay report."
	}
	if code == "lock_busy" {
		action = "Wait for the current holder to release the project lock, then retry the same operation."
	}
	if code == ux.SessionFinished && reportID != "" {
		action = "Call tasking_ux_finish with session_id to save and retrieve " + reportID + "."
	}
	var projectError *service.ProjectValidationError
	if errors.As(err, &projectError) && len(projectError.Issues) > 0 {
		violations = make([]Violation, 0, len(projectError.Issues))
		for _, issue := range projectError.Issues {
			detail := issue.Message
			if issue.Path != "" {
				detail = issue.Path + ": " + detail
			}
			violations = append(violations, Violation{Rule: issue.Code, Detail: detail})
			if entityID == "" {
				entityID = issue.EntityID
			}
		}
	}
	return ErrorOutput{Code: code, Message: err.Error(), EntityID: entityID, SessionID: sessionID, EndReason: endReason, ReportID: reportID, Field: field, Action: action, Violations: violations}
}
