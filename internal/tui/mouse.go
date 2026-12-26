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

// MouseTable routes a single left click to row selection (the table's
// selection-changed callback updates previews) and reserves the activate
// callback for a double click or the Enter key, so an accidental click cannot
// navigate away from the screen.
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
		if event != nil && t.InRect(event.Position()) {
			switch action {
			case tview.MouseLeftClick:
				row, column := t.CellAt(event.Position())
				setFocus(t)
				t.Select(row, column)
				return true, nil
			case tview.MouseLeftDoubleClick:
				if t.activate == nil {
					break
				}
				row, column := t.CellAt(event.Position())
				setFocus(t)
				t.Select(row, column)
				t.activate(row, column)
				return true, nil
			}
		}
		return handler(action, event, setFocus)
	}
}
