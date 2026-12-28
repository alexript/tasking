package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func verticalScrollbarThumb(offset, total, viewport, track int, enabled bool) (int, int, bool) {
	if !enabled || viewport <= 0 || track <= 0 || total <= viewport {
		return 0, 0, false
	}
	thumbHeight := track * viewport / total
	if thumbHeight < 1 {
		thumbHeight = 1
	}
	if thumbHeight > track {
		thumbHeight = track
	}
	maxOffset := total - viewport
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	thumbOffset := (track - thumbHeight) * offset / maxOffset
	return thumbOffset, thumbHeight, true
}

func drawVerticalPanelScrollbar(screen tcell.Screen, primitive tview.Primitive, offset, total int, enabled bool) {
	x, y, width, height := primitive.GetRect()
	box, ok := primitive.(interface{ GetInnerRect() (int, int, int, int) })
	if !ok {
		return
	}
	_, _, _, innerHeight := box.GetInnerRect()
	thumbOffset, thumbHeight, visible := verticalScrollbarThumb(offset, total, innerHeight, height-2, enabled)
	if !visible || width < 3 || height < 3 {
		return
	}
	barX := x + width - 1
	_, _, style, _ := screen.GetContent(barX, y+1)
	for index := 0; index < thumbHeight; index++ {
		screen.SetContent(barX, y+1+thumbOffset+index, '┃', nil, style)
	}
}
