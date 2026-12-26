package tui

import (
	"fmt"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/state"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type DeletedGroupsView struct {
	app    *App
	Layout *tview.Flex
	List   *tview.List
	ids    []state.GroupID
}

func (a *App) ConfirmDeleteGroup(id state.GroupID) *tview.Modal {
	name := a.epicGroups.names[id]
	if name == "" {
		return nil
	}
	count := len(a.epicGroups.epics[id])
	modal := a.newConfirmModal(l10n.Tr("tui.group_delete_confirm", tview.Escape(name), count), func(confirmed bool) {
		a.finishDeleteGroup(id, confirmed)
	})
	a.Pages.AddAndSwitchToPage("group-delete", modal, true)
	a.Application.SetFocus(modal)
	return modal
}

func (a *App) finishDeleteGroup(id state.GroupID, confirmed bool) {
	if !confirmed {
		a.closeDeleteGroup()
		return
	}
	if err := a.Service.DeleteGroup(id); err != nil {
		a.setError(err)
		return
	}
	moved := append([]domain.ID(nil), a.epicGroups.epics[id]...)
	a.closeDeleteGroup()
	a.Refresh()
	a.Status.SetText(l10n.Tr("tui.group_delete_done"))
	if len(moved) > 0 {
		a.selectNode(moved[0])
		return
	}
	if a.epicGroups.section != nil {
		a.Tree.SetCurrentNode(a.epicGroups.section)
		a.showGroupNode(a.epicGroups.section)
	}
}

func (a *App) closeDeleteGroup() {
	a.Pages.RemovePage("group-delete")
	a.Pages.SwitchToPage("main")
	a.Application.SetFocus(a.Tree)
}

func (a *App) ShowDeletedGroups() *DeletedGroupsView {
	view := &DeletedGroupsView{app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow), List: tview.NewList()}
	view.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionTrash), l10n.Tr("tui.deleted_groups")))
	view.Layout.AddItem(&clampingList{List: view.List}, 0, 1, true).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.restore_footer")), 1, 0, false)
	// Queued for the same reason as the entity trash restore: the restore
	// rebuilds the list and tview assigns currentItem after the callback.
	view.List.SetSelectedFunc(func(index int, _, _ string, _ rune) { _ = view.RestoreAt(index) })
	view.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			view.Close()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'r' {
			_ = view.RestoreSelected()
			return nil
		}
		return event
	})
	a.activeGroupTrash = view
	a.Pages.AddAndSwitchToPage("group-trash", view.Layout, true)
	a.Application.SetFocus(view.List)
	view.Refresh()
	return view
}

func (v *DeletedGroupsView) Refresh() {
	v.List.Clear()
	v.ids = nil
	listing, err := v.app.Service.UserGroups()
	if err != nil {
		v.app.setError(err)
		return
	}
	for _, group := range listing.Groups {
		if group.DeletedAt == nil {
			continue
		}
		v.ids = append(v.ids, group.ID)
		v.List.AddItem(tview.Escape(fmt.Sprintf("%s · %s", group.Name, group.ID)), "", 0, nil)
	}
}

func (v *DeletedGroupsView) RestoreSelected() error {
	index := v.List.GetCurrentItem()
	if index >= len(v.ids) {
		index = len(v.ids) - 1
	}
	if index < 0 {
		return nil
	}
	return v.RestoreAt(index)
}

// RestoreAt restores the group at the given list index. Selection callbacks
// fire before tview moves the current item, so they must pass the index
// explicitly instead of reading GetCurrentItem.
func (v *DeletedGroupsView) RestoreAt(index int) error {
	if index < 0 || index >= len(v.ids) {
		return nil
	}
	id := v.ids[index]
	if err := v.app.Service.RestoreGroup(id); err != nil {
		v.app.setError(err)
		return err
	}
	v.app.Refresh()
	v.app.Status.SetText(l10n.Tr("tui.group_restored"))
	if node := v.app.epicGroups.nodes[id]; node != nil {
		v.app.Tree.SetCurrentNode(node)
		v.app.showGroupNode(node)
	}
	v.Refresh()
	return nil
}

func (v *DeletedGroupsView) Close() {
	v.app.activeGroupTrash = nil
	v.app.Pages.RemovePage("group-trash")
	v.app.Pages.SwitchToPage("main")
	v.app.Application.SetFocus(v.app.Tree)
}
