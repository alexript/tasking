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

// SetFinishedFunc wraps the finished handler installed by tview.Form: while
// the list is open, Escape only closes the list and closeList returns the
// focus to the field, whereas the default form behavior would treat it as
// "done" and reset the focus to the first item. All other keys keep the form
// behavior (Tab and Enter move on, Escape with a closed list falls through).
func (v *dropDownView) SetFinishedFunc(handler func(key tcell.Key)) tview.FormItem {
	v.DropDown.SetFinishedFunc(func(key tcell.Key) {
		if key == tcell.KeyEscape && v.IsOpen() {
			return
		}
		if handler != nil {
			handler(key)
		}
	})
	return v
}

// anyDropDownOpen reports whether a wrapped drop-down of one of the forms
// currently holds an open list. Form and screen input captures pass Escape
// through while it is true, so the event reaches the drop-down and tview
// closes the list instead of the enclosing form or screen.
func anyDropDownOpen(forms ...*focusedForm) bool {
	for _, form := range forms {
		for index := 0; index < form.GetFormItemCount(); index++ {
			if view, ok := form.GetFormItem(index).(*dropDownView); ok && view.IsOpen() {
				return true
			}
		}
	}
	return false
}

func (v *dropDownView) Draw(screen tcell.Screen) {
	if v.IsOpen() {
		v.app.openDropDown = v
	} else if v.app.openDropDown == v {
		v.app.openDropDown = nil
	}
	selectedStyle := tcell.StyleDefault.
		Foreground(v.app.ColorTheme.Styles.PrimitiveBackgroundColor).
		Background(v.app.ColorTheme.Highlight)
	if isMonochromeScreen(screen) {
		selectedStyle = monochromeSelectionStyle()
	}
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
	// focusedForm stretches the field to the row minus one reserved cell, so
	// the indicator at the item's right edge always hugs the input area and
	// never covers its text; when focused it doubles as the right focus
	// marker (drawFocusMarkers skips the right ┃ for drop-downs).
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
