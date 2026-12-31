package tui

import (
	"sort"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/state"
	"github.com/rivo/tview"
)

func (a *App) isExpanded(id domain.ID) bool {
	return a.isExpandedID(string(id))
}

// isExpandedID resolves the expansion state for any tree branch identifier:
// entity IDs, group IDs, or the permanent ungrouped section key.
func (a *App) isExpandedID(id string) bool {
	a.sessionMu.Lock()
	defer a.sessionMu.Unlock()
	for _, expanded := range a.Session.Expanded {
		if expanded == id {
			return true
		}
	}
	for _, collapsed := range a.Session.Collapsed {
		if collapsed == id {
			return false
		}
	}
	return true
}

func (a *App) setBranchExpanded(id domain.ID, expanded bool) {
	a.setBranchExpandedID(string(id), a.nodes[id], expanded)
}

// setBranchExpandedID persists the expansion state of one tree branch and
// applies it to the node when the node is known.
func (a *App) setBranchExpandedID(id string, node *tview.TreeNode, expanded bool) {
	a.sessionMu.Lock()
	defer a.sessionMu.Unlock()
	expandedIDs := stringSet(a.Session.Expanded)
	collapsedIDs := stringSet(a.Session.Collapsed)
	if expanded {
		expandedIDs[id] = true
		delete(collapsedIDs, id)
	} else {
		collapsedIDs[id] = true
		delete(expandedIDs, id)
	}
	a.Session.Expanded = sortedIDs(expandedIDs)
	a.Session.Collapsed = sortedIDs(collapsedIDs)
	if node != nil {
		node.SetExpanded(expanded)
	}
	a.rememberSelectionLocked()
}

func (a *App) expandAncestors(id domain.ID) {
	a.sessionMu.Lock()
	defer a.sessionMu.Unlock()
	entities := a.Service.Entities()
	entity := entities[id]
	visited := map[domain.ID]bool{}
	expandedIDs := stringSet(a.Session.Expanded)
	collapsedIDs := stringSet(a.Session.Collapsed)
	for entity != nil && entity.ParentID != "" && !visited[entity.ID] {
		visited[entity.ID] = true
		parentID := entity.ParentID
		expandedIDs[string(parentID)] = true
		delete(collapsedIDs, string(parentID))
		if node := a.nodes[parentID]; node != nil {
			node.SetExpanded(true)
		}
		entity = entities[parentID]
	}
	if a.epicGroups != nil {
		if groupID, ok := a.epicGroups.groupOf(id); ok {
			expandedIDs[string(groupID)] = true
			delete(collapsedIDs, string(groupID))
			if node := a.epicGroups.nodes[groupID]; node != nil {
				node.SetExpanded(true)
			}
		}
	}
	a.Session.Expanded = sortedIDs(expandedIDs)
	a.Session.Collapsed = sortedIDs(collapsedIDs)
}

func (a *App) updateSession(update func(*state.Session)) {
	a.sessionMu.Lock()
	defer a.sessionMu.Unlock()
	update(&a.Session)
}

func (a *App) sessionSnapshot() state.Session {
	a.sessionMu.Lock()
	defer a.sessionMu.Unlock()
	return a.Session
}

const sessionSaveDelay = 350 * time.Millisecond

func (a *App) rememberSelection() {
	a.sessionMu.Lock()
	defer a.sessionMu.Unlock()
	a.Session.Selected = string(a.selected)
	a.rememberSelectionLocked()
}

func (a *App) rememberSelectionLocked() {
	queueUpdate := a.queueUpdate
	a.sessionDirty = true
	if a.sessionTimer != nil {
		a.sessionTimer.Stop()
	}
	a.sessionTimer = time.AfterFunc(sessionSaveDelay, func() {
		queueUpdate(a.flushSession)
	})
}

func (a *App) flushSession() {
	a.sessionMu.Lock()
	if a.sessionTimer != nil {
		a.sessionTimer.Stop()
		a.sessionTimer = nil
	}
	if !a.sessionDirty {
		a.sessionMu.Unlock()
		return
	}
	session := a.Session
	a.sessionDirty = false
	a.sessionMu.Unlock()
	if err := a.saveSessionState(a.Service.Root(), session); err != nil {
		a.setError(err)
	}
}

func stringSet(ids []string) map[string]bool {
	result := map[string]bool{}
	for _, id := range ids {
		result[id] = true
	}
	return result
}

func sortedIDs(set map[string]bool) []string {
	ids := make([]string, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
