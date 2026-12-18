package mcpserver_test

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestResources(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Resource epic"})
	story, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Resource story", ParentID: epic.ID})
	task, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Resource task", Description: "Markdown body", ParentID: story.ID})
	dependent, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Dependent task", ParentID: story.ID})
	if err := entityService.SetDependencies(context.Background(), dependent.ID, []domain.ID{task.ID}); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	ctx := context.Background()
	resources, err := session.ListResources(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	uris := map[string]bool{}
	for _, resource := range resources.Resources {
		uris[resource.URI] = true
	}
	for _, uri := range []string{"tasking://project", "tasking://tree", "tasking://ready", "tasking://entities/" + string(task.ID)} {
		if !uris[uri] {
			t.Fatalf("resource %s missing from %#v", uri, uris)
		}
	}
	templates, err := session.ListResourceTemplates(ctx, nil)
	if err != nil || len(templates.ResourceTemplates) != 1 {
		t.Fatalf("templates = %#v, error = %v", templates, err)
	}
	projectText := readTestResource(t, session, "tasking://project")
	if !strings.Contains(projectText, "\"valid\": true") {
		t.Fatalf("project document = %s", projectText)
	}
	for _, uri := range []string{"tasking://tree", "tasking://ready", "tasking://entities/" + string(task.ID)} {
		text := readTestResource(t, session, uri)
		if !strings.Contains(text, string(task.ID)) {
			t.Fatalf("resource %s does not contain task ID: %s", uri, text)
		}
	}
	entityText := readTestResource(t, session, "tasking://entities/"+string(task.ID))
	if !strings.Contains(entityText, "Markdown body") || !strings.Contains(entityText, "markdown") || !strings.Contains(entityText, "blocks") {
		t.Fatalf("entity document = %s", entityText)
	}
	var tree []*mcpserver.NodeView
	if err := json.Unmarshal([]byte(readTestResource(t, session, "tasking://tree")), &tree); err != nil {
		t.Fatal(err)
	}
	node := findTreeNode(tree, task.ID)
	if node == nil || len(node.Entity.Blocks) != 1 || node.Entity.Blocks[0] != dependent.ID {
		t.Fatalf("dependent tree node = %#v", node)
	}
	var toolTree mcpserver.TreeOutput
	callTestTool(t, session, "tasking_tree", map[string]any{}, &toolTree)
	node = findTreeNode(toolTree.Nodes, task.ID)
	if node == nil || len(node.Entity.Blocks) != 1 || node.Entity.Blocks[0] != dependent.ID {
		t.Fatalf("dependent tool node = %#v", node)
	}
	if _, err := session.ReadResource(ctx, &mcp.ReadResourceParams{URI: "tasking://entities/BUG-01JEXAMPLE0000000000000"}); err == nil {
		t.Fatal("unknown entity resource did not fail")
	}
}

func connectTestServer(t *testing.T, root string) *mcp.ClientSession {
	return connectTestServerWithConfig(t, root, nil)
}

func connectTestServerWithConfig(t *testing.T, root string, effectiveConfig *config.Config) *mcp.ClientSession {
	t.Helper()
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return connectTestServerWithService(t, entityService, effectiveConfig)
}

func connectTestServerWithService(t *testing.T, entityService *service.Service, effectiveConfig *config.Config) *mcp.ClientSession {
	t.Helper()
	return connectTestServerWithServiceVersion(t, entityService, effectiveConfig, "dev")
}

func connectTestServerWithServiceVersion(t *testing.T, entityService *service.Service, effectiveConfig *config.Config, version string) *mcp.ClientSession {
	t.Helper()
	server := mcpserver.NewWithConfig(entityService, version, effectiveConfig)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	serverSession, err := server.MCP.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "tasking-test-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func testExecutableName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func findTreeNode(nodes []*mcpserver.NodeView, id domain.ID) *mcpserver.NodeView {
	for _, node := range nodes {
		if node.Entity.ID == id {
			return node
		}
		if found := findTreeNode(node.Children, id); found != nil {
			return found
		}
	}
	return nil
}

func readTestResource(t *testing.T, session *mcp.ClientSession, uri string) string {
	t.Helper()
	result, err := session.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: uri})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Contents) != 1 {
		t.Fatalf("contents = %#v", result.Contents)
	}
	return result.Contents[0].Text
}
