package query

import (
	"fmt"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
)

const (
	DefaultParentCandidateLimit = 10

	ParentCandidateWeightTitle       = SimilarityWeightTitle
	ParentCandidateWeightDescription = SimilarityWeightDescription
	ParentCandidateWeightKind        = SimilarityWeightKind
	ParentCandidateWeightAncestry    = 0.25
)

type ParentCandidateOptions struct {
	Limit      int
	MinScore   float64
	AncestorID domain.ID
}

type ParentCandidate struct {
	Entity    *domain.Entity
	Ancestors []*domain.Entity
	Score     float64
	Factors   []SimilarityFactor
}

// EffectiveParentCandidateOptions returns the options ParentCandidates applies
// after filling unset fields and clamping values, so callers can report the
// applied defaults.
func EffectiveParentCandidateOptions(options ParentCandidateOptions) ParentCandidateOptions {
	limit := options.Limit
	if limit <= 0 {
		limit = DefaultParentCandidateLimit
	}
	minScore := options.MinScore
	if minScore < 0 {
		minScore = 0
	}
	if minScore > 1 {
		minScore = 1
	}
	return ParentCandidateOptions{Limit: limit, MinScore: minScore, AncestorID: options.AncestorID}
}

// ExpectedParentKind returns the only kind that can directly parent the given
// draft kind: stories host tasks and tasks host bugs. Epics and stories are
// never returned as direct candidates for other kinds.
func ExpectedParentKind(kind domain.Kind) (domain.Kind, error) {
	switch kind {
	case domain.KindTask:
		return domain.KindStory, nil
	case domain.KindBug:
		return domain.KindTask, nil
	default:
		return "", fmt.Errorf("unsupported draft kind %q; only task and bug drafts can be matched to a parent", kind)
	}
}

func ParentCandidates(index *Index, kind domain.Kind, title, description string, options ParentCandidateOptions) ([]ParentCandidate, error) {
	expected, err := ExpectedParentKind(kind)
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, fmt.Errorf("draft title is required")
	}
	effective := EffectiveParentCandidateOptions(options)
	if effective.AncestorID != "" {
		if _, ok := index.Entity(effective.AncestorID); !ok {
			return []ParentCandidate{}, nil
		}
	}
	done := index.ByState[domain.StateDone]
	candidates := []ParentCandidate{}
	for id := range index.ByKind[expected] {
		entity := index.ByID[id]
		if entity.DeletedAt != nil {
			continue
		}
		if _, isDone := done[id]; isDone {
			continue
		}
		if effective.AncestorID != "" && !indexIsDescendantOf(index, entity, effective.AncestorID) {
			continue
		}
		ancestors := parentAncestors(index, entity)
		factors := parentCandidateFactors(index, expected, title, description, ancestors, entity)
		score := clampParentCandidateScore(factors)
		if score < effective.MinScore {
			continue
		}
		candidates = append(candidates, ParentCandidate{
			Entity:    entity,
			Ancestors: ancestors,
			Score:     score,
			Factors:   factors,
		})
	}
	sort.Slice(candidates, func(left, right int) bool {
		if candidates[left].Score != candidates[right].Score {
			return candidates[left].Score > candidates[right].Score
		}
		if candidates[left].Entity.Priority != candidates[right].Entity.Priority {
			return candidates[left].Entity.Priority < candidates[right].Entity.Priority
		}
		if !candidates[left].Entity.CreatedAt.Equal(candidates[right].Entity.CreatedAt) {
			return candidates[left].Entity.CreatedAt.Before(candidates[right].Entity.CreatedAt)
		}
		return candidates[left].Entity.ID < candidates[right].Entity.ID
	})
	if len(candidates) > effective.Limit {
		candidates = candidates[:effective.Limit]
	}
	return candidates, nil
}

func parentCandidateFactors(index *Index, expected domain.Kind, title, description string, ancestors []*domain.Entity, entity *domain.Entity) []SimilarityFactor {
	branchTitles := make([]string, 0, len(ancestors))
	for _, ancestor := range ancestors {
		branchTitles = append(branchTitles, ancestor.Title)
	}
	return []SimilarityFactor{
		similarityFactorWithCorpus("title", ParentCandidateWeightTitle, title, entity.Title, index.corpus),
		similarityFactorWithCorpus("description", ParentCandidateWeightDescription, description, entity.Description, index.corpus),
		similarityKindFactor(expected, entity.Kind),
		similarityFactor("ancestry", ParentCandidateWeightAncestry,
			strings.Join([]string{title, description}, "\n"), strings.Join(branchTitles, "\n")),
	}
}

func clampParentCandidateScore(factors []SimilarityFactor) float64 {
	score := 0.0
	for _, factor := range factors {
		score += factor.Weight * factor.Score
	}
	return min(max(score, 0), 1)
}

// parentAncestors returns the ancestor chain above the candidate, ordered from
// the root epic down to the direct parent. The candidate itself is excluded.
func parentAncestors(index *Index, entity *domain.Entity) []*domain.Entity {
	ancestors := []*domain.Entity{}
	visited := map[domain.ID]bool{entity.ID: true}
	current := entity
	for current.ParentID != "" {
		if visited[current.ParentID] {
			break
		}
		visited[current.ParentID] = true
		parent, ok := index.Entity(current.ParentID)
		if !ok {
			break
		}
		ancestors = append([]*domain.Entity{parent}, ancestors...)
		current = parent
	}
	return ancestors
}
