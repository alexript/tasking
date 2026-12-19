package tui

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func (a *App) registerDefaultActions() {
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
		{ID: ActionExpand, Label: l10n.Tr("action.expand"), Keys: []KeyBinding{runeBinding('+')}, Run: func() {
			a.setSelectedBranchExpanded(true)
		}},
		{ID: ActionCollapse, Label: l10n.Tr("action.collapse"), Keys: []KeyBinding{runeBinding('-')}, Run: func() {
			a.setSelectedBranchExpanded(false)
		}},
		{ID: ActionTreeNarrower, Label: l10n.Tr("action.narrower"), Keys: []KeyBinding{runeBinding('[')}, Run: func() {
			a.resizeTree(-1)
		}},
		{ID: ActionTreeWider, Label: l10n.Tr("action.wider"), Keys: []KeyBinding{runeBinding(']')}, Run: func() {
			a.resizeTree(1)
		}},
		{ID: ActionDependency, Label: l10n.Tr("action.dependency"), Keys: []KeyBinding{runeBinding('d')}, Run: func() {
			if entity, err := a.Service.Get(a.selected); err == nil && len(entity.DependsOn) > 0 {
				a.selectNode(entity.DependsOn[0])
			}
		}},
		{ID: ActionBlocked, Label: l10n.Tr("action.blocked"), Keys: []KeyBinding{runeBinding('b')}, Run: func() {
			blocked := domain.Blocks(a.Service.Entities(), a.selected)
			if len(blocked) > 0 {
				a.selectNode(blocked[0])
			}
		}},
		{ID: ActionQuit, Label: l10n.Tr("action.quit"), Keys: []KeyBinding{runeBinding('q')}, Run: a.Application.Stop},
	}
	for _, action := range actions {
		if err := a.Actions.Register(action); err != nil {
			panic(err)
		}
	}
}

func (a *App) resizeTree(delta int) {
	proportion := max(1, a.Session.TreeProportion+delta)
	if proportion == a.Session.TreeProportion {
		return
	}
	a.Session.TreeProportion = proportion
	a.body.ResizeItem(a.Tree, 0, proportion)
	a.rememberSelection()
}

func (a *App) handleKey(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyCtrlC {
		a.Application.Stop()
		return nil
	}
	if !a.Status.hints {
		a.Status.SetHints(a.Actions.Hints())
		a.Status.SetTextColor(a.ColorTheme.Highlight)
	}
	if focus := a.Application.GetFocus(); focus != nil && focus != a.Tree {
		if !acceptsRuneInput(focus) && a.Actions.HandleQuit(event) {
			return nil
		}
		return event
	}
	if a.Actions.Handle(event) {
		return nil
	}
	return event
}

// quitBindingActive reports whether the quit binding acts on the current
// focus. It stays true on the tree and on navigation primitives such as
// lists, tables, and dialogs, and false while text input owns the focus,
// where the bound key has to insert its literal character.
func (a *App) quitBindingActive() bool {
	focus := a.Application.GetFocus()
	return focus == nil || focus == a.Tree || !acceptsRuneInput(focus)
}

func acceptsRuneInput(focus tview.Primitive) bool {
	switch focus.(type) {
	case *tview.Form, *tview.InputField, *tview.TextArea, *tview.DropDown:
		return true
	}
	return false
}

func (a *App) setSelectedBranchExpanded(expanded bool) {
	node := a.Tree.GetCurrentNode()
	if node == nil || len(node.GetChildren()) == 0 {
		return
	}
	id, ok := node.GetReference().(domain.ID)
	if ok {
		a.setBranchExpanded(id, expanded)
	}
}

func (a *App) toggleSelectedBranch(node *tview.TreeNode) {
	if node == nil || len(node.GetChildren()) == 0 {
		return
	}
	id, ok := node.GetReference().(domain.ID)
	if ok {
		a.setBranchExpanded(id, !node.IsExpanded())
	}
}

func (a *App) selectNode(id domain.ID) {
	a.expandAncestors(id)
	if node := a.nodes[id]; node != nil {
		a.Tree.SetCurrentNode(node)
	}
	a.Select(id)
}
