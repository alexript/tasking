package tui

import (
	"sort"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/state"
)

func (a *App) isExpanded(id domain.ID) bool {
	if len(a.Session.Expanded) == 0 {
		return true
	}
	for _, expanded := range a.Session.Expanded {
		if expanded == string(id) {
			return true
		}
	}
	return false
}

func (a *App) rememberSelection() {
	a.Session.Selected = string(a.selected)
	entities := a.Service.Entities()
	expanded := map[string]bool{}
	for _, id := range a.Session.Expanded {
		expanded[id] = true
	}
	entity := entities[a.selected]
	visited := map[domain.ID]bool{}
	for entity != nil && !visited[entity.ID] {
		visited[entity.ID] = true
		expanded[string(entity.ID)] = true
		entity = entities[entity.ParentID]
	}
	a.Session.Expanded = a.Session.Expanded[:0]
	for id := range expanded {
		a.Session.Expanded = append(a.Session.Expanded, id)
	}
	sort.Strings(a.Session.Expanded)
	if err := state.Save(a.Service.Root(), a.Session); err != nil {
		a.setError(err)
	}
}
