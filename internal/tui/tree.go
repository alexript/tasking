package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const treeHorizontalScrollStep = 4

type TreeView struct {
	*tview.TreeView
	horizontalOffset int
	scrollbars       bool
}

func NewTreeView() *TreeView {
	return &TreeView{TreeView: tview.NewTreeView(), scrollbars: true}
}

func (t *TreeView) SetScrollbars(enabled bool) {
	t.scrollbars = enabled
}

func (t *TreeView) Draw(screen tcell.Screen) {
	t.clampHorizontalOffset()
	if t.horizontalOffset == 0 {
		t.TreeView.Draw(screen)
	} else {
		t.drawScrolled(screen)
	}
	if t.scrollbars {
		t.drawHorizontalScrollbar(screen)
		t.drawVerticalScrollbar(screen)
	}
}

func (t *TreeView) InputHandler() func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
	handler := t.TreeView.InputHandler()
	return func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
		switch event.Key() {
		case tcell.KeyLeft:
			t.scrollHorizontal(-treeHorizontalScrollStep)
			return
		case tcell.KeyRight:
			t.scrollHorizontal(treeHorizontalScrollStep)
			return
		}
		handler(event, setFocus)
	}
}

func (t *TreeView) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
	handler := t.TreeView.MouseHandler()
	return func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
		if event != nil {
			x, y := event.Position()
			if t.InRect(x, y) {
				switch action {
				case tview.MouseScrollLeft:
					t.scrollHorizontal(-treeHorizontalScrollStep)
					return true, nil
				case tview.MouseScrollRight:
					t.scrollHorizontal(treeHorizontalScrollStep)
					return true, nil
				}
			}
		}
		return handler(action, event, setFocus)
	}
}

func (t *TreeView) drawScrolled(screen tcell.Screen) {
	x, y, width, height := t.GetRect()
	t.TreeView.SetRect(x, y, width+t.horizontalOffset, height)
	defer t.TreeView.SetRect(x, y, width, height)
	t.TreeView.Draw(horizontalTreeScreen{
		Screen: screen, minX: x, maxX: x + width, offsetX: t.horizontalOffset,
	})
}

func (t *TreeView) scrollHorizontal(delta int) {
	t.horizontalOffset += delta
	t.clampHorizontalOffset()
}

func (t *TreeView) clampHorizontalOffset() {
	maxOffset := t.maxHorizontalOffset()
	if t.horizontalOffset > maxOffset {
		t.horizontalOffset = maxOffset
	}
	if t.horizontalOffset < 0 {
		t.horizontalOffset = 0
	}
}

func (t *TreeView) maxHorizontalOffset() int {
	_, _, width, _ := t.GetInnerRect()
	contentWidth := 0
	var visit func(node *tview.TreeNode, level int)
	visit = func(node *tview.TreeNode, level int) {
		lineWidth := level*3 + tview.TaggedStringWidth(node.GetText())
		if lineWidth > contentWidth {
			contentWidth = lineWidth
		}
		if node.IsExpanded() {
			for _, child := range node.GetChildren() {
				visit(child, level+1)
			}
		}
	}
	if root := t.GetRoot(); root != nil {
		visit(root, 0)
	}
	if contentWidth <= width {
		return 0
	}
	return contentWidth - width
}

func (t *TreeView) drawHorizontalScrollbar(screen tcell.Screen) {
	maxOffset := t.maxHorizontalOffset()
	x, y, width, height := t.GetRect()
	if maxOffset == 0 || width < 4 || height < 2 {
		return
	}
	_, _, innerWidth, _ := t.GetInnerRect()
	trackWidth := width - 2
	thumbWidth := trackWidth * innerWidth / (innerWidth + maxOffset)
	if thumbWidth < 1 {
		thumbWidth = 1
	}
	thumbOffset := (trackWidth - thumbWidth) * t.horizontalOffset / maxOffset
	_, _, style, _ := screen.GetContent(x+1, y+height-1)
	for index := 0; index < thumbWidth; index++ {
		screen.SetContent(x+1+thumbOffset+index, y+height-1, '━', nil, style)
	}
}

func (t *TreeView) drawVerticalScrollbar(screen tcell.Screen) {
	thumbOffset, thumbHeight, visible := t.verticalScrollbar()
	if !visible {
		return
	}
	x, y, width, _ := t.GetRect()
	_, _, style, _ := screen.GetContent(x+width-1, y+1)
	for index := 0; index < thumbHeight; index++ {
		screen.SetContent(x+width-1, y+1+thumbOffset+index, '┃', nil, style)
	}
}

func (t *TreeView) verticalScrollbar() (int, int, bool) {
	if !t.scrollbars {
		return 0, 0, false
	}
	_, _, width, height := t.GetRect()
	_, _, _, innerHeight := t.GetInnerRect()
	totalHeight := t.GetRowCount()
	if totalHeight <= innerHeight || innerHeight <= 0 || width < 3 || height < 3 {
		return 0, 0, false
	}
	trackHeight := height - 2
	thumbHeight := trackHeight * innerHeight / totalHeight
	if thumbHeight < 1 {
		thumbHeight = 1
	}
	maxOffset := totalHeight - innerHeight
	offset := t.GetScrollOffset()
	if offset > maxOffset {
		offset = maxOffset
	}
	thumbOffset := (trackHeight - thumbHeight) * offset / maxOffset
	return thumbOffset, thumbHeight, true
}

type horizontalTreeScreen struct {
	tcell.Screen
	minX    int
	maxX    int
	offsetX int
}

func (s horizontalTreeScreen) Size() (int, int) {
	width, height := s.Screen.Size()
	return width + s.offsetX, height
}

func (s horizontalTreeScreen) SetContent(x, y int, primary rune, combining []rune, style tcell.Style) {
	x -= s.offsetX
	if x < s.minX || x >= s.maxX {
		return
	}
	s.Screen.SetContent(x, y, primary, combining, style)
}

func (s horizontalTreeScreen) GetContent(x, y int) (rune, []rune, tcell.Style, int) {
	x -= s.offsetX
	if x < s.minX || x >= s.maxX {
		return ' ', nil, tcell.StyleDefault, 1
	}
	return s.Screen.GetContent(x, y)
}
