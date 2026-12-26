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
	for _, ids := range i.ByState {
		delete(ids, entity.ID)
	}
	delete(i.NormalizedText, entity.ID)
}

func (i *Index) refreshStates(id, previousParent domain.ID) {
	affected := idSet{id: {}}
	i.addDescendantStates(affected, id)
	i.addAncestorStates(affected, previousParent)
	if entity := i.entities[id]; entity != nil {
		i.addAncestorStates(affected, entity.ParentID)
	}
	for affectedID := range affected {
		for dependent := range i.Blocks[affectedID] {
			affected[dependent] = struct{}{}
		}
	}
	for affectedID := range affected {
		for state, ids := range i.ByState {
			delete(ids, affectedID)
			if len(ids) == 0 {
				delete(i.ByState, state)
			}
		}
		if i.entities[affectedID] != nil {
			addToSet(i.ByState, domain.EntityState(i.entities, affectedID), affectedID)
		}
	}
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
	i.ByState = map[domain.State]idSet{}
	for id := range i.entities {
		addToSet(i.ByState, domain.EntityState(i.entities, id), id)
	}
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
