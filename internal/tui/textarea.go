package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type scrollableTextArea struct {
	*tview.TextArea
	app *App
}

func newScrollableTextArea(app *App) *scrollableTextArea {
	area := &scrollableTextArea{TextArea: tview.NewTextArea(), app: app}
	area.SetWrap(true)
	return area
}

func (a *scrollableTextArea) Draw(screen tcell.Screen) {
	a.TextArea.Draw(screen)
	thumbOffset, thumbHeight, visible := a.verticalScrollbar()
	if !visible {
		return
	}
	x, y, width, _ := a.textViewport()
	barX := x + width - 1
	_, _, style, _ := screen.GetContent(barX, y)
	for index := 0; index < thumbHeight; index++ {
		screen.SetContent(barX, y+thumbOffset+index, '┃', nil, style)
	}
}

func (a *scrollableTextArea) verticalScrollbar() (int, int, bool) {
	_, _, width, height := a.textViewport()
	if !a.app.Config.Bool("scrollbars") || width <= 0 || height <= 0 {
		return 0, 0, false
	}
	totalHeight := len(tview.WordWrap(a.GetText(), width))
	offset, _ := a.GetOffset()
	return verticalScrollbarThumb(offset, totalHeight, height, height, a.app.Config.Bool("scrollbars"))
}

func (a *scrollableTextArea) textViewport() (int, int, int, int) {
	x, y, width, height := a.GetInnerRect()
	labelWidth := a.GetLabelWidth()
	if labelWidth == 0 {
		labelWidth = tview.TaggedStringWidth(a.GetLabel())
	}
	if labelWidth > width {
		labelWidth = width
	}
	width -= labelWidth
	if fieldWidth := a.GetFieldWidth(); fieldWidth > 0 && fieldWidth < width {
		width = fieldWidth
	}
	if fieldHeight := a.GetFieldHeight(); fieldHeight > 0 && fieldHeight < height {
		height = fieldHeight
	}
	return x, y, width, height
}
