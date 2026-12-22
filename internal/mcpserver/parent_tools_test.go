package mcpserver_test

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type parentFixture struct {
	entityService *service.Service
	epic          domain.ID
	story         domain.ID
	other         domain.ID
	doneStory     domain.ID
	deletedStory  domain.ID
	task          domain.ID
	reportingEpic domain.ID
	reportingTask domain.ID
}

func parentCandidatesProject(t *testing.T) parentFixture {
	t.Helper()
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Localization"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Fix locale escaping", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	other, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Unrelated reporting", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	doneStory, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Completed escaping work", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	doneChild, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Completed escaping task", ParentID: doneStory.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := entityService.Complete(t.Context(), doneChild.ID); err != nil {
		t.Fatal(err)
	}
	deletedStory, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Deleted escaping work", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := entityService.Delete(t.Context(), deletedStory.ID); err != nil {
		t.Fatal(err)
	}
	task, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping in parser", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	reportingEpic, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Reporting"})
	if err != nil {
		t.Fatal(err)
	}
	reportingStory, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Charts reporting", ParentID: reportingEpic.ID})
	if err != nil {
		t.Fatal(err)
	}
	return parentFixture{
		entityService: entityService, epic: epic.ID, story: story.ID, other: other.ID,
		doneStory: doneStory.ID, deletedStory: deletedStory.ID, task: task.ID,
		reportingEpic: reportingEpic.ID, reportingTask: reportingStory.ID,
	}
}

func TestFindParentCandidatesTool(t *testing.T) {
	fixture := parentCandidatesProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.FindParentCandidatesOutput
	callTestTool(t, session, "tasking_find_parent_candidates", map[string]any{
		"kind": "task", "title": "Fix locale escaping", "description": "messages files",
	}, &output)
	if output.Kind != domain.KindTask || output.Title != "Fix locale escaping" {
		t.Fatalf("echo = %#v", output)
	}
	if output.Defaults.Limit != 10 || output.Defaults.MinScore != 0 || output.Defaults.ParentKind != domain.KindStory {
		t.Fatalf("defaults = %#v", output.Defaults)
	}
	if len(output.Candidates) != 3 || output.Candidates[0].ParentID != fixture.story {
		t.Fatalf("candidates = %#v", output.Candidates)
	}
	for index, candidate := range output.Candidates {
		if candidate.Entity.Kind != domain.KindStory {
			t.Fatalf("candidate %d kind = %s; epic must never be a direct parent", index, candidate.Entity.Kind)
		}
		if candidate.Entity.State == "" || candidate.Entity.Title == "" {
			t.Fatalf("candidate %d summary incomplete: %#v", index, candidate.Entity)
		}
		if len(candidate.Reasons) != 4 {
			t.Fatalf("candidate %d reasons = %#v", index, candidate.Reasons)
		}
	}
	first := output.Candidates[0]
	if first.Entity.ID != fixture.story || first.Entity.State != domain.StateOpen {
		t.Fatalf("first candidate = %#v", first.Entity)
	}
	if len(first.Ancestors) != 1 || first.Ancestors[0].ID != fixture.epic || first.Ancestors[0].Kind != domain.KindEpic {
		t.Fatalf("ancestors = %#v", first.Ancestors)
	}
	if first.Score <= output.Candidates[1].Score {
		t.Fatalf("scores not descending: %f <= %f", first.Score, output.Candidates[1].Score)
	}

	repeat := mcpserver.FindParentCandidatesOutput{}
	callTestTool(t, session, "tasking_find_parent_candidates", map[string]any{
		"kind": "task", "title": "Fix locale escaping", "description": "messages files",
	}, &repeat)
	firstJSON, err := json.Marshal(output.Candidates)
	if err != nil {
		t.Fatal(err)
	}
	secondJSON, err := json.Marshal(repeat.Candidates)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatalf("candidate order is not stable:\n%s\n%s", firstJSON, secondJSON)
	}
}

func TestFindParentCandidatesBugDraftCanCreateWithRecommendedParent(t *testing.T) {
	fixture := parentCandidatesProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.FindParentCandidatesOutput
	callTestTool(t, session, "tasking_find_parent_candidates", map[string]any{
		"kind": "bug", "title": "Locale escaping regression",
	}, &output)
	if output.Defaults.ParentKind != domain.KindTask {
		t.Fatalf("defaults = %#v", output.Defaults)
	}
	if len(output.Candidates) == 0 || output.Candidates[0].ParentID != fixture.task {
		t.Fatalf("candidates = %#v", output.Candidates)
	}
	for _, candidate := range output.Candidates {
		if candidate.Entity.Kind != domain.KindTask {
			t.Fatalf("candidate kind = %s; only tasks may parent bugs", candidate.Entity.Kind)
		}
		if len(candidate.Ancestors) != 2 || candidate.Ancestors[0].Kind != domain.KindEpic || candidate.Ancestors[1].Kind != domain.KindStory {
			t.Fatalf("ancestors = %#v", candidate.Ancestors)
		}
	}
	parentID := output.Candidates[0].ParentID
	var created mcpserver.MutationOutput
	callTestTool(t, session, "tasking_create", map[string]any{
		"kind": "bug", "title": "Locale escaping regression in parser", "parent_id": string(parentID),
	}, &created)
	if created.Entity.ParentID != parentID || created.Entity.Kind != domain.KindBug {
		t.Fatalf("created = %#v", created.Entity)
	}
}

func TestFindParentCandidatesRussianDraft(t *testing.T) {
	fixture := parentCandidatesProject(t)
	russianStory, err := fixture.entityService.Create(t.Context(), service.CreateInput{
		Kind: domain.KindStory, Title: "Исправить экранирование локалей", ParentID: fixture.epic,
	})
	if err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.FindParentCandidatesOutput
	callTestTool(t, session, "tasking_find_parent_candidates", map[string]any{
		"kind": "task", "title": "Исправить экранирование локалей", "description": "файлы сообщений",
	}, &output)
	if len(output.Candidates) == 0 || output.Candidates[0].ParentID != russianStory.ID {
		t.Fatalf("candidates = %#v", output.Candidates)
	}
	if output.Candidates[0].Score < 0.5 {
		t.Fatalf("russian match score = %f", output.Candidates[0].Score)
	}
}

func TestFindParentCandidatesFilters(t *testing.T) {
	fixture := parentCandidatesProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var filtered mcpserver.FindParentCandidatesOutput
	callTestTool(t, session, "tasking_find_parent_candidates", map[string]any{
		"kind": "task", "title": "Fix locale escaping", "min_score": 0.45,
	}, &filtered)
	if len(filtered.Candidates) != 1 || filtered.Candidates[0].ParentID != fixture.story {
		t.Fatalf("min_score candidates = %#v", filtered.Candidates)
	}
	if filtered.Defaults.MinScore != 0.45 {
		t.Fatalf("applied min_score = %f", filtered.Defaults.MinScore)
	}

	callTestTool(t, session, "tasking_find_parent_candidates", map[string]any{
		"kind": "task", "title": "Fix locale escaping", "limit": 1,
	}, &filtered)
	if len(filtered.Candidates) != 1 || filtered.Defaults.Limit != 1 {
		t.Fatalf("limit candidates = %#v, defaults = %#v", filtered.Candidates, filtered.Defaults)
	}

	callTestTool(t, session, "tasking_find_parent_candidates", map[string]any{
		"kind": "task", "title": "Charts reporting", "ancestor_id": string(fixture.reportingEpic),
	}, &filtered)
	if len(filtered.Candidates) != 1 || filtered.Candidates[0].ParentID != fixture.reportingTask {
		t.Fatalf("ancestor candidates = %#v", filtered.Candidates)
	}
}

func TestFindParentCandidatesEmptyResult(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()

	var output mcpserver.FindParentCandidatesOutput
	callTestTool(t, session, "tasking_find_parent_candidates", map[string]any{
		"kind": "task", "title": "Anything at all",
	}, &output)
	if len(output.Candidates) != 0 {
		t.Fatalf("candidates = %#v", output.Candidates)
	}
	if output.Defaults.ParentKind != domain.KindStory || output.Defaults.Limit != 10 {
		t.Fatalf("defaults = %#v", output.Defaults)
	}
}

func TestFindParentCandidatesErrors(t *testing.T) {
	fixture := parentCandidatesProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	raw := callRawTool(t, session, "tasking_find_parent_candidates", map[string]any{"kind": "task"})
	if !raw.IsError {
		t.Fatal("missing title was accepted")
	}
	text := raw.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(text, "validating") {
		t.Fatalf("schema error content = %q", text)
	}
	for _, arguments := range []map[string]any{
		{"kind": "task", "title": "   "},
		{"kind": "task", "title": ""},
		{"kind": "epic", "title": "Epic draft"},
		{"kind": "story", "title": "Story draft"},
		{"kind": "subtask", "title": "Subtask draft"},
		{"kind": "feature", "title": "Feature draft"},
		{"kind": "task", "title": "Fix locale escaping", "limit": -1},
		{"kind": "task", "title": "Fix locale escaping", "min_score": 1.5},
	} {
		assertToolError(t, callRawTool(t, session, "tasking_find_parent_candidates", arguments), "invalid_argument", "")
	}
}

func TestFindParentCandidatesStdioEndToEnd(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Localization"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Fix locale escaping", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	unrelated, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Unrelated reporting", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}

	moduleRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), testExecutableName("tasking"))
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = moduleRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "parent-stdio-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.Command(binary, "--root", root, "mcp")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAndWaitSession(t, session)

	var output mcpserver.FindParentCandidatesOutput
	callTestTool(t, session, "tasking_find_parent_candidates", map[string]any{
		"kind": "task", "title": "Fix locale escaping",
	}, &output)
	if output.Defaults.ParentKind != domain.KindStory {
		t.Fatalf("defaults = %#v", output.Defaults)
	}
	if len(output.Candidates) != 2 || output.Candidates[0].ParentID != story.ID || output.Candidates[1].ParentID != unrelated.ID {
		t.Fatalf("candidates = %#v", output.Candidates)
	}
	if len(output.Candidates[0].Ancestors) != 1 || output.Candidates[0].Ancestors[0].ID != epic.ID {
		t.Fatalf("ancestors = %#v", output.Candidates[0].Ancestors)
	}
}
