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
	ByState        map[domain.State]idSet
	NormalizedText map[domain.ID]string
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
	i.ByState = map[domain.State]idSet{}
	i.NormalizedText = map[domain.ID]string{}
	for _, entity := range i.entities {
		i.addRelations(entity)
	}
	i.rebuildStates()
}

func (i *Index) Apply(entity *domain.Entity) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if previous := i.entities[entity.ID]; previous != nil {
		i.removeRelations(previous)
	}
	i.entities[entity.ID] = entity.Clone()
	i.ByID = i.entities
	i.addRelations(entity)
	i.rebuildStates()
}

func (i *Index) Remove(id domain.ID) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if entity := i.entities[id]; entity != nil {
		i.removeRelations(entity)
		delete(i.entities, id)
		delete(i.NormalizedText, id)
		i.rebuildStates()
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

func (i *Index) addRelations(entity *domain.Entity) {
	addToSet(i.ByParent, entity.ParentID, entity.ID)
	addToSet(i.ByKind, entity.Kind, entity.ID)
	dependencies := idSet{}
	for _, dependency := range entity.DependsOn {
		dependencies[dependency] = struct{}{}
		addToSet(i.Blocks, dependency, entity.ID)
	}
	i.ByDependency[entity.ID] = dependencies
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
	for _, ids := range i.ByState {
		delete(ids, entity.ID)
	}
	delete(i.NormalizedText, entity.ID)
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
