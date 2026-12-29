package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
)

func TestRefreshReusesUnchangedTree(t *testing.T) {
	app, task := newTestApp(t)
	app.Refresh()
	firstRoot := app.Tree.GetRoot()
	firstNode := app.nodes[task.ID]
	if firstRoot == nil || firstNode == nil {
		t.Fatal("tree was not built")
	}
	if app.treeCache == nil {
		t.Fatal("refresh did not populate the tree cache")
	}
	app.Refresh()
	if app.Tree.GetRoot() != firstRoot {
		t.Fatal("unchanged refresh rebuilt the tree root")
	}
	if app.nodes[task.ID] != firstNode {
		t.Fatal("unchanged refresh rebuilt entity nodes")
	}
	if app.selected != task.ID {
		t.Fatalf("selection = %q, want %q", app.selected, task.ID)
	}
	if got := app.Details.GetText(false); !strings.Contains(got, task.Title) {
		t.Fatalf("details after cached refresh = %q", got)
	}
}

func TestRefreshRebuildsTreeOnTitleChange(t *testing.T) {
	app, task := newTestApp(t)
	app.Refresh()
	firstNode := app.nodes[task.ID]
	renamed := "Renamed task title"
	if err := app.Service.Update(t.Context(), task.ID, service.UpdateInput{Title: &renamed}); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	node := app.nodes[task.ID]
	if node == nil || node == firstNode {
		t.Fatal("title change did not rebuild the tree node")
	}
	if !strings.Contains(node.GetText(), renamed) {
		t.Fatalf("node label = %q, want %q", node.GetText(), renamed)
	}
	if app.selected != task.ID {
		t.Fatalf("selection = %q, want %q", app.selected, task.ID)
	}
}

func TestRefreshRebuildsTreeOnPriorityChange(t *testing.T) {
	app, task := newTestApp(t)
	app.Refresh()
	firstNode := app.nodes[task.ID]
	priority := int64(7)
	if err := app.Service.Update(t.Context(), task.ID, service.UpdateInput{Priority: &priority}); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	if node := app.nodes[task.ID]; node == nil || node == firstNode {
		t.Fatal("priority change did not rebuild the tree node")
	}
}

func TestRefreshRebuildsTreeOnCompletion(t *testing.T) {
	app, task := newTestApp(t)
	app.Refresh()
	firstNode := app.nodes[task.ID]
	if err := app.Service.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	node := app.nodes[task.ID]
	if node == nil || node == firstNode {
		t.Fatal("completion did not rebuild the tree node")
	}
	columns, exists := app.Tree.columns[node]
	if !exists {
		t.Fatal("rebuilt node has no column data")
	}
	if !strings.Contains(columns.attributes, treeStateMarker(domain.StateDone)) {
		t.Fatalf("node attributes = %q, want done marker", columns.attributes)
	}
}

func TestRefreshRebuildsTreeOnThemeChange(t *testing.T) {
	app, _ := newTestApp(t)
	app.Refresh()
	firstRoot := app.Tree.GetRoot()
	colors := theme.Default()
	colors.Accent = tcell.NewRGBColor(10, 200, 30)
	app.ColorTheme = colors
	app.Refresh()
	if app.Tree.GetRoot() == firstRoot {
		t.Fatal("theme change did not rebuild the tree")
	}
}

func TestRefreshRebuildsTreeOnGroupChange(t *testing.T) {
	app, _, _, _, second, _ := groupedApp(t)
	firstRoot := app.Tree.GetRoot()
	group, err := app.Service.CreateGroup("Archive", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.AssignEpic(second.ID, group.ID); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	if app.Tree.GetRoot() == firstRoot {
		t.Fatal("group change did not rebuild the tree")
	}
	children := app.Tree.GetRoot().GetChildren()
	if len(children) != 3 {
		t.Fatalf("root children = %d, want two group sections and ungrouped", len(children))
	}
	if label := children[1].GetText(); !strings.Contains(label, "Archive") {
		t.Fatalf("second group label = %q, want Archive section", label)
	}
}

func TestRefreshRebuildsTreeOnDelete(t *testing.T) {
	app, task := newTestApp(t)
	app.Refresh()
	firstNode := app.nodes[task.ID]
	if err := app.Service.Delete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	if node := app.nodes[task.ID]; node != nil && node == firstNode {
		t.Fatal("deletion did not rebuild the tree node")
	}
}
