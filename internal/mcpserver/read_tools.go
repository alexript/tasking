package mcpserver

import (
	"context"
	"fmt"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SearchInput struct {
	Pattern         string         `json:"pattern"`
	Kinds           []domain.Kind  `json:"kinds,omitempty"`
	States          []domain.State `json:"states,omitempty"`
	ParentID        domain.ID      `json:"parent_id,omitempty"`
	AncestorID      domain.ID      `json:"ancestor_id,omitempty"`
	MinPriority     *int64         `json:"min_priority,omitempty"`
	MaxPriority     *int64         `json:"max_priority,omitempty"`
	HasDependencies *bool          `json:"has_dependencies,omitempty"`
	DependsOn       domain.ID      `json:"depends_on,omitempty"`
	Blocks          domain.ID      `json:"blocks,omitempty"`
	IncludeDeleted  bool           `json:"include_deleted,omitempty"`
	Sort            string         `json:"sort,omitempty"`
	Descending      bool           `json:"descending,omitempty"`
	Group           string         `json:"group,omitempty"`
}

type SearchMatch struct {
	Entity     EntityView                 `json:"entity"`
	Score      int                        `json:"score"`
	Highlights map[query.MatchField][]int `json:"highlights"`
}

type GroupView struct {
	Key     string        `json:"key"`
	Results []SearchMatch `json:"results"`
}

type SearchOutput struct {
	Results []SearchMatch `json:"results"`
	Groups  []GroupView   `json:"groups"`
}

type GetInput struct {
	ID domain.ID `json:"id" jsonschema:"entity ID"`
}
type TreeInput struct {
	RootID domain.ID `json:"root_id,omitempty"`
	Depth  int       `json:"depth,omitempty" jsonschema:"maximum hierarchy depth; zero means unlimited"`
}
type TreeOutput struct {
	Nodes []*NodeView `json:"nodes"`
}
type ReadyOutput struct {
	Entities []EntityView `json:"entities"`
}
type ValidateOutput struct {
	Valid  bool            `json:"valid"`
	Issues []storage.Issue `json:"issues"`
}

func (s *Server) registerReadTools() {
	mcp.AddTool(s.MCP, &mcp.Tool{Name: "tasking_search", Description: "Fuzzy search with filters, grouping, and sorting"}, s.searchTool)
	mcp.AddTool(s.MCP, &mcp.Tool{Name: "tasking_get", Description: "Get an entity by ID"}, s.getTool)
	mcp.AddTool(s.MCP, &mcp.Tool{Name: "tasking_tree", Description: "Get the entity hierarchy", OutputSchema: treeOutputSchema()}, s.treeTool)
	mcp.AddTool(s.MCP, &mcp.Tool{Name: "tasking_ready", Description: "List entities ready for work"}, s.readyTool)
	mcp.AddTool(s.MCP, &mcp.Tool{Name: "tasking_validate", Description: "Validate project storage"}, s.validateTool)
}

func (s *Server) searchTool(_ context.Context, _ *mcp.CallToolRequest, input SearchInput) (*mcp.CallToolResult, SearchOutput, error) {
	sortField := query.SortField(input.Sort)
	if sortField == "" {
		sortField = query.SortRelevance
	}
	if !validSort(sortField) {
		return nil, SearchOutput{}, fmt.Errorf("invalid sort field %q", input.Sort)
	}
	groupField := query.GroupField(input.Group)
	if groupField == "" {
		groupField = query.GroupNone
	}
	if !validGroup(groupField) {
		return nil, SearchOutput{}, fmt.Errorf("invalid group field %q", input.Group)
	}
	result := s.Service.Search(service.SearchInput{
		Pattern: input.Pattern,
		Filter: query.Filter{
			Kinds: input.Kinds, States: input.States, ParentID: input.ParentID, AncestorID: input.AncestorID,
			MinPriority: input.MinPriority, MaxPriority: input.MaxPriority, HasDependencies: input.HasDependencies,
			DependsOn: input.DependsOn, Blocks: input.Blocks, IncludeDeleted: input.IncludeDeleted,
		},
		Sort: query.SortSpec{Field: sortField, Descending: input.Descending}, Group: query.GroupOptions{Field: groupField},
	})
	return nil, s.searchOutput(result), nil
}

func (s *Server) getTool(_ context.Context, _ *mcp.CallToolRequest, input GetInput) (*mcp.CallToolResult, EntityView, error) {
	entity, err := s.Service.Get(input.ID)
	if err != nil {
		return nil, EntityView{}, err
	}
	return nil, s.entityView(entity, true), nil
}

func (s *Server) treeTool(_ context.Context, _ *mcp.CallToolRequest, input TreeInput) (*mcp.CallToolResult, TreeOutput, error) {
	if input.Depth < 0 {
		return nil, TreeOutput{}, fmt.Errorf("depth must not be negative")
	}
	nodes := nodeViews(s.Service, s.Service.Tree(input.RootID))
	if input.Depth > 0 {
		nodes = limitNodeDepth(nodes, input.Depth)
	}
	return nil, TreeOutput{Nodes: nodes}, nil
}

func (s *Server) readyTool(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, ReadyOutput, error) {
	entities := s.Service.Ready()
	views := make([]EntityView, 0, len(entities))
	for _, entity := range entities {
		views = append(views, s.entityView(entity, false))
	}
	return nil, ReadyOutput{Entities: views}, nil
}

func (s *Server) validateTool(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, ValidateOutput, error) {
	issues, err := s.Service.Validate()
	if err != nil {
		return nil, ValidateOutput{}, err
	}
	return nil, ValidateOutput{Valid: len(issues) == 0, Issues: issues}, nil
}

func (s *Server) searchOutput(result service.SearchResult) SearchOutput {
	output := SearchOutput{Results: s.searchMatches(result.Results), Groups: []GroupView{}}
	for _, group := range result.Groups {
		output.Groups = append(output.Groups, GroupView{Key: group.Key, Results: s.searchMatches(group.Results)})
	}
	return output
}

func (s *Server) searchMatches(results []query.Result) []SearchMatch {
	matches := make([]SearchMatch, 0, len(results))
	for _, result := range results {
		matches = append(matches, SearchMatch{Entity: s.entityView(result.Entity, false), Score: result.Score, Highlights: result.Highlights})
	}
	return matches
}

func validSort(field query.SortField) bool {
	for _, candidate := range []query.SortField{query.SortRelevance, query.SortPriority, query.SortTitle, query.SortID, query.SortCreated, query.SortUpdated, query.SortDependencies} {
		if candidate == field {
			return true
		}
	}
	return false
}

func validGroup(field query.GroupField) bool {
	for _, candidate := range []query.GroupField{query.GroupNone, query.GroupParent, query.GroupKind, query.GroupState, query.GroupPriority} {
		if candidate == field {
			return true
		}
	}
	return false
}

func treeOutputSchema() *jsonschema.Schema {
	node := &jsonschema.Schema{Type: "object", Properties: map[string]*jsonschema.Schema{
		"entity":   {Type: "object"},
		"children": {Type: "array", Items: &jsonschema.Schema{Ref: "#/$defs/node"}},
	}}
	return &jsonschema.Schema{
		Type: "object", Defs: map[string]*jsonschema.Schema{"node": node},
		Properties: map[string]*jsonschema.Schema{"nodes": {Type: "array", Items: &jsonschema.Schema{Ref: "#/$defs/node"}}},
		Required:   []string{"nodes"},
	}
}

func limitNodeDepth(nodes []*NodeView, depth int) []*NodeView {
	if depth <= 1 {
		for _, node := range nodes {
			node.Children = []*NodeView{}
		}
		return nodes
	}
	for _, node := range nodes {
		node.Children = limitNodeDepth(node.Children, depth-1)
	}
	return nodes
}
