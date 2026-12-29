package query

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

var statesFixtureNow = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

// TestIndexDerivedStatesMatchDomain drives a randomized sequence of domain
// mutations through the incremental index and, after every step, compares the
// cached state, done, hidden, and reverse-dependency verdicts against direct
// domain computations over the same entity map.
func TestIndexDerivedStatesMatchDomain(t *testing.T) {
	random := rand.New(rand.NewSource(20261229))
	entities := map[domain.ID]*domain.Entity{}
	index := NewIndex(entities)
	assertDerivedStatesMatchDomain(t, entities, index)

	counter := 0
	newEntity := func(kind domain.Kind, parent domain.ID) *domain.Entity {
		counter++
		id := domain.ID(fmt.Sprintf("%s-%09d", kind.Prefix(), counter))
		entity := &domain.Entity{
			ID: id, Kind: kind, Title: fmt.Sprintf("Entity %d", counter),
			Priority: int64(random.Intn(500)), ParentID: parent,
			CreatedAt: statesFixtureNow, UpdatedAt: statesFixtureNow,
		}
		entities[id] = entity
		index.Apply(entity)
		return entity
	}

	roots := make([]*domain.Entity, 0, 3)
	for range 3 {
		roots = append(roots, newEntity(domain.KindEpic, ""))
	}
	stories := make([]*domain.Entity, 0, 6)
	for _, root := range roots {
		for range 2 {
			stories = append(stories, newEntity(domain.KindStory, root.ID))
		}
	}
	leaves := make([]*domain.Entity, 0, 12)
	for _, story := range stories {
		for range 2 {
			leaves = append(leaves, newEntity(domain.KindTask, story.ID))
		}
	}
	for _, task := range leaves[:6] {
		leaves = append(leaves, newEntity(domain.KindSubtask, task.ID))
	}
	leaves = append(leaves, newEntity(domain.KindBug, leaves[1].ID))
	leaves = append(leaves, newEntity(domain.KindBug, leaves[3].ID))
	assertDerivedStatesMatchDomain(t, entities, index)

	dependable := make([]*domain.Entity, 0, len(leaves))
	for _, entity := range leaves {
		if entity.Kind.CanHaveDependencies() {
			dependable = append(dependable, entity)
		}
	}

	for step := range 120 {
		entity := leaves[random.Intn(len(leaves))]
		mutated := entity.Clone()
		switch random.Intn(7) {
		case 0:
			if err := domain.Complete(entities, mutated.ID, statesFixtureNow.Add(time.Duration(step)*time.Minute)); err == nil {
				*entity = *mutated
			}
		case 1:
			if _, err := domain.Reopen(entities, mutated.ID, statesFixtureNow.Add(time.Duration(step)*time.Minute)); err == nil {
				*entity = *mutated
			}
		case 2:
			mutated.SoftDelete(statesFixtureNow.Add(time.Duration(step) * time.Minute))
			*entity = *mutated
		case 3:
			mutated.Restore(statesFixtureNow.Add(time.Duration(step) * time.Minute))
			*entity = *mutated
		case 4:
			parent := leaves[random.Intn(len(leaves))]
			if parent.ID != entity.ID {
				mutated.ParentID = parent.ID
				if err := domain.ValidateParentAvailability(entities, parent.ID); err == nil {
					*entity = *mutated
				}
			}
		case 5:
			if entity.Kind.CanHaveDependencies() && len(dependable) > 1 {
				dependencies := []domain.ID{}
				for _, candidate := range dependable {
					if candidate.ID != entity.ID && random.Intn(4) == 0 {
						dependencies = append(dependencies, candidate.ID)
					}
				}
				if _, err := domain.SetDependencies(entities, entity.ID, dependencies, statesFixtureNow); err == nil {
					*entity = *mutated
				}
			}
		case 6:
			if entity.CompletedAt != nil || entity.ReopenedAt != nil {
				mutated.ReopenedAt = nil
				mutated.CompletedAt = nil
				*entity = *mutated
			}
		}
		index.Apply(entity)
		assertDerivedStatesMatchDomain(t, entities, index)
		assertMatchesRebuild(t, index)
	}

	for _, entity := range leaves {
		index.Remove(entity.ID)
		delete(entities, entity.ID)
		assertDerivedStatesMatchDomain(t, entities, index)
	}
}

// TestIndexDependencyCycleMatchesDomain pins the derived caches on a
// dependency cycle, which the domain layer resolves without recursion over
// dependencies.
func TestIndexDependencyCycleMatchesDomain(t *testing.T) {
	first := &domain.Entity{ID: "TSK-000000001", Kind: domain.KindTask, Title: "First", CreatedAt: statesFixtureNow, UpdatedAt: statesFixtureNow}
	second := &domain.Entity{ID: "TSK-000000002", Kind: domain.KindTask, Title: "Second", CreatedAt: statesFixtureNow, UpdatedAt: statesFixtureNow}
	entities := map[domain.ID]*domain.Entity{first.ID: first, second.ID: second}
	index := NewIndex(entities)
	assertDerivedStatesMatchDomain(t, entities, index)

	first.DependsOn = []domain.ID{second.ID}
	second.DependsOn = []domain.ID{first.ID}
	index.Apply(first)
	index.Apply(second)
	assertDerivedStatesMatchDomain(t, entities, index)

	completed := second.Clone()
	completed.CompletedAt = &statesFixtureNow
	*second = *completed
	index.Apply(second)
	assertDerivedStatesMatchDomain(t, entities, index)
	if got := index.State(first.ID); got != domain.StateReady {
		t.Fatalf("state of %s = %s, want ready after unblocking", first.ID, got)
	}
}

// TestIndexReopenRuleMatchesDomain exercises the reopen rule: a reopened
// container with all children done counts as done only when a child completed
// after the reopen timestamp.
func TestIndexReopenRuleMatchesDomain(t *testing.T) {
	parent := &domain.Entity{ID: "TSK-000000001", Kind: domain.KindTask, Title: "Parent", CreatedAt: statesFixtureNow, UpdatedAt: statesFixtureNow}
	first := &domain.Entity{ID: "SUB-000000002", Kind: domain.KindSubtask, Title: "First", ParentID: parent.ID, CreatedAt: statesFixtureNow, UpdatedAt: statesFixtureNow}
	second := &domain.Entity{ID: "SUB-000000003", Kind: domain.KindSubtask, Title: "Second", ParentID: parent.ID, CreatedAt: statesFixtureNow, UpdatedAt: statesFixtureNow}
	entities := map[domain.ID]*domain.Entity{parent.ID: parent, first.ID: first, second.ID: second}
	index := NewIndex(entities)

	early := statesFixtureNow.Add(time.Hour)
	late := statesFixtureNow.Add(3 * time.Hour)
	reopened := statesFixtureNow.Add(2 * time.Hour)
	completedFirst := first.Clone()
	completedFirst.CompletedAt = &early
	*first = *completedFirst
	index.Apply(first)
	completedSecond := second.Clone()
	completedSecond.CompletedAt = &late
	*second = *completedSecond
	index.Apply(second)
	reopenedParent := parent.Clone()
	reopenedParent.ReopenedAt = &reopened
	*parent = *reopenedParent
	index.Apply(parent)
	assertDerivedStatesMatchDomain(t, entities, index)
	if !index.IsDone(parent.ID) {
		t.Fatal("parent must be done when a child completed after ReopenedAt")
	}

	stale := parent.Clone()
	stale.ReopenedAt = &late
	*parent = *stale
	index.Apply(parent)
	assertDerivedStatesMatchDomain(t, entities, index)
	if index.IsDone(parent.ID) {
		t.Fatal("parent must not be done when every child completed before ReopenedAt")
	}

	closed := parent.Clone()
	closed.CompletedAt = &late
	closed.ReopenedAt = nil
	*parent = *closed
	index.Apply(parent)
	assertDerivedStatesMatchDomain(t, entities, index)
	if !index.IsDone(parent.ID) {
		t.Fatal("explicitly completed parent must stay done")
	}
}

func TestIndexHiddenDeletionMatchesDomain(t *testing.T) {
	epic := &domain.Entity{ID: "EPI-000000001", Kind: domain.KindEpic, Title: "Epic", CreatedAt: statesFixtureNow, UpdatedAt: statesFixtureNow}
	story := &domain.Entity{ID: "STO-000000002", Kind: domain.KindStory, Title: "Story", ParentID: epic.ID, CreatedAt: statesFixtureNow, UpdatedAt: statesFixtureNow}
	task := &domain.Entity{ID: "TSK-000000003", Kind: domain.KindTask, Title: "Task", ParentID: story.ID, CreatedAt: statesFixtureNow, UpdatedAt: statesFixtureNow}
	entities := map[domain.ID]*domain.Entity{epic.ID: epic, story.ID: story, task.ID: task}
	index := NewIndex(entities)
	assertDerivedStatesMatchDomain(t, entities, index)

	deleted := epic.Clone()
	deleted.SoftDelete(statesFixtureNow)
	*epic = *deleted
	index.Apply(epic)
	assertDerivedStatesMatchDomain(t, entities, index)
	if !index.IsHidden(task.ID) || index.State(task.ID) != domain.StateDeleted {
		t.Fatalf("descendant of deleted epic must be hidden: hidden=%v state=%s", index.IsHidden(task.ID), index.State(task.ID))
	}

	restored := epic.Clone()
	restored.Restore(statesFixtureNow)
	*epic = *restored
	index.Apply(epic)
	assertDerivedStatesMatchDomain(t, entities, index)
	if index.IsHidden(task.ID) {
		t.Fatal("descendant of restored epic must not be hidden")
	}
}

func assertDerivedStatesMatchDomain(t *testing.T, entities map[domain.ID]*domain.Entity, index *Index) {
	t.Helper()
	for id := range entities {
		if want, got := domain.EntityState(entities, id), index.State(id); want != got {
			t.Fatalf("state of %s = %s, want %s", id, got, want)
		}
		if want, got := domain.IsDone(entities, id), index.IsDone(id); want != got {
			t.Fatalf("done of %s = %v, want %v", id, got, want)
		}
		if want, got := domain.IsHidden(id, entities), index.IsHidden(id); want != got {
			t.Fatalf("hidden of %s = %v, want %v", id, got, want)
		}
		if want, got := domain.Blocks(entities, id), index.BlockedBy(id); len(want) != len(got) {
			t.Fatalf("blocks of %s = %#v, want %#v", id, got, want)
		}
	}
	// also a few missing ids
	missing := domain.ID("TSK-999999999")
	if got := index.State(missing); got != domain.StateDeleted {
		t.Fatalf("state of missing entity = %s, want deleted", got)
	}
	if index.IsDone(missing) || index.IsHidden(missing) {
		t.Fatal("missing entity must report done=false and hidden=false")
	}
	if got := index.BlockedBy(missing); len(got) != 0 {
		t.Fatalf("blocks of missing entity = %#v, want empty", got)
	}
}
