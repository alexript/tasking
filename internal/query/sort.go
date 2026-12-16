package query

import (
	"fmt"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
)

type SortField string

const (
	SortRelevance    SortField = "relevance"
	SortPriority     SortField = "priority"
	SortTitle        SortField = "title"
	SortID           SortField = "id"
	SortCreated      SortField = "created"
	SortUpdated      SortField = "updated"
	SortDependencies SortField = "dependencies"
)

type SortSpec struct {
	Field      SortField
	Descending bool
}

type GroupField string

const (
	GroupNone     GroupField = "none"
	GroupParent   GroupField = "parent"
	GroupKind     GroupField = "kind"
	GroupState    GroupField = "state"
	GroupPriority GroupField = "priority"
)

type PriorityBand struct {
	Label string
	Min   int64
	Max   int64
}

type GroupOptions struct {
	Field         GroupField
	PriorityBands []PriorityBand
}

type Group struct {
	Key     string
	Results []Result
}

func SortResults(results []Result, entities map[domain.ID]*domain.Entity, spec SortSpec) []Result {
	sorted := append([]Result(nil), results...)
	sort.SliceStable(sorted, func(i, j int) bool {
		left, right := sorted[i], sorted[j]
		comparison := compareResults(left, right, entities, spec.Field)
		if spec.Descending {
			comparison = -comparison
		}
		if comparison != 0 {
			return comparison < 0
		}
		return left.Entity.ID < right.Entity.ID
	})
	return sorted
}

func GroupResults(results []Result, entities map[domain.ID]*domain.Entity, options GroupOptions) []Group {
	if options.Field == GroupNone || options.Field == "" {
		return []Group{{Results: append([]Result(nil), results...)}}
	}
	groups := map[string][]Result{}
	order := map[string]int{}
	for _, result := range results {
		key, rank := groupKey(result.Entity, entities, options)
		groups[key] = append(groups[key], result)
		order[key] = rank
	}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if options.Field == GroupPriority && order[keys[i]] != order[keys[j]] {
			return order[keys[i]] < order[keys[j]]
		}
		return keys[i] < keys[j]
	})
	result := make([]Group, 0, len(keys))
	for _, key := range keys {
		result = append(result, Group{Key: key, Results: groups[key]})
	}
	return result
}

func DefaultPriorityBands() []PriorityBand {
	return []PriorityBand{
		{Label: "critical", Min: 0, Max: 0},
		{Label: "high", Min: 1, Max: 10},
		{Label: "normal", Min: 11, Max: 100},
		{Label: "low", Min: 101, Max: 1000},
		{Label: "backlog", Min: 1001, Max: domain.DefaultPriority},
	}
}

func compareResults(left, right Result, entities map[domain.ID]*domain.Entity, field SortField) int {
	switch field {
	case SortRelevance:
		if left.Score > right.Score {
			return -1
		}
		if left.Score < right.Score {
			return 1
		}
	case SortPriority:
		return compareInt64(left.Entity.Priority, right.Entity.Priority)
	case SortTitle:
		return strings.Compare(strings.ToLower(left.Entity.Title), strings.ToLower(right.Entity.Title))
	case SortCreated:
		return left.Entity.CreatedAt.Compare(right.Entity.CreatedAt)
	case SortUpdated:
		return left.Entity.UpdatedAt.Compare(right.Entity.UpdatedAt)
	case SortDependencies:
		leftBlocked := len(domain.BlockedDependencies(entities, left.Entity.ID))
		rightBlocked := len(domain.BlockedDependencies(entities, right.Entity.ID))
		return compareInt64(int64(leftBlocked), int64(rightBlocked))
	case SortID:
		return strings.Compare(string(left.Entity.ID), string(right.Entity.ID))
	}
	return 0
}

func compareInt64(left, right int64) int {
	if left < right {
		return -1
	}
	if left > right {
		return 1
	}
	return 0
}

func groupKey(entity *domain.Entity, entities map[domain.ID]*domain.Entity, options GroupOptions) (string, int) {
	switch options.Field {
	case GroupParent:
		if entity.ParentID == "" {
			return "(root)", 0
		}
		return string(entity.ParentID), 0
	case GroupKind:
		return string(entity.Kind), 0
	case GroupState:
		return string(domain.EntityState(entities, entity.ID)), 0
	case GroupPriority:
		bands := options.PriorityBands
		if len(bands) == 0 {
			bands = DefaultPriorityBands()
		}
		for index, band := range bands {
			if entity.Priority >= band.Min && entity.Priority <= band.Max {
				return band.Label, index
			}
		}
		return fmt.Sprintf("other (%d)", entity.Priority), len(bands)
	default:
		return "", 0
	}
}
