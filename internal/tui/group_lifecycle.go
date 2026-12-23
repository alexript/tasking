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
	modal := tview.NewModal().SetText(l10n.Tr("tui.group_delete_confirm", tview.Escape(name), count)).
		AddButtons([]string{a.actionText(ActionDelete, l10n.Tr("tui.delete")), a.iconText(iconCancel, l10n.Tr("tui.cancel"))})
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		a.finishDeleteGroup(id, buttonIndex == 0)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			a.finishDeleteGroup(id, false)
			return nil
		}
		return event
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
	view.Layout.AddItem(view.List, 0, 1, true).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.restore_footer")), 1, 0, false)
	view.List.SetSelectedFunc(func(int, string, string, rune) { _ = view.RestoreSelected() })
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
