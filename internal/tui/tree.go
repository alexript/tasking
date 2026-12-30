package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const treeHorizontalScrollStep = 4

type treeColumns struct {
	attributes string
	compact    string
	minimal    string
	priority   string
}

type treeColumnLayout struct {
	attributes int
	priority   int
	prefix     int
	mode       int
}

type TreeView struct {
	*tview.TreeView
	horizontalOffset int
	topLevel         int
	scrollbars       bool
	border           bool
	columns          map[*tview.TreeNode]treeColumns
	layout           treeColumnLayout
}

func NewTreeView() *TreeView {
	return &TreeView{TreeView: tview.NewTreeView(), scrollbars: true, columns: map[*tview.TreeNode]treeColumns{}}
}

func (t *TreeView) SetBorder(show bool) *TreeView {
	t.border = show
	t.TreeView.SetBorder(show)
	return t
}

func (t *TreeView) SetTopLevel(topLevel int) *TreeView {
	t.topLevel = topLevel
	t.TreeView.SetTopLevel(topLevel)
	return t
}

func (t *TreeView) ClearColumns() {
	t.columns = map[*tview.TreeNode]treeColumns{}
}

func (t *TreeView) SetColumns(node *tview.TreeNode, attributes, compact, minimal, priority string) {
	t.columns[node] = treeColumns{attributes: attributes, compact: compact, minimal: minimal, priority: priority}
}

func (t *TreeView) SetScrollbars(enabled bool) {
	t.scrollbars = enabled
}

func (t *TreeView) Draw(screen tcell.Screen) {
	t.layout = t.columnLayout()
	t.clampHorizontalOffset()
	if t.layout.prefix == 0 {
		if t.horizontalOffset == 0 {
			t.TreeView.Draw(screen)
		} else {
			t.drawScrolled(screen)
		}
	} else {
		t.drawColumns(screen)
	}
	if t.scrollbars {
		t.drawHorizontalScrollbar(screen)
		t.drawVerticalScrollbar(screen)
	}
}

func (t *TreeView) drawColumns(screen tcell.Screen) {
	outerX, outerY, outerWidth, outerHeight := t.GetRect()
	t.Box.DrawForSubclass(screen, t)
	innerX, innerY, innerWidth, innerHeight := t.GetInnerRect()
	t.TreeView.SetBorder(false)
	t.SetRect(innerX, innerY, innerWidth-t.layout.prefix, innerHeight)
	if t.horizontalOffset == 0 {
		t.TreeView.Draw(screen)
	} else {
		t.drawScrolled(screen)
	}
	t.SetRect(outerX, outerY, outerWidth, outerHeight)
	t.TreeView.SetBorder(t.border)
	t.drawFixedColumns(screen)
}

func (t *TreeView) drawFixedColumns(screen tcell.Screen) {
	nodes := t.visibleNodes()
	x, y, width, height := t.GetInnerRect()
	right := x + width
	if _, _, visible := t.verticalScrollbar(); visible {
		outerX, _, outerWidth, _ := t.GetRect()
		right = min(right, outerX+outerWidth-1)
	}
	markersX := right - t.layout.attributes
	priorityX := markersX
	if t.layout.priority > 0 {
		priorityX = markersX - t.layout.priority - 1
	}
	offset := t.GetScrollOffset()
	for index := offset; index < len(nodes) && index-offset < height; index++ {
		node := nodes[index]
		columns, exists := t.columns[node]
		if !exists {
			continue
		}
		attributes := columns.attributes
		if t.layout.mode != 0 {
			attributes = columns.compact
			if t.layout.mode == 2 {
				attributes = columns.minimal
			}
		}
		rowY := y + index - offset
		if t.layout.priority > 0 {
			tview.Print(screen, columns.priority, priorityX, rowY, t.layout.priority, tview.AlignLeft, tcell.ColorDefault)
		}
		if t.layout.attributes > 0 {
			tview.Print(screen, attributes, markersX, rowY, t.layout.attributes, tview.AlignRight, tcell.ColorDefault)
		}
		if node == t.GetCurrentNode() {
			foreground, background, _ := node.GetSelectedTextStyle().Decompose()
			for column := 0; column < right-x; column++ {
				primary, combining, style, _ := screen.GetContent(x+column, rowY)
				if isMonochromeScreen(screen) {
					screen.SetContent(x+column, rowY, primary, combining, monochromeSelectionStyle())
				} else {
					screen.SetContent(x+column, rowY, primary, combining, style.Foreground(foreground).Background(background))
				}
			}
		}
	}
}

func (t *TreeView) columnLayout() treeColumnLayout {
	_, _, width, _ := t.GetInnerRect()
	priorityWidth := 0
	fullWidth := 0
	for _, columns := range t.columns {
		fullWidth = max(fullWidth, tview.TaggedStringWidth(columns.attributes))
		priorityWidth = max(priorityWidth, tview.TaggedStringWidth(columns.priority))
	}
	if fullWidth == 0 || width <= 1 {
		return treeColumnLayout{}
	}
	if width < fullWidth+priorityWidth+18 {
		priorityWidth = min(priorityWidth, 8)
	}
	full := newTreeColumnLayout(fullWidth, priorityWidth, 0)
	if width-full.prefix >= 24 {
		return full
	}
	compactWidth := 0
	for _, columns := range t.columns {
		compactWidth = max(compactWidth, tview.TaggedStringWidth(columns.compact))
	}
	compactWidth = min(fullWidth, compactWidth)
	compact := newTreeColumnLayout(compactWidth, priorityWidth, 1)
	if width-compact.prefix >= 16 {
		return compact
	}
	minimalWidth := 0
	for _, columns := range t.columns {
		minimalWidth = max(minimalWidth, tview.TaggedStringWidth(columns.minimal))
	}
	minimalWidth = min(fullWidth, minimalWidth)
	if minimal := newTreeColumnLayout(minimalWidth, 0, 2); width-minimal.prefix >= 8 {
		return minimal
	}
	return treeColumnLayout{mode: 2}
}

func newTreeColumnLayout(attributes, priority, mode int) treeColumnLayout {
	prefix := attributes
	if priority > 0 {
		prefix += 1 + priority
	}
	if prefix > 0 {
		prefix++
	}
	return treeColumnLayout{attributes: attributes, priority: priority, prefix: prefix, mode: mode}
}

func (t *TreeView) visibleNodes() []*tview.TreeNode {
	root := t.GetRoot()
	if root == nil {
		return nil
	}
	var nodes []*tview.TreeNode
	var visit func(*tview.TreeNode, int)
	visit = func(node *tview.TreeNode, depth int) {
		if depth >= t.topLevel {
			nodes = append(nodes, node)
		}
		if !node.IsExpanded() {
			return
		}
		for _, child := range node.GetChildren() {
			visit(child, depth+1)
		}
	}
	visit(root, 0)
	return nodes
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
	width -= t.layout.prefix
	if width <= 0 {
		return 0
	}
	contentWidth := 0
	var visit func(node *tview.TreeNode, level int)
	visit = func(node *tview.TreeNode, level int) {
		if level >= t.topLevel {
			lineWidth := (level-t.topLevel)*3 + tview.TaggedStringWidth(node.GetText())
			if lineWidth > contentWidth {
				contentWidth = lineWidth
			}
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
	width -= t.layout.prefix
	if maxOffset == 0 || width < 4 || height < 2 {
		return
	}
	_, _, innerWidth, _ := t.GetInnerRect()
	innerWidth -= t.layout.prefix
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
