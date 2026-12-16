package tui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestTreeViewVerticalScrollbar(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(40, 25)

	tree := NewTreeView()
	tree.SetRect(0, 0, 30, 8)
	tree.SetBorder(true)
	root := tview.NewTreeNode("root").SetExpanded(true)
	for index := 0; index < 11; index++ {
		root.AddChild(tview.NewTreeNode(strings.Repeat("long entity title ", index+1)))
	}
	tree.SetRoot(root).SetCurrentNode(root)
	tree.Draw(screen)
	if offset, size, visible := tree.verticalScrollbar(); !visible || offset != 0 || size != 3 {
		t.Fatalf("initial scrollbar = offset %d, size %d, visible %t", offset, size, visible)
	}
	if char, _, _, _ := screen.GetContent(29, 1); char != '┃' {
		t.Fatalf("vertical thumb rune = %q", char)
	}

	handler := tree.InputHandler()
	handler(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone), func(tview.Primitive) {})
	tree.Draw(screen)
	if tree.GetScrollOffset() != 6 {
		t.Fatalf("end navigation offset = %d", tree.GetScrollOffset())
	}
	if offset, size, visible := tree.verticalScrollbar(); !visible || offset != 3 || size != 3 {
		t.Fatalf("scrolled scrollbar = offset %d, size %d, visible %t", offset, size, visible)
	}

	root.SetExpanded(false)
	tree.Draw(screen)
	if _, _, visible := tree.verticalScrollbar(); visible {
		t.Fatal("collapsed tree still has a vertical scrollbar")
	}
	root.SetExpanded(true)
	tree.SetRect(0, 0, 30, 20)
	tree.Draw(screen)
	if _, _, visible := tree.verticalScrollbar(); visible {
		t.Fatal("large viewport still has a vertical scrollbar")
	}
	tree.SetRect(0, 0, 30, 8)
	tree.Draw(screen)
	if _, _, visible := tree.verticalScrollbar(); !visible {
		t.Fatal("scrollbar did not return after resizing")
	}

	for range 4 {
		handler(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), func(tview.Primitive) {})
	}
	tree.Draw(screen)
	if tree.horizontalOffset == 0 {
		t.Fatal("vertical scrollbar broke horizontal scrolling")
	}
	tree.SetScrollbars(false)
	if _, _, visible := tree.verticalScrollbar(); visible {
		t.Fatal("scrollbars setting did not disable the vertical scrollbar")
	}
	tree.SetRoot(tview.NewTreeNode("short root")).SetCurrentNode(nil)
	tree.SetScrollbars(true)
	tree.Draw(screen)
	if _, _, visible := tree.verticalScrollbar(); visible {
		t.Fatal("updated short tree still has a vertical scrollbar")
	}
}

func TestTreeScrollbarPreference(t *testing.T) {
	app, _ := newTestApp(t)
	app.Config.Values["scrollbars"] = false
	app.ApplyPreferences()
	if app.Tree.scrollbars {
		t.Fatal("scrollbars preference was not applied")
	}
}

func TestTreeViewHorizontalScroll(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(30, 6)

	tree := NewTreeView()
	tree.SetRect(0, 0, 30, 6)
	tree.SetBorder(true)
	root := tview.NewTreeNode("root").SetExpanded(true)
	longNode := tview.NewTreeNode("a very long entity title with a hidden END-MARKER")
	root.AddChild(longNode)
	tree.SetRoot(root).SetCurrentNode(longNode)
	tree.Draw(screen)
	if content := simulationText(screen, 30, 6); strings.Contains(content, "END-MARKER") {
		t.Fatalf("long label was not clipped before scrolling:\n%s", content)
	}

	handler := tree.InputHandler()
	for range 30 {
		handler(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), func(tview.Primitive) {})
	}
	tree.Draw(screen)
	content := simulationText(screen, 30, 6)
	if !strings.Contains(content, "END-MARKER") {
		t.Fatalf("horizontal scrolling did not reveal the label suffix:\n%s", content)
	}
	if !strings.Contains(content, "━") {
		t.Fatalf("horizontal scrollbar was not drawn:\n%s", content)
	}
	if tree.GetCurrentNode() != longNode {
		t.Fatal("horizontal scrolling changed the selected node")
	}

	for range 30 {
		handler(tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModNone), func(tview.Primitive) {})
	}
	if tree.horizontalOffset != 0 {
		t.Fatalf("horizontal offset = %d, want 0", tree.horizontalOffset)
	}
}
