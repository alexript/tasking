package query

import (
	"slices"
	"sort"

	"github.com/alexript/tasking/internal/domain"
)

const DefaultSimilarLimit = 10

type SimilarOptions struct {
	Limit          int
	MinScore       float64
	Kinds          []domain.Kind
	AncestorID     domain.ID
	IncludeDone    bool
	IncludeDeleted bool
}

type SimilarCandidate struct {
	Entity         *domain.Entity
	Score          float64
	Factors        []SimilarityFactor
	AlreadyRelated bool
}

// EffectiveSimilarOptions returns the options SimilarCandidates applies after
// filling unset fields and clamping values, so callers can report the applied
// defaults.
func EffectiveSimilarOptions(options SimilarOptions) SimilarOptions {
	limit := options.Limit
	if limit <= 0 {
		limit = DefaultSimilarLimit
	}
	minScore := options.MinScore
	if minScore < 0 {
		minScore = 0
	}
	if minScore > 1 {
		minScore = 1
	}
	kinds := make([]domain.Kind, 0, len(options.Kinds))
	if len(options.Kinds) == 0 {
		kinds = append(kinds, domain.KindTask, domain.KindSubtask, domain.KindBug)
	} else {
		for _, kind := range options.Kinds {
			if kind.CanHaveRelations() {
				kinds = append(kinds, kind)
			}
		}
	}
	return SimilarOptions{
		Limit: limit, MinScore: minScore, Kinds: kinds,
		AncestorID: options.AncestorID, IncludeDone: options.IncludeDone, IncludeDeleted: options.IncludeDeleted,
	}
}

func SimilarCandidates(index *Index, source *domain.Entity, options SimilarOptions) []SimilarCandidate {
	effective := EffectiveSimilarOptions(options)
	limit := effective.Limit
	minScore := effective.MinScore
	allowed := map[domain.Kind]bool{}
	for _, kind := range effective.Kinds {
		allowed[kind] = true
	}
	if options.AncestorID != "" {
		if _, ok := index.Entity(options.AncestorID); !ok {
			return []SimilarCandidate{}
		}
	}
	related := index.Relations[source.ID]
	branches := map[domain.ID]domain.ID{}
	sourceDocument := similarityDocument(index, source, setIDs(related), branches)

	ids := []domain.ID{}
	for kind := range allowed {
		for id := range index.ByKind[kind] {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)

	candidates := []SimilarCandidate{}
	done := index.ByState[domain.StateDone]
	for _, id := range ids {
		if id == source.ID {
			continue
		}
		entity := index.ByID[id]
		if !allowed[entity.Kind] {
			continue
		}
		if _, isDone := done[id]; isDone && !options.IncludeDone {
			continue
		}
		if entity.DeletedAt != nil && !options.IncludeDeleted {
			continue
		}
		if options.AncestorID != "" && !indexIsDescendantOf(index, entity, options.AncestorID) {
			continue
		}
		result := scoreSimilarity(sourceDocument, similarityDocument(index, entity, setIDs(index.Relations[id]), branches), index.corpus)
		if result.Score < minScore {
			continue
		}
		_, alreadyRelated := related[entity.ID]
		candidates = append(candidates, SimilarCandidate{
			Entity:         entity,
			Score:          result.Score,
			Factors:        result.Factors,
			AlreadyRelated: alreadyRelated,
		})
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Score != candidates[j].Score {
			return candidates[i].Score > candidates[j].Score
		}
		if candidates[i].Entity.Priority != candidates[j].Entity.Priority {
			return candidates[i].Entity.Priority < candidates[j].Entity.Priority
		}
		if !candidates[i].Entity.CreatedAt.Equal(candidates[j].Entity.CreatedAt) {
			return candidates[i].Entity.CreatedAt.Before(candidates[j].Entity.CreatedAt)
		}
		return candidates[i].Entity.ID < candidates[j].Entity.ID
	})
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}
	return candidates
}

func similarityDocument(index *Index, entity *domain.Entity, related []domain.ID, branches map[domain.ID]domain.ID) SimilarityDocument {
	var branch domain.ID
	if entity.Kind == domain.KindEpic || entity.ParentID == "" {
		_, branch, _ = entityAncestry(index.ByID, entity)
	} else if cached, ok := branches[entity.ParentID]; ok {
		branch = cached
	} else {
		_, branch, _ = entityAncestry(index.ByID, entity)
		branches[entity.ParentID] = branch
	}
	return SimilarityDocument{
		Kind:        entity.Kind,
		Title:       entity.Title,
		Description: entity.Description,
		Result:      entity.Result,
		Parent:      entity.ParentID,
		Branch:      branch,
		RelatedTo:   related,
	}
}

func setIDs(set idSet) []domain.ID {
	ids := make([]domain.ID, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func indexIsDescendantOf(index *Index, entity *domain.Entity, ancestor domain.ID) bool {
	visited := map[domain.ID]bool{entity.ID: true}
	current := entity
	for current.ParentID != "" {
		if current.ParentID == ancestor {
			return true
		}
		if visited[current.ParentID] {
			return false
		}
		visited[current.ParentID] = true
		parent, ok := index.Entity(current.ParentID)
		if !ok {
			return false
		}
		current = parent
	}
	return false
}
