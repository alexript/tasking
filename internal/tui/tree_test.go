package tui

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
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

func TestTreeUpAtFirstEntitySelectsGroupHeader(t *testing.T) {
	app, epic, _, _, second, groupID := groupedApp(t)
	groupNode := app.epicGroups.nodes[groupID]
	sectionNode := app.epicGroups.section
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(100, 20)
	app.Tree.SetRect(0, 0, 100, 20)

	// Up from the first row of the ungrouped section lands on the section
	// header: the current node, the Details panel, and the group actions all
	// describe the same header, exactly as they do after a mouse click.
	app.selectNode(second.ID)
	app.Tree.InputHandler()(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone), func(tview.Primitive) {})
	app.Tree.Draw(screen)
	if app.Tree.GetCurrentNode() != sectionNode {
		t.Fatal("Up at the first ungrouped row did not select the section header")
	}
	if text := app.Details.GetText(true); !strings.Contains(text, l10n.Tr("tui.tree_ungrouped")) {
		t.Fatalf("section header selection did not show the section summary:\n%s", text)
	}

	// The same boundary applies below a group header, and group actions
	// become available for the keyboard just as they are for the mouse.
	app.selectNode(epic.ID)
	app.Tree.InputHandler()(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone), func(tview.Primitive) {})
	app.Tree.Draw(screen)
	if app.Tree.GetCurrentNode() != groupNode {
		t.Fatal("Up at the first grouped row did not select the group header")
	}
	if app.selected != epic.ID {
		t.Fatalf("header selection changed the session selection to %q", app.selected)
	}
	if text := app.Details.GetText(true); !strings.Contains(text, "Research") {
		t.Fatalf("group header selection did not show the group summary:\n%s", text)
	}
	if !app.Actions.Available(ActionGroupRename) {
		t.Fatal("group.rename is not available on the keyboard-selected group header")
	}

	// Down from the header returns to its first epic.
	app.Tree.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), func(tview.Primitive) {})
	app.Tree.Draw(screen)
	if app.Tree.GetCurrentNode() != app.nodes[epic.ID] {
		t.Fatal("Down from the group header did not return to the epic")
	}
}

func TestTreeUpToGroupHeaderEnablesGroupRename(t *testing.T) {
	app, epic, _, _, _, groupID := groupedApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(100, 20)
	app.Tree.SetRect(0, 0, 100, 20)
	app.selectNode(epic.ID)
	app.Tree.Draw(screen)

	// Up onto the group header must make group.rename available and the R
	// key must open the rename form without a mouse click (BUG-01MAS79CWGFP2W27C962814YZ8).
	app.Tree.InputHandler()(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone), func(tview.Primitive) {})
	app.Tree.Draw(screen)
	if app.Tree.GetCurrentNode() != app.epicGroups.nodes[groupID] {
		t.Fatal("Up did not select the group header")
	}
	if !app.Actions.Available(ActionGroupRename) {
		t.Fatal("group.rename stays unavailable on the keyboard-selected group header")
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'R', tcell.ModNone))
	if app.activeGroupForm == nil || app.activeGroupForm.create {
		t.Fatal("R did not open the group rename form")
	}
}

func TestTreeRootIsHiddenFromRenderingNavigationAndSession(t *testing.T) {
	app, _, story, _, _, groupID := groupedApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(100, 12)
	app.Tree.SetRect(0, 0, 100, 12)
	app.Tree.Draw(screen)
	screen.Show()
	content := simulationText(screen, 100, 12)
	if strings.Contains(content, "tasking") {
		t.Fatalf("project root is visible in the tree:\n%s", content)
	}
	lines := strings.Split(content, "\n")
	if len(lines) < 2 || !strings.Contains(lines[1], "Research") {
		t.Fatalf("first visible tree row is not the first group:\n%s", content)
	}

	first := app.epicGroups.nodes[groupID]
	app.Tree.SetCurrentNode(first)
	app.Tree.InputHandler()(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone), func(tview.Primitive) {})
	app.Tree.Draw(screen)
	if app.Tree.GetCurrentNode() != first {
		t.Fatal("keyboard navigation selected the hidden project root")
	}

	app.selectNode(story.ID)
	app.setBranchExpanded(story.ID, false)
	app.flushSession()
	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	if reopened.Tree.GetCurrentNode() != reopened.nodes[story.ID] || reopened.selected != story.ID {
		t.Fatal("selected entity was not restored below the hidden root")
	}
	if reopened.nodes[story.ID].IsExpanded() {
		t.Fatal("collapsed entity was not restored below the hidden root")
	}
	reopened.Tree.SetRect(0, 0, 100, 12)
	reopened.Tree.Draw(screen)
	if reopened.Tree.GetCurrentNode() == reopened.Tree.GetRoot() {
		t.Fatal("drawing restored the hidden project root as the current node")
	}
}

func TestTreeBranchKeyboardMouseAndSession(t *testing.T) {
	app, task := newTestApp(t)
	storyID := task.ParentID
	app.selectNode(storyID)
	app.Application.SetFocus(app.Tree)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(120, 23)
	app.Layout().SetRect(0, 0, 120, 19)
	app.Layout().Draw(screen)
	if _, _, visible := app.Tree.verticalScrollbar(); !visible {
		t.Fatal("expanded tree should have a vertical scrollbar")
	}

	app.handleKey(tcell.NewEventKey(tcell.KeyRune, '-', tcell.ModNone))
	if app.nodes[storyID].IsExpanded() || app.isExpanded(storyID) {
		t.Fatal("collapse key left the branch expanded")
	}
	screen.Clear()
	app.Layout().Draw(screen)
	if content := simulationText(screen, 120, 23); strings.Contains(content, "Task title") {
		t.Fatalf("collapsed branch still shows its child:\n%s", content)
	}
	if _, _, visible := app.Tree.verticalScrollbar(); visible {
		t.Fatal("collapsed tree still has a vertical scrollbar")
	}
	app.flushSession()
	loaded, err := state.Load(app.Service.Root())
	if err != nil || !containsString(loaded.Collapsed, string(storyID)) {
		t.Fatalf("saved session = %#v, error = %v", loaded, err)
	}

	x, y, _, _ := app.Tree.GetInnerRect()
	storyRow := -1
	for index, node := range app.Tree.visibleNodes() {
		if node == app.nodes[storyID] {
			storyRow = index
			break
		}
	}
	if storyRow < 0 {
		t.Fatal("collapsed story is not visible")
	}
	mouse := app.Tree.MouseHandler()
	consumed, _ := mouse(tview.MouseLeftClick, tcell.NewEventMouse(x+1, y+storyRow, tcell.Button1, tcell.ModNone), func(tview.Primitive) {})
	if !consumed || !app.nodes[storyID].IsExpanded() || containsString(app.Session.Collapsed, string(storyID)) {
		t.Fatal("mouse click did not expand the collapsed branch")
	}

	app.handleKey(tcell.NewEventKey(tcell.KeyRune, '-', tcell.ModNone))
	app.flushSession()
	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	if reopened.isExpanded(storyID) {
		t.Fatal("collapsed branch was not restored")
	}
	reopened.selectNode(task.ID)
	if !reopened.isExpanded(storyID) || !reopened.nodes[storyID].IsExpanded() {
		t.Fatal("selecting a descendant did not expand its collapsed ancestor")
	}

	reopened.selectNode(storyID)
	reopened.Application.SetFocus(reopened.Tree)
	event := reopened.handleKey(tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone))
	if event == nil {
		t.Fatal("space was consumed before the tree")
	}
	reopened.Tree.InputHandler()(event, func(tview.Primitive) {})
	if reopened.nodes[storyID].IsExpanded() || !containsString(reopened.Session.Collapsed, string(storyID)) {
		t.Fatal("space did not collapse the selected branch")
	}
}

func TestTreePartialExpansionKeepsUnlistedBranchesExpanded(t *testing.T) {
	app, task := newTestApp(t)
	storyID := task.ParentID
	app.updateSession(func(s *state.Session) {
		s.Expanded = []string{string(storyID)}
		s.Collapsed = []string{}
	})
	if !app.isExpanded(task.ID) {
		t.Fatal("an unlisted branch collapsed in a partial session")
	}
	app.setBranchExpanded(storyID, false)
	if app.isExpanded(storyID) || !app.isExpanded(task.ID) {
		t.Fatal("explicit and default expansion states are inconsistent")
	}
}

func TestTreeEntityColumnsAreAlignedAndSelected(t *testing.T) {
	app, task := newTestApp(t)
	priorityText := fmt.Sprintf("p%d", task.Priority)
	app.Config.Values["nerdfont"] = "never"
	app.ApplyPreferences()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(100, 8)
	app.Tree.SetRect(0, 0, 100, 8)
	app.Tree.Draw(screen)
	screen.Show()
	content := simulationText(screen, 100, 8)
	lines := strings.Split(content, "\n")
	attributeX, priorityX := -1, -1
	for _, row := range []struct {
		title     string
		attribute string
	}{{"Epic title", "EPI OPN"}, {"Story title", "STO OPN"}, {"Task title", "TSK RDY"}} {
		line := ""
		for _, candidate := range lines {
			if strings.Contains(candidate, row.title) {
				line = candidate
				break
			}
		}
		if line == "" {
			t.Fatalf("tree does not contain %q:\n%s", row.title, content)
		}
		if got := treeColumnOf(line, row.attribute); attributeX == -1 {
			attributeX = got
		} else if got != attributeX {
			t.Fatalf("attribute column for %q = %d, want %d:\n%s", row.title, got, attributeX, content)
		}
		if got := treeColumnOf(line, priorityText); priorityX == -1 {
			priorityX = got
		} else if got != priorityX {
			t.Fatalf("priority column for %q = %d, want %d:\n%s", row.title, got, priorityX, content)
		}
	}
	for _, wanted := range []string{"EPI OPN", "STO OPN", "TSK RDY", "OPN", "RDY"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("tree does not contain complete attribute %q:\n%s", wanted, content)
		}
	}
	selectedY := -1
	for y := range lines {
		if strings.Contains(lines[y], "Task title") {
			selectedY = y
			break
		}
	}
	titleX := treeColumnOf(lines[selectedY], "Task title")
	for _, x := range []int{attributeX, priorityX, titleX} {
		_, _, style, _ := screen.GetContent(x, selectedY)
		_, background, _ := style.Decompose()
		if background != app.ColorTheme.Styles.MoreContrastBackgroundColor {
			t.Fatalf("selected background at x=%d = %v, want %v (attributes=%d priority=%d title=%d y=%d):\n%s", x, background, app.ColorTheme.Styles.MoreContrastBackgroundColor, attributeX, priorityX, titleX, selectedY, content)
		}
	}
}

func TestTreeEntityColumnsAtSupportedSizes(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, task := newTestApp(t)
			priorityText := fmt.Sprintf("p%d", task.Priority)
			app.Config.Values["nerdfont"] = "never"
			app.ApplyPreferences()
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(size.width, size.height)
			app.Layout().SetRect(0, 0, size.width, size.height)
			app.Layout().Draw(screen)
			screen.Show()
			content := simulationText(screen, size.width, size.height)
			attributeX, priorityX := -1, -1
			for _, row := range []struct{ title, attribute string }{{"Epic title", "EPI OPN"}, {"Story title", "STO OPN"}, {"Task title", "TSK RDY"}} {
				for _, line := range strings.Split(content, "\n") {
					if !strings.Contains(line, row.title) {
						continue
					}
					if got := treeColumnOf(line, row.attribute); got < 0 || (attributeX >= 0 && got != attributeX) {
						t.Fatalf("attribute alignment for %q = %d, want %d:\n%s", row.title, got, attributeX, content)
					} else {
						attributeX = got
					}
					if got := treeColumnOf(line, priorityText); got < 0 || (priorityX >= 0 && got != priorityX) {
						t.Fatalf("priority alignment for %q = %d, want %d:\n%s", row.title, got, priorityX, content)
					} else {
						priorityX = got
					}
					break
				}
			}
		})
	}
}

func TestTreeEntityColumnsPreserveTitlesOnNarrowScreens(t *testing.T) {
	app, task := newTestApp(t)
	priority := domain.DefaultPriority
	for _, entity := range app.Service.Entities() {
		if err := app.Service.Update(t.Context(), entity.ID, service.UpdateInput{Priority: &priority}); err != nil {
			t.Fatal(err)
		}
	}
	if updated, err := app.Service.Get(task.ID); err != nil {
		t.Fatal(err)
	} else {
		task = updated
	}
	app.Refresh()
	priorityText := fmt.Sprintf("p%d", task.Priority)
	app.Config.Values["nerdfont"] = "never"
	app.ApplyPreferences()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(40, 8)
	app.Tree.SetRect(0, 0, 44, 8)
	app.Tree.Draw(screen)
	screen.Show()
	content := simulationText(screen, 44, 8)
	for _, wanted := range []string{"EPI", "STO", "TSK", priorityText[:4], "Epic", "Story", "Task"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("narrow tree does not contain %q:\n%s", wanted, content)
		}
	}
	for _, unwanted := range []string{"EPI OPN", "STO OPN", "TSK RDY", "open", "ready"} {
		if strings.Contains(content, unwanted) {
			t.Fatalf("narrow tree retains full attribute %q:\n%s", unwanted, content)
		}
	}
}

func TestTreeHorizontalScrollKeepsEntityColumnsFixed(t *testing.T) {
	app, task := newTestApp(t)
	priority := domain.DefaultPriority
	for _, entity := range app.Service.Entities() {
		if err := app.Service.Update(t.Context(), entity.ID, service.UpdateInput{Priority: &priority}); err != nil {
			t.Fatal(err)
		}
	}
	if updated, err := app.Service.Get(task.ID); err != nil {
		t.Fatal(err)
	} else {
		task = updated
	}
	app.Refresh()
	priorityText := fmt.Sprintf("p%d", task.Priority)
	app.Config.Values["nerdfont"] = "never"
	app.ApplyPreferences()
	app.nodes[task.ID].SetText(semanticText("Task title with a long suffix and END-MARKER", app.ColorTheme.Styles.PrimaryTextColor))
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 8)
	app.Tree.SetRect(0, 0, 80, 8)
	app.Tree.Draw(screen)
	before := simulationText(screen, 80, 8)
	attributeX := treeColumnOf(before, "EPI OPN")
	priorityX := treeColumnOf(before, priorityText)
	if attributeX < 0 || priorityX < 0 || strings.Contains(before, "END-MARKER") {
		t.Fatalf("unexpected initial tree:\n%s", before)
	}
	for range 20 {
		app.Tree.InputHandler()(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), func(tview.Primitive) {})
	}
	app.Tree.Draw(screen)
	screen.Show()
	after := simulationText(screen, 80, 8)
	if !strings.Contains(after, "END-MARKER") {
		t.Fatalf("title suffix is not reachable:\n%s", after)
	}
	if got := treeColumnOf(after, "EPI OPN"); got != attributeX {
		t.Fatalf("attribute moved from %d to %d:\n%s", attributeX, got, after)
	}
	if got := treeColumnOf(after, priorityText); got != priorityX {
		t.Fatalf("priority moved from %d to %d:\n%s", priorityX, got, after)
	}
	if app.Tree.GetCurrentNode() != app.nodes[task.ID] {
		t.Fatal("horizontal scrolling changed the selected entity")
	}
}

func TestTreeCtrlArrowBindingsPersistAndRemainMainScoped(t *testing.T) {
	app, task := newTestApp(t)
	storyID := task.ParentID
	app.selectNode(storyID)
	app.Application.SetFocus(app.Details)
	if got := app.Actions.byKey[KeyBinding{Key: tcell.KeyLeft, Mod: tcell.ModCtrl}]; got != ActionCollapse {
		t.Fatalf("Ctrl+Left action = %s", got)
	}
	if got := app.Actions.byKey[KeyBinding{Key: tcell.KeyRight, Mod: tcell.ModCtrl}]; got != ActionExpand {
		t.Fatalf("Ctrl+Right action = %s", got)
	}
	hints := app.Actions.Hints()
	if strings.Count(hints, app.Actions.actions[ActionCollapse].Label) != 1 || !strings.Contains(hints, "Ctrl+"+tcell.KeyNames[tcell.KeyLeft]) {
		t.Fatalf("collapse hints = %q", hints)
	}
	for _, width := range []int{120, 80} {
		if fitted := fitHints(" "+hints+" ", width); !strings.Contains(fitted, "?") {
			t.Fatalf("hints at width %d lost help access: %q", width, fitted)
		}
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModCtrl)); event != nil {
		t.Fatal("Ctrl+Left was not consumed on the main page")
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone)); event == nil {
		t.Fatal("ordinary Right was consumed by Ctrl+Right binding")
	}
	if app.nodes[storyID].IsExpanded() || !containsString(app.Session.Collapsed, string(storyID)) {
		t.Fatal("Ctrl+Left did not collapse and save the selected branch")
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 24)
	app.Layout().SetRect(0, 0, 80, 24)
	app.Layout().Draw(screen)
	if content := simulationText(screen, 80, 24); strings.Contains(content, "Task title") {
		t.Fatalf("Ctrl+Left left the child visible:\n%s", content)
	}
	app.flushSession()
	loaded, err := state.Load(app.Service.Root())
	if err != nil || !containsString(loaded.Collapsed, string(storyID)) {
		t.Fatalf("saved Ctrl+Left state = %#v, error = %v", loaded, err)
	}

	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	if reopened.isExpanded(storyID) {
		t.Fatal("Ctrl+Left collapse was not restored")
	}
	reopened.Application.SetFocus(reopened.Details)
	if event := reopened.handleKey(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModCtrl)); event != nil {
		t.Fatal("Ctrl+Right was not consumed with Details focused")
	}
	if !reopened.nodes[storyID].IsExpanded() || containsString(reopened.Session.Collapsed, string(storyID)) {
		t.Fatal("Ctrl+Right did not expand and clear the collapsed state")
	}
	settings := reopened.ShowSettings()
	event := reopened.handleKey(tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModCtrl))
	if event == nil || !reopened.nodes[storyID].IsExpanded() {
		t.Fatal("Ctrl+Left escaped the main-page action scope")
	}
	settings.Close()
}

func TestTreeMarkersStayFixedAcrossLocalesAndExpansion(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	markerX := -1
	for _, locale := range []string{"en-US", "ru-RU"} {
		app, task := newTestApp(t)
		if err := l10n.SetLocale(locale); err != nil {
			t.Fatal(err)
		}
		app.Config.Values["nerdfont"] = "never"
		app.ApplyPreferences()
		screen := tcell.NewSimulationScreen("UTF-8")
		if err := screen.Init(); err != nil {
			t.Fatal(err)
		}
		screen.SetSize(80, 8)
		app.Tree.SetRect(0, 0, 80, 8)
		draw := func() string {
			app.Tree.Draw(screen)
			screen.Show()
			return simulationText(screen, 80, 8)
		}
		before := treeColumnOf(draw(), "EPI OPN")
		if before < 0 {
			t.Fatal("fixed marker is missing")
		}
		if markerX >= 0 && before != markerX {
			t.Fatalf("marker moved between locales: %d -> %d", markerX, before)
		}
		markerX = before
		app.setBranchExpanded(task.ParentID, false)
		afterCollapse := treeColumnOf(draw(), "EPI OPN")
		if afterCollapse != before {
			t.Fatalf("marker moved after collapse: %d -> %d", before, afterCollapse)
		}
		app.setBranchExpanded(task.ParentID, true)
		for range 10 {
			app.Tree.InputHandler()(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), func(tview.Primitive) {})
		}
		if afterScroll := treeColumnOf(draw(), "EPI OPN"); afterScroll != before {
			t.Fatalf("marker moved after horizontal scroll: %d -> %d", before, afterScroll)
		}
		screen.Fini()
	}
}

func TestTreeColumnLayoutDegeneratesDeterministically(t *testing.T) {
	app, _ := newTestApp(t)
	for _, test := range []struct {
		width, mode, attributes, priority int
	}{{100, 0, 7, 3}, {30, 1, 3, 3}, {20, 2, 3, 0}, {10, 2, 0, 0}} {
		app.Tree.SetRect(0, 0, test.width, 8)
		layout := app.Tree.columnLayout()
		if layout.mode != test.mode || layout.attributes != test.attributes || layout.priority != test.priority {
			t.Fatalf("layout at %d = %+v, want mode/attributes/priority %d/%d/%d", test.width, layout, test.mode, test.attributes, test.priority)
		}
	}
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

// treeColumnOf returns the rune column of text in the first screen row that
// contains it; flat byte offsets are unstable when multi-byte runes appear in
// the rows above the measured one.
func treeColumnOf(content, text string) int {
	for _, line := range strings.Split(content, "\n") {
		if index := strings.Index(line, text); index >= 0 {
			return utf8.RuneCountInString(line[:index])
		}
	}
	return -1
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
	longNode := tview.NewTreeNode("󰙅 Очень длинное название сущности с далёким END-MARKER")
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
