package acpclient

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
)

func TestAgentConfigOverrideAndProcessLifecycle(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(xdg, "config"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(xdg, "system"))
	t.Setenv("ACP_TEST_VALUE", "expanded")
	projectRoot := t.TempDir()
	agentBinary := buildTestAgent(t)
	if _, err := config.Save(config.ScopeUser, "", map[string]any{
		"agents": map[string]any{"test": map[string]any{"command": "user-command", "args": []any{"user"}}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Save(config.ScopeProject, projectRoot, map[string]any{
		"agents": map[string]any{"test": map[string]any{
			"command": agentBinary, "args": []any{}, "cwd": projectRoot,
			"env": map[string]any{"ACP_MARKER": "${ACP_TEST_VALUE}"},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: projectRoot})
	if err != nil {
		t.Fatal(err)
	}
	agents, err := AgentsFromConfig(loaded)
	if err != nil {
		t.Fatal(err)
	}
	agentConfig := agents["test"]
	if agentConfig.Command != agentBinary || len(agentConfig.Args) != 0 || agentConfig.Env["ACP_MARKER"] != "expanded" {
		t.Fatalf("agent config = %#v", agentConfig)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	agent, err := Start(ctx, agentConfig)
	if err != nil {
		t.Fatal(err)
	}
	if agent.Initialized.AgentInfo.Name != "tasking-test-agent" || agent.cmd.Dir != projectRoot {
		t.Fatalf("initialized = %#v", agent.Initialized)
	}
	if err := agent.Close(); err != nil {
		t.Fatal(err)
	}
	if agent.cmd.ProcessState == nil || !agent.cmd.ProcessState.Exited() {
		t.Fatal("agent process remains running")
	}
	if err := agent.Close(); err != nil {
		t.Fatal(err)
	}
}

var sharedTestAgent struct {
	once sync.Once
	dir  string
	path string
	err  error
}

func TestMain(m *testing.M) {
	code := m.Run()
	if sharedTestAgent.dir != "" {
		_ = os.RemoveAll(sharedTestAgent.dir)
	}
	os.Exit(code)
}

func buildTestAgent(t *testing.T) string {
	t.Helper()
	sharedTestAgent.once.Do(func() {
		moduleRoot, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			sharedTestAgent.err = err
			return
		}
		dir, err := os.MkdirTemp("", "acp-test-agent-")
		if err != nil {
			sharedTestAgent.err = err
			return
		}
		binary := filepath.Join(dir, testExecutableName("acp-test-agent"))
		command := exec.Command("go", "build", "-o", binary, "./internal/acpclient/testdata/agent")
		command.Dir = moduleRoot
		if output, err := command.CombinedOutput(); err != nil {
			_ = os.RemoveAll(dir)
			sharedTestAgent.err = fmt.Errorf("build test agent: %v\n%s", err, output)
			return
		}
		sharedTestAgent.dir = dir
		sharedTestAgent.path = binary
	})
	if sharedTestAgent.err != nil {
		t.Fatal(sharedTestAgent.err)
	}
	return sharedTestAgent.path
}

func testExecutableName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}
