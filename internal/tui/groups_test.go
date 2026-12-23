package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/gdamore/tcell/v2"
)

// groupedApp returns an app where the first epic (holding a nested story and
// task) belongs to the "Research" group and a second epic stays ungrouped.
func groupedApp(t *testing.T) (*App, *domain.Entity, *domain.Entity, *domain.Entity, *domain.Entity, state.GroupID) {
	t.Helper()
	app, task := newTestApp(t)
	story, err := app.Service.Get(task.ParentID)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := app.Service.Get(story.ParentID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Second epic"})
	if err != nil {
		t.Fatal(err)
	}
	group, err := app.Service.CreateGroup("Research", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.AssignEpic(epic.ID, group.ID); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	return app, epic, story, task, second, group.ID
}

func TestTreeShowsGroupsAndUngroupedSection(t *testing.T) {
	app, epic, _, _, second, groupID := groupedApp(t)
	children := app.Tree.GetRoot().GetChildren()
	if len(children) != 2 {
		t.Fatalf("root children = %d, want group and ungrouped sections", len(children))
	}
	if id, ok := children[0].GetReference().(state.GroupID); !ok || id != groupID {
		t.Fatalf("first section reference = %#v, want group %s", children[0].GetReference(), groupID)
	}
	if _, ok := children[1].GetReference().(ungroupedSection); !ok {
		t.Fatalf("second section reference = %#v, want ungrouped section", children[1].GetReference())
	}
	if got := children[0].GetChildren(); len(got) != 1 || got[0] != app.nodes[epic.ID] {
		t.Fatalf("group children = %v, want the epic node", got)
	}
	if got := children[1].GetChildren(); len(got) != 1 || got[0] != app.nodes[second.ID] {
		t.Fatalf("ungrouped children = %v, want the second epic node", got)
	}
	if label := children[0].GetText(); !strings.Contains(label, "Research") || !strings.Contains(label, "1") {
		t.Fatalf("group label = %q", label)
	}
	if app.epicGroups.nodes[groupID] != children[0] {
		t.Fatal("group node was not registered")
	}
	if got, ok := app.epicGroups.groupOf(epic.ID); !ok || got != groupID {
		t.Fatalf("groupOf(%s) = %s, %t", epic.ID, got, ok)
	}
	if got := app.epicGroups.ungrouped; len(got) != 1 || got[0] != second.ID {
		t.Fatalf("ungrouped epics = %v", got)
	}
}

func TestTreeGroupNodesKeepEntityNesting(t *testing.T) {
	app, _, story, task, _, _ := groupedApp(t)
	storyNode := app.nodes[story.ID]
	if storyNode == nil {
		t.Fatal("story node was not built")
	}
	if got := storyNode.GetChildren(); len(got) != 1 || got[0] != app.nodes[task.ID] {
		t.Fatalf("story children = %v, want the task node", got)
	}
	if columns, ok := app.Tree.columns[app.nodes[task.ID]]; !ok || !strings.Contains(columns.attributes, "task") {
		t.Fatalf("task columns = %#v", columns)
	}
}

func TestTreeGroupOrderFollowsUserState(t *testing.T) {
	app, _, _, _, _, _ := groupedApp(t)
	second, err := app.Service.CreateGroup("Бета", nil)
	if err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	children := app.Tree.GetRoot().GetChildren()
	if len(children) != 3 {
		t.Fatalf("root children = %d, want two groups and ungrouped", len(children))
	}
	if id, _ := children[1].GetReference().(state.GroupID); id != second.ID {
		t.Fatalf("second group = %s, want %s", id, second.ID)
	}
	if got := children[1].GetChildren(); len(got) != 0 {
		t.Fatalf("empty group has children = %v", got)
	}
	if label := children[1].GetText(); !strings.Contains(label, "Бета") || !strings.Contains(label, "0") {
		t.Fatalf("empty group label = %q", label)
	}
}

func TestTreeGroupSelectionShowsSummary(t *testing.T) {
	app, epic, _, _, second, groupID := groupedApp(t)
	app.Select(second.ID)

	app.selectTreeNode(app.epicGroups.nodes[groupID])
	details := app.Details.GetText(true)
	if !strings.Contains(details, "Research") || !strings.Contains(details, string(groupID)) {
		t.Fatalf("group details = %q", details)
	}
	if !strings.Contains(details, "Epic title") || strings.Contains(details, "Second epic") {
		t.Fatalf("group details list = %q", details)
	}
	if text := app.Dependencies.GetText(true); text != "" {
		t.Fatalf("dependencies = %q, want empty", text)
	}
	if app.selected != second.ID {
		t.Fatalf("selected = %s, want %s", app.selected, second.ID)
	}

	app.selectTreeNode(app.epicGroups.section)
	sectionDetails := app.Details.GetText(true)
	if !strings.Contains(sectionDetails, "Ungrouped") || !strings.Contains(sectionDetails, "Second epic") {
		t.Fatalf("ungrouped details = %q", sectionDetails)
	}
	if app.selected != second.ID {
		t.Fatalf("selected after section = %s, want %s", app.selected, second.ID)
	}
	if got := app.epicGroups.epics[groupID]; len(got) != 1 || got[0] != epic.ID {
		t.Fatalf("group epics = %v", got)
	}
}

func TestTreeGroupExpansionPersists(t *testing.T) {
	app, _, _, _, _, groupID := groupedApp(t)
	app.Tree.SetCurrentNode(app.epicGroups.nodes[groupID])
	app.Application.SetFocus(app.Tree)
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, '-', tcell.ModNone)); event != nil {
		t.Fatal("collapse key escaped the main page")
	}
	if app.epicGroups.nodes[groupID].IsExpanded() || !containsString(app.Session.Collapsed, string(groupID)) {
		t.Fatal("collapse key did not collapse the group branch")
	}
	app.flushSession()
	loaded, err := state.Load(app.Service.Root())
	if err != nil || !containsString(loaded.Collapsed, string(groupID)) {
		t.Fatalf("saved session = %#v, error = %v", loaded, err)
	}

	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	if reopened.isExpandedID(string(groupID)) {
		t.Fatal("collapsed group was not restored")
	}
	if node := reopened.epicGroups.nodes[groupID]; node != nil && node.IsExpanded() {
		t.Fatal("restored group node is expanded")
	}
}

func TestTreeSelectingEpicExpandsItsGroup(t *testing.T) {
	app, epic, _, _, _, groupID := groupedApp(t)
	app.setGroupBranch(groupID, false)
	if app.epicGroups.nodes[groupID].IsExpanded() {
		t.Fatal("group did not collapse")
	}
	app.selectNode(epic.ID)
	if !app.epicGroups.nodes[groupID].IsExpanded() {
		t.Fatal("selecting an epic did not expand its group")
	}
	if !containsString(app.Session.Expanded, string(groupID)) {
		t.Fatal("group expansion was not persisted")
	}
	if app.Tree.GetCurrentNode() != app.nodes[epic.ID] {
		t.Fatal("current node is not the selected epic")
	}
}

func TestTreeDeletedGroupMovesEpicsToUngrouped(t *testing.T) {
	app, epic, _, _, second, groupID := groupedApp(t)
	if err := app.Service.DeleteGroup(groupID); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	children := app.Tree.GetRoot().GetChildren()
	if len(children) != 1 {
		t.Fatalf("root children = %d, want only the ungrouped section", len(children))
	}
	if _, ok := children[0].GetReference().(ungroupedSection); !ok {
		t.Fatalf("single section reference = %#v, want ungrouped", children[0].GetReference())
	}
	if got := children[0].GetChildren(); len(got) != 2 {
		t.Fatalf("ungrouped children = %d, want both epics", len(got))
	}
	if _, ok := app.epicGroups.groupOf(epic.ID); ok {
		t.Fatal("deleted group still claims the epic")
	}
	if got := app.epicGroups.ungrouped; len(got) != 2 || got[0] != epic.ID || got[1] != second.ID {
		t.Fatalf("ungrouped epics = %v", got)
	}
}

func TestTreeNarrowPanelsRenderGroupsAndUnicodeNames(t *testing.T) {
	app, _, _, _, second, _ := groupedApp(t)
	name := "Исследования 🚀 и разработка " + strings.Repeat("длинное ", 6)
	group, err := app.Service.CreateGroup(name, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.MoveEpic(second.ID, group.ID); err != nil {
		t.Fatal(err)
	}
	app.Refresh()
	app.Config.Values["nerdfont"] = "never"
	app.ApplyPreferences()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(30, 8)
	app.Tree.SetRect(0, 0, 30, 8)
	app.Tree.Draw(screen)
	screen.Show()
	content := simulationText(screen, 30, 8)
	if !strings.Contains(content, "Иссл") {
		t.Fatalf("narrow tree dropped the unicode group name:\n%s", content)
	}
	if !strings.Contains(content, "Epic") {
		t.Fatalf("narrow tree dropped entity titles:\n%s", content)
	}
}

func TestTreeUngroupedSectionExpansionPersists(t *testing.T) {
	app, _, _, _, _, _ := groupedApp(t)
	app.Tree.SetCurrentNode(app.epicGroups.section)
	app.setSelectedBranchExpanded(false)
	if app.epicGroups.section.IsExpanded() || !containsString(app.Session.Collapsed, ungroupedSessionKey) {
		t.Fatal("ungrouped section did not collapse")
	}
	app.setBranchExpandedID(ungroupedSessionKey, app.epicGroups.section, true)
	if !app.epicGroups.section.IsExpanded() || containsString(app.Session.Collapsed, ungroupedSessionKey) {
		t.Fatal("ungrouped section did not expand")
	}
}
