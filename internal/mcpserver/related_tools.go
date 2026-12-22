package mcpserver

import (
	"context"
	"fmt"

	"github.com/alexript/tasking/internal/domain"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type RelatedInput struct {
	ID domain.ID `json:"id" jsonschema:"entity ID"`
}

type RelatedPair struct {
	Holder domain.ID `json:"holder" jsonschema:"canonical (lexicographically smaller) ID of the relation pair"`
	Other  domain.ID `json:"other" jsonschema:"counterpart ID of the requested entity"`
}

type RelatedEntity struct {
	Entity EntityView  `json:"entity"`
	Pair   RelatedPair `json:"pair"`
}

type RelatedOutput struct {
	Source    EntityView      `json:"source"`
	Relations []RelatedEntity `json:"relations"`
}

func (s *Server) relatedTool(_ context.Context, _ *mcp.CallToolRequest, input RelatedInput) (*mcp.CallToolResult, RelatedOutput, error) {
	if err := s.Service.Reload(); err != nil {
		return nil, RelatedOutput{}, err
	}
	source, err := s.Service.Get(input.ID)
	if err != nil {
		return nil, RelatedOutput{}, err
	}
	if !source.Kind.CanHaveRelations() {
		return nil, RelatedOutput{}, domain.WithEntityID(source.ID, fmt.Errorf("kind %q cannot have related entities; source must be task, subtask or bug", source.Kind))
	}
	ids, err := s.Service.Related(input.ID)
	if err != nil {
		return nil, RelatedOutput{}, err
	}
	output := RelatedOutput{
		Source:    s.entityView(source, false),
		Relations: make([]RelatedEntity, 0, len(ids)),
	}
	for _, relatedID := range ids {
		related, err := s.Service.Get(relatedID)
		if err != nil {
			return nil, RelatedOutput{}, err
		}
		holder, other := relatedPair(input.ID, relatedID)
		output.Relations = append(output.Relations, RelatedEntity{
			Entity: s.entityView(related, false),
			Pair:   RelatedPair{Holder: holder, Other: other},
		})
	}
	return nil, output, nil
}

func relatedPair(source, other domain.ID) (domain.ID, domain.ID) {
	if other < source {
		return other, source
	}
	return source, other
}
