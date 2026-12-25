package query

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/domain"
	"github.com/sahilm/fuzzy"
)

type MatchField string

const exactIDScore = 1_000_000_000

const (
	MatchID          MatchField = "id"
	MatchTitle       MatchField = "title"
	MatchDescription MatchField = "description"
)

type Result struct {
	Entity     *domain.Entity
	Score      int
	Highlights map[MatchField][]int
}

type entityFieldSource struct {
	entities map[domain.ID]*domain.Entity
	ids      []domain.ID
	field    MatchField
}

func (s entityFieldSource) Len() int { return len(s.ids) }

func (s entityFieldSource) String(index int) string {
	entity := s.entities[s.ids[index]]
	switch s.field {
	case MatchID:
		return string(entity.ID)
	case MatchTitle:
		return entity.Title
	case MatchDescription:
		return entity.Description
	default:
		return ""
	}
}

func Fuzzy(entities map[domain.ID]*domain.Entity, pattern string) []Result {
	pattern = normalizePattern(pattern)
	ids := make([]domain.ID, 0, len(entities))
	for id := range entities {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	if pattern == "" {
		results := make([]Result, 0, len(ids))
		for _, id := range ids {
			results = append(results, Result{Entity: entities[id].Clone(), Highlights: map[MatchField][]int{}})
		}
		return results
	}

	matches := map[domain.ID]Result{}
	for _, field := range []MatchField{MatchID, MatchTitle, MatchDescription} {
		source := entityFieldSource{entities: entities, ids: ids, field: field}
		for _, match := range fuzzy.FindFrom(pattern, source) {
			id := ids[match.Index]
			score := weightedScore(field, normalizedScore(match))
			if score >= exactIDScore {
				score = exactIDScore - 1
			}
			result, exists := matches[id]
			if !exists {
				result = Result{Entity: entities[id].Clone(), Highlights: map[MatchField][]int{}}
			}
			if score >= result.Score {
				result.Score = score
			}
			result.Highlights[field] = runeIndexes(match.Str, match.MatchedIndexes)
			matches[id] = result
		}
	}
	for id, entity := range entities {
		if strings.EqualFold(string(id), pattern) {
			result := matches[id]
			result.Entity = entity.Clone()
			result.Score = exactIDScore
			if result.Highlights == nil {
				result.Highlights = map[MatchField][]int{}
			}
			result.Highlights[MatchID] = allIndexes(string(id))
			matches[id] = result
		}
	}
	results := make([]Result, 0, len(matches))
	for _, result := range matches {
		results = append(results, result)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return results[i].Entity.ID < results[j].Entity.ID
	})
	return results
}

func normalizedScore(match fuzzy.Match) int {
	return match.Score + len(match.Str) - utf8.RuneCountInString(match.Str)
}

func runeIndexes(value string, byteIndexes []int) []int {
	positions := map[int]int{}
	runeIndex := 0
	for byteIndex := range value {
		positions[byteIndex] = runeIndex
		runeIndex++
	}
	indexes := make([]int, 0, len(byteIndexes))
	for _, byteIndex := range byteIndexes {
		if runeIndex, exists := positions[byteIndex]; exists {
			indexes = append(indexes, runeIndex)
		}
	}
	return indexes
}

func normalizePattern(pattern string) string {
	if strings.Trim(pattern, "*") == "" {
		return ""
	}
	return strings.ReplaceAll(pattern, "*", "")
}

func weightedScore(field MatchField, score int) int {
	switch field {
	case MatchTitle:
		return 300_000 + score*3
	case MatchID:
		return 200_000 + score*2
	case MatchDescription:
		return 100_000 + score
	default:
		return score
	}
}

func allIndexes(value string) []int {
	indexes := make([]int, 0, len([]rune(value)))
	for index := range []rune(value) {
		indexes = append(indexes, index)
	}
	return indexes
}
