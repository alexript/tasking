package query

import (
	"sort"
	"strings"
	"sync"

	"github.com/alexript/tasking/internal/domain"
)

type idSet map[domain.ID]struct{}

type Index struct {
	mu             sync.RWMutex
	entities       map[domain.ID]*domain.Entity
	ByID           map[domain.ID]*domain.Entity
	ByParent       map[domain.ID]idSet
	ByKind         map[domain.Kind]idSet
	ByDependency   map[domain.ID]idSet
	Blocks         map[domain.ID]idSet
	Relations      map[domain.ID]idSet
	ByState        map[domain.State]idSet
	hidden         map[domain.ID]bool
	done           map[domain.ID]bool
	NormalizedText map[domain.ID]string
	corpus         similarityCorpus
}

func NewIndex(entities map[domain.ID]*domain.Entity) *Index {
	index := &Index{}
	index.Rebuild(entities)
	return index
}

func (i *Index) Rebuild(entities map[domain.ID]*domain.Entity) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.entities = cloneEntities(entities)
	i.ByID = i.entities
	i.ByParent = map[domain.ID]idSet{}
	i.ByKind = map[domain.Kind]idSet{}
	i.ByDependency = map[domain.ID]idSet{}
	i.Blocks = map[domain.ID]idSet{}
	i.Relations = map[domain.ID]idSet{}
	i.ByState = map[domain.State]idSet{}
	i.NormalizedText = map[domain.ID]string{}
	i.corpus = newSimilarityCorpus()
	for _, entity := range i.entities {
		i.addRelations(entity)
		i.addToCorpus(entity)
	}
	i.rebuildStates()
}

func (i *Index) Apply(entity *domain.Entity) {
	i.mu.Lock()
	defer i.mu.Unlock()
	previousParent := domain.ID("")
	if previous := i.entities[entity.ID]; previous != nil {
		previousParent = previous.ParentID
		i.removeRelations(previous)
		i.removeFromCorpus(previous)
	}
	i.entities[entity.ID] = entity.Clone()
	i.ByID = i.entities
	i.addRelations(entity)
	i.addToCorpus(entity)
	i.refreshStates(entity.ID, previousParent)
}

func (i *Index) Remove(id domain.ID) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if entity := i.entities[id]; entity != nil {
		i.removeRelations(entity)
		i.removeFromCorpus(entity)
		delete(i.entities, id)
		delete(i.NormalizedText, id)
		i.refreshStates(id, entity.ParentID)
	}
}

func (i *Index) Entity(id domain.ID) (*domain.Entity, bool) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	entity := i.entities[id]
	if entity == nil {
		return nil, false
	}
	return entity.Clone(), true
}

func (i *Index) Children(id domain.ID) []domain.ID {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return sortedSet(i.ByParent[id])
}

func (i *Index) KindIDs(kind domain.Kind) []domain.ID {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return sortedSet(i.ByKind[kind])
}

func (i *Index) Dependencies(id domain.ID) []domain.ID {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return sortedSet(i.ByDependency[id])
}

func (i *Index) BlockedBy(id domain.ID) []domain.ID {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return sortedSet(i.Blocks[id])
}

func (i *Index) Related(id domain.ID) []domain.ID {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return sortedSet(i.Relations[id])
}

func (i *Index) StateIDs(state domain.State) []domain.ID {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return sortedSet(i.ByState[state])
}

// State returns the cached derived state of an entity without recomputing it
// from the entity graph. Missing entities report StateDeleted, matching
// domain.EntityState.
func (i *Index) State(id domain.ID) domain.State {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.stateFromCache(id)
}

// IsDone returns the cached domain.IsDone verdict for an entity.
func (i *Index) IsDone(id domain.ID) bool {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.done[id]
}

// IsHidden returns the cached domain.IsHidden verdict for an entity.
func (i *Index) IsHidden(id domain.ID) bool {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.hidden[id]
}

func (i *Index) Text(id domain.ID) string {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.NormalizedText[id]
}

func (i *Index) Snapshot() map[domain.ID]*domain.Entity {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return cloneEntities(i.entities)
}

func (i *Index) Search(filter Filter, pattern string) []Result {
	i.mu.RLock()
	defer i.mu.RUnlock()
	if filter.HasChildren != nil {
		filter.activeParents = i.parentsWithActiveChildren()
	}
	ids := i.candidateIDs(filter, pattern)
	return Fuzzy(FilterEntityIDs(i.entities, ids, filter), pattern)
}

// parentsWithActiveChildren walks the ByParent index, so entities without
// children are never inspected, and returns the set of parent IDs that have
// at least one active (not deleted) child.
func (i *Index) parentsWithActiveChildren() map[domain.ID]bool {
	parents := map[domain.ID]bool{}
	for parent, children := range i.ByParent {
		for child := range children {
			if entity := i.entities[child]; entity != nil && entity.DeletedAt == nil {
				parents[parent] = true
				break
			}
		}
	}
	return parents
}

func (i *Index) candidateIDs(filter Filter, pattern string) []domain.ID {
	var candidates idSet
	consider := func(ids idSet) {
		if candidates == nil {
			candidates = idSet{}
			for id := range ids {
				candidates[id] = struct{}{}
			}
			return
		}
		for id := range candidates {
			if _, ok := ids[id]; !ok {
				delete(candidates, id)
			}
		}
	}
	if filter.ParentID != "" {
		consider(i.ByParent[filter.ParentID])
	}
	if len(filter.Kinds) > 0 {
		consider(i.kindSet(filter.Kinds))
	}
	if len(filter.States) > 0 {
		consider(i.stateSet(filter.States))
	}
	if filter.DependsOn != "" {
		consider(i.Blocks[filter.DependsOn])
	}
	if filter.Blocks != "" {
		consider(i.ByDependency[filter.Blocks])
	}
	if candidates == nil {
		candidates = idSet{}
		for id := range i.entities {
			candidates[id] = struct{}{}
		}
	}
	normalizedPattern := strings.ToLower(normalizePattern(pattern))
	ids := make([]domain.ID, 0, len(candidates))
	for id := range candidates {
		if normalizedPattern != "" && !hasSubsequence(i.NormalizedText[id], normalizedPattern) {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(left, right int) bool { return ids[left] < ids[right] })
	return ids
}

func (i *Index) kindSet(kinds []domain.Kind) idSet {
	ids := idSet{}
	for _, kind := range kinds {
		for id := range i.ByKind[kind] {
			ids[id] = struct{}{}
		}
	}
	return ids
}

func (i *Index) stateSet(states []domain.State) idSet {
	ids := idSet{}
	for _, state := range states {
		for id := range i.ByState[state] {
			ids[id] = struct{}{}
		}
	}
	return ids
}

func hasSubsequence(text, pattern string) bool {
	wanted := []rune(pattern)
	position := 0
	for _, char := range []rune(text) {
		if char == wanted[position] {
			position++
			if position == len(wanted) {
				return true
			}
		}
	}
	return false
}

func (i *Index) addRelations(entity *domain.Entity) {
	addToSet(i.ByParent, entity.ParentID, entity.ID)
	addToSet(i.ByKind, entity.Kind, entity.ID)
	dependencies := idSet{}
	for _, dependency := range entity.DependsOn {
		dependencies[dependency] = struct{}{}
		addToSet(i.Blocks, dependency, entity.ID)
	}
	i.ByDependency[entity.ID] = dependencies
	relations := entity.RelatedTo
	for _, related := range relations {
		addToSet(i.Relations, entity.ID, related)
		addToSet(i.Relations, related, entity.ID)
	}
	i.NormalizedText[entity.ID] = strings.ToLower(strings.Join([]string{
		string(entity.ID), entity.Title, entity.Description,
	}, "\n"))
}

func (i *Index) removeRelations(entity *domain.Entity) {
	removeFromSet(i.ByParent, entity.ParentID, entity.ID)
	removeFromSet(i.ByKind, entity.Kind, entity.ID)
	delete(i.ByDependency, entity.ID)
	for _, dependency := range entity.DependsOn {
		removeFromSet(i.Blocks, dependency, entity.ID)
	}
	for _, related := range entity.RelatedTo {
		removeFromSet(i.Relations, entity.ID, related)
		removeFromSet(i.Relations, related, entity.ID)
	}
	delete(i.NormalizedText, entity.ID)
}

// refreshStates recomputes the derived-state caches only for the entities
// affected by a change: the changed entity, its descendant subtree, the
// ancestor chains of both old and new parents, and every transitive
// dependent. Hidden is refreshed top-down, done bottom-up (children before
// parents), and states are then derived from the cached values without
// walking the whole entity graph.
func (i *Index) refreshStates(id, previousParent domain.ID) {
	affected := idSet{id: {}}
	i.addDescendantStates(affected, id)
	i.addAncestorStates(affected, previousParent)
	if entity := i.entities[id]; entity != nil {
		i.addAncestorStates(affected, entity.ParentID)
	}
	i.addDependents(affected)
	ordered := i.affectedByDepth(affected)
	for position := len(ordered) - 1; position >= 0; position-- {
		i.recomputeHidden(ordered[position])
	}
	for position := range ordered {
		i.recomputeDone(ordered[position])
	}
	for _, affectedID := range ordered {
		i.recomputeState(affectedID)
	}
}

// addDependents expands the affected set with every transitive dependent via
// an explicit worklist over the reverse dependency graph, so propagation does
// not rely on mutating a map while ranging over it.
func (i *Index) addDependents(affected idSet) {
	queue := make([]domain.ID, 0, len(affected))
	for affectedID := range affected {
		queue = append(queue, affectedID)
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for dependent := range i.Blocks[current] {
			if _, exists := affected[dependent]; exists {
				continue
			}
			affected[dependent] = struct{}{}
			queue = append(queue, dependent)
		}
	}
}

// affectedByDepth returns the affected entities ordered from the deepest
// nodes to the shallowest, so a single forward pass refreshes done bottom-up
// and a reverse pass refreshes hidden top-down.
func (i *Index) affectedByDepth(affected idSet) []domain.ID {
	depths := make(map[domain.ID]int, len(affected))
	ordered := make([]domain.ID, 0, len(affected))
	for affectedID := range affected {
		depths[affectedID] = i.depth(affectedID)
		ordered = append(ordered, affectedID)
	}
	sort.Slice(ordered, func(left, right int) bool {
		if depths[ordered[left]] != depths[ordered[right]] {
			return depths[ordered[left]] > depths[ordered[right]]
		}
		return ordered[left] < ordered[right]
	})
	return ordered
}

func (i *Index) depth(id domain.ID) int {
	visited := idSet{}
	for level := 0; id != ""; level++ {
		if _, cyclic := visited[id]; cyclic {
			return level
		}
		visited[id] = struct{}{}
		entity := i.entities[id]
		if entity == nil || entity.ParentID == "" {
			return level
		}
		id = entity.ParentID
	}
	return 0
}

func (i *Index) recomputeHidden(id domain.ID) {
	entity := i.entities[id]
	if entity == nil {
		delete(i.hidden, id)
		return
	}
	hidden := entity.DeletedAt != nil
	if !hidden && entity.ParentID != "" {
		hidden = i.hidden[entity.ParentID]
	}
	i.hidden[id] = hidden
}

func (i *Index) recomputeDone(id domain.ID) {
	entity := i.entities[id]
	if entity == nil {
		delete(i.done, id)
		return
	}
	if entity.DeletedAt != nil {
		i.done[id] = true
		return
	}
	children := i.activeChildren(id)
	done := entity.Kind != domain.KindEpic && entity.Kind != domain.KindStory && entity.CompletedAt != nil
	if len(children) > 0 {
		done = true
		for _, child := range children {
			if !i.done[child.ID] {
				done = false
				break
			}
		}
		if done && entity.CompletedAt == nil && entity.ReopenedAt != nil {
			done = false
			for _, child := range children {
				if child.CompletedAt != nil && child.CompletedAt.After(*entity.ReopenedAt) {
					done = true
					break
				}
			}
		}
	}
	i.done[id] = done
}

func (i *Index) recomputeState(id domain.ID) {
	for state, ids := range i.ByState {
		if _, ok := ids[id]; ok {
			delete(ids, id)
			if len(ids) == 0 {
				delete(i.ByState, state)
			}
		}
	}
	if i.entities[id] == nil {
		return
	}
	addToSet(i.ByState, i.stateFromCache(id), id)
}

// stateFromCache derives the domain state of one entity from the cached
// hidden and done verdicts, mirroring domain.EntityState without touching the
// rest of the graph.
func (i *Index) stateFromCache(id domain.ID) domain.State {
	if i.entities[id] == nil || i.hidden[id] {
		return domain.StateDeleted
	}
	if i.done[id] {
		return domain.StateDone
	}
	for dependency := range i.ByDependency[id] {
		if dependencyEntity := i.entities[dependency]; dependencyEntity == nil {
			return domain.StateBlocked
		} else if !i.hidden[dependency] && !i.done[dependency] {
			return domain.StateBlocked
		}
	}
	for child := range i.ByParent[id] {
		if childEntity := i.entities[child]; childEntity != nil && childEntity.DeletedAt == nil {
			return domain.StateOpen
		}
	}
	return domain.StateReady
}

func (i *Index) activeChildren(id domain.ID) []*domain.Entity {
	children := make([]*domain.Entity, 0, len(i.ByParent[id]))
	for child := range i.ByParent[id] {
		if entity := i.entities[child]; entity != nil && entity.DeletedAt == nil {
			children = append(children, entity)
		}
	}
	sort.Slice(children, func(left, right int) bool { return children[left].ID < children[right].ID })
	return children
}

func (i *Index) addDescendantStates(ids idSet, id domain.ID) {
	for child := range i.ByParent[id] {
		if _, exists := ids[child]; exists {
			continue
		}
		ids[child] = struct{}{}
		i.addDescendantStates(ids, child)
	}
}

func (i *Index) addAncestorStates(ids idSet, id domain.ID) {
	visited := idSet{}
	for id != "" {
		if _, exists := visited[id]; exists {
			return
		}
		visited[id] = struct{}{}
		ids[id] = struct{}{}
		entity := i.entities[id]
		if entity == nil {
			return
		}
		id = entity.ParentID
	}
}

func (i *Index) rebuildStates() {
	i.hidden = make(map[domain.ID]bool, len(i.entities))
	i.done = make(map[domain.ID]bool, len(i.entities))
	i.ByState = map[domain.State]idSet{}
	for id := range i.entities {
		i.computeHidden(id, idSet{})
	}
	for id := range i.entities {
		i.computeDone(id, idSet{})
	}
	for id := range i.entities {
		addToSet(i.ByState, i.stateFromCache(id), id)
	}
}

// computeHidden memoizes domain.IsHidden for one entity by walking ancestors
// with a fresh visiting set, mirroring the cycle handling of the domain
// function.
func (i *Index) computeHidden(id domain.ID, visiting idSet) bool {
	if hidden, ok := i.hidden[id]; ok {
		return hidden
	}
	entity := i.entities[id]
	if entity == nil {
		return false
	}
	if entity.DeletedAt != nil {
		i.hidden[id] = true
		return true
	}
	if _, cyclic := visiting[id]; cyclic {
		return true
	}
	visiting[id] = struct{}{}
	parentHidden := false
	if entity.ParentID != "" {
		parentHidden = i.computeHidden(entity.ParentID, visiting)
	}
	hidden := entity.DeletedAt != nil || parentHidden
	i.hidden[id] = hidden
	return hidden
}

// computeDone memoizes domain.IsDone for one entity by recursing into active
// children with a fresh visiting set, mirroring the cycle handling and the
// reopen rule of the domain function.
func (i *Index) computeDone(id domain.ID, visiting idSet) bool {
	if done, ok := i.done[id]; ok {
		return done
	}
	entity := i.entities[id]
	if entity == nil {
		return false
	}
	if entity.DeletedAt != nil {
		i.done[id] = true
		return true
	}
	if _, cyclic := visiting[id]; cyclic {
		return false
	}
	visiting[id] = struct{}{}
	children := i.activeChildren(id)
	var done bool
	if len(children) == 0 {
		done = entity.Kind != domain.KindEpic && entity.Kind != domain.KindStory && entity.CompletedAt != nil
	} else {
		done = true
		for _, child := range children {
			if !i.computeDone(child.ID, visiting) {
				done = false
				break
			}
		}
		if done && entity.CompletedAt == nil && entity.ReopenedAt != nil {
			done = false
			for _, child := range children {
				if child.CompletedAt != nil && child.CompletedAt.After(*entity.ReopenedAt) {
					done = true
					break
				}
			}
		}
	}
	delete(visiting, id)
	i.done[id] = done
	return done
}

func addToSet[K comparable](index map[K]idSet, key K, id domain.ID) {
	set := index[key]
	if set == nil {
		set = idSet{}
		index[key] = set
	}
	set[id] = struct{}{}
}

func removeFromSet[K comparable](index map[K]idSet, key K, id domain.ID) {
	set := index[key]
	delete(set, id)
	if len(set) == 0 {
		delete(index, key)
	}
}

func sortedSet(set idSet) []domain.ID {
	ids := make([]domain.ID, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func cloneEntities(source map[domain.ID]*domain.Entity) map[domain.ID]*domain.Entity {
	result := make(map[domain.ID]*domain.Entity, len(source))
	for id, entity := range source {
		result[id] = entity.Clone()
	}
	return result
}
