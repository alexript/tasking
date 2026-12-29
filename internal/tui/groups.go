package tui

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/rivo/tview"
)

// ungroupedSessionKey persists the expansion of the permanent ungrouped
// section; the prefix cannot collide with entity or group identifiers.
const ungroupedSessionKey = "tasking.ungrouped"

// ungroupedSection is the reference of the permanent "Ungrouped" tree node;
// it is not an entity and not a stored group.
type ungroupedSection struct{}

// treeGroups holds the epic group definitions and memberships that shape the
// main tree, together with the tree nodes representing each group.
type treeGroups struct {
	order     []state.GroupID
	names     map[state.GroupID]string
	epicOf    map[domain.ID]state.GroupID
	epics     map[state.GroupID][]domain.ID
	ungrouped []domain.ID
	nodes     map[state.GroupID]*tview.TreeNode
	section   *tview.TreeNode
}

func newTreeGroups() *treeGroups {
	return &treeGroups{
		names:  map[state.GroupID]string{},
		epicOf: map[domain.ID]state.GroupID{},
		epics:  map[state.GroupID][]domain.ID{},
		nodes:  map[state.GroupID]*tview.TreeNode{},
	}
}

func (g *treeGroups) add(group state.UserEpicGroup) {
	if _, exists := g.names[group.ID]; exists {
		return
	}
	g.names[group.ID] = group.Name
	g.order = append(g.order, group.ID)
}

func (g *treeGroups) assign(epicID domain.ID, groupID state.GroupID) {
	if _, known := g.names[groupID]; !known {
		return
	}
	if _, exists := g.epicOf[epicID]; exists {
		return
	}
	g.epicOf[epicID] = groupID
}

func (g *treeGroups) groupOf(epicID domain.ID) (state.GroupID, bool) {
	groupID, ok := g.epicOf[epicID]
	return groupID, ok
}

// setBranch persists the expansion of one group node.
func (a *App) setGroupBranch(groupID state.GroupID, expanded bool) {
	a.setBranchExpandedID(string(groupID), a.epicGroups.nodes[groupID], expanded)
}

// loadTreeGroups shapes group definitions and memberships into the tree's
// group data. The listing and the service tree are passed in by the caller so
// a single read per refresh serves both the fingerprint and the build.
// Damaged user state surfaces through the status bar while the tree still
// renders the records that loaded successfully.
func (a *App) loadTreeGroups(listing service.GroupListing, treeNodes []*service.Node) *treeGroups {
	groups := newTreeGroups()
	active := map[state.GroupID]bool{}
	for _, group := range listing.Groups {
		if group.DeletedAt != nil {
			continue
		}
		groups.add(group)
		active[group.ID] = true
	}
	activeEpics := map[domain.ID]bool{}
	for _, node := range treeNodes {
		activeEpics[node.Entity.ID] = true
	}
	for _, membership := range listing.Memberships {
		if membership.DeletedAt != nil || !active[membership.GroupID] || !activeEpics[membership.EpicID] {
			continue
		}
		groups.assign(membership.EpicID, membership.GroupID)
	}
	return groups
}

// groupNode builds the tree node for one epic group; the reference is the
// group ID, so group nodes never resolve to an entity.
func (a *App) groupNode(groupID state.GroupID, epics []*service.Node) *tview.TreeNode {
	name := a.epicGroups.names[groupID]
	count := semanticText(fmt.Sprintf("%d", len(epics)), a.ColorTheme.Muted)
	label := semanticText(name, a.ColorTheme.Accent) + semanticText(" · ", a.ColorTheme.Muted) + count
	node := tview.NewTreeNode(label).
		SetReference(groupID).
		SetExpanded(a.isExpandedID(string(groupID)))
	node.SetTextStyle(a.treeTextStyle()).SetSelectedTextStyle(a.treeSelectedStyle())
	a.epicGroups.nodes[groupID] = node
	for _, child := range epics {
		node.AddChild(a.treeNode(child))
	}
	return node
}

// ungroupedNode builds the permanent "Ungrouped" section node.
func (a *App) ungroupedNode(epics []*service.Node) *tview.TreeNode {
	count := semanticText(fmt.Sprintf("%d", len(epics)), a.ColorTheme.Muted)
	label := semanticText(l10n.Tr("tui.tree_ungrouped"), a.ColorTheme.Muted) + semanticText(" · ", a.ColorTheme.Muted) + count
	node := tview.NewTreeNode(label).
		SetReference(ungroupedSection{}).
		SetExpanded(a.isExpandedID(ungroupedSessionKey))
	node.SetTextStyle(a.treeTextStyle()).SetSelectedTextStyle(a.treeSelectedStyle())
	for _, child := range epics {
		node.AddChild(a.treeNode(child))
	}
	return node
}

// selectTreeNode routes tree selection to the entity details or to the group
// summary; group and section nodes never resolve to an entity.
func (a *App) selectTreeNode(node *tview.TreeNode) {
	if node == nil {
		return
	}
	switch reference := node.GetReference().(type) {
	case domain.ID:
		a.Select(reference)
	case state.GroupID, ungroupedSection:
		a.showGroupNode(node)
	}
}

// showGroupNode renders the summary of a group or the ungrouped section in
// the details panel. The selection stays on the last entity, so the session
// selected ID keeps working as before.
func (a *App) showGroupNode(node *tview.TreeNode) {
	var details strings.Builder
	var epics []domain.ID
	switch reference := node.GetReference().(type) {
	case state.GroupID:
		name := a.epicGroups.names[reference]
		if name == "" {
			return
		}
		epics = a.epicGroups.epics[reference]
		fmt.Fprintf(&details, "[::b]%s[::-]\n\n%s %s\n",
			semanticText(name, a.ColorTheme.Accent),
			semanticText(l10n.Tr("tui.id"), a.ColorTheme.Muted), reference)
	case ungroupedSection:
		epics = a.epicGroups.ungrouped
		details.WriteString("[::b]" + semanticText(l10n.Tr("tui.tree_ungrouped"), a.ColorTheme.Accent) + "[::-]\n\n")
	default:
		return
	}
	details.WriteString("\n[::b]" + semanticText(l10n.Tr("tui.group_epics"), a.ColorTheme.Highlight) + "[::-]\n")
	refs := a.Service.Refs(epics)
	if len(refs) == 0 {
		details.WriteString(semanticText(l10n.Tr("tui.group_empty"), a.ColorTheme.Muted) + "\n")
	}
	for _, ref := range refs {
		if ref.Missing {
			continue
		}
		fmt.Fprintf(&details, "- %s %s %s\n", ref.ID,
			semanticText(ref.Title, a.ColorTheme.KindColor(string(ref.Kind))),
			semanticText("["+stateLabel(ref.State)+"]", a.ColorTheme.StateColor(string(ref.State))))
	}
	a.Details.SetText(details.String())
	a.Dependencies.SetText("")
}
