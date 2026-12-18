package mcpserver

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	Service *service.Service
	MCP     *mcp.Server
	Config  *config.Config
	logger  *slog.Logger
}

func New(entityService *service.Service, version string) *Server {
	return NewWithConfig(entityService, version, config.Default())
}

func NewWithConfig(entityService *service.Service, version string, effectiveConfig *config.Config) *Server {
	if effectiveConfig == nil {
		effectiveConfig = config.Default()
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	server := &Server{
		Service: entityService,
		MCP: mcp.NewServer(&mcp.Implementation{Name: "tasking", Version: version}, &mcp.ServerOptions{
			Instructions: "Manage project epics, stories, tasks, subtasks, and bugs stored in .tasking.",
			Logger:       logger,
		}),
		logger: logger, Config: effectiveConfig,
	}
	server.registerResources()
	server.registerReadTools()
	server.registerWriteTools()
	server.registerDocumentTools()
	server.registerPickWorkTool()
	return server
}

func (s *Server) Run(ctx context.Context) error {
	watcher, err := storage.WatchProject(ctx, s.Service.Root(), 100*time.Millisecond)
	if err != nil {
		return err
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.consumeWatcher(watcher)
	}()
	defer func() {
		_ = watcher.Close()
		<-done
	}()
	return s.MCP.Run(ctx, &mcp.StdioTransport{})
}

func (s *Server) consumeWatcher(watcher *storage.Watcher) {
	for event := range watcher.Events() {
		if event.Err != nil {
			s.logger.Error("external entity reload failed", "path", event.Path, "error", event.Err)
			continue
		}
		s.Service.ApplyExternal(event)
	}
}
