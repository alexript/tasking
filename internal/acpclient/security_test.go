package acpclient

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	acp "github.com/coder/acp-go-sdk"
)

func TestSecureFilesPermissionsAndRoot(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "file.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\nthree"), 0o644); err != nil {
		t.Fatal(err)
	}
	var operations []string
	handler := NewSecureHandler(root, func(_ context.Context, request PermissionRequest) (bool, error) {
		operations = append(operations, request.Operation)
		return true, nil
	})
	line, limit := int64(2), int64(1)
	read, err := handler.ReadTextFile(context.Background(), acp.ReadTextFileRequest{Path: path, Line: &line, Limit: &limit})
	if err != nil || read.Content != "two" {
		t.Fatalf("read = %#v, error = %v", read, err)
	}
	writePath := filepath.Join(root, "written.txt")
	if _, err := handler.WriteTextFile(context.Background(), acp.WriteTextFileRequest{Path: writePath, Content: "written"}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(writePath); string(data) != "written" {
		t.Fatalf("written data = %q", data)
	}
	if len(operations) != 2 {
		t.Fatalf("operations = %#v", operations)
	}
	if _, err := handler.ReadTextFile(context.Background(), acp.ReadTextFileRequest{Path: filepath.Join(root, "..", "outside")}); !errors.Is(err, ErrOutsideProject) {
		t.Fatalf("escape error = %v", err)
	}
	denied := NewSecureHandler(root, nil)
	if _, err := denied.ReadTextFile(context.Background(), acp.ReadTextFileRequest{Path: path}); !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("denied error = %v", err)
	}
}

func TestSecurePathRejectsSymlinkResolutionErrors(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "regular-file"), []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}
	called := false
	handler := NewSecureHandler(root, func(context.Context, PermissionRequest) (bool, error) {
		called = true
		return true, nil
	})
	_, err := handler.ReadTextFile(context.Background(), acp.ReadTextFileRequest{Path: filepath.Join(root, "regular-file", "child")})
	if err == nil || errors.Is(err, ErrPermissionDenied) || called {
		t.Fatalf("read error = %v, authorizer called = %t", err, called)
	}
}

func TestRequestPermissionSelectsOptionByKind(t *testing.T) {
	allowOnce := acp.PermissionOption{OptionId: "once", Name: "Allow once", Kind: acp.PermissionOptionKindAllowOnce}
	allowAlways := acp.PermissionOption{OptionId: "always", Name: "Allow always", Kind: acp.PermissionOptionKindAllowAlways}
	rejectOnce := acp.PermissionOption{OptionId: "reject", Name: "Reject", Kind: acp.PermissionOptionKindRejectOnce}
	for _, test := range []struct {
		name     string
		options  []acp.PermissionOption
		allowed  bool
		selected acp.PermissionOptionId
	}{
		{name: "reject first", options: []acp.PermissionOption{rejectOnce, allowOnce}, allowed: true, selected: "once"},
		{name: "once before always", options: []acp.PermissionOption{allowAlways, allowOnce}, allowed: true, selected: "once"},
		{name: "always fallback", options: []acp.PermissionOption{rejectOnce, allowAlways}, allowed: true, selected: "always"},
		{name: "no allow option", options: []acp.PermissionOption{rejectOnce}, allowed: true},
		{name: "denied", options: []acp.PermissionOption{allowOnce}},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler := NewSecureHandler(t.TempDir(), func(context.Context, PermissionRequest) (bool, error) {
				return test.allowed, nil
			})
			response, err := handler.RequestPermission(context.Background(), acp.RequestPermissionRequest{Options: test.options})
			if err != nil {
				t.Fatal(err)
			}
			if test.selected == "" {
				if response.Outcome.Cancelled == nil || response.Outcome.Selected != nil {
					t.Fatalf("outcome = %#v", response.Outcome)
				}
				return
			}
			if response.Outcome.Selected == nil || response.Outcome.Selected.OptionId != test.selected {
				t.Fatalf("outcome = %#v, want selected %q", response.Outcome, test.selected)
			}
		})
	}
}

func TestTerminalOutputKillAndCancellation(t *testing.T) {
	root := t.TempDir()
	handler := NewSecureHandler(root, func(context.Context, PermissionRequest) (bool, error) { return true, nil })
	created, err := handler.CreateTerminal(context.Background(), terminalHelperRequest("output"))
	if err != nil {
		t.Fatal(err)
	}
	exit, err := handler.WaitForTerminalExit(context.Background(), acp.WaitForTerminalExitRequest{TerminalId: created.TerminalId})
	if err != nil || exit.ExitCode == nil || *exit.ExitCode != 0 {
		t.Fatalf("exit = %#v, error = %v", exit, err)
	}
	output, err := handler.TerminalOutput(context.Background(), acp.TerminalOutputRequest{TerminalId: created.TerminalId})
	if err != nil || output.Output != "terminal-output" || output.ExitStatus == nil {
		t.Fatalf("output = %#v, error = %v", output, err)
	}
	long, err := handler.CreateTerminal(context.Background(), terminalHelperRequest("sleep"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := handler.WaitForTerminalExit(ctx, acp.WaitForTerminalExitRequest{TerminalId: long.TerminalId}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cancellation error = %v", err)
	}
	if _, err := handler.KillTerminal(context.Background(), acp.KillTerminalRequest{TerminalId: long.TerminalId}); err != nil {
		t.Fatal(err)
	}
	if _, err := handler.ReleaseTerminal(context.Background(), acp.ReleaseTerminalRequest{TerminalId: long.TerminalId}); err != nil {
		t.Fatal(err)
	}
	denied := NewSecureHandler(root, nil)
	if _, err := denied.CreateTerminal(context.Background(), acp.CreateTerminalRequest{Command: "/bin/true"}); !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("terminal permission error = %v", err)
	}
}

func TestTerminalExitDoesNotWaitForGrandchild(t *testing.T) {
	handler := NewSecureHandler(t.TempDir(), func(context.Context, PermissionRequest) (bool, error) { return true, nil })
	t.Cleanup(handler.Close)
	created, err := handler.CreateTerminal(context.Background(), terminalHelperRequest("orphan"))
	if err != nil {
		t.Fatal(err)
	}
	// The helper spawns a grandchild that sleeps for 10s, so a correct
	// implementation returns as soon as the direct child exits while a
	// regression waiting for the grandchild blocks for the full 10s. The
	// timeout stays below the grandchild sleep to keep that distinction, with
	// enough margin for process startup under a loaded race build.
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	exit, err := handler.WaitForTerminalExit(ctx, acp.WaitForTerminalExitRequest{TerminalId: created.TerminalId})
	if err != nil || exit.ExitCode == nil || *exit.ExitCode != 0 {
		t.Fatalf("exit = %#v, error = %v", exit, err)
	}
	output, err := handler.TerminalOutput(context.Background(), acp.TerminalOutputRequest{TerminalId: created.TerminalId})
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(output.Output))
	if err != nil {
		t.Fatalf("orphan PID output = %q: %v", output.Output, err)
	}
	process, err := os.FindProcess(pid)
	if err == nil {
		t.Cleanup(func() { _ = process.Kill() })
	}
}

func TestSecureTerminalLifecycle(t *testing.T) {
	for _, mode := range []string{"cancel", "close"} {
		t.Run(mode, func(t *testing.T) {
			agent, err := StartSecure(context.Background(), AgentConfig{
				Command: buildTestAgent(t), AllowTerminal: true,
			}, t.TempDir(), func(context.Context, PermissionRequest) (bool, error) { return true, nil })
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = agent.Close() })
			session, err := agent.NewSession(context.Background(), t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			promptCtx, cancelPrompt := context.WithCancel(context.Background())
			defer cancelPrompt()
			promptResult := make(chan error, 1)
			go func() {
				_, err := session.Prompt(promptCtx, "terminal")
				promptResult <- err
			}()
			select {
			case <-agent.Handler.Updates():
			case <-time.After(5 * time.Second):
				t.Fatal("terminal was not created")
			}
			agent.Secure.mu.Lock()
			var running *terminal
			for _, candidate := range agent.Secure.terminals {
				running = candidate
			}
			agent.Secure.mu.Unlock()
			if running == nil {
				t.Fatal("terminal is not registered")
			}
			if mode == "cancel" {
				cancelPrompt()
			} else if err := agent.Close(); err != nil {
				t.Fatal(err)
			}
			select {
			case <-running.done:
			case <-time.After(2 * time.Second):
				t.Fatal("terminal process remains running")
			}
			select {
			case <-promptResult:
			case <-time.After(2 * time.Second):
				t.Fatal("prompt remains blocked")
			}
			agent.Secure.mu.Lock()
			remaining := len(agent.Secure.terminals)
			agent.Secure.mu.Unlock()
			if remaining != 0 {
				t.Fatalf("terminals remaining = %d", remaining)
			}
		})
	}
}

func TestTerminalHelperProcess(t *testing.T) {
	if os.Getenv("ACP_TERMINAL_HELPER") != "1" {
		return
	}
	switch os.Args[len(os.Args)-1] {
	case "sleep":
		time.Sleep(10 * time.Second)
	case "orphan":
		command := exec.Command(os.Args[0], "-test.run=^TestTerminalHelperProcess$", "--", "sleep")
		command.Env = os.Environ()
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		if err := command.Start(); err != nil {
			fmt.Fprint(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Print(command.Process.Pid)
	default:
		fmt.Print("terminal-output")
	}
	os.Exit(0)
}

func terminalHelperRequest(mode string) acp.CreateTerminalRequest {
	return acp.CreateTerminalRequest{
		Command: os.Args[0],
		Args:    []string{"-test.run=^TestTerminalHelperProcess$", "--", mode},
		Env:     []acp.EnvVariable{{Name: "ACP_TERMINAL_HELPER", Value: "1"}},
	}
}
