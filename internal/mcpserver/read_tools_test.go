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
	"github.com/alexript/tasking/internal/testutil"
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
	search := testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{"pattern": "fuzzy", "kinds": []string{"task"}, "group": "kind"})
	if len(search.Results) != 1 || search.Results[0].Entity.ID != task.ID || len(search.Groups) == 0 {
		t.Fatalf("search output = %#v", search)
	}
	get := testutil.CallTool[mcpserver.EntityView](t, session, "tasking_get", map[string]any{"id": task.ID})
	if get.ID != task.ID || get.Markdown == "" {
		t.Fatalf("get output = %#v", get)
	}
	tree := testutil.CallTool[mcpserver.TreeOutput](t, session, "tasking_tree", map[string]any{"depth": 1})
	if len(tree.Nodes) != 1 || len(tree.Nodes[0].Children) != 0 {
		t.Fatalf("tree output = %#v", tree)
	}
	ready := testutil.CallTool[mcpserver.ReadyOutput](t, session, "tasking_ready", map[string]any{})
	if len(ready.Entities) != 1 || ready.Entities[0].ID != task.ID || ready.Entities[0].State != domain.StateReady {
		t.Fatalf("ready output = %#v", ready)
	}
	readySearch := testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{"pattern": "", "states": []string{"ready"}})
	if len(readySearch.Results) != 1 || readySearch.Results[0].Entity.ID != task.ID {
		t.Fatalf("ready search = %#v", readySearch)
	}
	if readySearch.Counts == nil || readySearch.Counts.Total != 1 || readySearch.Counts.States[domain.StateReady] != 1 || readySearch.Counts.Kinds[domain.KindTask] != 1 {
		t.Fatalf("ready search counts = %#v", readySearch.Counts)
	}
	allSearch := testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{"pattern": ""})
	wantStates := map[domain.State]int{domain.StateOpen: 2, domain.StateReady: 1}
	wantKinds := map[domain.Kind]int{domain.KindEpic: 1, domain.KindStory: 1, domain.KindTask: 1}
	if allSearch.Counts == nil || allSearch.Counts.Total != 3 || !reflect.DeepEqual(allSearch.Counts.States, wantStates) || !reflect.DeepEqual(allSearch.Counts.Kinds, wantKinds) {
		t.Fatalf("all search counts = %#v", allSearch.Counts)
	}
	fullTree := testutil.CallTool[mcpserver.TreeOutput](t, session, "tasking_tree", map[string]any{})
	if got := fullTree.Nodes[0].Children[0].Children[0].Entity.State; got != domain.StateReady {
		t.Fatalf("tree state = %s", got)
	}
	createdAt := task.CreatedAt.Format(time.RFC3339Nano)
	createdSearch := testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{
		"pattern": "", "kinds": []string{"task"},
		"created": map[string]any{"from": createdAt, "to": createdAt},
	})
	if len(createdSearch.Results) != 1 || createdSearch.Results[0].Entity.ID != task.ID {
		t.Fatalf("created date search = %#v", createdSearch)
	}
	updatedAt := task.UpdatedAt.Format(time.RFC3339Nano)
	createdSearch = testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{
		"pattern": "", "kinds": []string{"task"},
		"updated": map[string]any{"from": updatedAt, "to": updatedAt},
	})
	if len(createdSearch.Results) != 1 || createdSearch.Results[0].Entity.ID != task.ID {
		t.Fatalf("updated date search = %#v", createdSearch)
	}
	createdSearch = testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{
		"pattern": "", "completed": map[string]any{"from": createdAt},
	})
	if len(createdSearch.Results) != 0 {
		t.Fatalf("entity without completed_at matched: %#v", createdSearch)
	}
	invalidDate := callRawTool(t, session, "tasking_search", map[string]any{
		"pattern": "", "created": map[string]any{"from": "not-a-date"},
	})
	assertToolError(t, invalidDate, "invalid_argument", "")
	completed := testutil.CallTool[mcpserver.MutationOutput](t, session, "tasking_complete", map[string]any{"id": task.ID})
	completedAt := completed.Entity.CompletedAt.Format(time.RFC3339Nano)
	createdSearch = testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{
		"pattern": "", "kinds": []string{"task"},
		"completed": map[string]any{"from": completedAt, "to": completedAt},
	})
	if len(createdSearch.Results) != 1 || createdSearch.Results[0].Entity.ID != task.ID {
		t.Fatalf("completed date search = %#v", createdSearch)
	}
	validation := testutil.CallTool[mcpserver.ValidateOutput](t, session, "tasking_validate", map[string]any{})
	if !validation.Valid || len(validation.Issues) != 0 {
		t.Fatalf("validation output = %#v", validation)
	}
}

func TestSearchWildcardPatternReturnsAllFilteredEntities(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	storyOne, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story one", ParentID: epic.ID})
	storyTwo, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story two", ParentID: epic.ID})
	if _, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: storyOne.ID}); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()

	search := testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{"pattern": "*", "kinds": []string{"story"}, "limit": 200})
	if len(search.Results) != 2 || search.Results[0].Entity.ID != storyOne.ID || search.Results[1].Entity.ID != storyTwo.ID {
		t.Fatalf("wildcard search results = %#v", search.Results)
	}
	if search.Counts == nil || search.Counts.Total != 2 || search.Counts.Kinds[domain.KindStory] != 2 {
		t.Fatalf("wildcard search counts = %#v", search.Counts)
	}
	children := testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{"pattern": "*", "parent_id": epic.ID})
	if len(children.Results) != 2 {
		t.Fatalf("wildcard parent search results = %#v", children.Results)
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
	search = testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{"pattern": ""})
	if len(search.Results) != 1 {
		t.Fatalf("configured limit results = %d", len(search.Results))
	}
	wantStates := map[domain.State]int{domain.StateOpen: 2, domain.StateReady: 2}
	wantKinds := map[domain.Kind]int{domain.KindEpic: 1, domain.KindStory: 1, domain.KindTask: 2}
	if search.Counts == nil || search.Counts.Total != 4 || !reflect.DeepEqual(search.Counts.States, wantStates) || !reflect.DeepEqual(search.Counts.Kinds, wantKinds) {
		t.Fatalf("configured limit counts = %#v", search.Counts)
	}
	search = testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{"pattern": "", "limit": 0})
	if len(search.Results) != 4 {
		t.Fatalf("unlimited results = %d", len(search.Results))
	}
	result := callRawTool(t, session, "tasking_search", map[string]any{"pattern": "", "limit": -1})
	if !result.IsError {
		t.Fatal("negative search limit was accepted")
	}
}

func TestSearchHasChildrenTool(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Story with task", ParentID: epic.ID})
	empty, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Empty story", ParentID: epic.ID})
	if _, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID}); err != nil {
		t.Fatal(err)
	}
	disposable, _ := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Disposable", ParentID: empty.ID})
	if err := entityService.Delete(context.Background(), disposable.ID); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()

	leafStories := testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{"pattern": "", "kinds": []string{"story"}, "has_children": false})
	if len(leafStories.Results) != 1 || leafStories.Results[0].Entity.ID != empty.ID {
		t.Fatalf("leaf story search = %#v", leafStories.Results)
	}
	parents := testutil.CallTool[mcpserver.SearchOutput](t, session, "tasking_search", map[string]any{"pattern": "", "has_children": true})
	if len(parents.Results) != 2 {
		t.Fatalf("parent search = %#v", parents.Results)
	}
	for _, match := range parents.Results {
		if match.Entity.ID != epic.ID && match.Entity.ID != story.ID {
			t.Fatalf("unexpected parent: %#v", match.Entity)
		}
	}
}

func callTestTool(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any, output any) {
	t.Helper()
	raw := testutil.CallTool[json.RawMessage](t, session, name, arguments)
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, output); err != nil {
		t.Fatal(err)
	}
}

func int64Ptr(value int64) *int64 { return &value }
