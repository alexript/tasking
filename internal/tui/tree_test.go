package tui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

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
