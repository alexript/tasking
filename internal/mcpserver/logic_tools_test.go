package mcpserver_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func openLogicProject(t *testing.T) (string, *service.Service) {
	t.Helper()
	testutil.IsolateCLIEnvironment(t)
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return root, entityService
}

func writeLogicFile(t *testing.T, directory, name, content string) {
	t.Helper()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLogicListToolListsFilesDefinitionsAndIssues(t *testing.T) {
	root, entityService := openLogicProject(t)
	personal := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "tasking", "logic")
	writeLogicFile(t, personal, "mine.lisp", "(defn mine [] 1)\n")
	project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	writeLogicFile(t, project, "rules.lisp", "(defn shared [] 2)\n")
	writeLogicFile(t, project, "broken.lisp", "(defn broken [])\n")

	session := connectTestServerWithService(t, entityService, nil)
	defer session.Close()
	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	registered := map[string]*mcp.Tool{}
	for _, tool := range tools.Tools {
		registered[tool.Name] = tool
	}
	for _, name := range []string{"tasking_logic_list", "tasking_logic_read", "tasking_logic_diagnostics", "tasking_logic_validate", "tasking_logic_reload"} {
		tool := registered[name]
		if tool == nil || tool.InputSchema == nil || tool.OutputSchema == nil {
			t.Fatalf("tool %s or schemas missing: %#v", name, tool)
		}
	}

	listed := testutil.CallTool[mcpserver.LogicListOutput](t, session, "tasking_logic_list", map[string]any{})
	if len(listed.Files) == 0 {
		t.Fatal("no files listed")
	}
	var personalFile, projectFile bool
	for _, file := range listed.Files {
		if file.Layer == "personal" && file.Name == "mine.lisp" && file.LineCount == 1 {
			personalFile = true
		}
		if file.Layer == "project" && file.Name == "rules.lisp" {
			projectFile = true
		}
		if file.Layer == "" || file.Name == "" {
			t.Fatalf("incomplete file entry: %+v", file)
		}
	}
	if !personalFile || !projectFile {
		t.Fatalf("files = %+v, want personal mine.lisp and project rules.lisp", listed.Files)
	}
	definitions := map[string]mcpserver.LogicDefinitionView{}
	for _, definition := range listed.Definitions {
		definitions[definition.Layer+"/"+definition.Name] = definition
	}
	if mine, ok := definitions["personal/mine"]; !ok || !mine.Winner || mine.File != "mine.lisp" || mine.Line != 1 {
		t.Fatalf("personal mine definition = %+v, want a winning occurrence in mine.lisp:1", mine)
	}

	// The layer filter restricts files and definitions.
	personalOnly := testutil.CallTool[mcpserver.LogicListOutput](t, session, "tasking_logic_list", map[string]any{"layer": "personal"})
	if len(personalOnly.Files) != 1 {
		t.Fatalf("personal filter files = %+v, want one file", personalOnly.Files)
	}
	for _, definition := range personalOnly.Definitions {
		if definition.Layer != "personal" {
			t.Fatalf("personal filter leaked %s", definition.Layer)
		}
	}
}

func TestLogicListToolReportsLoadIssues(t *testing.T) {
	root, entityService := openLogicProject(t)
	// A layer path that is a regular file makes the layer unreadable; the
	// listing reports the issue instead of failing.
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if err := os.MkdirAll(filepath.Join(configHome, "tasking"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configHome, "tasking", "logic"), []byte("not a dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = root

	session := connectTestServerWithService(t, entityService, nil)
	defer session.Close()
	listed := testutil.CallTool[mcpserver.LogicListOutput](t, session, "tasking_logic_list", map[string]any{})
	if len(listed.Issues) == 0 {
		t.Fatal("load issues missing for the unreadable personal layer")
	}
	issue := listed.Issues[0]
	if issue.Layer != "personal" || issue.Message == "" {
		t.Fatalf("issue = %+v, want a personal layer issue with a message", issue)
	}
}

func TestLogicReadToolReturnsSourceContent(t *testing.T) {
	root, entityService := openLogicProject(t)
	project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	writeLogicFile(t, project, "rules.lisp", "(defn rules [] 2)\n")
	session := connectTestServerWithService(t, entityService, nil)
	defer session.Close()

	read := testutil.CallTool[mcpserver.LogicReadOutput](t, session, "tasking_logic_read", map[string]any{"layer": "project", "file": "rules.lisp"})
	if read.Layer != "project" || read.File != "rules.lisp" || read.Content != "(defn rules [] 2)\n" || read.LineCount != 1 {
		t.Fatalf("read = %+v", read)
	}

	builtin := logic.BuiltinSources()[0]
	readBuiltin := testutil.CallTool[mcpserver.LogicReadOutput](t, session, "tasking_logic_read", map[string]any{"layer": "builtin", "file": builtin.Name})
	if readBuiltin.Content != builtin.Content {
		t.Fatalf("built-in read content differs from %s", builtin.Name)
	}

	// A missing source reports a structured error naming the file.
	missing, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "tasking_logic_read", Arguments: map[string]any{"layer": "project", "file": "absent.lisp"}})
	if err != nil {
		t.Fatal(err)
	}
	if !missing.IsError {
		t.Fatalf("missing source: expected an error result, got %+v", missing)
	}
	text, ok := missing.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(text.Text, "absent.lisp") {
		t.Fatalf("structured error = %+v, want it to name the file", missing.Content)
	}
}

func TestLogicReadToolRejectsInvalidLayer(t *testing.T) {
	_, entityService := openLogicProject(t)
	session := connectTestServerWithService(t, entityService, nil)
	defer session.Close()

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "tasking_logic_read", Arguments: map[string]any{"layer": "moon", "file": "x.lisp"}})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatalf("invalid layer: expected an error result, got %+v", result)
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(text.Text, "builtin, personal, project") {
		t.Fatalf("structured error = %+v, want it to name the allowed layers", result.Content)
	}
}

func TestLogicValidateAndReloadTools(t *testing.T) {
	root, entityService := openLogicProject(t)
	project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	writeLogicFile(t, project, "hook.lisp", "(defn readinessRule [id] \"before\")\n")
	if _, err := entityService.CallLogicHook("readinessRule", logic.Str("TSK-1")); err != nil {
		t.Fatal(err)
	}
	writeLogicFile(t, project, "broken.lisp", "(defn broken [x]\n")

	session := connectTestServerWithService(t, entityService, nil)
	defer session.Close()
	invalid := testutil.CallTool[mcpserver.LogicValidateOutput](t, session, "tasking_logic_validate", map[string]any{"layer": "project", "file": "broken.lisp"})
	if invalid.Valid || invalid.Issue == nil || invalid.Issue.Layer != "project" || invalid.Issue.File != "broken.lisp" || invalid.Issue.Message == "" {
		t.Fatalf("invalid validation = %+v, want a project load issue", invalid)
	}
	if diagnostics := entityService.LogicDiagnostics(); len(diagnostics) != 0 {
		t.Fatalf("isolated validation changed the active journal: %+v", diagnostics)
	}

	valid := testutil.CallTool[mcpserver.LogicValidateOutput](t, session, "tasking_logic_validate", map[string]any{"layer": "project", "file": "hook.lisp"})
	if !valid.Valid || valid.Issue != nil || valid.Layer != "project" || valid.File != "hook.lisp" {
		t.Fatalf("valid validation = %+v", valid)
	}
	writeLogicFile(t, project, "hook.lisp", "(defn readinessRule [id] \"after\")\n")
	writeLogicFile(t, project, "broken.lisp", "(defn broken [x] x)\n")
	value, err := entityService.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "before" {
		t.Fatalf("hook before reload = %s, %v; want before", value.StringForm(), err)
	}

	reloaded := testutil.CallTool[mcpserver.LogicReloadOutput](t, session, "tasking_logic_reload", map[string]any{})
	if len(reloaded.Diagnostics) != 0 || len(reloaded.Layers) != 3 {
		t.Fatalf("reload report = %+v, want clean diagnostics and three layers", reloaded)
	}
	if len(reloaded.HooksAfter) == 0 {
		t.Fatal("reload report has no active hooks")
	}
	value, err = entityService.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if state, ok := value.String(); err != nil || !ok || state != "after" {
		t.Fatalf("hook after reload = %s, %v; want after", value.StringForm(), err)
	}
}

func TestLogicDiagnosticsToolReturnsJournal(t *testing.T) {
	root, entityService := openLogicProject(t)
	project := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	writeLogicFile(t, project, "broken.lisp", "(defn broken [])\n")
	session := connectTestServerWithService(t, entityService, nil)
	defer session.Close()

	report := testutil.CallTool[mcpserver.LogicDiagnosticsOutput](t, session, "tasking_logic_diagnostics", map[string]any{})
	if len(report.Diagnostics) == 0 {
		t.Fatal("no diagnostics returned")
	}
	entry := report.Diagnostics[0]
	if entry.Severity == "" || entry.Category == "" || entry.Message == "" {
		t.Fatalf("incomplete diagnostic: %+v", entry)
	}

	// The layer filter keeps only the matching load entries.
	filtered := testutil.CallTool[mcpserver.LogicDiagnosticsOutput](t, session, "tasking_logic_diagnostics", map[string]any{"layer": "project"})
	for _, diagnostic := range filtered.Diagnostics {
		if !strings.EqualFold(diagnostic.Layer, "project") {
			t.Fatalf("filter leaked %q", diagnostic.Layer)
		}
	}
}
