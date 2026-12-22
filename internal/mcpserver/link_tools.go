package mcpserver

import (
	"context"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type LinkRelatedInput struct {
	ID              domain.ID        `json:"id" jsonschema:"entity ID"`
	RelatedID       domain.ID        `json:"related_id" jsonschema:"counterpart entity ID"`
	ExpectedVersion *storage.Version `json:"expected_version,omitempty" jsonschema:"expected version of the id entity"`
}

type LinkRelatedOutput struct {
	Created bool        `json:"created"`
	Pair    RelatedPair `json:"pair"`
	Source  EntityView  `json:"source"`
	Other   EntityView  `json:"other"`
}

func (s *Server) registerLinkRelatedTool() {
	addTool(s.MCP, s.version, &mcp.Tool{
		Name:        "tasking_link_related",
		Description: "Link two task, subtask, or bug entities as related; idempotent in both directions and never changes dependencies or parents",
	}, s.linkRelatedTool)
}

func (s *Server) linkRelatedTool(ctx context.Context, _ *mcp.CallToolRequest, input LinkRelatedInput) (*mcp.CallToolResult, LinkRelatedOutput, error) {
	created, err := s.Service.LinkRelatedWithVersion(ctx, input.ID, input.RelatedID, input.ExpectedVersion)
	if err != nil {
		return nil, LinkRelatedOutput{}, domain.WithEntityID(input.ID, err)
	}
	source, err := s.Service.Get(input.ID)
	if err != nil {
		return nil, LinkRelatedOutput{}, err
	}
	other, err := s.Service.Get(input.RelatedID)
	if err != nil {
		return nil, LinkRelatedOutput{}, err
	}
	holder, counterpart := relatedPair(input.ID, input.RelatedID)
	return nil, LinkRelatedOutput{
		Created: created,
		Pair:    RelatedPair{Holder: holder, Other: counterpart},
		Source:  s.entityView(source, false),
		Other:   s.entityView(other, false),
	}, nil
}
