package tui

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/gdamore/tcell/v2"
)

func (a *App) registerDefaultActions() {
	actions := []Action{
		{ID: ActionParent, Label: "parent", Keys: []KeyBinding{runeBinding('u')}, Run: func() {
			if entity, err := a.Service.Get(a.selected); err == nil && entity.ParentID != "" {
				a.selectNode(entity.ParentID)
			}
		}},
		{ID: ActionChild, Label: "child", Keys: []KeyBinding{runeBinding('n')}, Run: func() {
			nodes := a.Service.Tree(a.selected)
			if len(nodes) > 0 && len(nodes[0].Children) > 0 {
				a.selectNode(nodes[0].Children[0].Entity.ID)
			}
		}},
		{ID: ActionDependency, Label: "dependency", Keys: []KeyBinding{runeBinding('d')}, Run: func() {
			if entity, err := a.Service.Get(a.selected); err == nil && len(entity.DependsOn) > 0 {
				a.selectNode(entity.DependsOn[0])
			}
		}},
		{ID: ActionBlocked, Label: "blocked", Keys: []KeyBinding{runeBinding('b')}, Run: func() {
			blocked := domain.Blocks(a.Service.Entities(), a.selected)
			if len(blocked) > 0 {
				a.selectNode(blocked[0])
			}
		}},
		{ID: ActionQuit, Label: "quit", Keys: []KeyBinding{runeBinding('q')}, Run: a.Application.Stop},
	}
	for _, action := range actions {
		if err := a.Actions.Register(action); err != nil {
			panic(err)
		}
	}
}

func (a *App) handleKey(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyCtrlC {
		a.Application.Stop()
		return nil
	}
	if focus := a.Application.GetFocus(); focus != nil && focus != a.Tree {
		return event
	}
	if a.Actions.Handle(event) {
		return nil
	}
	return event
}

func (a *App) selectNode(id domain.ID) {
	if node := a.nodes[id]; node != nil {
		a.Tree.SetCurrentNode(node)
	}
	a.Select(id)
}
