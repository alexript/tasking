package mcpserver

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type DateRangeInput struct {
	From string `json:"from,omitempty" jsonschema:"inclusive RFC3339 lower bound"`
	To   string `json:"to,omitempty" jsonschema:"inclusive RFC3339 upper bound"`
}

type SearchInput struct {
	Pattern         string          `json:"pattern"`
	Kinds           []domain.Kind   `json:"kinds,omitempty"`
	States          []domain.State  `json:"states,omitempty"`
	ParentID        domain.ID       `json:"parent_id,omitempty"`
	AncestorID      domain.ID       `json:"ancestor_id,omitempty"`
	MinPriority     *int64          `json:"min_priority,omitempty"`
	MaxPriority     *int64          `json:"max_priority,omitempty"`
	HasDependencies *bool           `json:"has_dependencies,omitempty"`
	HasChildren     *bool           `json:"has_children,omitempty" jsonschema:"filter by active (not deleted) children: true keeps parents, false keeps leaf entities"`
	DependsOn       domain.ID       `json:"depends_on,omitempty"`
	Blocks          domain.ID       `json:"blocks,omitempty"`
	Created         *DateRangeInput `json:"created,omitempty"`
	Updated         *DateRangeInput `json:"updated,omitempty"`
	Completed       *DateRangeInput `json:"completed,omitempty"`
	IncludeDeleted  bool            `json:"include_deleted,omitempty"`
	Sort            string          `json:"sort,omitempty"`
	Descending      bool            `json:"descending,omitempty"`
	Group           string          `json:"group,omitempty"`
	Limit           *int            `json:"limit,omitempty"`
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
	Counts  *query.Counts `json:"counts,omitempty"`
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
type StorageCompatibilityOutput struct {
	StorageSchema         int      `json:"storage_schema"`
	SupportedSchema       int      `json:"supported_schema"`
	RequiredCapabilities  []string `json:"required_capabilities"`
	SupportedCapabilities []string `json:"supported_capabilities"`
	ServerVersion         string   `json:"server_version"`
	Action                string   `json:"action"`
}

type ValidateOutput struct {
	Valid         bool                        `json:"valid"`
	Issues        []storage.Issue             `json:"issues"`
	Compatibility *StorageCompatibilityOutput `json:"compatibility,omitempty"`
}

func (s *Server) registerReadTools() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_search", Description: "Fuzzy search with filters, grouping, and sorting. The has_children filter selects parents (true) or leaf entities without active children (false); deleted children never count, so a leaf entity without blocking dependencies matches states=[\"ready\"]"}, s.searchTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_get", Description: "Get an entity by ID"}, s.getTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_tree", Description: "Get the entity hierarchy", OutputSchema: treeOutputSchema()}, s.treeTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ready", Description: "List entities ready for work"}, s.readyTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_find_similar", Description: "Find entities similar to the given one"}, s.findSimilarTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_find_parent_candidates", Description: "Find existing entities suitable as a parent for a new task or bug draft"}, s.findParentCandidatesTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_find_complex_tasks", Description: "Find open tasks ranked by complexity for decomposition recommendations"}, s.findComplexTasksTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_plan_decomposition", Description: "Plan ordered drafts for an active task, childless subtask, or bug from its own description without writing; tasks get child subtasks, childless subtasks get sibling subtasks under the parent task, and bugs get sibling fix bugs under the parent task (see draft_kind)"}, s.planDecompositionTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_related", Description: "List entities related to the given one"}, s.relatedTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_analyze_priorities", Description: "Analyze entity priorities with observations and recommendations"}, s.analyzePrioritiesTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_validate", Description: "Validate project storage"}, s.validateTool)
}

func (s *Server) searchTool(_ context.Context, _ *mcp.CallToolRequest, input SearchInput) (*mcp.CallToolResult, SearchOutput, error) {
	for _, kind := range input.Kinds {
		if !validEntityKind(kind) {
			return nil, SearchOutput{}, fmt.Errorf("invalid kind %q; allowed: epic, story, task, subtask, bug", kind)
		}
	}
	for _, state := range input.States {
		if !validEntityState(state) {
			return nil, SearchOutput{}, fmt.Errorf("invalid state %q; allowed: open, ready, blocked, done, deleted", state)
		}
	}
	created, err := parseDateRange("created", input.Created)
	if err != nil {
		return nil, SearchOutput{}, err
	}
	updated, err := parseDateRange("updated", input.Updated)
	if err != nil {
		return nil, SearchOutput{}, err
	}
	completed, err := parseDateRange("completed", input.Completed)
	if err != nil {
		return nil, SearchOutput{}, err
	}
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
	if input.Limit != nil && *input.Limit < 0 {
		return nil, SearchOutput{}, fmt.Errorf("limit must not be negative")
	}
	limit, err := s.Config.Int("search.limit")
	if err != nil {
		return nil, SearchOutput{}, err
	}
	if input.Limit != nil {
		limit = *input.Limit
	}
	if err := s.Service.Reload(); err != nil {
		return nil, SearchOutput{}, err
	}
	result := s.Service.Search(service.SearchInput{
		Pattern: input.Pattern,
		Filter: query.Filter{
			Kinds: input.Kinds, States: input.States, ParentID: input.ParentID, AncestorID: input.AncestorID,
			MinPriority: input.MinPriority, MaxPriority: input.MaxPriority, HasDependencies: input.HasDependencies,
			HasChildren: input.HasChildren,
			DependsOn:   input.DependsOn, Blocks: input.Blocks, Created: created, Updated: updated, Completed: completed,
			IncludeDeleted: input.IncludeDeleted,
		},
		Sort: query.SortSpec{Field: sortField, Descending: input.Descending}, Group: query.GroupOptions{Field: groupField}, Limit: limit, IncludeCounts: true,
	})
	return nil, s.searchOutput(result), nil
}

func parseDateRange(name string, input *DateRangeInput) (query.DateRange, error) {
	if input == nil {
		return query.DateRange{}, nil
	}
	from, err := parseDateBoundary(name+".from", input.From)
	if err != nil {
		return query.DateRange{}, err
	}
	to, err := parseDateBoundary(name+".to", input.To)
	if err != nil {
		return query.DateRange{}, err
	}
	return query.DateRange{From: from, To: to}, nil
}

func parseDateBoundary(name, value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, fmt.Errorf("%s must be an RFC3339 timestamp: %w", name, err)
	}
	return &parsed, nil
}

func (s *Server) getTool(_ context.Context, _ *mcp.CallToolRequest, input GetInput) (*mcp.CallToolResult, EntityView, error) {
	if err := s.Service.Reload(); err != nil {
		return nil, EntityView{}, err
	}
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
	if err := s.Service.Reload(); err != nil {
		return nil, TreeOutput{}, err
	}
	nodes := nodeViews(s.Service, s.Service.Tree(input.RootID))
	if input.Depth > 0 {
		nodes = limitNodeDepth(nodes, input.Depth)
	}
	return nil, TreeOutput{Nodes: nodes}, nil
}

func (s *Server) readyTool(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, ReadyOutput, error) {
	if err := s.Service.Reload(); err != nil {
		return nil, ReadyOutput{}, err
	}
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
	compatibility := s.Service.StorageCompatibility()
	output := ValidateOutput{Valid: len(issues) == 0 && compatibility == nil, Issues: issues}
	if compatibility != nil {
		output.Compatibility = &StorageCompatibilityOutput{
			StorageSchema: compatibility.Schema, SupportedSchema: compatibility.SupportedSchema,
			RequiredCapabilities: compatibility.RequiredCapabilities, SupportedCapabilities: compatibility.SupportedCapabilities,
			ServerVersion: s.version,
			Action:        "Restart or update the MCP process with a Tasking version that supports the required storage capabilities.",
		}
	}
	return nil, output, nil
}

func (s *Server) searchOutput(result service.SearchResult) SearchOutput {
	output := SearchOutput{Results: s.searchMatches(result.Results), Groups: []GroupView{}, Counts: result.Counts}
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

func validEntityKind(kind domain.Kind) bool {
	for _, candidate := range []domain.Kind{domain.KindEpic, domain.KindStory, domain.KindTask, domain.KindSubtask, domain.KindBug} {
		if candidate == kind {
			return true
		}
	}
	return false
}

func validEntityState(state domain.State) bool {
	for _, candidate := range []domain.State{domain.StateOpen, domain.StateReady, domain.StateBlocked, domain.StateDone, domain.StateDeleted} {
		if candidate == state {
			return true
		}
	}
	return false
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
