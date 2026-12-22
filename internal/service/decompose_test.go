package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func decomposeFixture(t *testing.T) (*Service, domain.ID) {
	t.Helper()
	base := newTestService(t)
	epic, err := base.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Delivery"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := base.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Backend", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindTask, Title: "Implement storage layer", ParentID: story.ID, Priority: priorityValue(15),
		Description: "- Update internal/storage/project.go\n- Add internal/storage/documents.go\n- Update CLI documentation in README.md",
	})
	if err != nil {
		t.Fatal(err)
	}
	return base, task.ID
}

func decomposeDrafts() []SubtaskBatchDraft {
	priority := int64(7)
	return []SubtaskBatchDraft{
		{Title: "Update project storage", Description: "Update internal/storage/project.go", Marker: "<!-- tasking-decompose:fingerprint=fp:index=0 -->"},
		{Title: "Add documents storage", Description: "Add internal/storage/documents.go", Priority: &priority, Marker: "<!-- tasking-decompose:fingerprint=fp:index=1 -->"},
		{Title: "Update documentation", Description: "Update CLI documentation in README.md", DependsOn: []int{0, 1}, Marker: "<!-- tasking-decompose:fingerprint=fp:index=2 -->"},
	}
}

func TestCreateSubtaskBatchCreatesAtomically(t *testing.T) {
	base, taskID := decomposeFixture(t)
	result, err := base.CreateSubtaskBatch(t.Context(), taskID, nil, decomposeDrafts())
	if err != nil {
		t.Fatalf("CreateSubtaskBatch: %v", err)
	}
	if len(result.Created) != 3 || len(result.NoOps) != 0 {
		t.Fatalf("result = %#v", result)
	}
	createdByID := map[domain.ID]*domain.Entity{}
	for _, entity := range result.Created {
		if entity.Kind != domain.KindSubtask || entity.ParentID != taskID {
			t.Fatalf("created entity = %#v", entity)
		}
		createdByID[entity.ID] = entity
	}
	second := result.Created[1]
	if second.Priority != 7 {
		t.Fatalf("explicit priority = %d", second.Priority)
	}
	first := result.Created[0]
	if first.Priority != 20 {
		t.Fatalf("default priority = %d, want default_priority.subtask 20", first.Priority)
	}
	third := result.Created[2]
	if len(third.DependsOn) != 2 {
		t.Fatalf("dependencies = %#v", third.DependsOn)
	}
	for _, dependency := range third.DependsOn {
		if _, ok := createdByID[dependency]; !ok {
			t.Fatalf("dependency %s was not created in the batch", dependency)
		}
	}
	if !strings.Contains(third.Description, "tasking-decompose:fingerprint=fp:index=2") {
		t.Fatalf("marker missing: %q", third.Description)
	}

	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	parent, err := loaded.Get(taskID)
	if err != nil {
		t.Fatal(err)
	}
	if parent.Title != "Implement storage layer" || parent.Priority != 15 || parent.Description == "" {
		t.Fatalf("parent changed: %#v", parent)
	}
	if state := domain.EntityState(loaded.Entities(), taskID); state != domain.StateOpen {
		t.Fatalf("parent state = %s", state)
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after batch: %#v, %v", issues, err)
	}
}

func TestCreateSubtaskBatchRepeatsWithoutDuplicates(t *testing.T) {
	base, taskID := decomposeFixture(t)
	if _, err := base.CreateSubtaskBatch(t.Context(), taskID, nil, decomposeDrafts()); err != nil {
		t.Fatal(err)
	}
	before, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	countBefore := len(before.Entities())

	repeat, err := base.CreateSubtaskBatch(t.Context(), taskID, nil, decomposeDrafts())
	if err != nil {
		t.Fatalf("repeat batch: %v", err)
	}
	if len(repeat.Created) != 0 || len(repeat.NoOps) != 3 {
		t.Fatalf("repeat result = %#v", repeat)
	}
	after, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Entities()) != countBefore {
		t.Fatalf("duplicate subtasks created: %d -> %d", countBefore, len(after.Entities()))
	}
}

func TestCreateSubtaskBatchValidatesWithoutWrites(t *testing.T) {
	base, taskID := decomposeFixture(t)
	version, err := base.Version(taskID)
	if err != nil {
		t.Fatal(err)
	}
	stale := version
	stale.Digest = "0000000000000000000000000000000000000000000000000000000000000000"
	if _, err := base.CreateSubtaskBatch(t.Context(), taskID, &stale, decomposeDrafts()); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale version error = %v", err)
	}

	cyclic := []SubtaskBatchDraft{
		{Title: "First", DependsOn: []int{1}, Marker: "m0"},
		{Title: "Second", DependsOn: []int{0}, Marker: "m1"},
	}
	if _, err := base.CreateSubtaskBatch(t.Context(), taskID, nil, cyclic); !errors.Is(err, domain.ErrDependencyCycle) {
		t.Fatalf("cycle error = %v", err)
	}
	if _, err := base.CreateSubtaskBatch(t.Context(), taskID, nil, []SubtaskBatchDraft{
		{Title: "First", DependsOn: []int{5}},
	}); err == nil {
		t.Fatal("unknown dependency index was accepted")
	}
	if _, err := base.CreateSubtaskBatch(t.Context(), taskID, nil, []SubtaskBatchDraft{
		{Title: "First", Priority: priorityValue(-1)},
	}); err == nil {
		t.Fatal("negative priority was accepted")
	}

	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 3 {
		t.Fatalf("invalid batch wrote entities: %d", len(loaded.Entities()))
	}
	if _, err := base.CreateSubtaskBatch(t.Context(), "TSK-unknown", nil, decomposeDrafts()); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown parent error = %v", err)
	}
}

func TestCreateSubtaskBatchRejectsCompletedParent(t *testing.T) {
	base, taskID := decomposeFixture(t)
	if err := base.Complete(t.Context(), taskID); err != nil {
		t.Fatal(err)
	}
	if _, err := base.CreateSubtaskBatch(t.Context(), taskID, nil, decomposeDrafts()); err == nil {
		t.Fatal("completed parent accepted a batch")
	}
}

func TestCreateSubtaskBatchUsesConfiguredDefaultPriority(t *testing.T) {
	base, taskID := decomposeFixture(t)
	cfg, err := config.LoadIsolated(config.Default(), "", map[string]any{
		"default_priority": map[string]any{"subtask": 33},
	})
	if err != nil {
		t.Fatal(err)
	}
	service, err := OpenWithCommitter(base.Root(), nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.CreateSubtaskBatch(t.Context(), taskID, nil, decomposeDrafts())
	if err != nil {
		t.Fatalf("CreateSubtaskBatch: %v", err)
	}
	if result.Created[0].Priority != 33 || result.Created[2].Priority != 33 {
		t.Fatalf("configured default priority = %d, %d", result.Created[0].Priority, result.Created[2].Priority)
	}
}

func TestCreateSubtaskBatchRejectsDuplicateAndEmptyTitles(t *testing.T) {
	base, taskID := decomposeFixture(t)
	_, err := base.CreateSubtaskBatch(t.Context(), taskID, nil, []SubtaskBatchDraft{
		{Title: "Same title", Marker: "m0"},
		{Title: "  Same title  ", Marker: "m1"},
	})
	if err == nil || !errors.Is(err, domain.ErrInvalidDependency) || !strings.Contains(err.Error(), "duplicates subtask 0") {
		t.Fatalf("duplicate title error = %v", err)
	}
	_, err = base.CreateSubtaskBatch(t.Context(), taskID, nil, []SubtaskBatchDraft{
		{Title: "   ", Marker: "m0"},
	})
	if err == nil || !errors.Is(err, domain.ErrInvalidDependency) || !strings.Contains(err.Error(), "title must not be empty") {
		t.Fatalf("empty title error = %v", err)
	}
	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 3 {
		t.Fatalf("invalid titles wrote entities: %d", len(loaded.Entities()))
	}
}

func TestCreateSubtaskBatchRejectsAmbiguousMarker(t *testing.T) {
	base, taskID := decomposeFixture(t)
	if _, err := base.CreateSubtaskBatch(t.Context(), taskID, nil, decomposeDrafts()); err != nil {
		t.Fatal(err)
	}
	before, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	countBefore := len(before.Entities())
	if _, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindSubtask, Title: "Second marker carrier", ParentID: taskID,
		Description: "Duplicated dedup marker\n\n<!-- tasking-decompose:fingerprint=fp:index=0 -->\n",
	}); err != nil {
		t.Fatal(err)
	}
	_, err = base.CreateSubtaskBatch(t.Context(), taskID, nil, decomposeDrafts())
	if err == nil || !errors.Is(err, domain.ErrInvalidDependency) || !strings.Contains(err.Error(), "matches multiple existing subtasks") {
		t.Fatalf("ambiguous marker error = %v", err)
	}
	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != countBefore+1 {
		t.Fatalf("ambiguous batch wrote entities: %d -> %d", countBefore, len(loaded.Entities()))
	}
}
