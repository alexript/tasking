package query

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/domain"
)

func TestTaskComplexitySignalsAndEvidence(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 40, now)
	otherStory := priorityTestEntity(t, entities, domain.KindStory, "Other story", epic.ID, 40, now)
	dependency := priorityTestEntity(t, entities, domain.KindTask, "Dependency", otherStory.ID, 20, now)
	task := priorityTestEntity(t, entities, domain.KindTask, "Implement TUI and MCP support", story.ID, 20, now)
	task.Description = "- Update internal/service/service.go\n- Add internal/query/complexity.go\n- Update CLI documentation in README.md\n" + strings.Repeat("Контекст решения с подробным описанием. ", 8)
	task.Result = "- Return deterministic assessment"
	task.DependsOn = []domain.ID{dependency.ID}
	priorityTestEntity(t, entities, domain.KindBug, "Child bug", task.ID, 20, now)
	index := NewIndex(entities)
	before := index.Snapshot()

	assessment, err := TaskComplexity(index, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !assessment.Applicable || assessment.AlgorithmVersion != ComplexityAlgorithmVersion || assessment.Score <= 0.6 || assessment.Score > 1 {
		t.Fatalf("assessment = %#v", assessment)
	}
	for _, name := range []string{"independent_results", "work_list", "multiple_components", "cross_dependencies", "unclear_acceptance", "context_volume"} {
		signal := findComplexitySignal(t, assessment, name)
		if signal.Value <= 0 || signal.Weight <= 0 || signal.Contribution <= 0 || len(signal.Evidence) == 0 {
			t.Fatalf("signal %s = %#v", name, signal)
		}
		for _, evidence := range signal.Evidence {
			if evidence.Field == "" || evidence.Text == "" {
				t.Fatalf("empty evidence in %#v", signal)
			}
		}
	}
	if assessment.Context.Dependencies != 1 || assessment.Context.Children != 1 || assessment.Context.TextRunes == 0 || assessment.Context.Words == 0 {
		t.Fatalf("context = %#v", assessment.Context)
	}
	if got := findComplexitySignal(t, assessment, "cross_dependencies").Evidence[0].Text; got != string(dependency.ID) {
		t.Fatalf("dependency evidence = %q", got)
	}
	repeated, err := TaskComplexity(index, task.ID)
	if err != nil || !reflect.DeepEqual(assessment, repeated) {
		t.Fatalf("repeated assessment = %#v, error = %v", repeated, err)
	}
	if !reflect.DeepEqual(before, index.Snapshot()) {
		t.Fatal("TaskComplexity changed entities")
	}
}

func TestTaskComplexityRecognizesAcceptanceCriteria(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 40, now)
	task := priorityTestEntity(t, entities, domain.KindTask, "Implement parser", story.ID, 20, now)
	task.Description = "Implement the parser. Acceptance criteria: all tests pass and invalid input returns an error."
	assessment, err := TaskComplexity(NewIndex(entities), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if hasComplexitySignal(assessment, "unclear_acceptance") {
		t.Fatalf("explicit acceptance criteria were ignored: %#v", assessment)
	}
	if hasComplexitySignal(assessment, "context_volume") {
		t.Fatalf("small context was marked as complex: %#v", assessment)
	}
}

func TestTaskComplexityApplicabilityAndUnicodeSnippet(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 40, now)
	task := priorityTestEntity(t, entities, domain.KindTask, "Task", story.ID, 20, now)
	task.Description = strings.Repeat("Описание с юникодом ", 30)
	index := NewIndex(entities)
	assessment, err := TaskComplexity(index, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	evidence := findComplexitySignal(t, assessment, "unclear_acceptance").Evidence[0].Text
	if !utf8.ValidString(evidence) || utf8.RuneCountInString(evidence) > 180 || !strings.HasSuffix(evidence, "…") {
		t.Fatalf("snippet = %q", evidence)
	}
	assessment, err = TaskComplexity(index, story.ID)
	if err != nil || assessment.Applicable {
		t.Fatalf("story assessment = %#v, error = %v", assessment, err)
	}
	task.CompletedAt = &now
	index.Apply(task)
	assessment, err = TaskComplexity(index, task.ID)
	if err != nil || assessment.Applicable || assessment.Reason != "task state is done" {
		t.Fatalf("done assessment = %#v, error = %v", assessment, err)
	}
	task.CompletedAt = nil
	task.DeletedAt = &now
	index.Apply(task)
	assessment, err = TaskComplexity(index, task.ID)
	if err != nil || assessment.Applicable || assessment.Reason != "task state is deleted" {
		t.Fatalf("deleted assessment = %#v, error = %v", assessment, err)
	}
	if _, err := TaskComplexity(index, "TSK-01JEXAMPLE0000000000000"); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown entity error = %v", err)
	}
}

func findComplexitySignal(t *testing.T, assessment ComplexityAssessment, name string) ComplexitySignal {
	t.Helper()
	for _, signal := range assessment.Signals {
		if signal.Name == name {
			return signal
		}
	}
	t.Fatalf("signal %s not found in %#v", name, assessment.Signals)
	return ComplexitySignal{}
}

func hasComplexitySignal(assessment ComplexityAssessment, name string) bool {
	for _, signal := range assessment.Signals {
		if signal.Name == name {
			return true
		}
	}
	return false
}
