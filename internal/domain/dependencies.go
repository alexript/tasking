package domain

import (
	"fmt"
	"sort"
	"time"

	"github.com/alexript/tasking/internal/l10n"
)

var (
	ErrEntityNotFound    error = l10n.Message("domain.not_found")
	ErrDependencyCycle   error = l10n.Message("domain.dependency_cycle")
	ErrInvalidDependency error = l10n.Message("domain.invalid_dependency")
)

func SetDependencies(entities map[ID]*Entity, id ID, dependencies []ID, now time.Time) (bool, error) {
	entity := entities[id]
	if entity == nil {
		return false, fmt.Errorf("%w: %s", ErrEntityNotFound, id)
	}
	if !entity.Kind.CanHaveDependencies() {
		return false, fmt.Errorf("%w: %s", ErrInvalidDependency, l10n.Tr("domain.dependencies_forbidden", entity.Kind))
	}
	unique := map[ID]struct{}{}
	for _, dependencyID := range dependencies {
		if dependencyID == id {
			return false, fmt.Errorf("%w: %s", ErrDependencyCycle, l10n.Tr("domain.depends_self", entity.Title))
		}
		dependency := entities[dependencyID]
		if dependency == nil {
			return false, fmt.Errorf("%w: %s", ErrEntityNotFound, dependencyID)
		}
		if !dependency.Kind.CanHaveDependencies() {
			return false, fmt.Errorf("%w: %s", ErrInvalidDependency, l10n.Tr("domain.dependency_type", dependency.Title, dependency.Kind))
		}
		unique[dependencyID] = struct{}{}
	}
	canonical := make([]ID, 0, len(unique))
	for dependencyID := range unique {
		canonical = append(canonical, dependencyID)
	}
	sort.Slice(canonical, func(i, j int) bool { return canonical[i] < canonical[j] })
	if equalIDs(entity.DependsOn, canonical) {
		return false, nil
	}
	for _, dependencyID := range canonical {
		if dependencyPath(entities, dependencyID, id, map[ID]bool{}) {
			dependency := entities[dependencyID]
			return false, fmt.Errorf("%w: %s", ErrDependencyCycle, l10n.Tr("domain.adding_cycle", dependency.Title, entity.Title))
		}
	}
	entity.DependsOn = canonical
	entity.UpdatedAt = now.UTC()
	return true, nil
}

func AddDependencies(entities map[ID]*Entity, id ID, dependencies []ID, now time.Time) (bool, error) {
	entity := entities[id]
	if entity == nil {
		return false, fmt.Errorf("%w: %s", ErrEntityNotFound, id)
	}
	combined := append(append([]ID(nil), entity.DependsOn...), dependencies...)
	return SetDependencies(entities, id, combined, now)
}

func RemoveDependencies(entities map[ID]*Entity, id ID, dependencies []ID, now time.Time) (bool, error) {
	entity := entities[id]
	if entity == nil {
		return false, fmt.Errorf("%w: %s", ErrEntityNotFound, id)
	}
	if !entity.Kind.CanHaveDependencies() {
		return false, fmt.Errorf("%w: %s", ErrInvalidDependency, l10n.Tr("domain.dependencies_forbidden", entity.Kind))
	}
	remove := map[ID]bool{}
	for _, dependencyID := range dependencies {
		remove[dependencyID] = true
	}
	kept := make([]ID, 0, len(entity.DependsOn))
	for _, dependencyID := range entity.DependsOn {
		if !remove[dependencyID] {
			kept = append(kept, dependencyID)
		}
	}
	if len(kept) == len(entity.DependsOn) {
		return false, nil
	}
	entity.DependsOn = kept
	entity.UpdatedAt = now.UTC()
	return true, nil
}

func Blocks(entities map[ID]*Entity, id ID) []ID {
	var result []ID
	for candidateID, entity := range entities {
		for _, dependencyID := range entity.DependsOn {
			if dependencyID == id {
				result = append(result, candidateID)
				break
			}
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func dependencyPath(entities map[ID]*Entity, from, target ID, visited map[ID]bool) bool {
	if from == target {
		return true
	}
	if visited[from] {
		return false
	}
	visited[from] = true
	entity := entities[from]
	if entity == nil {
		return false
	}
	for _, dependencyID := range entity.DependsOn {
		if dependencyPath(entities, dependencyID, target, visited) {
			return true
		}
	}
	return false
}

func equalIDs(left, right []ID) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
