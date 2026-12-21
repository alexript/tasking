package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const dropDownNerdFontIcon = '󰁃'

type dropDownView struct {
	*tview.DropDown
	app *App
}

func baseFormPrimitive(primitive tview.Primitive) tview.Primitive {
	if view, ok := primitive.(*dropDownView); ok {
		return view.DropDown
	}
	return primitive
}

func (a *App) formItem(item tview.FormItem) tview.FormItem {
	if dropDown, ok := item.(*tview.DropDown); ok {
		return &dropDownView{DropDown: dropDown, app: a}
	}
	return item
}

func (v *dropDownView) Draw(screen tcell.Screen) {
	v.DropDown.Draw(screen)
	x, y, width, height := v.GetRect()
	if width <= 0 || height <= 0 {
		return
	}
	color := v.app.ColorTheme.Muted
	if v.HasFocus() {
		color = v.app.ColorTheme.Highlight
	}
	_, _, style, _ := screen.GetContent(x+width-1, y)
	symbol := '▼'
	if v.app.nerdFontEnabled() {
		symbol = dropDownNerdFontIcon
	}
	screen.SetContent(x+width-1, y, symbol, nil, style.Foreground(color))
}
