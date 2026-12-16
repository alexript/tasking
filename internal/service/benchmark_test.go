package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
)

func BenchmarkIndexBuild(b *testing.B) {
	entities := benchmarkEntities(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		query.NewIndex(entities)
	}
}

func BenchmarkIndexApply(b *testing.B) {
	entities := benchmarkEntities(1000)
	index := query.NewIndex(entities)
	entity := entities[domain.ID(fmt.Sprintf("TSK-%09d", 500))]
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		entity.Title = fmt.Sprintf("Task %d", i)
		index.Apply(entity)
	}
}

func BenchmarkFuzzySearch(b *testing.B) {
	entities := benchmarkEntities(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		query.Fuzzy(entities, "task 900")
	}
}

func BenchmarkServiceSearch(b *testing.B) {
	entities := benchmarkEntities(1000)
	service := &Service{
		project: &storage.Project{Entities: entities},
		index:   query.NewIndex(entities),
	}
	input := SearchInput{
		Pattern: "task 900",
		Filter:  query.Filter{Kinds: []domain.Kind{domain.KindTask}},
		Sort:    query.SortSpec{Field: query.SortRelevance},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.Search(input)
	}
}

func BenchmarkPickWork(b *testing.B) {
	entities := benchmarkEntities(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := PickWork(entities, PickWorkInput{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkProjectLoad(b *testing.B) {
	root := b.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		b.Fatal(err)
	}
	now := time.Now()
	for i := 0; i < 200; i++ {
		entity, _ := domain.NewEntity(domain.KindEpic, fmt.Sprintf("Epic %d", i), "", now)
		if _, err := storage.WriteEntityAtomic(root, entity, nil); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := storage.LoadProject(root); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkEntities(count int) map[domain.ID]*domain.Entity {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	story, _ := domain.NewEntity(domain.KindStory, "Story", epic.ID, now)
	entities := map[domain.ID]*domain.Entity{epic.ID: epic, story.ID: story}
	var previous domain.ID
	for i := 0; i < count; i++ {
		id := domain.ID(fmt.Sprintf("TSK-%09d", i))
		entity := &domain.Entity{
			ID: id, Kind: domain.KindTask, Title: fmt.Sprintf("Task %d fuzzy title", i),
			Description: "Benchmark project entity description", Priority: int64(i % 100),
			ParentID: story.ID, CreatedAt: now.Add(time.Duration(i) * time.Second), UpdatedAt: now,
		}
		if previous != "" && i%2 == 0 {
			entity.DependsOn = []domain.ID{previous}
		}
		entities[id] = entity
		previous = id
	}
	return entities
}
