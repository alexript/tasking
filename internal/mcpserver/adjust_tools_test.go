package mcpserver_test

import (
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

type adjustFixture struct {
	entityService *service.Service
	first         domain.ID
	second        domain.ID
	third         domain.ID
}

func adjustPrioritiesProject(t *testing.T) adjustFixture {
	t.Helper()
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Backend", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	first, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "First", ParentID: story.ID, Priority: int64Ptr(10)})
	if err != nil {
		t.Fatal(err)
	}
	second, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Second", ParentID: story.ID, Priority: int64Ptr(20)})
	if err != nil {
		t.Fatal(err)
	}
	third, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Third", ParentID: story.ID, Priority: int64Ptr(30)})
	if err != nil {
		t.Fatal(err)
	}
	return adjustFixture{entityService: entityService, first: first.ID, second: second.ID, third: third.ID}
}

func TestAdjustPrioritiesToolDryRun(t *testing.T) {
	fixture := adjustPrioritiesProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.AdjustPrioritiesOutput
	callTestTool(t, session, "tasking_adjust_priorities", map[string]any{
		"changes": []any{
			map[string]any{"id": string(fixture.first), "priority": 5},
			map[string]any{"id": string(fixture.second), "priority": 20},
			map[string]any{"id": string(fixture.third), "priority": 5},
		},
	}, &output)
	if !output.DryRun {
		t.Fatalf("dry run default = %v", output.DryRun)
	}
	if len(output.Preview) != 2 || len(output.NoOps) != 1 || len(output.Applied) != 0 {
		t.Fatalf("output = %#v", output)
	}
	byID := map[domain.ID]mcpserver.AdjustPriorityEntityChange{}
	for _, entry := range output.Preview {
		byID[entry.Entity.ID] = entry
	}
	first := byID[fixture.first]
	if first.PreviousPriority != 10 || first.Priority != 5 || first.NoOp {
		t.Fatalf("first preview = %#v", first)
	}
	if first.Before.Priority != 10 || first.After.Priority != 5 || first.Before.Entity == nil || first.After.Entity == nil {
		t.Fatalf("first metrics = %#v", first)
	}
	if first.Entity.Priority != 10 || !first.Entity.Version.Exists {
		t.Fatalf("first entity view = %#v", first.Entity)
	}
	third := byID[fixture.third]
	if third.PreviousPriority != 30 || third.Priority != 5 {
		t.Fatalf("third preview = %#v", third)
	}
	noOp := output.NoOps[0]
	if noOp.Entity.ID != fixture.second || !noOp.NoOp || noOp.Priority != 20 {
		t.Fatalf("no-op = %#v", noOp)
	}
	if len(output.Ranking.Sibling) == 0 {
		t.Fatalf("sibling ranking impact empty: %#v", output.Ranking)
	}

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	firstEntity, _ := loaded.Get(fixture.first)
	if firstEntity.Priority != 10 {
		t.Fatalf("dry run changed storage: %d", firstEntity.Priority)
	}
}

func TestAdjustPrioritiesToolApplies(t *testing.T) {
	fixture := adjustPrioritiesProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.AdjustPrioritiesOutput
	callTestTool(t, session, "tasking_adjust_priorities", map[string]any{
		"dry_run": false,
		"changes": []any{
			map[string]any{"id": string(fixture.first), "priority": 5},
			map[string]any{"id": string(fixture.second), "priority": 20},
			map[string]any{"id": string(fixture.third), "priority": 40},
		},
	}, &output)
	if output.DryRun || len(output.Applied) != 2 || len(output.NoOps) != 1 || len(output.Preview) != 0 {
		t.Fatalf("output = %#v", output)
	}
	appliedByID := map[domain.ID]mcpserver.AdjustPriorityEntityChange{}
	for _, entry := range output.Applied {
		appliedByID[entry.Entity.ID] = entry
	}
	first := appliedByID[fixture.first]
	if first.PreviousPriority != 10 || first.Priority != 5 || first.Entity.Priority != 5 || !first.Entity.Version.Exists {
		t.Fatalf("first applied = %#v", first)
	}
	if first.Before.Priority != 10 || first.After.Priority != 5 {
		t.Fatalf("applied metrics = %#v", first)
	}
	if output.NoOps[0].Entity.ID != fixture.second || output.NoOps[0].Priority != 20 {
		t.Fatalf("no-op = %#v", output.NoOps[0])
	}

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	firstEntity, _ := loaded.Get(fixture.first)
	thirdEntity, _ := loaded.Get(fixture.third)
	if firstEntity.Priority != 5 || thirdEntity.Priority != 40 {
		t.Fatalf("disk priorities = %d, %d", firstEntity.Priority, thirdEntity.Priority)
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after apply: %#v, %v", issues, err)
	}

	repeat := mcpserver.AdjustPrioritiesOutput{}
	callTestTool(t, session, "tasking_adjust_priorities", map[string]any{
		"dry_run": false,
		"changes": []any{
			map[string]any{"id": string(fixture.first), "priority": 5},
			map[string]any{"id": string(fixture.second), "priority": 20},
			map[string]any{"id": string(fixture.third), "priority": 40},
		},
	}, &repeat)
	if len(repeat.Applied) != 0 || len(repeat.NoOps) != 3 {
		t.Fatalf("repeat output = %#v", repeat)
	}
}

func TestAdjustPrioritiesToolRecommendationsAndErrors(t *testing.T) {
	fixture := adjustPrioritiesProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	recommendations, err := fixture.entityService.PriorityRecommendations(query.PriorityRecommendationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(recommendations) == 0 {
		t.Fatal("no recommendations produced")
	}
	recommendation := recommendations[0]

	var output mcpserver.AdjustPrioritiesOutput
	callTestTool(t, session, "tasking_adjust_priorities", map[string]any{
		"dry_run": false, "recommendation_ids": []string{recommendation.ID},
	}, &output)
	if len(output.Applied) != 1 || output.Applied[0].Entity.ID != recommendation.Entity.ID {
		t.Fatalf("recommendation apply = %#v", output)
	}
	if output.Applied[0].Priority != recommendation.SuggestedPriority || output.Applied[0].RecommendationID != recommendation.ID {
		t.Fatalf("applied entry = %#v", output.Applied[0])
	}

	for name, arguments := range map[string]map[string]any{
		"stale_version": {
			"dry_run": false,
			"changes": []any{map[string]any{
				"id": string(fixture.second), "priority": 99,
				"expected_version": map[string]any{"digest": "0000000000000000000000000000000000000000000000000000000000000000", "exists": true},
			}},
		},
		"unknown_entity": {
			"changes": []any{map[string]any{"id": "TSK-unknown", "priority": 5}},
		},
		"negative_priority": {
			"changes": []any{map[string]any{"id": string(fixture.second), "priority": -1}},
		},
		"unknown_recommendation": {
			"recommendation_ids": []string{"PR1:unknown"},
		},
		"mixed_sources": {
			"changes":            []any{map[string]any{"id": string(fixture.second), "priority": 25}},
			"recommendation_ids": []string{recommendation.ID},
		},
	} {
		raw := callRawTool(t, session, "tasking_adjust_priorities", arguments)
		if !raw.IsError {
			t.Fatalf("%s: expected tool error", name)
		}
	}

	loaded, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	secondEntity, _ := loaded.Get(fixture.second)
	if secondEntity.Priority != 20 {
		t.Fatalf("failed batch changed storage: %d", secondEntity.Priority)
	}
}
