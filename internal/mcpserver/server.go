package mcpserver

import (
	"context"
	"log/slog"
	"os"

	"github.com/alexript/tasking/internal/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	Service *service.Service
	MCP     *mcp.Server
}

func New(entityService *service.Service, version string) *Server {
	server := &Server{
		Service: entityService,
		MCP: mcp.NewServer(&mcp.Implementation{Name: "tasking", Version: version}, &mcp.ServerOptions{
			Instructions: "Manage project epics, stories, tasks, subtasks, and bugs stored in .tasking.",
			Logger:       slog.New(slog.NewTextHandler(os.Stderr, nil)),
		}),
	}
	server.registerResources()
	server.registerReadTools()
	server.registerWriteTools()
	server.registerPickWorkTool()
	return server
}

func (s *Server) Run(ctx context.Context) error {
	return s.MCP.Run(ctx, &mcp.StdioTransport{})
}
