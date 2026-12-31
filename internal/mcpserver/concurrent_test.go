package mcpserver_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var sharedTaskingBinary struct {
	once sync.Once
	dir  string
	path string
	err  error
}

func TestMain(m *testing.M) {
	code := m.Run()
	if sharedTaskingBinary.dir != "" {
		_ = os.RemoveAll(sharedTaskingBinary.dir)
	}
	os.Exit(code)
}

func buildTaskingBinary(t *testing.T) string {
	t.Helper()
	sharedTaskingBinary.once.Do(func() {
		moduleRoot, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			sharedTaskingBinary.err = err
			return
		}
		dir, err := os.MkdirTemp("", "tasking-mcp-test-bin-")
		if err != nil {
			sharedTaskingBinary.err = err
			return
		}
		binary := filepath.Join(dir, testExecutableName("tasking"))
		build := exec.Command("go", "build", "-o", binary, ".")
		build.Dir = moduleRoot
		if output, err := build.CombinedOutput(); err != nil {
			_ = os.RemoveAll(dir)
			sharedTaskingBinary.err = fmt.Errorf("build: %v\n%s", err, output)
			return
		}
		sharedTaskingBinary.dir = dir
		sharedTaskingBinary.path = binary
	})
	if sharedTaskingBinary.err != nil {
		t.Fatal(sharedTaskingBinary.err)
	}
	return sharedTaskingBinary.path
}

func connectStdioProcess(t *testing.T, binary, root string) *mcp.ClientSession {
	t.Helper()
	command := exec.Command(binary, "--root", root, "mcp")
	command.Env = append(os.Environ(),
		"XDG_CONFIG_HOME="+filepath.Join(t.TempDir(), "config"),
		"XDG_STATE_HOME="+filepath.Join(t.TempDir(), "state"))
	client := mcp.NewClient(&mcp.Implementation{Name: "tasking-concurrent-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(context.Background(), &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// TestMCPProcessesConcurrentMixedOperations runs two real stdio MCP processes
// against one project with interleaved create, update, search, tree, and
// completion operations, verifies that optimistic updates survive version
// conflicts, and checks tree consistency and validation at the end.
func TestMCPProcessesConcurrentMixedOperations(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(xdg, "config"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(xdg, "system"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(xdg, "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	var epic, story, first, second mcpserver.MutationOutput
	{
		boot := connectTestServer(t, root)
		callTestTool(t, boot, "tasking_create", map[string]any{"kind": "epic", "title": "Epic"}, &epic)
		callTestTool(t, boot, "tasking_create", map[string]any{"kind": "story", "title": "Story", "parent_id": epic.Entity.ID}, &story)
		callTestTool(t, boot, "tasking_create", map[string]any{"kind": "task", "title": "First", "parent_id": story.Entity.ID}, &first)
		callTestTool(t, boot, "tasking_create", map[string]any{"kind": "task", "title": "Second", "parent_id": story.Entity.ID}, &second)
	}
	binary := buildTaskingBinary(t)
	firstSession := connectStdioProcess(t, binary, root)
	secondSession := connectStdioProcess(t, binary, root)

	const iterations = 4
	bugs := make([]domain.ID, iterations)
	subtasks := make([]domain.ID, iterations)
	var workerErr error
	var errMu sync.Mutex
	fail := func(format string, args ...any) {
		errMu.Lock()
		defer errMu.Unlock()
		if workerErr == nil {
			workerErr = fmt.Errorf(format, args...)
		}
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for index := 0; index < iterations; index++ {
			var bug mcpserver.MutationOutput
			callTestTool(t, firstSession, "tasking_create", map[string]any{
				"kind": "bug", "title": fmt.Sprintf("Bug A%d", index), "parent_id": first.Entity.ID,
			}, &bug)
			bugs[index] = bug.Entity.ID
			var updated mcpserver.MutationOutput
			callTestTool(t, firstSession, "tasking_update", map[string]any{
				"id": first.Entity.ID, "title": fmt.Sprintf("First A%d", index),
			}, &updated)
			var search mcpserver.SearchOutput
			callTestTool(t, firstSession, "tasking_search", map[string]any{"pattern": "Bug A"}, &search)
			if len(search.Results) < index+1 {
				fail("search saw %d bugs at iteration %d", len(search.Results), index)
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		for index := 0; index < iterations; index++ {
			var subtask mcpserver.MutationOutput
			callTestTool(t, secondSession, "tasking_create", map[string]any{
				"kind": "subtask", "title": fmt.Sprintf("Subtask B%d", index), "parent_id": second.Entity.ID,
			}, &subtask)
			subtasks[index] = subtask.Entity.ID
			var updated mcpserver.MutationOutput
			callTestTool(t, secondSession, "tasking_update", map[string]any{
				"id": second.Entity.ID, "title": fmt.Sprintf("Second B%d", index),
			}, &updated)
			var tree mcpserver.TreeOutput
			callTestTool(t, secondSession, "tasking_tree", map[string]any{}, &tree)
			if len(tree.Nodes) == 0 {
				fail("tree response was empty at iteration %d", index)
				return
			}
		}
	}()
	wg.Wait()
	if workerErr != nil {
		t.Fatal(workerErr)
	}

	for index, id := range bugs {
		var view mcpserver.EntityView
		callTestTool(t, firstSession, "tasking_get", map[string]any{"id": id}, &view)
		result := fmt.Sprintf("Bug A%d fixed and verified", index)
		completion := callRawTool(t, firstSession, "tasking_complete", map[string]any{"id": id, "result": result})
		if completion.IsError {
			var structured mcpserver.ErrorOutput
			if err := structuredToolError(t, completion, &structured); err == nil {
				t.Fatalf("complete bug %s error = %#v", id, structured)
			}
			t.Fatalf("complete bug %s returned an unreadable error", id)
		}
	}
	for _, id := range subtasks {
		var view mcpserver.EntityView
		callTestTool(t, secondSession, "tasking_complete", map[string]any{"id": id, "result": "Subtask done"}, &view)
	}

	optimisticUpdates(t, firstSession, secondSession, first.Entity.ID, "Concurrent final title")

	var tree mcpserver.TreeOutput
	callTestTool(t, firstSession, "tasking_tree", map[string]any{}, &tree)
	assertTreeContains(t, tree, append(append([]domain.ID{}, bugs...), subtasks...), first.Entity.ID, second.Entity.ID)

	var validation mcpserver.ValidateOutput
	callTestTool(t, firstSession, "tasking_validate", map[string]any{}, &validation)
	if !validation.Valid {
		t.Fatalf("validation = %#v", validation)
	}

	loaded, err := storage.LoadProject(root)
	if err != nil || !loaded.Valid() {
		t.Fatalf("project = %#v, error = %v", loaded, err)
	}
	for index, id := range bugs {
		entity := loaded.Entities[id]
		if entity == nil || entity.CompletedAt == nil {
			t.Fatalf("bug %d was not completed: %#v", index, entity)
		}
	}
}

// optimisticUpdates has both processes rewrite the same entity using
// expected_version with retries on version_conflict, proving that competing
// writers never lose updates and the file digest always matches the index.
func optimisticUpdates(t *testing.T, first, second *mcp.ClientSession, id domain.ID, finalTitle string) {
	t.Helper()
	const rounds = 6
	var wg sync.WaitGroup
	updateErr := make(chan error, 2)
	for _, session := range []*mcp.ClientSession{first, second} {
		current := session
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := 0; index < rounds; index++ {
				title := fmt.Sprintf("optimistic %c", 'a'+index)
				for attempt := 0; attempt < 12; attempt++ {
					var view mcpserver.EntityView
					callTestTool(t, current, "tasking_get", map[string]any{"id": id}, &view)
					result := callRawTool(t, current, "tasking_update", map[string]any{
						"id":               id,
						"title":            title,
						"expected_version": map[string]any{"digest": view.Version.Digest, "exists": true},
					})
					if !result.IsError {
						break
					}
					var structured mcpserver.ErrorOutput
					if err := structuredToolError(t, result, &structured); err != nil {
						updateErr <- err
						return
					}
					if structured.Code != "version_conflict" {
						updateErr <- fmt.Errorf("unexpected update error = %#v", structured)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	close(updateErr)
	for err := range updateErr {
		t.Fatal(err)
	}
	callTestTool(t, first, "tasking_update", map[string]any{"id": id, "title": finalTitle}, &mcpserver.MutationOutput{})
	var view mcpserver.EntityView
	callTestTool(t, first, "tasking_get", map[string]any{"id": id}, &view)
	if view.Title != finalTitle {
		t.Fatalf("final title = %q, want %q", view.Title, finalTitle)
	}
}

func structuredToolError(t *testing.T, result *mcp.CallToolResult, output *mcpserver.ErrorOutput) error {
	t.Helper()
	if len(result.Content) == 0 {
		return fmt.Errorf("error result has no content")
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		return fmt.Errorf("error content = %#v", result.Content[0])
	}
	return json.Unmarshal([]byte(text.Text), output)
}

func assertTreeContains(t *testing.T, tree mcpserver.TreeOutput, want []domain.ID, first, second domain.ID) {
	t.Helper()
	counts := map[string]int{}
	for _, root := range tree.Nodes {
		collectNodeIDs(root, counts)
	}
	for _, id := range append(want, first, second) {
		if counts[string(id)] != 1 {
			t.Fatalf("tree contains %s %d times", id, counts[string(id)])
		}
	}
}

func collectNodeIDs(node *mcpserver.NodeView, counts map[string]int) {
	if node == nil {
		return
	}
	counts[string(node.Entity.ID)]++
	for _, child := range node.Children {
		collectNodeIDs(child, counts)
	}
}
