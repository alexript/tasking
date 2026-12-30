package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// monochromeSelectionStyle marks the selected row with reverse video and bold
// on the default terminal foreground. When Colors()==0, tcell's sendFgBg
// ignores backgrounds and XORs reverse depending on foreground luminance; an
// invalid (default) foreground skips that luminance branch and preserves
// AttrReverse and AttrBold verbatim, guaranteeing SGR 7 + SGR 1 output.
func monochromeSelectionStyle() tcell.Style {
	return tcell.StyleDefault.Foreground(tcell.ColorDefault).Background(tcell.ColorDefault).Reverse(true).Bold(true)
}

// isMonochromeScreen checks screen color support rather than NO_COLOR directly:
// tcell's tScreen reports Colors()==0 under NO_COLOR, whereas SimulationScreen
// (used by UX sessions running inside a NO_COLOR shell) still supports colors.
func isMonochromeScreen(screen tcell.Screen) bool {
	return screen != nil && screen.Colors() == 0
}

func applyMonochromeListStyle(list *tview.List) {
	if list == nil {
		return
	}
	list.SetSelectedStyle(monochromeSelectionStyle())
	list.SetHighlightFullLine(true)
}

func (a *App) newList() *tview.List {
	list := tview.NewList()
	a.lists = append(a.lists, list)
	return list
}

func (a *App) applyMonochromeStyles(screen tcell.Screen) {
	if !isMonochromeScreen(screen) {
		return
	}
	for _, list := range a.lists {
		applyMonochromeListStyle(list)
	}
	for _, node := range a.nodes {
		if node != nil {
			node.SetSelectedTextStyle(monochromeSelectionStyle())
		}
	}
}
