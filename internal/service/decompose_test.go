package service

import (
	"errors"
	"slices"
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

func decomposeSubtaskFixture(t *testing.T) (*Service, domain.ID, domain.ID) {
	t.Helper()
	base, taskID := decomposeFixture(t)
	subtask, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindSubtask, Title: "Migrate storage layer", ParentID: taskID, Priority: priorityValue(9),
		Description: "- Update internal/storage/project.go\n- Add internal/storage/documents.go",
	})
	if err != nil {
		t.Fatal(err)
	}
	return base, taskID, subtask.ID
}

func decomposeBugFixture(t *testing.T) (*Service, domain.ID, domain.ID) {
	t.Helper()
	base, taskID := decomposeFixture(t)
	bug, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindBug, Title: "Storage race on concurrent write", ParentID: taskID, Priority: priorityValue(9),
		Description: "- Serialize writers in internal/storage/project.go\n- Cover the race in internal/storage/project_test.go",
	})
	if err != nil {
		t.Fatal(err)
	}
	return base, taskID, bug.ID
}

func TestDecomposeBugBatchCreatesSiblingsAndCompletesSource(t *testing.T) {
	base, taskID, bugID := decomposeBugFixture(t)
	result, err := base.DecomposeSubtaskBatch(t.Context(), bugID, nil, decomposeDrafts(), nil)
	if err != nil {
		t.Fatalf("DecomposeSubtaskBatch: %v", err)
	}
	if len(result.Created) != 3 || len(result.NoOps) != 0 {
		t.Fatalf("result = %#v", result)
	}
	createdByTitle := map[string]*domain.Entity{}
	for _, entity := range result.Created {
		if entity.Kind != domain.KindBug || entity.ParentID != taskID {
			t.Fatalf("created entity = %#v, want kind bug under parent %s", entity, taskID)
		}
		if !strings.Contains(entity.Description, "tasking-decompose:fingerprint=fp:index=") {
			t.Fatalf("created bug misses fingerprint marker: %#v", entity)
		}
		createdByTitle[entity.Title] = entity
	}
	updated := createdByTitle["Update project storage"]
	doc := createdByTitle["Update documentation"]
	if updated.Priority != 20 || doc.Priority != 20 {
		t.Fatalf("nil-priority bug drafts did not use default_priority.bug (20): %d, %d", updated.Priority, doc.Priority)
	}
	if explicit := createdByTitle["Add documents storage"]; explicit.Priority != 7 {
		t.Fatalf("explicit priority lost: %d", explicit.Priority)
	}
	if len(doc.DependsOn) != 2 || !slices.Contains(doc.DependsOn, updated.ID) {
		t.Fatalf("depends_on not wired between sibling bugs: %+v", doc.DependsOn)
	}
	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	source, err := loaded.Get(bugID)
	if err != nil {
		t.Fatal(err)
	}
	if source.CompletedAt == nil || !strings.HasPrefix(source.Result, "Decomposed into fix bugs:") {
		t.Fatalf("source bug = %#v", source)
	}
	for _, entity := range result.Created {
		if !strings.Contains(source.Result, string(entity.ID)) {
			t.Fatalf("source result %q misses fix bug ID %s", source.Result, entity.ID)
		}
	}
	entities := loaded.Entities()
	if state := domain.EntityState(entities, bugID); state != domain.StateDone {
		t.Fatalf("source bug state = %s", state)
	}
	if state := domain.EntityState(entities, taskID); state != domain.StateOpen {
		t.Fatalf("parent state = %s", state)
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after decomposition: %#v, %v", issues, err)
	}
}

func TestDecomposeBugBatchUsesBugDefaultPriorityAndCustomResult(t *testing.T) {
	base, taskID, bugID := decomposeBugFixture(t)
	cfg := config.Default()
	cfg.Values["default_priority"] = map[string]any{"bug": 31, "subtask": 12}
	custom, err := OpenWithCommitter(base.Root(), nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	result, err := custom.DecomposeSubtaskBatch(t.Context(), bugID, nil, decomposeDrafts(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, entity := range result.Created {
		if entity.Kind != domain.KindBug {
			t.Fatalf("created kind = %s, want bug", entity.Kind)
		}
		if entity.Title != "Add documents storage" && entity.Priority != 31 {
			t.Fatalf("draft %q priority = %d, want default_priority.bug 31 (not subtask 12)", entity.Title, entity.Priority)
		}
	}

	second, err := custom.Create(t.Context(), CreateInput{
		Kind: domain.KindBug, Title: "Second race on write", ParentID: taskID, Priority: priorityValue(9),
		Description: "Split me",
	})
	if err != nil {
		t.Fatal(err)
	}
	explicitResult := "Resolved by sibling fix bugs"
	freshDrafts := decomposeDrafts()
	for i := range freshDrafts {
		freshDrafts[i].Marker = strings.ReplaceAll(freshDrafts[i].Marker, "fp:", "fp-custom:")
	}
	res, err := custom.DecomposeSubtaskBatch(t.Context(), second.ID, nil, freshDrafts, &explicitResult)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) != 3 {
		t.Fatalf("second batch created = %d, want 3 (distinct markers must not dedup)", len(res.Created))
	}
	after, err := custom.Get(second.ID)
	if err != nil || after.Result != explicitResult {
		t.Fatalf("explicit source_result was not preserved: %+v err=%v", after, err)
	}

	third, err := custom.Create(t.Context(), CreateInput{
		Kind: domain.KindBug, Title: "Third race on write", ParentID: taskID, Priority: priorityValue(9),
		Description: "Split via no-op markers",
	})
	if err != nil {
		t.Fatal(err)
	}
	noOpRes, err := custom.DecomposeSubtaskBatch(t.Context(), third.ID, nil, decomposeDrafts(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(noOpRes.Created) != 0 || len(noOpRes.NoOps) != 3 {
		t.Fatalf("expected full dedup no-op batch: created=%d noops=%d", len(noOpRes.Created), len(noOpRes.NoOps))
	}
	afterThird, err := custom.Get(third.ID)
	if err != nil || !strings.HasPrefix(afterThird.Result, "Decomposed into fix bugs:") {
		t.Fatalf("third source bug result = %+v err=%v", afterThird, err)
	}
	for _, noop := range noOpRes.NoOps {
		if !strings.Contains(afterThird.Result, string(noop.ID)) {
			t.Fatalf("default no-op resolution %q misses fix bug ID %s", afterThird.Result, noop.ID)
		}
	}
}

func TestDecomposeSubtaskBatchCreatesSiblingsAndCompletesSource(t *testing.T) {
	base, taskID, subtaskID := decomposeSubtaskFixture(t)
	result, err := base.DecomposeSubtaskBatch(t.Context(), subtaskID, nil, decomposeDrafts(), nil)
	if err != nil {
		t.Fatalf("DecomposeSubtaskBatch: %v", err)
	}
	if len(result.Created) != 3 || len(result.NoOps) != 0 {
		t.Fatalf("result = %#v", result)
	}
	for _, entity := range result.Created {
		if entity.Kind != domain.KindSubtask || entity.ParentID != taskID {
			t.Fatalf("created entity = %#v", entity)
		}
	}
	if result.Created[0].Priority != 20 {
		t.Fatalf("default priority = %d", result.Created[0].Priority)
	}
	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	source, err := loaded.Get(subtaskID)
	if err != nil {
		t.Fatal(err)
	}
	if source.CompletedAt == nil || source.Result != "Decomposed" {
		t.Fatalf("source = %#v", source)
	}
	entities := loaded.Entities()
	if state := domain.EntityState(entities, subtaskID); state != domain.StateDone {
		t.Fatalf("source state = %s", state)
	}
	if state := domain.EntityState(entities, taskID); state != domain.StateOpen {
		t.Fatalf("parent state = %s", state)
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after decomposition: %#v, %v", issues, err)
	}
}

func TestDecomposeSubtaskBatchRecordsCustomResult(t *testing.T) {
	base, _, subtaskID := decomposeSubtaskFixture(t)
	result := "декомпозирован"
	if _, err := base.DecomposeSubtaskBatch(t.Context(), subtaskID, nil, decomposeDrafts(), &result); err != nil {
		t.Fatalf("DecomposeSubtaskBatch: %v", err)
	}
	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	source, err := loaded.Get(subtaskID)
	if err != nil {
		t.Fatal(err)
	}
	if source.CompletedAt == nil || source.Result != "декомпозирован" {
		t.Fatalf("source = %#v", source)
	}
}

func TestDecomposeSubtaskBatchValidatesWithoutWrites(t *testing.T) {
	base, taskID, subtaskID := decomposeSubtaskFixture(t)
	version, err := base.Version(subtaskID)
	if err != nil {
		t.Fatal(err)
	}
	stale := version
	stale.Digest = "0000000000000000000000000000000000000000000000000000000000000000"
	if _, err := base.DecomposeSubtaskBatch(t.Context(), subtaskID, &stale, decomposeDrafts(), nil); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale version error = %v", err)
	}
	if _, err := base.DecomposeSubtaskBatch(t.Context(), taskID, nil, decomposeDrafts(), nil); err == nil || !strings.Contains(err.Error(), "decomposition applies only to subtasks") {
		t.Fatalf("task kind error = %v", err)
	}
	if _, err := base.DecomposeSubtaskBatch(t.Context(), subtaskID, nil, nil, nil); err == nil || !strings.Contains(err.Error(), "no subtask drafts") {
		t.Fatalf("empty drafts error = %v", err)
	}
	if _, err := base.DecomposeSubtaskBatch(t.Context(), "SUB-unknown", nil, decomposeDrafts(), nil); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown source error = %v", err)
	}
	blank := "   "
	if _, err := base.DecomposeSubtaskBatch(t.Context(), subtaskID, nil, decomposeDrafts(), &blank); !errors.Is(err, domain.ErrResultRequired) {
		t.Fatalf("blank result error = %v", err)
	}
	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 4 {
		t.Fatalf("invalid decomposition wrote entities: %d", len(loaded.Entities()))
	}
}

func TestDecomposeSubtaskBatchRejectsBlockedSource(t *testing.T) {
	base, taskID, subtaskID := decomposeSubtaskFixture(t)
	sibling, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindSubtask, Title: "Unfinished sibling", ParentID: taskID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := base.SetDependencies(t.Context(), subtaskID, []domain.ID{sibling.ID}); err != nil {
		t.Fatal(err)
	}
	_, err = base.DecomposeSubtaskBatch(t.Context(), subtaskID, nil, decomposeDrafts(), nil)
	if err == nil || !errors.Is(err, domain.ErrEntityBlocked) || !strings.Contains(err.Error(), "unfinished dependencies") {
		t.Fatalf("blocked error = %v", err)
	}
	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Entities()) != 5 {
		t.Fatalf("blocked decomposition wrote entities: %d", len(loaded.Entities()))
	}
}

func TestDecomposeSubtaskBatchRejectsDoneSource(t *testing.T) {
	base, _, subtaskID := decomposeSubtaskFixture(t)
	completeLeaf(t, base, subtaskID)
	_, err := base.DecomposeSubtaskBatch(t.Context(), subtaskID, nil, decomposeDrafts(), nil)
	if err == nil || !strings.Contains(err.Error(), "subtask state is done") {
		t.Fatalf("done source error = %v", err)
	}
}

func TestDecomposeSubtaskBatchCompletesParentWhenChildrenDone(t *testing.T) {
	base, taskID, subtaskID := decomposeSubtaskFixture(t)
	sibling, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindSubtask, Title: "Finished sibling", ParentID: taskID,
	})
	if err != nil {
		t.Fatal(err)
	}
	completeLeaf(t, base, sibling.ID)
	marker := "<!-- tasking-decompose:fingerprint=fp:index=0 -->"
	carrier, err := base.Create(t.Context(), CreateInput{
		Kind: domain.KindSubtask, Title: "Existing work", ParentID: taskID,
		Description: "Existing work\n\n" + marker,
	})
	if err != nil {
		t.Fatal(err)
	}
	completeLeaf(t, base, carrier.ID)
	result, err := base.DecomposeSubtaskBatch(t.Context(), subtaskID, nil, []SubtaskBatchDraft{
		{Title: "Existing work", Description: "Existing work", Marker: marker},
	}, nil)
	if err != nil {
		t.Fatalf("DecomposeSubtaskBatch: %v", err)
	}
	if len(result.Created) != 0 || len(result.NoOps) != 1 {
		t.Fatalf("result = %#v", result)
	}
	loaded, err := Open(base.Root())
	if err != nil {
		t.Fatal(err)
	}
	parent, err := loaded.Get(taskID)
	if err != nil {
		t.Fatal(err)
	}
	if parent.CompletedAt == nil {
		t.Fatalf("parent did not complete automatically: %#v", parent)
	}
	entities := loaded.Entities()
	for _, id := range []domain.ID{taskID, subtaskID, sibling.ID} {
		if state := domain.EntityState(entities, id); state != domain.StateDone {
			t.Fatalf("%s state = %s", id, state)
		}
	}
	issues, err := loaded.Validate()
	if err != nil || len(issues) != 0 {
		t.Fatalf("validation after auto-completion: %#v, %v", issues, err)
	}
}
