package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Violation struct {
	Rule   string `json:"rule"`
	Detail string `json:"detail"`
}

type ErrorOutput struct {
	Code       string      `json:"code"`
	Message    string      `json:"message"`
	EntityID   string      `json:"entity_id,omitempty"`
	Violations []Violation `json:"violations"`
}

func addTool[In, Out any](server *mcp.Server, tool *mcp.Tool, handler mcp.ToolHandlerFor[In, Out]) {
	mcp.AddTool(server, tool, func(ctx context.Context, request *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error) {
		result, output, err := handler(ctx, request, input)
		if err == nil {
			return result, output, nil
		}
		structured := classifyError(err)
		data, _ := json.Marshal(structured)
		return &mcp.CallToolResult{
			IsError:           true,
			Content:           []mcp.Content{&mcp.TextContent{Text: string(data)}},
			StructuredContent: structured,
		}, output, nil
	})
}

func classifyError(err error) ErrorOutput {
	code := "invalid_argument"
	for _, candidate := range []struct {
		target error
		code   string
	}{
		{domain.ErrEntityNotFound, "not_found"},
		{domain.ErrDependencyCycle, "dependency_cycle"},
		{domain.ErrInvalidDependency, "invalid_dependency"},
		{storage.ErrVersionConflict, "version_conflict"},
		{domain.ErrEntityBlocked, "entity_blocked"},
		{domain.ErrNotManuallyCompletable, "not_manually_completable"},
		{service.ErrInvalidProject, "invalid_project"},
	} {
		if errors.Is(err, candidate.target) {
			code = candidate.code
			break
		}
	}
	if strings.Contains(err.Error(), "requires parent") || strings.Contains(err.Error(), "must have a parent") {
		code = "invalid_parent"
	}
	return ErrorOutput{
		Code: code, Message: err.Error(), EntityID: extractEntityID(err.Error()),
		Violations: []Violation{{Rule: code, Detail: err.Error()}},
	}
}

var entityIDPattern = regexp.MustCompile(`(?:EPI|STO|TSK|SUB|BUG)-[0-9A-Z]+`)

func extractEntityID(message string) string {
	return entityIDPattern.FindString(message)
}
