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
	addTool(s.MCP, s.version, &mcp.Tool{
		Name:        "tasking_unlink_related",
		Description: "Remove the related relation between two entities; removing an absent pair is a safe no-op and entities and dependencies stay untouched",
	}, s.unlinkRelatedTool)
}

type UnlinkRelatedInput struct {
	ID              domain.ID        `json:"id" jsonschema:"entity ID"`
	RelatedID       domain.ID        `json:"related_id" jsonschema:"counterpart entity ID"`
	ExpectedVersion *storage.Version `json:"expected_version,omitempty" jsonschema:"expected version of the id entity"`
}

type UnlinkRelatedOutput struct {
	Removed   bool            `json:"removed"`
	Pair      RelatedPair     `json:"pair"`
	Source    EntityView      `json:"source"`
	Relations []RelatedEntity `json:"relations"`
}

func (s *Server) unlinkRelatedTool(ctx context.Context, _ *mcp.CallToolRequest, input UnlinkRelatedInput) (*mcp.CallToolResult, UnlinkRelatedOutput, error) {
	if input.ID == input.RelatedID {
		return nil, UnlinkRelatedOutput{}, domain.WithEntityID(input.ID, domain.ErrInvalidRelation)
	}
	removed, err := s.Service.UnlinkRelatedWithVersion(ctx, input.ID, input.RelatedID, input.ExpectedVersion)
	if err != nil {
		return nil, UnlinkRelatedOutput{}, domain.WithEntityID(input.ID, err)
	}
	source, err := s.Service.Get(input.ID)
	if err != nil {
		return nil, UnlinkRelatedOutput{}, err
	}
	holder, counterpart := relatedPair(input.ID, input.RelatedID)
	output := UnlinkRelatedOutput{
		Removed:   removed,
		Pair:      RelatedPair{Holder: holder, Other: counterpart},
		Source:    s.entityView(source, false),
		Relations: []RelatedEntity{},
	}
	ids, err := s.Service.Related(input.ID)
	if err != nil {
		return nil, UnlinkRelatedOutput{}, err
	}
	for _, relatedID := range ids {
		related, err := s.Service.Get(relatedID)
		if err != nil {
			return nil, UnlinkRelatedOutput{}, err
		}
		holder, other := relatedPair(input.ID, relatedID)
		output.Relations = append(output.Relations, RelatedEntity{
			Entity: s.entityView(related, false),
			Pair:   RelatedPair{Holder: holder, Other: other},
		})
	}
	return nil, output, nil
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
