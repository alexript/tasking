package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type EntityView struct {
	ID          domain.ID       `json:"id"`
	Kind        domain.Kind     `json:"kind"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Result      string          `json:"result"`
	Priority    int64           `json:"priority"`
	ParentID    domain.ID       `json:"parent_id,omitempty"`
	DependsOn   []domain.ID     `json:"depends_on"`
	Blocks      []domain.ID     `json:"blocks"`
	State       domain.State    `json:"state"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	CompletedAt *time.Time      `json:"completed_at"`
	ReopenedAt  *time.Time      `json:"reopened_at"`
	DeletedAt   *time.Time      `json:"deleted_at"`
	Markdown    string          `json:"markdown,omitempty"`
	Version     storage.Version `json:"version"`
}

type NodeView struct {
	Entity   EntityView  `json:"entity"`
	Children []*NodeView `json:"children"`
}

func (s *Server) registerResources() {
	for _, resource := range []*mcp.Resource{
		{URI: "tasking://project", Name: "tasking-project", Title: "Project", MIMEType: "application/json"},
		{URI: "tasking://tree", Name: "tasking-tree", Title: "Entity tree", MIMEType: "application/json"},
		{URI: "tasking://ready", Name: "tasking-ready", Title: "Ready work", MIMEType: "application/json"},
	} {
		s.MCP.AddResource(resource, s.readResource)
	}
	s.MCP.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "tasking://entities/{id}", Name: "tasking-entity",
		Title: "Entity by ID", MIMEType: "application/json",
	}, s.readResource)
	for id := range s.Service.Entities() {
		s.registerEntityResource(id)
	}
}

func (s *Server) registerEntityResource(id domain.ID) {
	s.MCP.AddResource(&mcp.Resource{
		URI: "tasking://entities/" + string(id), Name: "tasking-entity-" + string(id),
		Title: "Entity " + string(id), MIMEType: "application/json",
	}, s.readResource)
}

func (s *Server) readResource(_ context.Context, request *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	uri := request.Params.URI
	if err := s.Service.Reload(); err != nil {
		return nil, err
	}
	var value any
	switch {
	case uri == "tasking://project":
		issues, err := s.Service.Validate()
		if err != nil {
			return nil, err
		}
		value = map[string]any{"root": s.Service.Root(), "entities": len(s.Service.Entities()), "valid": len(issues) == 0, "issues": issues}
	case uri == "tasking://tree":
		value = nodeViews(s.Service, s.Service.Tree(""))
	case uri == "tasking://ready":
		entities := s.Service.Ready()
		views := make([]EntityView, 0, len(entities))
		for _, entity := range entities {
			views = append(views, s.entityView(entity, false))
		}
		value = views
	case strings.HasPrefix(uri, "tasking://entities/"):
		id := domain.ID(strings.TrimPrefix(uri, "tasking://entities/"))
		entity, err := s.Service.Get(id)
		if err != nil {
			return nil, mcp.ResourceNotFoundError(uri)
		}
		value = s.entityView(entity, true)
	default:
		return nil, mcp.ResourceNotFoundError(uri)
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode resource %s: %w", uri, err)
	}
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: "application/json", Text: string(data)}}}, nil
}

func (s *Server) entityView(entity *domain.Entity, markdown bool) EntityView {
	version, _ := s.Service.Version(entity.ID)
	return makeEntityView(s.Service.Entities(), entity, version, markdown)
}

func makeEntityView(entities map[domain.ID]*domain.Entity, entity *domain.Entity, version storage.Version, markdown bool) EntityView {
	view := EntityView{
		ID: entity.ID, Kind: entity.Kind, Title: entity.Title, Description: entity.Description, Result: entity.Result,
		Priority: entity.Priority, ParentID: entity.ParentID, DependsOn: append([]domain.ID(nil), entity.DependsOn...),
		Blocks: domain.Blocks(entities, entity.ID), State: domain.EntityState(entities, entity.ID),
		CreatedAt: entity.CreatedAt, UpdatedAt: entity.UpdatedAt, CompletedAt: entity.CompletedAt,
		ReopenedAt: entity.ReopenedAt, DeletedAt: entity.DeletedAt, Version: version,
	}
	if markdown {
		data, err := storage.MarshalEntity(entity)
		if err == nil {
			view.Markdown = string(data)
		}
	}
	return view
}

func nodeViews(entityService *service.Service, nodes []*service.Node) []*NodeView {
	return nodeViewsWithEntities(entityService, entityService.Entities(), nodes)
}

func nodeViewsWithEntities(entityService *service.Service, entities map[domain.ID]*domain.Entity, nodes []*service.Node) []*NodeView {
	views := make([]*NodeView, 0, len(nodes))
	for _, node := range nodes {
		version, _ := entityService.Version(node.Entity.ID)
		views = append(views, &NodeView{
			Entity:   makeEntityView(entities, node.Entity, version, false),
			Children: nodeViewsWithEntities(entityService, entities, node.Children),
		})
	}
	return views
}
