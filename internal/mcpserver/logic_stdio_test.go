package mcpserver_test

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestLogicStdioWorkflowAndConcurrentReload(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	writeLogicFile(t, project, "rules.lisp", "(defn readinessRule [id] \"before\")\n")
	binary := buildTaskingBinary(t)
	session := connectStdioProcess(t, binary, root)

	var before mcpserver.LogicReadOutput
	callTestTool(t, session, "tasking_logic_read", map[string]any{"layer": "project", "file": "rules.lisp"}, &before)
	if before.Content != "(defn readinessRule [id] \"before\")\n" {
		t.Fatalf("read before = %+v", before)
	}
	writeLogicFile(t, project, "rules.lisp", "(defn readinessRule [id] \"after\")\n")
	var valid mcpserver.LogicValidateOutput
	callTestTool(t, session, "tasking_logic_validate", map[string]any{"layer": "project", "file": "rules.lisp"}, &valid)
	if !valid.Valid || valid.Issue != nil {
		t.Fatalf("validation after external edit = %+v", valid)
	}
	var reloaded mcpserver.LogicReloadOutput
	callTestTool(t, session, "tasking_logic_reload", map[string]any{}, &reloaded)
	if len(reloaded.Diagnostics) != 0 || len(reloaded.Layers) != 3 {
		t.Fatalf("reload = %+v", reloaded)
	}
	var after mcpserver.LogicReadOutput
	callTestTool(t, session, "tasking_logic_read", map[string]any{"layer": "project", "file": "rules.lisp"}, &after)
	if after.Content != "(defn readinessRule [id] \"after\")\n" {
		t.Fatalf("read after reload = %q", after.Content)
	}

	writeLogicFile(t, project, "rules.lisp", "(defn broken [x]\n")
	callTestTool(t, session, "tasking_logic_validate", map[string]any{"layer": "project", "file": "rules.lisp"}, &valid)
	if valid.Valid || valid.Issue == nil || valid.Issue.File != "rules.lisp" || valid.Issue.Message == "" {
		t.Fatalf("broken validation = %+v, want structured load issue", valid)
	}
	callTestTool(t, session, "tasking_logic_reload", map[string]any{}, &reloaded)
	if len(reloaded.Diagnostics) == 0 || reloaded.Diagnostics[0].File != "rules.lisp" {
		t.Fatalf("diagnostics after broken reload = %+v", reloaded.Diagnostics)
	}
	writeLogicFile(t, project, "rules.lisp", "(defn readinessRule [id] \"after\")\n")
	callTestTool(t, session, "tasking_logic_reload", map[string]any{}, &reloaded)
	if len(reloaded.Diagnostics) != 0 {
		t.Fatalf("diagnostics after repair = %+v", reloaded.Diagnostics)
	}

	second := connectStdioProcess(t, binary, root)
	var wg sync.WaitGroup
	errors := make(chan error, 2)
	for _, worker := range []struct {
		session   *mcp.ClientSession
		tool      string
		arguments map[string]any
		output    any
	}{
		{session: session, tool: "tasking_logic_validate", arguments: map[string]any{"layer": "project", "file": "rules.lisp"}, output: &mcpserver.LogicValidateOutput{}},
		{session: second, tool: "tasking_logic_reload", arguments: map[string]any{}, output: &mcpserver.LogicReloadOutput{}},
	} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 5 {
				if err := callLogicTool(worker.session, worker.tool, worker.arguments, worker.output); err != nil {
					errors <- err
					return
				}
			}
			errors <- nil
		}()
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func callLogicTool(session *mcp.ClientSession, name string, arguments map[string]any, output any) error {
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		return err
	}
	if result.IsError {
		return fmt.Errorf("%s returned an error: %v", name, result.Content)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, output)
}
