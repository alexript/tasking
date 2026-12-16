package mcpserver_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStdioLifecycle(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	moduleRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), testExecutableName("tasking"))
	build := exec.Command("go", "build", "-o", binary, "./cmd/tasking")
	build.Dir = moduleRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "tasking-test-client", Version: "1.0.0"}, nil)
	transport := &mcp.CommandTransport{Command: exec.Command(binary, "--root", root, "mcp")}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	initialized := session.InitializeResult()
	if initialized.ServerInfo.Name != "tasking" || initialized.ServerInfo.Version != "dev" {
		t.Fatalf("server info = %#v", initialized.ServerInfo)
	}
	if _, err := session.ListTools(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	if err := session.Wait(); err != nil && !strings.Contains(err.Error(), "file already closed") {
		t.Fatal(err)
	}
}
