package mcpserver

import (
	"context"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type DocumentCreateInput struct {
	EntityID domain.ID `json:"entity_id"`
	Title    string    `json:"title"`
	Content  string    `json:"content,omitempty"`
}

type DocumentListInput struct {
	EntityID domain.ID `json:"entity_id"`
}

type DocumentGetInput struct {
	ID domain.DocumentID `json:"id"`
}

type DocumentUpdateInput struct {
	ID      domain.DocumentID `json:"id"`
	Title   *string           `json:"title,omitempty"`
	Content *string           `json:"content,omitempty"`
}

type DocumentDeleteInput struct {
	ID domain.DocumentID `json:"id"`
}

type DocumentView struct {
	ID        domain.DocumentID `json:"id"`
	Title     string            `json:"title"`
	EntityID  domain.ID         `json:"entity_id"`
	Content   string            `json:"content"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	DeletedAt *time.Time        `json:"deleted_at"`
	Markdown  string            `json:"markdown,omitempty"`
}

type DocumentOutput struct {
	Document DocumentView `json:"document"`
}

type DocumentListOutput struct {
	Documents []DocumentView `json:"documents"`
}

func (s *Server) registerDocumentTools() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_document_create", Description: "Create a linked Markdown document"}, s.documentCreateTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_document_list", Description: "List active documents linked to an entity"}, s.documentListTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_document_get", Description: "Read a Markdown document"}, s.documentGetTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_document_update", Description: "Update document title and Markdown content"}, s.documentUpdateTool)
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_document_delete", Description: "Soft-delete a document"}, s.documentDeleteTool)
}

func (s *Server) documentCreateTool(ctx context.Context, _ *mcp.CallToolRequest, input DocumentCreateInput) (*mcp.CallToolResult, DocumentOutput, error) {
	document, err := s.Service.CreateDocument(ctx, service.DocumentCreateInput{EntityID: input.EntityID, Title: input.Title, Content: input.Content})
	if err != nil {
		return nil, DocumentOutput{}, err
	}
	return nil, DocumentOutput{Document: documentView(document, true)}, nil
}

func (s *Server) documentListTool(_ context.Context, _ *mcp.CallToolRequest, input DocumentListInput) (*mcp.CallToolResult, DocumentListOutput, error) {
	if err := s.Service.Reload(); err != nil {
		return nil, DocumentListOutput{}, err
	}
	documents := s.Service.ListDocuments(input.EntityID)
	output := DocumentListOutput{Documents: []DocumentView{}}
	for _, document := range documents {
		output.Documents = append(output.Documents, documentView(document, false))
	}
	return nil, output, nil
}

func (s *Server) documentGetTool(_ context.Context, _ *mcp.CallToolRequest, input DocumentGetInput) (*mcp.CallToolResult, DocumentView, error) {
	if err := s.Service.Reload(); err != nil {
		return nil, DocumentView{}, err
	}
	document, err := s.Service.GetDocument(input.ID)
	if err != nil {
		return nil, DocumentView{}, err
	}
	return nil, documentView(document, true), nil
}

func (s *Server) documentUpdateTool(ctx context.Context, _ *mcp.CallToolRequest, input DocumentUpdateInput) (*mcp.CallToolResult, DocumentOutput, error) {
	document, err := s.Service.UpdateDocument(ctx, input.ID, service.DocumentUpdateInput{Title: input.Title, Content: input.Content})
	if err != nil {
		return nil, DocumentOutput{}, err
	}
	return nil, DocumentOutput{Document: documentView(document, true)}, nil
}

func (s *Server) documentDeleteTool(ctx context.Context, _ *mcp.CallToolRequest, input DocumentDeleteInput) (*mcp.CallToolResult, DocumentOutput, error) {
	if err := s.Service.DeleteDocument(ctx, input.ID); err != nil {
		return nil, DocumentOutput{}, err
	}
	document, err := s.Service.GetDocument(input.ID)
	if err != nil {
		return nil, DocumentOutput{}, err
	}
	return nil, DocumentOutput{Document: documentView(document, true)}, nil
}

func documentView(document *domain.Document, markdown bool) DocumentView {
	view := DocumentView{
		ID: document.ID, Title: document.Title, EntityID: document.EntityID, Content: document.Content,
		CreatedAt: document.CreatedAt, UpdatedAt: document.UpdatedAt, DeletedAt: document.DeletedAt,
	}
	if markdown {
		if data, err := storage.MarshalDocument(document); err == nil {
			view.Markdown = string(data)
		}
	}
	return view
}
