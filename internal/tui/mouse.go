package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func normalizeSingleClick(action tview.MouseAction) tview.MouseAction {
	switch action {
	case tview.MouseLeftDoubleClick:
		return tview.MouseLeftClick
	case tview.MouseMiddleDoubleClick:
		return tview.MouseMiddleClick
	case tview.MouseRightDoubleClick:
		return tview.MouseRightClick
	default:
		return action
	}
}

type MouseTable struct {
	*tview.Table
	activate func(row, column int)
}

func NewMouseTable() *MouseTable {
	return &MouseTable{Table: tview.NewTable()}
}

func (t *MouseTable) SetMouseActivateFunc(activate func(row, column int)) {
	t.activate = activate
}

func (t *MouseTable) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(tview.Primitive)) (bool, tview.Primitive) {
	handler := t.Table.MouseHandler()
	return func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(tview.Primitive)) (bool, tview.Primitive) {
		if action == tview.MouseLeftClick && event != nil && t.activate != nil && t.InRect(event.Position()) {
			row, column := t.CellAt(event.Position())
			setFocus(t)
			t.Select(row, column)
			t.activate(row, column)
			return true, nil
		}
		return handler(action, event, setFocus)
	}
}
