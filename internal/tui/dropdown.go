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
		dropDown.SetTextOptions("  ", "", "", "", "")
		return &dropDownView{DropDown: dropDown, app: a}
	}
	return item
}

func (v *dropDownView) Draw(screen tcell.Screen) {
	selectedStyle := tcell.StyleDefault.
		Foreground(v.app.ColorTheme.Styles.PrimitiveBackgroundColor).
		Background(v.app.ColorTheme.Highlight)
	v.DropDown.SetListStyles(
		tcell.StyleDefault.
			Foreground(v.app.ColorTheme.Styles.PrimaryTextColor).
			Background(v.app.ColorTheme.Styles.MoreContrastBackgroundColor),
		selectedStyle,
	)
	v.DropDown.SetFocusedStyle(tcell.StyleDefault.
		Foreground(v.app.ColorTheme.Styles.PrimaryTextColor).
		Background(v.app.ColorTheme.Styles.MoreContrastBackgroundColor))
	v.DropDown.Draw(screen)
	v.drawSelectionMarker(screen, selectedStyle)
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

func (v *dropDownView) drawSelectionMarker(screen tcell.Screen, selectedStyle tcell.Style) {
	if !v.IsOpen() {
		return
	}
	_, y, _, _ := v.GetInnerRect()
	width, height := screen.Size()
	minY := max(0, y-v.GetOptionCount())
	maxY := min(height, y+v.GetOptionCount()+1)
	for row := minY; row < maxY; row++ {
		if row == y {
			continue
		}
		for column := 0; column < width; column++ {
			_, _, style, _ := screen.GetContent(column, row)
			if style == selectedStyle {
				screen.SetContent(column, row, '>', nil, style)
				return
			}
		}
	}
}
