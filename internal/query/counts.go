package query

import "github.com/alexript/tasking/internal/domain"

type Counts struct {
	Total  int                  `json:"total"`
	States map[domain.State]int `json:"states,omitempty"`
	Kinds  map[domain.Kind]int  `json:"kinds,omitempty"`
}

func CountResults(results []Result, entities map[domain.ID]*domain.Entity) Counts {
	counts := Counts{Total: len(results), States: map[domain.State]int{}, Kinds: map[domain.Kind]int{}}
	for _, result := range results {
		entity := result.Entity
		if entity == nil {
			continue
		}
		counts.States[domain.EntityState(entities, entity.ID)]++
		counts.Kinds[entity.Kind]++
	}
	return counts
}
