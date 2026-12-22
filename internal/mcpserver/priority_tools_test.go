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

type analysisFixture struct {
	entityService *service.Service
	epic          domain.ID
	story         domain.ID
	task          domain.ID
}

func analysisToolProject(t *testing.T) analysisFixture {
	t.Helper()
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Analysis epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Analysis story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Analysis task", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	urgent := int64(30)
	if err := entityService.Update(context.Background(), task.ID, service.UpdateInput{Priority: &urgent}); err != nil {
		t.Fatal(err)
	}
	moderate := int64(100)
	if err := entityService.Update(context.Background(), story.ID, service.UpdateInput{Priority: &moderate}); err != nil {
		t.Fatal(err)
	}
	high := int64(10)
	if err := entityService.Update(context.Background(), epic.ID, service.UpdateInput{Priority: &high}); err != nil {
		t.Fatal(err)
	}
	return analysisFixture{entityService: entityService, epic: epic.ID, story: story.ID, task: task.ID}
}

func TestAnalyzePrioritiesTool(t *testing.T) {
	fixture := analysisToolProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.AnalyzePrioritiesOutput
	callTestTool(t, session, "tasking_analyze_priorities", map[string]any{}, &output)
	if output.AlgorithmVersion == "" || output.Scope.Entities != 3 {
		t.Fatalf("analysis header = %#v", output)
	}
	if output.Defaults.Limit != 10 || output.Defaults.MinScore != 0 || output.Defaults.IncludeDone || output.Defaults.IncludeDeleted || len(output.Defaults.Kinds) != 5 {
		t.Fatalf("defaults = %#v", output.Defaults)
	}
	if len(output.Recommendations) == 0 || output.Recommendations[0].Rule != "parent_child_mismatch" || output.Recommendations[0].Entity.ID != fixture.story {
		t.Fatalf("recommendations = %#v", output.Recommendations)
	}
	first := output.Recommendations[0]
	if first.Entity.State == "" || first.Entity.Version.Digest == "" || first.CurrentPriority != 100 || first.SuggestedPriority != 30 {
		t.Fatalf("recommendation view = %#v", first)
	}
	if len(first.Reasons) == 0 || len(first.Factors) != 2 || first.Factors[0].Name == "" {
		t.Fatalf("recommendation evidence = %#v", first)
	}

	repeat := mcpserver.AnalyzePrioritiesOutput{}
	callTestTool(t, session, "tasking_analyze_priorities", map[string]any{}, &repeat)
	a, err := json.Marshal(output.Recommendations)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(repeat.Recommendations)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatalf("recommendation order is not stable:\n%s\n%s", a, b)
	}
}

func TestAnalyzePrioritiesToolScopesAndObservations(t *testing.T) {
	fixture := analysisToolProject(t)
	missingID := domain.ID("TSK-01JEXAMPLE0000000000000")
	current, err := fixture.entityService.Get(fixture.task)
	if err != nil {
		t.Fatal(err)
	}
	external := current.Clone()
	external.DependsOn = []domain.ID{missingID}
	if _, err := storage.WriteEntityAtomic(fixture.entityService.Root(), external, nil); err != nil {
		t.Fatal(err)
	}

	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var scoped mcpserver.AnalyzePrioritiesOutput
	callTestTool(t, session, "tasking_analyze_priorities", map[string]any{"id": string(fixture.story)}, &scoped)
	if scoped.Scope.EntityID != fixture.story || scoped.Scope.Entities != 1 || scoped.Scope.AncestorID != "" {
		t.Fatalf("entity scope = %#v", scoped.Scope)
	}
	if len(scoped.Recommendations) != 1 || scoped.Recommendations[0].Entity.ID != fixture.story {
		t.Fatalf("scoped recommendations = %#v", scoped.Recommendations)
	}

	var branch mcpserver.AnalyzePrioritiesOutput
	callTestTool(t, session, "tasking_analyze_priorities", map[string]any{"ancestor_id": string(fixture.epic)}, &branch)
	if branch.Scope.AncestorID != fixture.epic || branch.Scope.Entities != 2 {
		t.Fatalf("branch scope = %#v", branch.Scope)
	}

	var observations mcpserver.AnalyzePrioritiesOutput
	callTestTool(t, session, "tasking_analyze_priorities", map[string]any{"id": string(fixture.task)}, &observations)
	if len(observations.Observations) != 1 || observations.Observations[0].Rule != "missing_dependency" || observations.Observations[0].EntityID != fixture.task {
		t.Fatalf("observations = %#v", observations.Observations)
	}
	if observations.Observations[0].ID != "PA1:missing_dependency:"+string(fixture.task)+":"+string(missingID) {
		t.Fatalf("observation ID = %q", observations.Observations[0].ID)
	}
}

func TestAnalyzePrioritiesToolFilters(t *testing.T) {
	fixture := analysisToolProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var filtered mcpserver.AnalyzePrioritiesOutput
	callTestTool(t, session, "tasking_analyze_priorities", map[string]any{"min_score": 0.5}, &filtered)
	if filtered.Defaults.MinScore != 0.5 || len(filtered.Recommendations) != 1 {
		t.Fatalf("min score output = %#v", filtered)
	}
	callTestTool(t, session, "tasking_analyze_priorities", map[string]any{"limit": 0}, &filtered)
	if filtered.Defaults.Limit != 10 || len(filtered.Recommendations) != 1 {
		t.Fatalf("limit output = %#v, defaults = %#v", filtered.Recommendations, filtered.Defaults)
	}
	callTestTool(t, session, "tasking_analyze_priorities", map[string]any{"kinds": []string{"task"}}, &filtered)
	if filtered.Scope.Entities != 1 || len(filtered.Recommendations) != 0 || len(filtered.Defaults.Kinds) != 1 || filtered.Defaults.Kinds[0] != domain.KindTask {
		t.Fatalf("kinds output = %#v", filtered)
	}
}

func TestAnalyzePrioritiesToolErrors(t *testing.T) {
	fixture := analysisToolProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	raw := callRawTool(t, session, "tasking_analyze_priorities", map[string]any{"id": "TSK-unknown"})
	assertToolError(t, raw, "not_found", "TSK-unknown")
	raw = callRawTool(t, session, "tasking_analyze_priorities", map[string]any{"ancestor_id": "STO-unknown"})
	assertToolError(t, raw, "not_found", "STO-unknown")
	raw = callRawTool(t, session, "tasking_analyze_priorities", map[string]any{"id": string(fixture.epic), "ancestor_id": string(fixture.story)})
	assertToolError(t, raw, "invalid_argument", "")
	raw = callRawTool(t, session, "tasking_analyze_priorities", map[string]any{"kinds": []string{"feature"}})
	assertToolError(t, raw, "invalid_argument", "")
	raw = callRawTool(t, session, "tasking_analyze_priorities", map[string]any{"limit": -1})
	assertToolError(t, raw, "invalid_argument", "")
	raw = callRawTool(t, session, "tasking_analyze_priorities", map[string]any{"min_score": 1.5})
	assertToolError(t, raw, "invalid_argument", "")
}
