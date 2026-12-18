package acpclient

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	acp "github.com/coder/acp-go-sdk"
)

var ErrPermissionDenied = errors.New("ACP permission denied")
var ErrOutsideProject = errors.New("path escapes project root")

const terminalWaitDelay = 100 * time.Millisecond

type PermissionRequest struct {
	Operation string
	Path      string
	Detail    string
}

type Authorizer func(context.Context, PermissionRequest) (bool, error)

type SecureHandler struct {
	*Handler
	root       string
	authorizer Authorizer
	terminals  map[acp.TerminalId]*terminal
	sessions   map[acp.SessionId]*terminalSession
	rootScope  *terminalScope
	mu         sync.Mutex
	nextID     atomic.Uint64
	closed     bool
}

func NewSecureHandler(root string, authorizer Authorizer) *SecureHandler {
	ctx, cancel := context.WithCancel(context.Background())
	return &SecureHandler{
		Handler: NewHandler(), root: root, authorizer: authorizer,
		terminals: map[acp.TerminalId]*terminal{}, sessions: map[acp.SessionId]*terminalSession{},
		rootScope: &terminalScope{ctx: ctx, cancel: cancel},
	}
}

func (h *SecureHandler) ReadTextFile(ctx context.Context, params acp.ReadTextFileRequest) (acp.ReadTextFileResponse, error) {
	path, err := h.authorizePath(ctx, "read", params.Path)
	if err != nil {
		return acp.ReadTextFileResponse{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return acp.ReadTextFileResponse{}, err
	}
	content := string(data)
	if params.Line != nil || params.Limit != nil {
		lines := strings.Split(content, "\n")
		start := 0
		if params.Line != nil && *params.Line > 1 {
			start = int(*params.Line - 1)
		}
		if start > len(lines) {
			start = len(lines)
		}
		end := len(lines)
		if params.Limit != nil && start+int(*params.Limit) < end {
			end = start + int(*params.Limit)
		}
		content = strings.Join(lines[start:end], "\n")
	}
	return acp.ReadTextFileResponse{Content: content}, nil
}

func (h *SecureHandler) WriteTextFile(ctx context.Context, params acp.WriteTextFileRequest) (acp.WriteTextFileResponse, error) {
	path, err := h.authorizePath(ctx, "write", params.Path)
	if err != nil {
		return acp.WriteTextFileResponse{}, err
	}
	if err := os.WriteFile(path, []byte(params.Content), 0o644); err != nil {
		return acp.WriteTextFileResponse{}, err
	}
	return acp.WriteTextFileResponse{}, nil
}

func (h *SecureHandler) RequestPermission(ctx context.Context, params acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	title, _ := params.ToolCall.Title.Value()
	allowed, err := h.authorize(ctx, PermissionRequest{Operation: "tool", Detail: title})
	if err != nil {
		return acp.RequestPermissionResponse{}, err
	}
	if len(params.Options) == 0 || !allowed {
		return acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeCancelled()}, nil
	}
	for _, kind := range []acp.PermissionOptionKind{acp.PermissionOptionKindAllowOnce, acp.PermissionOptionKindAllowAlways} {
		for _, option := range params.Options {
			if option.Kind == kind {
				return acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeSelected(option.OptionId)}, nil
			}
		}
	}
	return acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeCancelled()}, nil
}

func (h *SecureHandler) CreateTerminal(ctx context.Context, params acp.CreateTerminalRequest) (acp.CreateTerminalResponse, error) {
	allowed, err := h.authorize(ctx, PermissionRequest{Operation: "terminal", Detail: params.Command})
	if err != nil || !allowed {
		return acp.CreateTerminalResponse{}, ErrPermissionDenied
	}
	cwd := h.root
	if params.Cwd != nil {
		cwd, err = h.securePath(*params.Cwd)
		if err != nil {
			return acp.CreateTerminalResponse{}, err
		}
	}
	h.mu.Lock()
	scope := h.rootScope
	if session := h.sessions[params.SessionId]; session != nil {
		scope = session.scope
		if session.prompt != nil {
			scope = session.prompt
		}
	}
	closed := h.closed
	h.mu.Unlock()
	if closed {
		return acp.CreateTerminalResponse{}, errors.New("secure handler is closed")
	}
	ctx, cancel := context.WithCancel(scope.ctx)
	command := exec.CommandContext(ctx, params.Command, params.Args...)
	command.WaitDelay = terminalWaitDelay
	command.Dir = cwd
	command.Env = os.Environ()
	for _, variable := range params.Env {
		command.Env = append(command.Env, variable.Name+"="+variable.Value)
	}
	terminal := &terminal{cmd: command, cancel: cancel, scope: scope, done: make(chan struct{})}
	terminal.output.limit = 1 << 20
	if params.OutputByteLimit != nil {
		terminal.output.limit = int(*params.OutputByteLimit)
	}
	command.Stdout, command.Stderr = &terminal.output, &terminal.output
	if err := command.Start(); err != nil {
		cancel()
		return acp.CreateTerminalResponse{}, err
	}
	id := acp.TerminalId(fmt.Sprintf("terminal-%d", h.nextID.Add(1)))
	terminal.id = id
	go terminal.wait()
	h.mu.Lock()
	if h.closed || ctx.Err() != nil {
		h.mu.Unlock()
		cancel()
		<-terminal.done
		return acp.CreateTerminalResponse{}, errors.New("terminal scope is closed")
	}
	h.terminals[id] = terminal
	h.mu.Unlock()
	return acp.CreateTerminalResponse{TerminalId: id}, nil
}

func (h *SecureHandler) TerminalOutput(_ context.Context, params acp.TerminalOutputRequest) (acp.TerminalOutputResponse, error) {
	terminal := h.terminal(params.TerminalId)
	if terminal == nil {
		return acp.TerminalOutputResponse{}, errors.New("terminal not found")
	}
	output, truncated := terminal.output.text()
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	return acp.TerminalOutputResponse{Output: output, Truncated: truncated, ExitStatus: terminal.exit}, nil
}

func (h *SecureHandler) WaitForTerminalExit(ctx context.Context, params acp.WaitForTerminalExitRequest) (acp.WaitForTerminalExitResponse, error) {
	terminal := h.terminal(params.TerminalId)
	if terminal == nil {
		return acp.WaitForTerminalExitResponse{}, errors.New("terminal not found")
	}
	select {
	case <-terminal.done:
		terminal.mu.Lock()
		defer terminal.mu.Unlock()
		if terminal.exit == nil {
			return acp.WaitForTerminalExitResponse{}, nil
		}
		return acp.WaitForTerminalExitResponse{ExitCode: terminal.exit.ExitCode, Signal: terminal.exit.Signal}, nil
	case <-ctx.Done():
		terminal.cancel()
		return acp.WaitForTerminalExitResponse{}, ctx.Err()
	}
}

func (h *SecureHandler) KillTerminal(_ context.Context, params acp.KillTerminalRequest) (acp.KillTerminalResponse, error) {
	terminal := h.terminal(params.TerminalId)
	if terminal == nil {
		return acp.KillTerminalResponse{}, errors.New("terminal not found")
	}
	terminal.cancel()
	return acp.KillTerminalResponse{}, nil
}

func (h *SecureHandler) ReleaseTerminal(_ context.Context, params acp.ReleaseTerminalRequest) (acp.ReleaseTerminalResponse, error) {
	h.mu.Lock()
	terminal := h.terminals[params.TerminalId]
	delete(h.terminals, params.TerminalId)
	h.mu.Unlock()
	if terminal != nil {
		terminal.cancel()
	}
	return acp.ReleaseTerminalResponse{}, nil
}

func (h *SecureHandler) registerSession(id acp.SessionId) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return errors.New("secure handler is closed")
	}
	if h.sessions[id] == nil {
		ctx, cancel := context.WithCancel(h.rootScope.ctx)
		h.sessions[id] = &terminalSession{scope: &terminalScope{ctx: ctx, cancel: cancel}}
	}
	return nil
}

func (h *SecureHandler) beginPrompt(id acp.SessionId, ctx context.Context) (func(), error) {
	h.mu.Lock()
	session := h.sessions[id]
	if h.closed || session == nil {
		h.mu.Unlock()
		return nil, errors.New("terminal session is closed")
	}
	promptCtx, cancel := context.WithCancel(ctx)
	scope := &terminalScope{ctx: promptCtx, cancel: cancel}
	session.prompt = scope
	h.mu.Unlock()
	return func() {
		h.mu.Lock()
		if session.prompt == scope {
			session.prompt = nil
		}
		h.mu.Unlock()
		h.cancelScope(scope)
	}, nil
}

func (h *SecureHandler) cancelPrompt(id acp.SessionId) {
	h.mu.Lock()
	session := h.sessions[id]
	var scope *terminalScope
	if session != nil {
		scope = session.prompt
	}
	h.mu.Unlock()
	if scope != nil {
		h.cancelScope(scope)
	}
}

func (h *SecureHandler) cancelScope(scope *terminalScope) {
	scope.cancel()
	h.mu.Lock()
	terminals := make([]*terminal, 0)
	for _, terminal := range h.terminals {
		if terminal.scope == scope {
			terminals = append(terminals, terminal)
		}
	}
	h.mu.Unlock()
	for _, terminal := range terminals {
		terminal.cancel()
		<-terminal.done
	}
	h.mu.Lock()
	for _, terminal := range terminals {
		if h.terminals[terminal.id] == terminal {
			delete(h.terminals, terminal.id)
		}
	}
	h.mu.Unlock()
}

func (h *SecureHandler) Close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	h.rootScope.cancel()
	terminals := make([]*terminal, 0, len(h.terminals))
	for _, session := range h.sessions {
		session.scope.cancel()
		if session.prompt != nil {
			session.prompt.cancel()
		}
	}
	for _, terminal := range h.terminals {
		terminal.cancel()
		terminals = append(terminals, terminal)
	}
	h.mu.Unlock()
	for _, terminal := range terminals {
		<-terminal.done
	}
	h.mu.Lock()
	clear(h.terminals)
	clear(h.sessions)
	h.mu.Unlock()
}

func (h *SecureHandler) authorizePath(ctx context.Context, operation, path string) (string, error) {
	resolved, err := h.securePath(path)
	if err != nil {
		return "", err
	}
	allowed, err := h.authorize(ctx, PermissionRequest{Operation: operation, Path: resolved})
	if err != nil {
		return "", err
	}
	if !allowed {
		return "", ErrPermissionDenied
	}
	return resolved, nil
}

func (h *SecureHandler) authorize(ctx context.Context, request PermissionRequest) (bool, error) {
	if h.authorizer == nil {
		return false, nil
	}
	return h.authorizer(ctx, request)
}

func (h *SecureHandler) securePath(path string) (string, error) {
	root, err := filepath.Abs(h.root)
	if err != nil {
		return "", err
	}
	candidate := path
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(root, candidate)
	}
	candidate, err = filepath.Abs(candidate)
	if err != nil {
		return "", err
	}
	if !withinRoot(root, candidate) {
		return "", ErrOutsideProject
	}
	if resolved, err := filepath.EvalSymlinks(candidate); err == nil {
		if !withinRoot(root, resolved) {
			return "", ErrOutsideProject
		}
	} else if os.IsNotExist(err) {
		parent, parentErr := filepath.EvalSymlinks(filepath.Dir(candidate))
		if parentErr != nil {
			return "", fmt.Errorf("resolve parent path %s: %w", filepath.Dir(candidate), parentErr)
		}
		info, statErr := os.Stat(parent)
		if statErr != nil {
			return "", fmt.Errorf("inspect parent path %s: %w", parent, statErr)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("parent path %s is not a directory", parent)
		}
		if !withinRoot(root, filepath.Join(parent, filepath.Base(candidate))) {
			return "", ErrOutsideProject
		}
	} else {
		return "", fmt.Errorf("resolve path %s: %w", candidate, err)
	}
	return candidate, nil
}

func withinRoot(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func (h *SecureHandler) terminal(id acp.TerminalId) *terminal {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.terminals[id]
}

type terminalSession struct {
	scope  *terminalScope
	prompt *terminalScope
}

type terminalScope struct {
	ctx    context.Context
	cancel context.CancelFunc
}

type terminal struct {
	id     acp.TerminalId
	cmd    *exec.Cmd
	cancel context.CancelFunc
	scope  *terminalScope
	output limitedBuffer
	done   chan struct{}
	mu     sync.Mutex
	exit   *acp.TerminalExitStatus
}

func (t *terminal) wait() {
	err := t.cmd.Wait()
	code := int64(0)
	if t.cmd.ProcessState != nil {
		code = int64(t.cmd.ProcessState.ExitCode())
	}
	t.mu.Lock()
	t.exit = &acp.TerminalExitStatus{ExitCode: &code}
	t.mu.Unlock()
	close(t.done)
	_ = err
}

type limitedBuffer struct {
	mu        sync.Mutex
	buffer    bytes.Buffer
	limit     int
	truncated bool
}

func (b *limitedBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	written, err := b.buffer.Write(data)
	if b.limit > 0 && b.buffer.Len() > b.limit {
		content := b.buffer.Bytes()
		start := len(content) - b.limit
		for start < len(content) && content[start]&0xC0 == 0x80 {
			start++
		}
		b.buffer.Reset()
		b.buffer.Write(content[start:])
		b.truncated = true
	}
	return written, err
}

func (b *limitedBuffer) text() (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String(), b.truncated
}

var _ acp.Client = (*SecureHandler)(nil)
