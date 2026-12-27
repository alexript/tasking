package mcpserver

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/alexript/tasking/internal/buildinfo"
	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/tui"
	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	Service    *service.Service
	MCP        *mcp.Server
	Config     *config.Config
	UXSessions *ux.SessionManager
	uxContext  context.Context
	logger     *slog.Logger
	version    string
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
		MCP: mcp.NewServer(&mcp.Implementation{Name: "tasking", Version: buildinfo.VersionWithCommit(version)}, &mcp.ServerOptions{
			Instructions: "Manage project epics, stories, tasks, subtasks, and bugs stored in .tasking.",
			Logger:       logger,
		}),
		logger: logger, Config: effectiveConfig, uxContext: context.Background(), version: version,
	}
	server.UXSessions = ux.NewSessionManager(server.startUXSession)
	server.registerResources()
	server.registerReadTools()
	server.registerLogicReadTools()
	server.registerServerInfoTool()
	server.registerWriteTools()
	server.registerDocumentTools()
	server.registerRegressionReadTools()
	server.registerRegressionWriteTools()
	server.registerUXTools()
	server.registerUXCreateTasksTool()
	server.registerUXReplayTool()
	server.registerUXCompareTool()
	server.registerUXBaselineTool()
	server.registerPickWorkTool()
	return server
}

func (s *Server) startUXSession(ctx context.Context, scenario ux.Scenario, _ ux.Persona, options ux.SessionOptions) (ux.SessionDriver, error) {
	driver, err := tui.StartUXDriver(ctx, scenario.Fixture, tui.UXDriverOptions{
		Width: options.Width, Height: options.Height, Locale: options.Locale, App: tui.UXAppOptions{Config: s.Config},
	})
	if errors.Is(err, tui.ErrUXSessionActive) {
		return nil, ux.ErrSessionActive
	}
	return driver, err
}

func (s *Server) Run(ctx context.Context) error {
	return s.run(ctx, &mcp.StdioTransport{})
}

func (s *Server) run(ctx context.Context, transport mcp.Transport) error {
	s.uxContext = ctx
	if info := s.serverInfo(); info.ServerStale {
		s.logger.Warn("server binary is stale relative to the project git HEAD; restart the MCP server with a fresh build",
			"server_commit", buildinfo.Short(info.ServerCommit), "project_head", buildinfo.Short(info.ProjectGitHead))
	}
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
	defer func() { _ = s.UXSessions.Shutdown(context.Background()) }()
	return s.MCP.Run(ctx, transport)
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
