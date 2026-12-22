package query

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestEntityPriorityMetrics(t *testing.T) {
	entities := map[domain.ID]*domain.Entity{}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 40, now)
	target := priorityTestEntity(t, entities, domain.KindTask, "Target", story.ID, 20, now)
	priorityTestEntity(t, entities, domain.KindTask, "Other", story.ID, 10, now)
	direct := priorityTestEntity(t, entities, domain.KindTask, "Direct", story.ID, 30, now)
	direct.DependsOn = []domain.ID{target.ID}
	transitive := priorityTestEntity(t, entities, domain.KindTask, "Transitive", story.ID, 40, now)
	transitive.DependsOn = []domain.ID{direct.ID}
	otherEpic := priorityTestEntity(t, entities, domain.KindEpic, "Other epic", "", 60, now)
	otherStory := priorityTestEntity(t, entities, domain.KindStory, "Other story", otherEpic.ID, 50, now)
	priorityTestEntity(t, entities, domain.KindTask, "Outside", otherStory.ID, 5, now)

	index := NewIndex(entities)
	metrics, err := EntityPriorityMetrics(index, target.ID, PriorityMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if metrics.Priority != 20 || metrics.State != domain.StateReady || metrics.Depth != 2 || !metrics.DepthKnown {
		t.Fatalf("basic metrics = %#v", metrics)
	}
	assertPriorityPosition(t, "sibling", metrics.Sibling, 2, 4)
	assertPriorityPosition(t, "branch", metrics.Branch, 2, 6)
	assertPriorityPosition(t, "project", metrics.Project, 3, 9)
	assertPriorityPosition(t, "pick work", metrics.PickWork, 3, 3)
	if metrics.DirectUnblockImpact != 1 || metrics.TransitiveUnblockImpact != 2 {
		t.Fatalf("unblock impact = direct %d, transitive %d", metrics.DirectUnblockImpact, metrics.TransitiveUnblockImpact)
	}
	if len(metrics.Issues) != 0 {
		t.Fatalf("issues = %#v", metrics.Issues)
	}
	repeated, err := EntityPriorityMetrics(index, target.ID, PriorityMetricsOptions{})
	if err != nil || !reflect.DeepEqual(metrics, repeated) {
		t.Fatalf("repeated metrics = %#v, error = %v", repeated, err)
	}
	if _, err := EntityPriorityMetrics(index, "TSK-01JEXAMPLE0000000000000", PriorityMetricsOptions{}); !errors.Is(err, domain.ErrEntityNotFound) {
		t.Fatalf("unknown entity error = %v", err)
	}
}

func TestEntityPriorityMetricsExcludeDoneAndDeletedByDefault(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	epic := priorityTestEntity(t, entities, domain.KindEpic, "Epic", "", 50, now)
	story := priorityTestEntity(t, entities, domain.KindStory, "Story", epic.ID, 40, now)
	target := priorityTestEntity(t, entities, domain.KindTask, "Target", story.ID, 20, now)
	priorityTestEntity(t, entities, domain.KindTask, "Active", story.ID, 10, now)
	index := NewIndex(entities)

	target.CompletedAt = &now
	index.Apply(target)
	metrics, err := EntityPriorityMetrics(index, target.ID, PriorityMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if metrics.State != domain.StateDone || metrics.Sibling != nil || metrics.Branch != nil || metrics.Project != nil || metrics.PickWork != nil {
		t.Fatalf("done metrics = %#v", metrics)
	}
	included, err := EntityPriorityMetrics(index, target.ID, PriorityMetricsOptions{IncludeDone: true})
	if err != nil {
		t.Fatal(err)
	}
	assertPriorityPosition(t, "included done project", included.Project, 2, 4)

	target.CompletedAt = nil
	target.DeletedAt = &now
	index.Apply(target)
	metrics, err = EntityPriorityMetrics(index, target.ID, PriorityMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if metrics.State != domain.StateDeleted || metrics.Project != nil {
		t.Fatalf("deleted metrics = %#v", metrics)
	}
	included, err = EntityPriorityMetrics(index, target.ID, PriorityMetricsOptions{IncludeDeleted: true})
	if err != nil {
		t.Fatal(err)
	}
	assertPriorityPosition(t, "included deleted project", included.Project, 2, 4)
}

func TestEntityPriorityMetricsReportIncompleteAncestry(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	entities := map[domain.ID]*domain.Entity{}
	missingID := domain.ID("STO-01JEXAMPLE0000000000000")
	target := priorityTestEntity(t, entities, domain.KindTask, "Target", missingID, 20, now)
	index := NewIndex(entities)
	metrics, err := EntityPriorityMetrics(index, target.ID, PriorityMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if metrics.DepthKnown || metrics.Depth != -1 || metrics.Branch != nil || metrics.Project == nil || len(metrics.Issues) != 1 || !strings.Contains(metrics.Issues[0], "missing") {
		t.Fatalf("missing parent metrics = %#v", metrics)
	}

	story := priorityTestEntity(t, entities, domain.KindStory, "Story", target.ID, 10, now)
	target.ParentID = story.ID
	index = NewIndex(entities)
	metrics, err = EntityPriorityMetrics(index, target.ID, PriorityMetricsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if metrics.DepthKnown || metrics.Branch != nil || len(metrics.Issues) != 1 || !strings.Contains(metrics.Issues[0], "cycle") {
		t.Fatalf("cycle metrics = %#v", metrics)
	}
}

func priorityTestEntity(t *testing.T, entities map[domain.ID]*domain.Entity, kind domain.Kind, title string, parent domain.ID, priority int64, now time.Time) *domain.Entity {
	t.Helper()
	entity, err := domain.NewEntity(kind, title, parent, now)
	if err != nil {
		t.Fatal(err)
	}
	entity.Priority = priority
	entities[entity.ID] = entity
	return entity
}

func assertPriorityPosition(t *testing.T, name string, actual *PriorityPosition, position, total int) {
	t.Helper()
	if actual == nil || actual.Position != position || actual.Total != total {
		t.Fatalf("%s position = %#v, want %d/%d", name, actual, position, total)
	}
}
