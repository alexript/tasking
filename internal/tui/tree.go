package tui

import (
	"github.com/alexript/tasking/internal/domain"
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
	t.SetRect(innerX+t.layout.prefix, innerY, innerWidth-t.layout.prefix, innerHeight)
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
	x, y, _, height := t.GetInnerRect()
	offset := t.GetScrollOffset()
	for index := offset; index < len(nodes) && index-offset < height; index++ {
		node := nodes[index]
		columns, exists := t.columns[node]
		if !exists {
			continue
		}
		attributes := columns.attributes
		if t.layout.mode == 1 {
			attributes = columns.compact
		} else if t.layout.mode == 2 {
			attributes = columns.minimal
		}
		rowY := y + index - offset
		selected := node == t.GetCurrentNode()
		if selected {
			style := node.GetSelectedTextStyle()
			for column := 0; column < t.layout.prefix; column++ {
				screen.SetContent(x+column, rowY, ' ', nil, style)
			}
		}
		tview.Print(screen, attributes, x, rowY, t.layout.attributes, tview.AlignLeft, tcell.ColorDefault)
		if t.layout.priority > 0 {
			tview.Print(screen, columns.priority, x+t.layout.attributes+1, rowY, t.layout.priority, tview.AlignLeft, tcell.ColorDefault)
		}
		if selected {
			_, background, _ := node.GetSelectedTextStyle().Decompose()
			for column := 0; column < t.layout.prefix; column++ {
				primary, combining, style, _ := screen.GetContent(x+column, rowY)
				screen.SetContent(x+column, rowY, primary, combining, style.Background(background))
			}
		}
	}
}

func (t *TreeView) columnLayout() treeColumnLayout {
	_, _, width, _ := t.GetInnerRect()
	nodes := t.visibleNodes()
	priorityWidth := 0
	fullWidth, compactWidth, minimalWidth := 0, 0, 0
	for _, node := range nodes {
		columns, exists := t.columns[node]
		if !exists {
			continue
		}
		fullWidth = max(fullWidth, tview.TaggedStringWidth(columns.attributes))
		compactWidth = max(compactWidth, tview.TaggedStringWidth(columns.compact))
		minimalWidth = max(minimalWidth, tview.TaggedStringWidth(columns.minimal))
		priorityWidth = max(priorityWidth, tview.TaggedStringWidth(columns.priority))
	}
	if fullWidth == 0 || width <= 1 {
		return treeColumnLayout{}
	}
	indentWidth := t.maxIndentWidth()
	full := newTreeColumnLayout(fullWidth, priorityWidth, 0)
	if width-full.prefix >= indentWidth+12 {
		return full
	}
	compact := newTreeColumnLayout(compactWidth, priorityWidth, 1)
	if width-compact.prefix >= indentWidth+8 {
		return compact
	}
	minimal := newTreeColumnLayout(minimalWidth, priorityWidth, 2)
	if width-minimal.prefix >= indentWidth+4 {
		return minimal
	}
	minimal = newTreeColumnLayout(minimalWidth, 0, 2)
	minimal.attributes = min(minimal.attributes, width-1)
	minimal.prefix = minimal.attributes
	if minimal.prefix > 0 && minimal.prefix < width {
		minimal.prefix++
	}
	return minimal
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

func (t *TreeView) maxIndentWidth() int {
	root := t.GetRoot()
	if root == nil {
		return 0
	}
	maximum := 0
	var visit func(*tview.TreeNode, int)
	visit = func(node *tview.TreeNode, depth int) {
		if depth >= t.topLevel {
			maximum = max(maximum, (depth-t.topLevel)*3)
		}
		if !node.IsExpanded() {
			return
		}
		for _, child := range node.GetChildren() {
			visit(child, depth+1)
		}
	}
	visit(root, 0)
	return maximum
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
		case tcell.KeyUp:
			previous := t.GetCurrentNode()
			handler(event, setFocus)
			// A boundary Up must not move the focus from an entity onto a
			// group or section header: the selection and the Details panel
			// would silently switch to the group listing while the session
			// selection keeps pointing at the entity. Headers stay reachable
			// with Down and the mouse.
			if current := t.GetCurrentNode(); previous != current && treeNodeIsEntity(previous) && !treeNodeIsEntity(current) {
				t.SetCurrentNode(previous)
			}
			return
		}
		handler(event, setFocus)
	}
}

// treeNodeIsEntity reports whether the node references an entity; group and
// section headers reference group state, and the hidden project root carries
// no reference at all.
func treeNodeIsEntity(node *tview.TreeNode) bool {
	if node == nil {
		return false
	}
	_, ok := node.GetReference().(domain.ID)
	return ok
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
	x += t.layout.prefix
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
