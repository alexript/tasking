package tui

import "github.com/gdamore/tcell/v2"

type readyTable struct {
	*MouseTable
	app *App
}

func (t *readyTable) Draw(screen tcell.Screen) {
	t.MouseTable.Draw(screen)
	offset, _ := t.GetOffset()
	drawVerticalPanelScrollbar(screen, t, offset, t.GetRowCount(), t.app.Config.Bool("scrollbars"))
}
