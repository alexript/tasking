package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

type complexityFixture struct {
	entityService *service.Service
	epic          domain.ID
	story         domain.ID
	otherStory    domain.ID
	complex       domain.ID
	simple        domain.ID
	decomposed    domain.ID
	blocked       domain.ID
	doneTask      domain.ID
}

func complexityProject(t *testing.T) complexityFixture {
	t.Helper()
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	create := func(kind domain.Kind, title, description string, parent domain.ID) domain.ID {
		entity, err := entityService.Create(t.Context(), service.CreateInput{
			Kind: kind, Title: title, Description: description, ParentID: parent,
		})
		if err != nil {
			t.Fatal(err)
		}
		return entity.ID
	}
	epic := create(domain.KindEpic, "Complexity epic", "", "")
	story := create(domain.KindStory, "Backend", "", epic)
	otherStory := create(domain.KindStory, "Frontend", "", epic)
	complexID := create(domain.KindTask, "Implement services and queries",
		"- Update internal/service/service.go\n- Add internal/query/complexity.go\n- Update CLI documentation in README.md", story)
	simpleID := create(domain.KindTask, "Bump dependency", "", story)
	decomposedID := create(domain.KindTask, "Rework interface and storage",
		"- Update internal/tui/app.go\n- Update internal/storage/project.go", otherStory)
	create(domain.KindSubtask, "Existing subtask", "", decomposedID)
	blocker := create(domain.KindTask, "Blocking prerequisite", "", otherStory)
	blockedID := create(domain.KindTask, "Migrate storage and search",
		"- Update internal/storage/project.go\n- Update internal/query/filter.go", otherStory)
	if err := entityService.SetDependencies(t.Context(), blockedID, []domain.ID{blocker}); err != nil {
		t.Fatal(err)
	}
	doneID := create(domain.KindTask, "Implement finished query work",
		"- Update internal/query/sort.go\n- Update internal/query/filter.go", story)
	if err := entityService.Complete(t.Context(), doneID); err != nil {
		t.Fatal(err)
	}
	return complexityFixture{
		entityService: entityService, epic: epic, story: story, otherStory: otherStory,
		complex: complexID, simple: simpleID, decomposed: decomposedID, blocked: blockedID, doneTask: doneID,
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestFindComplexTasksTool(t *testing.T) {
	fixture := complexityProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.FindComplexTasksOutput
	callTestTool(t, session, "tasking_find_complex_tasks", map[string]any{}, &output)
	if output.AlgorithmVersion == "" || output.Defaults.Limit != 10 || output.Defaults.MinScore != 0 || output.Defaults.IncludeDone {
		t.Fatalf("defaults = %#v, version = %q", output.Defaults, output.AlgorithmVersion)
	}
	byID := map[domain.ID]mcpserver.ComplexTaskCandidateView{}
	for _, candidate := range output.Candidates {
		if candidate.Entity.Kind != domain.KindTask {
			t.Fatalf("non-task candidate: %#v", candidate.Entity)
		}
		byID[candidate.Entity.ID] = candidate
	}
	complexCandidate := byID[fixture.complex]
	if complexCandidate.Entity.ID == "" || complexCandidate.Score <= 0 || len(complexCandidate.Signals) == 0 {
		t.Fatalf("complex candidate = %#v", complexCandidate)
	}
	hasEvidence := false
	for _, signal := range complexCandidate.Signals {
		if signal.Name == "" || signal.Weight <= 0 || signal.Contribution <= 0 {
			t.Fatalf("signal = %#v", signal)
		}
		for _, evidence := range signal.Evidence {
			hasEvidence = hasEvidence || (evidence.Field != "" && evidence.Text != "")
		}
	}
	if !hasEvidence {
		t.Fatalf("signals without evidence: %#v", complexCandidate.Signals)
	}
	if !complexCandidate.Suitable || len(complexCandidate.SuitabilityReasons) != 0 {
		t.Fatalf("complex suitability = %v %v", complexCandidate.Suitable, complexCandidate.SuitabilityReasons)
	}
	simple := byID[fixture.simple]
	if simple.Score != 0 || simple.Suitable || !containsString(simple.SuitabilityReasons, "no_complexity_signals") {
		t.Fatalf("simple candidate = %#v", simple)
	}
	decomposed := byID[fixture.decomposed]
	if decomposed.Suitable || !containsString(decomposed.SuitabilityReasons, "already_decomposed") || len(decomposed.Children) != 1 {
		t.Fatalf("decomposed candidate = %#v", decomposed)
	}
	if decomposed.Children[0].Kind != domain.KindSubtask || decomposed.Children[0].Title == "" || decomposed.Children[0].State == "" {
		t.Fatalf("children summary = %#v", decomposed.Children)
	}
	blocked := byID[fixture.blocked]
	if blocked.Suitable || !containsString(blocked.SuitabilityReasons, "blocked") || len(blocked.BlockedBy) != 1 {
		t.Fatalf("blocked candidate = %#v", blocked)
	}
	if _, ok := byID[fixture.doneTask]; ok {
		t.Fatal("done task included by default")
	}

	repeat := mcpserver.FindComplexTasksOutput{}
	callTestTool(t, session, "tasking_find_complex_tasks", map[string]any{}, &repeat)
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

func TestFindComplexTasksToolIncludeDoneAndFilters(t *testing.T) {
	fixture := complexityProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.FindComplexTasksOutput
	callTestTool(t, session, "tasking_find_complex_tasks", map[string]any{"include_done": true}, &output)
	byID := map[domain.ID]mcpserver.ComplexTaskCandidateView{}
	for _, candidate := range output.Candidates {
		byID[candidate.Entity.ID] = candidate
	}
	done := byID[fixture.doneTask]
	if done.Entity.ID == "" || done.Entity.State != domain.StateDone {
		t.Fatalf("done candidate missing: %#v", byID)
	}
	if done.Suitable || !containsString(done.SuitabilityReasons, "done") {
		t.Fatalf("done suitability = %#v", done)
	}
	if output.Defaults.IncludeDone != true {
		t.Fatalf("applied defaults = %#v", output.Defaults)
	}

	callTestTool(t, session, "tasking_find_complex_tasks", map[string]any{"min_score": 0.5}, &output)
	for _, candidate := range output.Candidates {
		if candidate.Score < 0.5 {
			t.Fatalf("candidate below min_score: %f", candidate.Score)
		}
	}
	if output.Defaults.MinScore != 0.5 {
		t.Fatalf("applied min_score = %f", output.Defaults.MinScore)
	}

	callTestTool(t, session, "tasking_find_complex_tasks", map[string]any{"limit": 2}, &output)
	if len(output.Candidates) != 2 || output.Defaults.Limit != 2 {
		t.Fatalf("limit candidates = %#v, defaults = %#v", output.Candidates, output.Defaults)
	}

	callTestTool(t, session, "tasking_find_complex_tasks", map[string]any{"ancestor_id": string(fixture.otherStory)}, &output)
	for _, candidate := range output.Candidates {
		if candidate.Entity.ParentID != fixture.otherStory {
			t.Fatalf("candidate outside ancestor: %#v", candidate.Entity)
		}
	}

	raw := callRawTool(t, session, "tasking_find_complex_tasks", map[string]any{"limit": -1})
	assertToolError(t, raw, "invalid_argument", "")
	raw = callRawTool(t, session, "tasking_find_complex_tasks", map[string]any{"min_score": 1.5})
	assertToolError(t, raw, "invalid_argument", "")
}

func TestFindComplexTasksToolDoesNotWrite(t *testing.T) {
	fixture := complexityProject(t)
	root := fixture.entityService.Root()
	before, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	entityCount := len(before.Entities())
	session := connectTestServer(t, root)
	defer session.Close()

	var output mcpserver.FindComplexTasksOutput
	callTestTool(t, session, "tasking_find_complex_tasks", map[string]any{}, &output)
	if len(output.Candidates) == 0 {
		t.Fatal("no candidates returned")
	}
	after, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Entities()) != entityCount {
		t.Fatalf("entity count changed: %d -> %d", entityCount, len(after.Entities()))
	}
	issues, err := after.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation issues after read: %#v, %v", issues, err)
	}
}
