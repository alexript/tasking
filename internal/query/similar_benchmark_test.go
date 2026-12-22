package query

import (
	"fmt"
	"testing"

	"github.com/alexript/tasking/internal/domain"
)

// BenchmarkSimilarCandidates measures the ranking scan on fixtures where the
// number of allowed-kind candidates grows linearly and the rest of the project
// (epics and stories) grows alongside them. The scan must stay proportional to
// the allowed kinds only, so costs stay predictable on large projects.
func BenchmarkSimilarCandidates(b *testing.B) {
	for _, tasks := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("tasks-%d", tasks), func(b *testing.B) {
			source, index := buildSimilarityFixture(tasks)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				SimilarCandidates(index, source, SimilarOptions{})
			}
		})
	}
}

func buildSimilarityFixture(tasks int) (*domain.Entity, *Index) {
	entities := map[domain.ID]*domain.Entity{
		"EPI-0": similarEntity("EPI-0", domain.KindEpic, "Delivery epic", "", "", "", 10),
	}
	stories := 10
	for story := range stories {
		id := domain.ID(fmt.Sprintf("STO-%02d", story))
		entities[id] = similarEntity(id, domain.KindStory, fmt.Sprintf("Story %02d", story), "", "", "EPI-0", 10)
	}
	for i := range tasks {
		id := domain.ID(fmt.Sprintf("TSK-%06d", i))
		title := fmt.Sprintf("Fix locale escaping variant %d", i%7)
		entities[id] = similarEntity(id, domain.KindTask, title, "", "", domain.ID(fmt.Sprintf("STO-%02d", i%stories)), 10)
	}
	return entities["TSK-000000"], NewIndex(entities)
}
