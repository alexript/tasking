package tui

import (
	"encoding/binary"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/rivo/tview"
)

// treeCache keeps the previously built main tree together with the fingerprint
// of everything that shapes it. A refresh with an unchanged fingerprint reuses
// the built tview nodes, group sections and column data instead of re-walking
// the whole project and re-creating the widgets.
type treeCache struct {
	fingerprint uint64
	nodes       map[domain.ID]*tview.TreeNode
	groups      *treeGroups
}

const (
	fingerprintOffset64 uint64 = 14695981039346656037
	fingerprintPrime64  uint64 = 1099511628211
)

func mixFingerprint(hash *uint64, value string) {
	for index := 0; index < len(value); index++ {
		*hash ^= uint64(value[index])
		*hash *= fingerprintPrime64
	}
	*hash ^= 0
	*hash *= fingerprintPrime64
}

// treeFingerprint combines the service entity fingerprint with the epic group
// listing, the locale and the theme signature: exactly the inputs the visible
// tree labels depend on.
func (a *App) treeFingerprint(listing service.GroupListing) uint64 {
	hash := a.Service.TreeFingerprint()
	mixFingerprint(&hash, l10n.Locale())
	mixFingerprint(&hash, themeSignature(a.ColorTheme))
	for _, group := range listing.Groups {
		if group.DeletedAt != nil {
			continue
		}
		mixFingerprint(&hash, string(group.ID))
		mixFingerprint(&hash, group.Name)
		mixFingerprint(&hash, string(binary.LittleEndian.AppendUint64(nil, uint64(group.Position))))
	}
	for _, membership := range listing.Memberships {
		if membership.DeletedAt != nil {
			continue
		}
		mixFingerprint(&hash, string(membership.EpicID))
		mixFingerprint(&hash, string(membership.GroupID))
	}
	return hash
}

func (a *App) refresh() {
	listing, err := a.Service.UserGroups()
	if err != nil {
		a.setError(err)
	}
	fingerprint := a.treeFingerprint(listing)
	if cached := a.treeCache; cached != nil && a.Tree.GetRoot() != nil && fingerprint == cached.fingerprint {
		a.nodes = cached.nodes
		a.epicGroups = cached.groups
		a.restoreSelection()
		return
	}
	a.rebuildTree(fingerprint, listing)
	a.restoreSelection()
}

func (a *App) rebuildTree(fingerprint uint64, listing service.GroupListing) {
	a.nodes = map[domain.ID]*tview.TreeNode{}
	a.Tree.ClearColumns()
	root := tview.NewTreeNode("tasking").SetExpanded(true)
	a.Tree.SetRoot(root).SetCurrentNode(root)
	treeNodes := a.Service.Tree("")
	a.epicGroups = a.loadTreeGroups(listing, treeNodes)
	byGroup := map[state.GroupID][]*service.Node{}
	var ungrouped []*service.Node
	for _, node := range treeNodes {
		if groupID, ok := a.epicGroups.groupOf(node.Entity.ID); ok {
			byGroup[groupID] = append(byGroup[groupID], node)
			a.epicGroups.epics[groupID] = append(a.epicGroups.epics[groupID], node.Entity.ID)
			continue
		}
		ungrouped = append(ungrouped, node)
		a.epicGroups.ungrouped = append(a.epicGroups.ungrouped, node.Entity.ID)
	}
	for _, groupID := range a.epicGroups.order {
		root.AddChild(a.groupNode(groupID, byGroup[groupID]))
	}
	section := a.ungroupedNode(ungrouped)
	a.epicGroups.section = section
	root.AddChild(section)
	a.treeCache = &treeCache{fingerprint: fingerprint, nodes: a.nodes, groups: a.epicGroups}
}

// restoreSelection re-applies the selected entity to the tree and the details
// panel, or falls back to the first entity, mirroring the tail of the
// historical unconditional tree rebuild.
func (a *App) restoreSelection() {
	if a.selected != "" {
		if node := a.nodes[a.selected]; node != nil {
			a.Tree.SetCurrentNode(node)
			a.Select(a.selected)
			return
		}
	}
	if first := firstEntityNode(a.Tree.GetRoot()); first != nil {
		a.Tree.SetCurrentNode(first)
		if id, ok := first.GetReference().(domain.ID); ok {
			a.Select(id)
			return
		}
	}
	a.selected = ""
	a.sessionMu.Lock()
	a.Session.Selected = ""
	a.sessionMu.Unlock()
	a.Details.SetText(l10n.Tr("tui.no_entities"))
	a.Dependencies.SetText("")
}
