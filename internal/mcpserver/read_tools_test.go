package mcpserver_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestReadOnlyTools(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Read epic"})
	story, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Read story", ParentID: epic.ID})
	task, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Read fuzzy task", ParentID: story.ID, Priority: int64Ptr(0)})
	session := connectTestServer(t, root)
	defer session.Close()
	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	registered := map[string]*mcp.Tool{}
	for _, tool := range tools.Tools {
		registered[tool.Name] = tool
	}
	for _, name := range []string{"tasking_search", "tasking_get", "tasking_tree", "tasking_ready", "tasking_find_similar", "tasking_related", "tasking_analyze_priorities", "tasking_validate"} {
		tool := registered[name]
		if tool == nil || tool.InputSchema == nil || tool.OutputSchema == nil {
			t.Fatalf("tool %s or schemas missing: %#v", name, tool)
		}
	}
	data, err := json.Marshal(registered["tasking_search"].InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	var inputSchema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(data, &inputSchema); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"created", "updated", "completed"} {
		if inputSchema.Properties[name] == nil {
			t.Fatalf("date range %q missing from input schema: %s", name, data)
		}
	}
	var search mcpserver.SearchOutput
	callTestTool(t, session, "tasking_search", map[string]any{"pattern": "fuzzy", "kinds": []string{"task"}, "group": "kind"}, &search)
	if len(search.Results) != 1 || search.Results[0].Entity.ID != task.ID || len(search.Groups) == 0 {
		t.Fatalf("search output = %#v", search)
	}
	var get mcpserver.EntityView
	callTestTool(t, session, "tasking_get", map[string]any{"id": task.ID}, &get)
	if get.ID != task.ID || get.Markdown == "" {
		t.Fatalf("get output = %#v", get)
	}
	var tree mcpserver.TreeOutput
	callTestTool(t, session, "tasking_tree", map[string]any{"depth": 1}, &tree)
	if len(tree.Nodes) != 1 || len(tree.Nodes[0].Children) != 0 {
		t.Fatalf("tree output = %#v", tree)
	}
	var ready mcpserver.ReadyOutput
	callTestTool(t, session, "tasking_ready", map[string]any{}, &ready)
	if len(ready.Entities) != 1 || ready.Entities[0].ID != task.ID || ready.Entities[0].State != domain.StateReady {
		t.Fatalf("ready output = %#v", ready)
	}
	var readySearch mcpserver.SearchOutput
	callTestTool(t, session, "tasking_search", map[string]any{"pattern": "", "states": []string{"ready"}}, &readySearch)
	if len(readySearch.Results) != 1 || readySearch.Results[0].Entity.ID != task.ID {
		t.Fatalf("ready search = %#v", readySearch)
	}
	if readySearch.Counts == nil || readySearch.Counts.Total != 1 || readySearch.Counts.States[domain.StateReady] != 1 || readySearch.Counts.Kinds[domain.KindTask] != 1 {
		t.Fatalf("ready search counts = %#v", readySearch.Counts)
	}
	var allSearch mcpserver.SearchOutput
	callTestTool(t, session, "tasking_search", map[string]any{"pattern": ""}, &allSearch)
	wantStates := map[domain.State]int{domain.StateOpen: 2, domain.StateReady: 1}
	wantKinds := map[domain.Kind]int{domain.KindEpic: 1, domain.KindStory: 1, domain.KindTask: 1}
	if allSearch.Counts == nil || allSearch.Counts.Total != 3 || !reflect.DeepEqual(allSearch.Counts.States, wantStates) || !reflect.DeepEqual(allSearch.Counts.Kinds, wantKinds) {
		t.Fatalf("all search counts = %#v", allSearch.Counts)
	}
	var fullTree mcpserver.TreeOutput
	callTestTool(t, session, "tasking_tree", map[string]any{}, &fullTree)
	if got := fullTree.Nodes[0].Children[0].Children[0].Entity.State; got != domain.StateReady {
		t.Fatalf("tree state = %s", got)
	}
	createdAt := task.CreatedAt.Format(time.RFC3339Nano)
	var createdSearch mcpserver.SearchOutput
	callTestTool(t, session, "tasking_search", map[string]any{
		"pattern": "", "kinds": []string{"task"},
		"created": map[string]any{"from": createdAt, "to": createdAt},
	}, &createdSearch)
	if len(createdSearch.Results) != 1 || createdSearch.Results[0].Entity.ID != task.ID {
		t.Fatalf("created date search = %#v", createdSearch)
	}
	updatedAt := task.UpdatedAt.Format(time.RFC3339Nano)
	callTestTool(t, session, "tasking_search", map[string]any{
		"pattern": "", "kinds": []string{"task"},
		"updated": map[string]any{"from": updatedAt, "to": updatedAt},
	}, &createdSearch)
	if len(createdSearch.Results) != 1 || createdSearch.Results[0].Entity.ID != task.ID {
		t.Fatalf("updated date search = %#v", createdSearch)
	}
	callTestTool(t, session, "tasking_search", map[string]any{
		"pattern": "", "completed": map[string]any{"from": createdAt},
	}, &createdSearch)
	if len(createdSearch.Results) != 0 {
		t.Fatalf("entity without completed_at matched: %#v", createdSearch)
	}
	invalidDate := callRawTool(t, session, "tasking_search", map[string]any{
		"pattern": "", "created": map[string]any{"from": "not-a-date"},
	})
	assertToolError(t, invalidDate, "invalid_argument", "")
	var completed mcpserver.MutationOutput
	callTestTool(t, session, "tasking_complete", map[string]any{"id": task.ID}, &completed)
	completedAt := completed.Entity.CompletedAt.Format(time.RFC3339Nano)
	callTestTool(t, session, "tasking_search", map[string]any{
		"pattern": "", "kinds": []string{"task"},
		"completed": map[string]any{"from": completedAt, "to": completedAt},
	}, &createdSearch)
	if len(createdSearch.Results) != 1 || createdSearch.Results[0].Entity.ID != task.ID {
		t.Fatalf("completed date search = %#v", createdSearch)
	}
	var validation mcpserver.ValidateOutput
	callTestTool(t, session, "tasking_validate", map[string]any{}, &validation)
	if !validation.Valid || len(validation.Issues) != 0 {
		t.Fatalf("validation output = %#v", validation)
	}
}

func TestSearchLimitConfiguration(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	for _, title := range []string{"First", "Second"} {
		if _, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: title, ParentID: story.ID}); err != nil {
			t.Fatal(err)
		}
	}
	effectiveConfig := config.Default()
	effectiveConfig.Values["search"] = map[string]any{"limit": 1}
	session := connectTestServerWithConfig(t, root, effectiveConfig)
	defer session.Close()
	var search mcpserver.SearchOutput
	raw := callRawTool(t, session, "tasking_search", map[string]any{"pattern": ""})
	if raw.IsError {
		t.Fatalf("configured search error: %s", raw.Content[0].(*mcp.TextContent).Text)
	}
	callTestTool(t, session, "tasking_search", map[string]any{"pattern": ""}, &search)
	if len(search.Results) != 1 {
		t.Fatalf("configured limit results = %d", len(search.Results))
	}
	wantStates := map[domain.State]int{domain.StateOpen: 2, domain.StateReady: 2}
	wantKinds := map[domain.Kind]int{domain.KindEpic: 1, domain.KindStory: 1, domain.KindTask: 2}
	if search.Counts == nil || search.Counts.Total != 4 || !reflect.DeepEqual(search.Counts.States, wantStates) || !reflect.DeepEqual(search.Counts.Kinds, wantKinds) {
		t.Fatalf("configured limit counts = %#v", search.Counts)
	}
	callTestTool(t, session, "tasking_search", map[string]any{"pattern": "", "limit": 0}, &search)
	if len(search.Results) != 4 {
		t.Fatalf("unlimited results = %d", len(search.Results))
	}
	result := callRawTool(t, session, "tasking_search", map[string]any{"pattern": "", "limit": -1})
	if !result.IsError {
		t.Fatal("negative search limit was accepted")
	}
}

func callTestTool(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any, output any) {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatalf("tool %s returned error: %#v", name, result.Content)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, output); err != nil {
		t.Fatal(err)
	}
}

func int64Ptr(value int64) *int64 { return &value }
