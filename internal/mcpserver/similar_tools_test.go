package mcpserver_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

type similarFixture struct {
	entityService *service.Service
	source        domain.ID
	mirror        domain.ID
	host          domain.ID
	bug           domain.ID
	epic          domain.ID
	story         domain.ID
}

func similarProject(t *testing.T) similarFixture {
	t.Helper()
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Similar epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Similar story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	source, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	mirror, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Fix locale escaping in yaml", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	host, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Locale escaping host", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	bug, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindBug, Title: "Fix locale escaping regression", ParentID: host.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entityService.LinkRelated(context.Background(), source.ID, bug.ID); err != nil {
		t.Fatal(err)
	}
	return similarFixture{entityService: entityService, source: source.ID, mirror: mirror.ID, host: host.ID, bug: bug.ID, epic: epic.ID, story: story.ID}
}

func TestFindSimilarTool(t *testing.T) {
	fixture := similarProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.FindSimilarOutput
	callTestTool(t, session, "tasking_find_similar", map[string]any{"id": string(fixture.source)}, &output)
	if output.Source.ID != fixture.source || output.Source.Kind != domain.KindTask {
		t.Fatalf("source view = %#v", output.Source)
	}
	if output.Defaults.Limit != 10 || output.Defaults.MinScore != 0 || output.Defaults.IncludeDone || output.Defaults.IncludeDeleted {
		t.Fatalf("defaults = %#v", output.Defaults)
	}
	if len(output.Defaults.Kinds) != 3 || output.Defaults.Kinds[0] != domain.KindTask || output.Defaults.Kinds[1] != domain.KindSubtask || output.Defaults.Kinds[2] != domain.KindBug {
		t.Fatalf("default kinds = %#v", output.Defaults.Kinds)
	}
	if len(output.Candidates) != 3 || output.Candidates[0].Entity.ID != fixture.mirror || output.Candidates[1].Entity.ID != fixture.host || output.Candidates[2].Entity.ID != fixture.bug {
		t.Fatalf("candidates = %#v", output.Candidates)
	}
	if output.Candidates[0].Score <= output.Candidates[1].Score || output.Candidates[1].Score <= output.Candidates[2].Score {
		t.Fatalf("scores are not descending: %v", output.Candidates)
	}
	if output.Candidates[0].AlreadyRelated || output.Candidates[1].AlreadyRelated {
		t.Fatal("unrelated candidate marked as related")
	}
	if !output.Candidates[2].AlreadyRelated {
		t.Fatal("existing relation was not reported")
	}
	for _, candidate := range output.Candidates {
		if len(candidate.Reasons) != 6 {
			t.Fatalf("reasons = %#v", candidate.Reasons)
		}
		if candidate.Entity.Title == "" || candidate.Entity.State == "" || candidate.Entity.ID == "" {
			t.Fatalf("entity summary incomplete: %#v", candidate.Entity)
		}
	}

	repeat := mcpserver.FindSimilarOutput{}
	callTestTool(t, session, "tasking_find_similar", map[string]any{"id": string(fixture.source)}, &repeat)
	first, err := json.Marshal(output.Candidates)
	if err != nil {
		t.Fatal(err)
	}
	second, err := json.Marshal(repeat.Candidates)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("candidate order is not stable:\n%s\n%s", first, second)
	}
}

func TestFindSimilarToolFilters(t *testing.T) {
	fixture := similarProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var filtered mcpserver.FindSimilarOutput
	callTestTool(t, session, "tasking_find_similar", map[string]any{"id": string(fixture.source), "min_score": 0.45}, &filtered)
	if len(filtered.Candidates) != 1 || filtered.Candidates[0].Entity.ID != fixture.mirror {
		t.Fatalf("min_score candidates = %#v", filtered.Candidates)
	}
	if filtered.Defaults.MinScore != 0.45 {
		t.Fatalf("applied min_score = %f", filtered.Defaults.MinScore)
	}

	callTestTool(t, session, "tasking_find_similar", map[string]any{"id": string(fixture.source), "limit": 1}, &filtered)
	if len(filtered.Candidates) != 1 || filtered.Defaults.Limit != 1 {
		t.Fatalf("limit candidates = %#v, defaults = %#v", filtered.Candidates, filtered.Defaults)
	}

	callTestTool(t, session, "tasking_find_similar", map[string]any{"id": string(fixture.source), "kinds": []string{"bug"}}, &filtered)
	if len(filtered.Candidates) != 1 || filtered.Candidates[0].Entity.ID != fixture.bug {
		t.Fatalf("kinds candidates = %#v", filtered.Candidates)
	}
	if len(filtered.Defaults.Kinds) != 1 || filtered.Defaults.Kinds[0] != domain.KindBug {
		t.Fatalf("applied kinds = %#v", filtered.Defaults.Kinds)
	}

	raw := callRawTool(t, session, "tasking_find_similar", map[string]any{"id": string(fixture.source), "min_score": 1.5})
	assertToolError(t, raw, "invalid_argument", "")
	raw = callRawTool(t, session, "tasking_find_similar", map[string]any{"id": string(fixture.source), "limit": -1})
	assertToolError(t, raw, "invalid_argument", "")
	raw = callRawTool(t, session, "tasking_find_similar", map[string]any{"id": string(fixture.source), "kinds": []string{"feature"}})
	assertToolError(t, raw, "invalid_argument", "")
}

func TestFindSimilarToolErrors(t *testing.T) {
	fixture := similarProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	raw := callRawTool(t, session, "tasking_find_similar", map[string]any{"id": "TSK-unknown"})
	assertToolError(t, raw, "not_found", "TSK-unknown")
	raw = callRawTool(t, session, "tasking_find_similar", map[string]any{"id": string(fixture.epic)})
	assertToolError(t, raw, "invalid_argument", string(fixture.epic))
	raw = callRawTool(t, session, "tasking_find_similar", map[string]any{"id": string(fixture.story)})
	assertToolError(t, raw, "invalid_argument", string(fixture.story))
}
