package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

// The hot-path benchmarks measure the cost of one tree-selection step and its
// components on a project-sized fixture, so the navigation optimization work
// has a stable baseline to compare against. Refresh and renderMarkdown have a
// cached and an uncached variant: the cached ones measure the steady-state
// path, the uncached ones the full rebuild.

const (
	benchmarkEpics          = 10
	benchmarkStoriesPerEpic = 5
)

// benchmarkDescription keeps the markdown rendering part of Select realistic:
// headings, inline markup, a list and a fenced code block exercise goldmark,
// chroma and the ANSI normalization on every call.
var benchmarkDescription = strings.Join([]string{
	"## Context",
	"",
	strings.Repeat("Lorem **ipsum** dolor `sit` amet, consectetur adipiscing elit, sed do eiusmod tempor.\n", 6),
	"- first item with `code` span",
	"- second **bold** item",
	"- third item with a [link](https://example.com)",
	"",
	"```go",
	"func main() {",
	"\tfmt.Println(\"tasking\")",
	"}",
	"```",
	"",
}, "\n")

type benchmarkFixture struct {
	app      *App
	sampleID domain.ID
}

func newBenchmarkApp(b *testing.B, tasksPerStory int) benchmarkFixture {
	b.Helper()
	stateDir := b.TempDir()
	root := b.TempDir()
	setenvForBenchmark(b, "XDG_STATE_HOME", stateDir)
	setenvForBenchmark(b, "XDG_CONFIG_HOME", filepath.Join(root, "xdg-user"))
	setenvForBenchmark(b, "XDG_CONFIG_DIRS", filepath.Join(root, "xdg-system"))
	if _, err := storage.Initialize(root); err != nil {
		b.Fatal(err)
	}
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	done := now.Add(time.Hour)
	write := func(entity *domain.Entity) {
		if err := entity.Validate(); err != nil {
			b.Fatal(err)
		}
		if _, err := storage.WriteEntityAtomic(root, entity, nil); err != nil {
			b.Fatal(err)
		}
	}
	var tasks []*domain.Entity
	var previousStoryLast domain.ID
	for epicIndex := 0; epicIndex < benchmarkEpics; epicIndex++ {
		epic, err := domain.NewEntity(domain.KindEpic, fmt.Sprintf("Epic %d", epicIndex), "", now)
		if err != nil {
			b.Fatal(err)
		}
		write(epic)
		for storyIndex := 0; storyIndex < benchmarkStoriesPerEpic; storyIndex++ {
			story, err := domain.NewEntity(domain.KindStory, fmt.Sprintf("Story %d.%d", epicIndex, storyIndex), epic.ID, now)
			if err != nil {
				b.Fatal(err)
			}
			write(story)
			var previousTask domain.ID
			for taskIndex := 0; taskIndex < tasksPerStory; taskIndex++ {
				task, err := domain.NewEntity(domain.KindTask, fmt.Sprintf("Task %d.%d.%d", epicIndex, storyIndex, taskIndex), story.ID, now)
				if err != nil {
					b.Fatal(err)
				}
				task.Priority = int64(taskIndex % 100)
				task.Description = benchmarkDescription
				if previousTask != "" {
					task.DependsOn = []domain.ID{previousTask}
				}
				if taskIndex > 0 && previousStoryLast != "" && taskIndex%3 == 0 {
					task.DependsOn = append(task.DependsOn, previousStoryLast)
				}
				if previousTask != "" && taskIndex%7 == 0 {
					task.RelatedTo = []domain.ID{previousTask}
				}
				write(task)
				subtask, err := domain.NewEntity(domain.KindSubtask, fmt.Sprintf("Subtask %d.%d.%d", epicIndex, storyIndex, taskIndex), task.ID, now)
				if err != nil {
					b.Fatal(err)
				}
				if taskIndex%4 == 3 {
					subtask.CompletedAt = &done
					subtask.Result = "Fixture result paragraph."
				}
				write(subtask)
				if taskIndex%2 == 1 {
					bug, err := domain.NewEntity(domain.KindBug, fmt.Sprintf("Bug %d.%d.%d", epicIndex, storyIndex, taskIndex), task.ID, now)
					if err != nil {
						b.Fatal(err)
					}
					if taskIndex%6 == 5 {
						bug.CompletedAt = &done
					}
					write(bug)
				}
				previousTask = task.ID
				tasks = append(tasks, task)
			}
			previousStoryLast = previousTask
		}
	}
	sample := tasks[len(tasks)/2]
	entityService, err := service.Open(root)
	if err != nil {
		b.Fatal(err)
	}
	app := New(entityService)
	app.Select(sample.ID)
	b.Cleanup(app.flushSession)
	return benchmarkFixture{app: app, sampleID: sample.ID}
}

func setenvForBenchmark(b *testing.B, key, value string) {
	b.Helper()
	previous, had := os.LookupEnv(key)
	os.Setenv(key, value)
	b.Cleanup(func() {
		if had {
			os.Setenv(key, previous)
		} else {
			os.Unsetenv(key)
		}
	})
}

func BenchmarkAppSelect(b *testing.B) {
	fixture := newBenchmarkApp(b, 4)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fixture.app.Select(fixture.sampleID)
	}
}

func BenchmarkAppSelectScaling(b *testing.B) {
	for _, tasksPerStory := range []int{1, 2, 4, 8} {
		b.Run(fmt.Sprintf("tasks=%d", benchmarkEpics*benchmarkStoriesPerEpic*tasksPerStory), func(b *testing.B) {
			fixture := newBenchmarkApp(b, tasksPerStory)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				fixture.app.Select(fixture.sampleID)
			}
		})
	}
}

func BenchmarkAppRefresh(b *testing.B) {
	fixture := newBenchmarkApp(b, 4)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fixture.app.Refresh()
	}
}

// BenchmarkAppRefreshRebuild forces the full tree rebuild on every iteration
// by dropping the tree cache first.
func BenchmarkAppRefreshRebuild(b *testing.B) {
	fixture := newBenchmarkApp(b, 4)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fixture.app.treeCache = nil
		fixture.app.Refresh()
	}
}

func BenchmarkServiceEntities(b *testing.B) {
	fixture := newBenchmarkApp(b, 4)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = fixture.app.Service.Entities()
	}
}

// BenchmarkRenderMarkdown measures the steady-state path: the same content is
// rendered repeatedly, which hits the Markdown cache.
func BenchmarkRenderMarkdown(b *testing.B) {
	fixture := newBenchmarkApp(b, 4)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = renderMarkdown(benchmarkDescription, 60, fixture.app.ColorTheme)
	}
}

// BenchmarkRenderMarkdownUncached measures the cache-miss path, which still
// reuses the pooled glamour renderer.
func BenchmarkRenderMarkdownUncached(b *testing.B) {
	fixture := newBenchmarkApp(b, 4)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = renderMarkdownUncached(benchmarkDescription, 60, fixture.app.ColorTheme)
	}
}

func BenchmarkDomainEntityState(b *testing.B) {
	fixture := newBenchmarkApp(b, 4)
	entities := fixture.app.Service.Entities()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = domain.EntityState(entities, fixture.sampleID)
	}
}

func BenchmarkDomainBlocks(b *testing.B) {
	fixture := newBenchmarkApp(b, 4)
	entities := fixture.app.Service.Entities()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = domain.Blocks(entities, fixture.sampleID)
	}
}
