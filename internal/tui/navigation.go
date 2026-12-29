package tui

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/state"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// dependencyJumpState remembers the last d-jump so repeated presses cycle
// through the dependencies of the same base entity instead of re-selecting
// the first one.
type dependencyJumpState struct {
	base  domain.ID
	index int
}

func (a *App) registerDefaultActions() {
	jump := dependencyJumpState{}
	actions := []Action{
		{ID: ActionParent, Label: l10n.Tr("action.parent"), Keys: []KeyBinding{runeBinding('u')}, Run: func() {
			if entity, err := a.Service.Get(a.selected); err == nil && entity.ParentID != "" {
				a.selectNode(entity.ParentID)
			}
		}},
		{ID: ActionChild, Label: l10n.Tr("action.child"), Keys: []KeyBinding{runeBinding('n')}, Run: func() {
			nodes := a.Service.Tree(a.selected)
			if len(nodes) > 0 && len(nodes[0].Children) > 0 {
				a.selectNode(nodes[0].Children[0].Entity.ID)
			}
		}},
		{ID: ActionExpand, Label: l10n.Tr("action.expand"), Keys: []KeyBinding{runeBinding('+'), {Key: tcell.KeyRight, Mod: tcell.ModCtrl}}, Run: func() {
			a.setSelectedBranchExpanded(true)
		}},
		{ID: ActionCollapse, Label: l10n.Tr("action.collapse"), Keys: []KeyBinding{runeBinding('-'), {Key: tcell.KeyLeft, Mod: tcell.ModCtrl}}, Run: func() {
			a.setSelectedBranchExpanded(false)
		}},
		{ID: ActionTreeNarrower, Label: l10n.Tr("action.narrower"), Keys: []KeyBinding{runeBinding('[')}, Run: func() {
			a.resizeTree(-1)
		}},
		{ID: ActionTreeWider, Label: l10n.Tr("action.wider"), Keys: []KeyBinding{runeBinding(']')}, Run: func() {
			a.resizeTree(1)
		}},
		{ID: ActionDependency, Label: l10n.Tr("action.dependency"), Keys: []KeyBinding{runeBinding('d')}, Run: func() {
			if jump.base != "" {
				if base, err := a.Service.Get(jump.base); err == nil {
					for i, id := range base.DependsOn {
						if id == a.selected {
							next := (i + 1) % len(base.DependsOn)
							jump = dependencyJumpState{base: jump.base, index: next}
							a.selectNode(base.DependsOn[next])
							return
						}
					}
				}
			}
			entity, err := a.Service.Get(a.selected)
			if err != nil || len(entity.DependsOn) == 0 {
				return
			}
			dependencies := entity.DependsOn
			index := 0
			if blocked := a.blockedDependencies(entity.ID); len(blocked) > 0 {
				for i, id := range dependencies {
					if id == blocked[0] {
						index = i
						break
					}
				}
			}
			jump = dependencyJumpState{base: entity.ID, index: index}
			a.selectNode(dependencies[index])
		}},
		{ID: ActionBlocked, Label: l10n.Tr("action.blocked"), Keys: []KeyBinding{runeBinding('b')}, Run: func() {
			blocked := a.Service.BlockedBy(a.selected)
			if len(blocked) > 0 {
				a.selectNode(blocked[0])
			}
		}},
		{ID: ActionQuit, Label: l10n.Tr("action.quit"), Keys: []KeyBinding{runeBinding('q')}, Run: func() {
			if a.uxProtected() {
				return
			}
			a.Application.Stop()
		}},
	}
	for _, action := range actions {
		if err := a.Actions.Register(action); err != nil {
			panic(err)
		}
	}
}

// blockedDependencies lists the DependsOn entries of an entity that are not
// done, using the service state cache instead of cloning the entity map.
func (a *App) blockedDependencies(id domain.ID) []domain.ID {
	entity, err := a.Service.Get(id)
	if err != nil {
		return nil
	}
	var blocked []domain.ID
	for _, dependencyID := range entity.DependsOn {
		if a.Service.IsHidden(dependencyID) {
			continue
		}
		if !a.Service.IsDone(dependencyID) {
			blocked = append(blocked, dependencyID)
		}
	}
	return blocked
}

func (a *App) resizeTree(delta int) {
	a.sessionMu.Lock()
	defer a.sessionMu.Unlock()
	proportion := max(1, a.Session.TreeProportion+delta)
	if proportion == a.Session.TreeProportion {
		return
	}
	a.Session.TreeProportion = proportion
	a.body.ResizeItem(a.Tree, 0, proportion)
	a.rememberSelectionLocked()
}

func (a *App) handleKey(event *tcell.EventKey) *tcell.EventKey {
	if a.activeLogicSources != nil {
		defer a.activeLogicSources.rememberSession()
	}
	if event.Key() == tcell.KeyCtrlC {
		if a.uxProtected() {
			return nil
		}
		a.Application.Stop()
		return nil
	}
	if !a.Status.hints {
		a.Status.SetHints(a.hints())
		a.Status.SetTextColor(a.ColorTheme.Highlight)
	}
	// Registered actions are scoped to the main page: other pages own their
	// keys through their own input captures, and the mouse can move the main
	// page focus to the details panel, so the focus alone must not decide
	// whether global hotkeys react. The linked-document screens are reading
	// surfaces: a stray letter must not kill the session there, so q stays
	// inert while a document page is front and Ctrl+C anywhere (or q on the
	// main page) remains the quit path.
	page, _ := a.Pages.GetFrontPage()
	if page != "main" {
		if event.Key() == tcell.KeyRune && event.Rune() == 'q' && !a.acceptsRuneInput() {
			switch page {
			case "documents", "document":
				return event
			}
			if a.uxProtected() {
				return event
			}
			a.Application.Stop()
			return nil
		}
		return event
	}
	if a.acceptsRuneInput() {
		return event
	}
	if a.Actions.Handle(event) {
		return nil
	}
	return event
}

// uxProtected reports whether the app runs inside a UX research session, where
// quitting would kill the driver and strand the session as active, so quit
// inputs must be ignored instead of stopping the application.
func (a *App) uxProtected() bool {
	return a.researchRoot != ""
}

func (a *App) acceptsRuneInput() bool {
	if a.openDropDown != nil {
		if a.openDropDown.IsOpen() {
			return true
		}
		a.openDropDown = nil
	}
	return acceptsRuneInput(a.Application.GetFocus())
}

// acceptsRuneInput reports whether the focused primitive would treat the
// event's character as literal text, so the bindings must not consume it.
func acceptsRuneInput(focus tview.Primitive) bool {
	switch focus.(type) {
	case *tview.Form, *focusedForm, *tview.InputField, *tview.TextArea, *scrollableTextArea, *tview.DropDown, *dropDownView:
		return true
	}
	return false
}

func (a *App) setSelectedBranchExpanded(expanded bool) {
	node := a.Tree.GetCurrentNode()
	if node == nil || len(node.GetChildren()) == 0 {
		return
	}
	if id, ok := node.GetReference().(domain.ID); ok {
		a.setBranchExpanded(id, expanded)
		return
	}
	if groupID, ok := node.GetReference().(state.GroupID); ok {
		a.setGroupBranch(groupID, expanded)
		return
	}
	if _, ok := node.GetReference().(ungroupedSection); ok {
		a.setBranchExpandedID(ungroupedSessionKey, a.epicGroups.section, expanded)
	}
}

func (a *App) toggleSelectedBranch(node *tview.TreeNode) {
	if node == nil || len(node.GetChildren()) == 0 {
		return
	}
	if id, ok := node.GetReference().(domain.ID); ok {
		a.setBranchExpanded(id, !node.IsExpanded())
		return
	}
	if groupID, ok := node.GetReference().(state.GroupID); ok {
		a.setGroupBranch(groupID, !node.IsExpanded())
		return
	}
	if _, ok := node.GetReference().(ungroupedSection); ok {
		a.setBranchExpandedID(ungroupedSessionKey, a.epicGroups.section, !node.IsExpanded())
	}
}

func (a *App) selectNode(id domain.ID) {
	a.expandAncestors(id)
	if node := a.nodes[id]; node != nil {
		a.Tree.SetCurrentNode(node)
	}
	a.Select(id)
}
