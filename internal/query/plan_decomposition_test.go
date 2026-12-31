package query

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func decompositionTask(t *testing.T, entities map[domain.ID]*domain.Entity, title, description string, now time.Time) *domain.Entity {
	t.Helper()
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 40, now)
	task := priorityTestEntity(t, entities, domain.KindTask, title, story.ID, 20, now)
	task.Description = description
	return task
}

func TestPlanDecompositionFromListDescription(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	task := decompositionTask(t, entities, "Implement storage layer",
		"- Update internal/storage/project.go\n- Add internal/storage/documents.go\n- Update CLI documentation in README.md", now)
	index := NewIndex(entities)

	plan, err := PlanDecomposition(index, task.ID, DecompositionOptions{})
	if err != nil {
		t.Fatalf("PlanDecomposition: %v", err)
	}
	if plan.AlgorithmVersion != DecompositionPlannerVersion || plan.EntityID != task.ID {
		t.Fatalf("plan header = %#v", plan)
	}
	if len(plan.Drafts) != 3 {
		t.Fatalf("drafts = %#v", plan.Drafts)
	}
	for index, draft := range plan.Drafts {
		if draft.Index != index {
			t.Fatalf("draft %d index = %d", index, draft.Index)
		}
		if draft.Title == "" || draft.Description == "" {
			t.Fatalf("draft %d incomplete: %#v", index, draft)
		}
		if draft.Priority != task.Priority {
			t.Fatalf("draft %d priority = %d, want %d", index, draft.Priority, task.Priority)
		}
		if len(draft.DependsOnIndexes) != 0 {
			t.Fatalf("draft %d invented dependencies: %#v", index, draft.DependsOnIndexes)
		}
	}
	if plan.Drafts[0].Title != "Update internal/storage/project.go" {
		t.Fatalf("first draft title = %q", plan.Drafts[0].Title)
	}
	if len(plan.Signals) == 0 {
		t.Fatal("signals missing")
	}
	if plan.NeedsClarification || len(plan.Questions) != 0 {
		t.Fatalf("unexpected clarification = %v %v", plan.NeedsClarification, plan.Questions)
	}
	if plan.Fingerprint == "" {
		t.Fatal("fingerprint missing")
	}
	repeat, err := PlanDecomposition(index, task.ID, DecompositionOptions{})
	if err != nil || repeat.Fingerprint != plan.Fingerprint {
		t.Fatalf("repeat fingerprint = %q, %v", repeat.Fingerprint, err)
	}
	changed := task.Clone()
	changed.Description = "- Different outcome one\n- Different outcome two"
	index.Apply(changed)
	updated, err := PlanDecomposition(index, task.ID, DecompositionOptions{})
	if err != nil {
		t.Fatalf("PlanDecomposition after change: %v", err)
	}
	if updated.Fingerprint == plan.Fingerprint {
		t.Fatal("fingerprint ignored description change")
	}
	if len(updated.Drafts) != 2 || updated.Drafts[0].Title != "Different outcome one" {
		t.Fatalf("updated drafts = %#v", updated.Drafts)
	}
}

func TestPlanDecompositionTitleTruncation(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	long := strings.Repeat("очень длинный пункт ", 10)
	task := decompositionTask(t, entities, "Implement localization",
		"- "+long+"\n- Update messages file", now)
	index := NewIndex(entities)
	plan, err := PlanDecomposition(index, task.ID, DecompositionOptions{})
	if err != nil {
		t.Fatalf("PlanDecomposition: %v", err)
	}
	if len(plan.Drafts) != 2 {
		t.Fatalf("drafts = %#v", plan.Drafts)
	}
	title := plan.Drafts[0].Title
	if got := len([]rune(title)); got > decompositionTitleRunes {
		t.Fatalf("title length = %d: %q", got, title)
	}
	if !strings.HasSuffix(title, "…") {
		t.Fatalf("truncated title = %q", title)
	}
	if strings.HasSuffix(title, "очень ") {
		t.Fatalf("title cut mid-word: %q", title)
	}
}

func TestPlanDecompositionChildrenAndWarnings(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	task := decompositionTask(t, entities, "Implement storage layer",
		"Update the parser for escaped quotes; go", now)
	child := priorityTestEntity(t, entities, domain.KindSubtask, "Existing subtask", task.ID, 20, now)
	index := NewIndex(entities)

	plan, err := PlanDecomposition(index, task.ID, DecompositionOptions{})
	if err != nil {
		t.Fatalf("PlanDecomposition: %v", err)
	}
	if len(plan.Drafts) != 1 || plan.Drafts[0].Title != "Update the parser for escaped quotes" {
		t.Fatalf("drafts = %#v", plan.Drafts)
	}
	if len(plan.ExistingChildren) != 1 || plan.ExistingChildren[0] != child.ID {
		t.Fatalf("existing children = %v", plan.ExistingChildren)
	}
	warnings := strings.Join(plan.Warnings, "\n")
	if !strings.Contains(warnings, "already has 1 active children") {
		t.Fatalf("children warning missing: %v", plan.Warnings)
	}
	if !strings.Contains(warnings, "only one independent result") {
		t.Fatalf("single outcome warning missing: %v", plan.Warnings)
	}
	if !strings.Contains(warnings, "acceptance criteria are not identifiable") {
		t.Fatalf("acceptance warning missing: %v", plan.Warnings)
	}
}

func TestPlanDecompositionAcceptsBug(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	task := decompositionTask(t, entities, "Implement storage layer", "Update the parser for escaped quotes", now)
	bug := priorityTestEntity(t, entities, domain.KindBug, "Race on save", task.ID, 20, now)
	bug.Description = "- Serialize writers in storage\n- Add regression coverage"
	index := NewIndex(entities)

	plan, err := PlanDecomposition(index, bug.ID, DecompositionOptions{})
	if err != nil {
		t.Fatalf("PlanDecomposition: %v", err)
	}
	if len(plan.Drafts) != 2 || plan.Drafts[0].Title != "Serialize writers in storage" {
		t.Fatalf("drafts = %#v", plan.Drafts)
	}
	warnings := strings.Join(plan.Warnings, "\n")
	if !strings.Contains(warnings, "decomposing a bug creates sibling fix bugs under the parent task "+string(task.ID)) {
		t.Fatalf("sibling warning missing: %v", plan.Warnings)
	}
}

func TestPlanDecompositionAmbiguityAndRefinement(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	long := strings.Repeat("Требуется переработать взаимодействие компонентов и проверить поведение. ", 4)
	task := decompositionTask(t, entities, "Improve the subsystem", long, now)
	index := NewIndex(entities)

	plan, err := PlanDecomposition(index, task.ID, DecompositionOptions{})
	if err != nil {
		t.Fatalf("PlanDecomposition: %v", err)
	}
	if !plan.NeedsClarification || len(plan.Questions) == 0 {
		t.Fatalf("clarification = %v %v", plan.NeedsClarification, plan.Questions)
	}
	if len(plan.Drafts) != 0 {
		t.Fatalf("ambiguous text produced drafts: %#v", plan.Drafts)
	}

	refined, err := PlanDecomposition(index, task.ID, DecompositionOptions{Refinement: "First: migrate storage\nSecond: rewrite search"})
	if err != nil {
		t.Fatalf("PlanDecomposition refined: %v", err)
	}
	if refined.NeedsClarification || len(refined.Questions) != 0 {
		t.Fatalf("refined clarification = %v %v", refined.NeedsClarification, refined.Questions)
	}
	if len(refined.Drafts) != 2 || refined.Drafts[0].Title != "First: migrate storage" || refined.Drafts[1].Title != "Second: rewrite search" {
		t.Fatalf("refined drafts = %#v", refined.Drafts)
	}

	short := decompositionTask(t, entities, "Bump dependency", "Update go.mod", now)
	index.Apply(short)
	trivial, err := PlanDecomposition(index, short.ID, DecompositionOptions{})
	if err != nil {
		t.Fatalf("PlanDecomposition trivial: %v", err)
	}
	if trivial.NeedsClarification || len(trivial.Drafts) != 0 {
		t.Fatalf("trivial plan = %#v", trivial)
	}
	joined := strings.Join(trivial.Warnings, "\n")
	if !strings.Contains(joined, "does not contain identifiable independent results") {
		t.Fatalf("trivial warnings = %v", trivial.Warnings)
	}
}

func TestPlanDecompositionRefinementKeepsMultilineItemsWhole(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	task := decompositionTask(t, entities, "Ускорить граф зависимостей", strings.Repeat("Длинное описание задачи для планировщика. ", 8), now)
	index := NewIndex(entities)

	refinement := strings.Join([]string{
		"Построить обратный индекс зависимостей для быстрых проверок",
		"Упростить расчёт блокировок для цепочек задач; реверс-граф зависимостей вместо domain.Blocks",
		"Переписать проверку готовности на индексный проход; тесты эквивалентности прямому вычислению (циклы, удалённые, reopen, внешние изменения).",
		"Кэшировать выборку зависимостей на время запроса; исключить cloneEntities и полный Snapshot внутри одного предложения",
		"Задокументировать схему индекса в docs/data-model.md",
	}, "\n")
	plan, err := PlanDecomposition(index, task.ID, DecompositionOptions{Refinement: refinement})
	if err != nil {
		t.Fatal(err)
	}
	if plan.NeedsClarification || len(plan.Questions) != 0 {
		t.Fatalf("unexpected clarification: %+v", plan)
	}
	if len(plan.Drafts) != 5 {
		t.Fatalf("drafts = %d, want 5 (no semicolon fragment drafts): %+v", len(plan.Drafts), plan.Drafts)
	}
	if !strings.Contains(plan.Drafts[1].Description, "реверс-граф зависимостей вместо domain.Blocks") ||
		!strings.Contains(plan.Drafts[2].Description, "тесты эквивалентности прямому вычислению") ||
		!strings.Contains(plan.Drafts[3].Description, "исключить cloneEntities и полный Snapshot") {
		t.Fatalf("semicolons lost inside line descriptions: %+v", plan.Drafts)
	}
	if strings.Contains(plan.Drafts[1].Title, "реверс-граф") || strings.HasPrefix(plan.Drafts[3].Title, "исключить cloneEntities") {
		t.Fatalf("draft title built from semicolon fragment instead of line start: %+v", plan.Drafts)
	}
}

func TestPlanDecompositionSingleLineRefinementMergesFragments(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	task := decompositionTask(t, entities, "Optimize dependency graph", strings.Repeat("Long task description for planner. ", 10), now)
	index := NewIndex(entities)

	plan, err := PlanDecomposition(index, task.ID, DecompositionOptions{
		Refinement: "Упростить подсчёт блокировок; реверс-граф вместо domain.Blocks; чтобы не клонировать граф; и без лишних копий; Добавить тесты циклов; а также проверить граничные случаи",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Drafts) != 2 {
		t.Fatalf("drafts = %d, want 2 merged outcomes: %+v", len(plan.Drafts), plan.Drafts)
	}
	if plan.Drafts[0].Title != "Упростить подсчёт блокировок" {
		t.Fatalf("first draft title = %q", plan.Drafts[0].Title)
	}
	if !strings.Contains(plan.Drafts[0].Description, "реверс-граф вместо domain.Blocks") ||
		!strings.Contains(plan.Drafts[0].Description, "чтобы не клонировать граф") ||
		!strings.Contains(plan.Drafts[0].Description, "и без лишних копий") {
		t.Fatalf("fragments not merged into first draft: %q", plan.Drafts[0].Description)
	}
	if plan.Drafts[1].Title != "Добавить тесты циклов" || !strings.Contains(plan.Drafts[1].Description, "а также проверить") {
		t.Fatalf("second draft wrong: %+v", plan.Drafts[1])
	}

	en, err := PlanDecomposition(index, task.ID, DecompositionOptions{
		Refinement: "Add reverse dependency index; Cover callers with benchmarks; so that picks stay fast; Remove legacy graph scans",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(en.Drafts) != 3 {
		t.Fatalf("English action outcomes after semicolons must stay separate while continuation merges: %+v", en.Drafts)
	}
	if en.Drafts[1].Title != "Cover callers with benchmarks" || !strings.Contains(en.Drafts[1].Description, "so that picks stay fast") {
		t.Fatalf("English continuation merge wrong: %+v", en.Drafts[1])
	}
}

func TestPlanDecompositionValidation(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	task := decompositionTask(t, entities, "Implement storage layer",
		"- Update internal/storage/project.go\n- Add internal/storage/documents.go", now)
	story := entities[task.ParentID]
	doneTask := task.Clone()
	doneTask.CompletedAt = &now
	entities[task.ID] = doneTask
	deletedTask := task.Clone()
	deletedTask.CompletedAt = nil
	deletedTask.DeletedAt = &now
	entities[task.ID] = deletedTask
	index := NewIndex(entities)

	if _, err := PlanDecomposition(nil, task.ID, DecompositionOptions{}); err == nil {
		t.Fatal("nil index was accepted")
	}
	if _, err := PlanDecomposition(index, "TSK-unknown", DecompositionOptions{}); err == nil {
		t.Fatal("unknown ID was accepted")
	}
	for _, kind := range []domain.Kind{domain.KindEpic, domain.KindStory} {
		if _, err := PlanDecomposition(index, story.ID, DecompositionOptions{}); err == nil || !strings.Contains(err.Error(), "applies only to tasks") {
			t.Fatalf("kind %s error = %v", kind, err)
		}
	}
	if _, err := PlanDecomposition(index, task.ID, DecompositionOptions{}); err == nil || !strings.Contains(err.Error(), "task state is deleted") {
		t.Fatalf("deleted task error = %v", err)
	}
	entities[task.ID] = doneTask
	index.Apply(doneTask)
	if _, err := PlanDecomposition(index, task.ID, DecompositionOptions{}); err == nil || !strings.Contains(err.Error(), "task state is done") {
		t.Fatalf("done task error = %v", err)
	}
}

func decompositionSubtaskFixture(t *testing.T, entities map[domain.ID]*domain.Entity, title, description string, now time.Time) (*domain.Entity, *domain.Entity) {
	t.Helper()
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 40, now)
	task := priorityTestEntity(t, entities, domain.KindTask, "Implement storage layer", story.ID, 20, now)
	subtask := priorityTestEntity(t, entities, domain.KindSubtask, title, task.ID, 15, now)
	subtask.Description = description
	return task, subtask
}

func TestPlanDecompositionFromSubtaskDescription(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	task, subtask := decompositionSubtaskFixture(t, entities, "Migrate storage layer",
		"- Update internal/storage/project.go\n- Add internal/storage/documents.go", now)
	index := NewIndex(entities)

	plan, err := PlanDecomposition(index, subtask.ID, DecompositionOptions{})
	if err != nil {
		t.Fatalf("PlanDecomposition: %v", err)
	}
	if plan.EntityID != subtask.ID || len(plan.Drafts) != 2 {
		t.Fatalf("plan = %#v", plan)
	}
	for index, draft := range plan.Drafts {
		if draft.Priority != subtask.Priority {
			t.Fatalf("draft %d priority = %d, want %d", index, draft.Priority, subtask.Priority)
		}
	}
	if len(plan.ExistingChildren) != 0 {
		t.Fatalf("existing children = %v", plan.ExistingChildren)
	}
	warnings := strings.Join(plan.Warnings, "\n")
	if !strings.Contains(warnings, "sibling subtasks under the parent task "+string(task.ID)) {
		t.Fatalf("sibling warning missing: %v", plan.Warnings)
	}
	if !strings.Contains(warnings, "completes the source subtask") {
		t.Fatalf("completion warning missing: %v", plan.Warnings)
	}
	if plan.NeedsClarification || len(plan.Questions) != 0 {
		t.Fatalf("unexpected clarification = %v %v", plan.NeedsClarification, plan.Questions)
	}
	if plan.Fingerprint == "" {
		t.Fatal("fingerprint missing")
	}
	repeat, err := PlanDecomposition(index, subtask.ID, DecompositionOptions{})
	if err != nil || repeat.Fingerprint != plan.Fingerprint {
		t.Fatalf("repeat fingerprint = %q, %v", repeat.Fingerprint, err)
	}
}

func TestPlanDecompositionSubtaskValidation(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	_, subtask := decompositionSubtaskFixture(t, entities, "Migrate storage layer",
		"- Update internal/storage/project.go\n- Add internal/storage/documents.go", now)
	doneSubtask := subtask.Clone()
	doneSubtask.CompletedAt = &now
	entities[subtask.ID] = doneSubtask
	deletedSubtask := subtask.Clone()
	deletedSubtask.CompletedAt = nil
	deletedSubtask.DeletedAt = &now
	entities[subtask.ID] = deletedSubtask
	index := NewIndex(entities)

	if _, err := PlanDecomposition(index, subtask.ID, DecompositionOptions{}); err == nil || !strings.Contains(err.Error(), "subtask state is deleted") {
		t.Fatalf("deleted subtask error = %v", err)
	}
	entities[subtask.ID] = doneSubtask
	index.Apply(doneSubtask)
	if _, err := PlanDecomposition(index, subtask.ID, DecompositionOptions{}); err == nil || !strings.Contains(err.Error(), "subtask state is done") {
		t.Fatalf("done subtask error = %v", err)
	}

	active := subtask.Clone()
	entities[subtask.ID] = active
	index.Apply(active)
	child, err := domain.NewEntity(domain.KindSubtask, "Nested child", subtask.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	entities[child.ID] = child
	index.Apply(child)
	if _, err := PlanDecomposition(index, subtask.ID, DecompositionOptions{}); err == nil || !strings.Contains(err.Error(), "has active children") {
		t.Fatalf("childful subtask error = %v", err)
	}
}

func TestPlanDecompositionMixedUnicodeContent(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	task := decompositionTask(t, entities, "Улучшить интерфейс 世界", "Контекст с пояснением, который не является отдельной работой.\n\n- Обновить parser для Unicode 🚀\n- Добавить CLI подсказку\n\nДополнительный свободный текст.", now)
	index := NewIndex(entities)
	plan, err := PlanDecomposition(index, task.ID, DecompositionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Drafts) != 2 || plan.Drafts[0].Title != "Обновить parser для Unicode 🚀" || plan.Drafts[1].Title != "Добавить CLI подсказку" {
		t.Fatalf("mixed Unicode drafts = %#v", plan.Drafts)
	}
}

func TestPlanDecompositionWithDependencyCycleIsReadOnly(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	task := decompositionTask(t, entities, "Break the cycle", "- Проверить первый цикл\n- Проверить второй цикл", now)
	other := priorityTestEntity(t, entities, domain.KindTask, "Other", task.ParentID, 20, now)
	task.DependsOn = []domain.ID{other.ID}
	other.DependsOn = []domain.ID{task.ID}
	index := NewIndex(entities)
	before := index.Snapshot()
	plan, err := PlanDecomposition(index, task.ID, DecompositionOptions{})
	if err != nil || len(plan.Drafts) != 2 {
		t.Fatalf("cycle plan = %#v, %v", plan, err)
	}
	if !reflect.DeepEqual(index.Snapshot(), before) {
		t.Fatal("planning changed the cyclic index")
	}
}
