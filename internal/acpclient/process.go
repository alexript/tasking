package acpclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	acp "github.com/coder/acp-go-sdk"
)

type Agent struct {
	Config      AgentConfig
	Connection  *acp.ClientSideConnection
	Handler     *Handler
	Secure      *SecureHandler
	Initialized acp.InitializeResponse
	cmd         *exec.Cmd
	stdin       io.WriteCloser
	stdout      io.ReadCloser
	wait        chan error
	closeOnce   sync.Once
	closeErr    error
}

func Start(ctx context.Context, config AgentConfig) (*Agent, error) {
	return start(ctx, config, NewHandler(), nil)
}

func StartSecure(ctx context.Context, config AgentConfig, root string, authorizer Authorizer) (*Agent, error) {
	secure := NewSecureHandler(root, authorizer)
	return start(ctx, config, secure.Handler, secure)
}

func start(ctx context.Context, config AgentConfig, handler *Handler, secure *SecureHandler) (*Agent, error) {
	if config.Command == "" {
		return nil, errors.New("agent command is required")
	}
	command := exec.Command(config.Command, config.Args...)
	command.Dir = config.WorkingDir
	command.Stderr = os.Stderr
	command.Env = os.Environ()
	for key, value := range config.Env {
		command.Env = append(command.Env, key+"="+value)
	}
	stdin, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("start ACP agent: %w", err)
	}
	client := acp.Client(handler)
	if secure != nil {
		client = secure
	}
	agent := &Agent{
		Config: config, Handler: handler, Secure: secure, cmd: command, stdin: stdin, stdout: stdout,
		wait: make(chan error, 1),
	}
	agent.Connection = acp.NewClientSideConnection(client, stdin, stdout)
	go func() { agent.wait <- command.Wait() }()
	initialized, err := agent.Connection.Initialize(ctx, acp.InitializeRequest{
		ProtocolVersion: acp.ProtocolVersionNumber,
		ClientInfo:      &acp.Implementation{Name: "tasking", Version: "dev"},
		ClientCapabilities: acp.ClientCapabilities{
			Fs:       acp.FileSystemCapabilities{ReadTextFile: config.AllowRead, WriteTextFile: config.AllowWrite},
			Terminal: config.AllowTerminal,
		},
	})
	if err != nil {
		agent.Close()
		return nil, fmt.Errorf("initialize ACP agent: %w", err)
	}
	agent.Initialized = initialized
	return agent, nil
}

func (a *Agent) Close() error {
	a.closeOnce.Do(func() {
		if a.Secure != nil {
			a.Secure.Close()
		}
		a.stdin.Close()
		select {
		case err := <-a.wait:
			a.closeErr = err
		case <-time.After(2 * time.Second):
			a.closeErr = a.cmd.Process.Kill()
			<-a.wait
		}
		a.stdout.Close()
		<-a.Connection.Done()
	})
	return a.closeErr
}
