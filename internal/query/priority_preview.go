package query

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

type EntityPriorityChangePreview struct {
	ID     domain.ID       `json:"id"`
	Before PriorityMetrics `json:"before"`
	After  PriorityMetrics `json:"after"`
	NoOp   bool            `json:"no_op"`
}

type PriorityRankingChange struct {
	ID          domain.ID         `json:"id"`
	Before      *PriorityPosition `json:"before,omitempty"`
	After       *PriorityPosition `json:"after,omitempty"`
	Reasons     []string          `json:"reasons"`
	TieBreakers []string          `json:"tie_breakers"`
}

type PriorityChangePreview struct {
	Changes   []EntityPriorityChangePreview `json:"changes"`
	Sibling   []PriorityRankingChange       `json:"sibling"`
	Branch    []PriorityRankingChange       `json:"branch"`
	ReadyWork []PriorityRankingChange       `json:"ready_work"`
	PickWork  []PriorityRankingChange       `json:"pick_work"`
}

type priorityRanking struct {
	positions map[domain.ID]*PriorityPosition
	tied      map[domain.ID]bool
}

type priorityValueChange struct {
	before int64
	after  int64
}

func PreviewPriorityChanges(index *Index, priorities map[domain.ID]int64) (PriorityChangePreview, error) {
	if index == nil {
		return PriorityChangePreview{}, fmt.Errorf("entity index is required")
	}
	before := index.Snapshot()
	after := cloneEntities(before)
	changes := make(map[domain.ID]priorityValueChange, len(priorities))
	for id, priority := range priorities {
		entity := after[id]
		if entity == nil {
			return PriorityChangePreview{}, domain.WithEntityID(id, domain.ErrEntityNotFound)
		}
		changes[id] = priorityValueChange{before: entity.Priority, after: priority}
		entity.Priority = priority
	}
	preview := PriorityChangePreview{
		Changes:   []EntityPriorityChangePreview{},
		Sibling:   []PriorityRankingChange{},
		Branch:    []PriorityRankingChange{},
		ReadyWork: []PriorityRankingChange{},
		PickWork:  []PriorityRankingChange{},
	}
	beforeIndex := NewIndex(before)
	afterIndex := NewIndex(after)
	ids := make([]domain.ID, 0, len(priorities))
	for id := range priorities {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		beforeMetrics, err := EntityPriorityMetrics(beforeIndex, id, PriorityMetricsOptions{})
		if err != nil {
			return PriorityChangePreview{}, err
		}
		afterMetrics, err := EntityPriorityMetrics(afterIndex, id, PriorityMetricsOptions{})
		if err != nil {
			return PriorityChangePreview{}, err
		}
		preview.Changes = append(preview.Changes, EntityPriorityChangePreview{
			ID: id, Before: beforeMetrics, After: afterMetrics, NoOp: changes[id].before == changes[id].after,
		})
	}

	beforeSibling := scopedPriorityRanking(before, "sibling")
	afterSibling := scopedPriorityRanking(after, "sibling")
	preview.Sibling = rankingChanges(beforeSibling, afterSibling, after, changes, "sibling")
	beforeBranch := scopedPriorityRanking(before, "branch")
	afterBranch := scopedPriorityRanking(after, "branch")
	preview.Branch = rankingChanges(beforeBranch, afterBranch, after, changes, "branch")
	beforeReady, err := workPriorityRanking(before, true)
	if err != nil {
		return PriorityChangePreview{}, err
	}
	afterReady, err := workPriorityRanking(after, true)
	if err != nil {
		return PriorityChangePreview{}, err
	}
	preview.ReadyWork = rankingChanges(beforeReady, afterReady, after, changes, "ready_work")
	beforePick, err := workPriorityRanking(before, false)
	if err != nil {
		return PriorityChangePreview{}, err
	}
	afterPick, err := workPriorityRanking(after, false)
	if err != nil {
		return PriorityChangePreview{}, err
	}
	preview.PickWork = rankingChanges(beforePick, afterPick, after, changes, "pick_work")
	return preview, nil
}

func scopedPriorityRanking(entities map[domain.ID]*domain.Entity, scope string) priorityRanking {
	candidates := priorityCandidates(entities, PriorityMetricsOptions{})
	ranking := priorityRanking{positions: map[domain.ID]*PriorityPosition{}, tied: map[domain.ID]bool{}}
	for _, entity := range candidates {
		include := func(*domain.Entity) bool { return true }
		switch scope {
		case "sibling":
			include = func(candidate *domain.Entity) bool { return candidate.ParentID == entity.ParentID }
		case "branch":
			_, root, _ := entityAncestry(entities, entity)
			if root == "" {
				continue
			}
			include = func(candidate *domain.Entity) bool {
				_, candidateRoot, _ := entityAncestry(entities, candidate)
				return candidateRoot == root
			}
		}
		position := priorityPosition(candidates, include, entity.ID)
		if position != nil {
			ranking.positions[entity.ID] = position
		}
	}
	markPriorityTies(entities, ranking, scope)
	return ranking
}

func workPriorityRanking(entities map[domain.ID]*domain.Entity, readyOnly bool) (priorityRanking, error) {
	input := PickWorkInput{Limit: math.MaxInt}
	if readyOnly {
		input.Kinds = []domain.Kind{domain.KindTask, domain.KindBug}
	}
	work, err := PickWork(entities, input)
	if err != nil {
		return priorityRanking{}, err
	}
	ordered := make([]*domain.Entity, 0, len(work.Alternatives)+1)
	if work.Selected != nil {
		ordered = append(ordered, work.Selected)
	}
	ordered = append(ordered, work.Alternatives...)
	ranking := priorityRanking{positions: map[domain.ID]*PriorityPosition{}, tied: map[domain.ID]bool{}}
	for position, entity := range ordered {
		ranking.positions[entity.ID] = &PriorityPosition{Position: position + 1, Total: len(ordered)}
	}
	markPriorityTies(entities, ranking, "work")
	return ranking, nil
}

func markPriorityTies(entities map[domain.ID]*domain.Entity, ranking priorityRanking, scope string) {
	for id := range ranking.positions {
		entity := entities[id]
		for otherID := range ranking.positions {
			if id == otherID || entities[otherID].Priority != entity.Priority || !sameRankingScope(entities, id, otherID, scope) {
				continue
			}
			ranking.tied[id] = true
			break
		}
	}
}

func sameRankingScope(entities map[domain.ID]*domain.Entity, left, right domain.ID, scope string) bool {
	if scope == "work" {
		return true
	}
	if scope == "sibling" {
		return entities[left].ParentID == entities[right].ParentID
	}
	_, leftRoot, _ := entityAncestry(entities, entities[left])
	_, rightRoot, _ := entityAncestry(entities, entities[right])
	return leftRoot != "" && leftRoot == rightRoot
}

func rankingChanges(before, after priorityRanking, entities map[domain.ID]*domain.Entity, changes map[domain.ID]priorityValueChange, scope string) []PriorityRankingChange {
	ids := map[domain.ID]bool{}
	for id := range before.positions {
		ids[id] = true
	}
	for id := range after.positions {
		ids[id] = true
	}
	ordered := make([]domain.ID, 0, len(ids))
	for id := range ids {
		ordered = append(ordered, id)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i] < ordered[j] })
	result := []PriorityRankingChange{}
	for _, id := range ordered {
		beforePosition, afterPosition := before.positions[id], after.positions[id]
		if positionsEqual(beforePosition, afterPosition) {
			continue
		}
		change := PriorityRankingChange{ID: id, Before: beforePosition, After: afterPosition, Reasons: []string{}, TieBreakers: []string{}}
		if priorityChange, ok := changes[id]; ok {
			change.Reasons = append(change.Reasons, fmt.Sprintf("Priority changed from %d to %d; %s position changed from %s to %s.", priorityChange.before, priorityChange.after, scope, formatPriorityPosition(beforePosition), formatPriorityPosition(afterPosition)))
		} else {
			change.Reasons = append(change.Reasons, fmt.Sprintf("Priority changes in the %s scope moved this candidate from %s to %s without changing its own priority.", scope, formatPriorityPosition(beforePosition), formatPriorityPosition(afterPosition)))
		}
		if after.tied[id] {
			change.TieBreakers = priorityTieBreakers(entities, id, scope)
		}
		result = append(result, change)
	}
	return result
}

func priorityTieBreakers(entities map[domain.ID]*domain.Entity, id domain.ID, scope string) []string {
	if scope == "sibling" || scope == "branch" {
		return []string{fmt.Sprintf("id=%s ascending", id)}
	}
	transitive, direct := unblockedCounts(entities, id)
	return []string{
		fmt.Sprintf("transitive_unblock_impact=%d descending", transitive),
		fmt.Sprintf("direct_unblock_impact=%d descending", direct),
		fmt.Sprintf("created_at=%s ascending", entities[id].CreatedAt.UTC().Format(time.RFC3339Nano)),
		fmt.Sprintf("id=%s ascending", id),
	}
}

func positionsEqual(left, right *PriorityPosition) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func formatPriorityPosition(position *PriorityPosition) string {
	if position == nil {
		return "not ranked"
	}
	return fmt.Sprintf("%d/%d", position.Position, position.Total)
}
