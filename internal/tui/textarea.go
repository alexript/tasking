package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/rivo/uniseg"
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
	_, _, width, height := a.textViewport()
	textWidth := width
	if a.scrollbarColumnReserved(width) {
		textWidth--
	}
	fieldHeight, fieldWidth := a.GetFieldHeight(), a.GetFieldWidth()
	a.TextArea.SetSize(height, textWidth)
	a.TextArea.Draw(screen)
	a.TextArea.SetSize(fieldHeight, fieldWidth)
	if !a.scrollbarColumnReserved(width) {
		return
	}
	x, y, _, _ := a.textViewport()
	barX := x + textWidth
	textStyle := a.GetTextStyle()
	for row := 0; row < height; row++ {
		screen.SetContent(barX, y+row, ' ', nil, textStyle)
	}
	thumbOffset, thumbHeight, visible := a.verticalScrollbar()
	if !visible {
		return
	}
	style := textStyle.Foreground(a.app.ColorTheme.Muted)
	for index := 0; index < thumbHeight; index++ {
		screen.SetContent(barX, y+thumbOffset+index, '┃', nil, style)
	}
}

func (a *scrollableTextArea) scrollbarColumnReserved(width int) bool {
	return width > 1 && a.app.Config.Bool("scrollbars")
}

func (a *scrollableTextArea) verticalScrollbar() (int, int, bool) {
	_, _, width, height := a.textViewport()
	if !a.scrollbarColumnReserved(width) || height <= 0 {
		return 0, 0, false
	}
	totalHeight := textAreaLineCount(a.GetText(), width-1)
	offset, _ := a.GetOffset()
	return verticalScrollbarThumb(offset, totalHeight, height, height, true)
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
	x += labelWidth
	width -= labelWidth
	if fieldWidth := a.GetFieldWidth(); fieldWidth > 0 && fieldWidth < width {
		width = fieldWidth
	}
	if fieldHeight := a.GetFieldHeight(); fieldHeight > 0 && fieldHeight < height {
		height = fieldHeight
	}
	return x, y, width, height
}

// textAreaLineCount counts wrapped lines using the same rules as tview.TextArea
// with wrap and word wrap enabled (uniseg line breaks, tab width and breaks at
// the last line or grapheme opportunity once lineWidth exceeds width).
func textAreaLineCount(text string, width int) int {
	if text == "" || width <= 0 {
		return 0
	}
	lines := 1
	lineWidth, widthSinceLineBreak := 0, 0
	lastGraphemeBreak, lastLineBreak := false, false
	state := -1
	rest := text
	for len(rest) > 0 {
		var cluster string
		var boundaries int
		cluster, rest, boundaries, state = uniseg.StepString(rest, state)
		clusterWidth := boundaries >> uniseg.ShiftWidth
		if cluster == "\t" {
			clusterWidth = tview.TabSize
		}
		lineWidth += clusterWidth
		widthSinceLineBreak += clusterWidth

		if lineWidth <= width {
			if boundaries&uniseg.MaskLine == uniseg.LineMustBreak && (len(rest) > 0 || uniseg.HasTrailingLineBreakInString(cluster)) {
				lines++
				lineWidth = 0
				lastGraphemeBreak, lastLineBreak, widthSinceLineBreak = false, false, 0
				continue
			}
		} else if lastLineBreak {
			lines++
			lineWidth = widthSinceLineBreak
			lastLineBreak = false
		} else if lastGraphemeBreak {
			lines++
			lineWidth = clusterWidth
			lastLineBreak = false
		}

		if boundaries&uniseg.MaskLine == uniseg.LineCanBreak {
			lastLineBreak = true
			widthSinceLineBreak = 0
		}
		lastGraphemeBreak = true
	}
	return lines
}
