package tui

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	ActionToggleComplete ActionID = "entity.toggle-complete"
	ActionDelete         ActionID = "entity.delete"
	ActionTrash          ActionID = "entity.trash"
)

type TrashView struct {
	app    *App
	Layout *tview.Flex
	List   *tview.List
	ids    []domain.ID
}

func (a *App) registerLifecycleActions() {
	actions := []Action{
		{ID: ActionToggleComplete, Label: l10n.Tr("action.complete"), Keys: []KeyBinding{runeBinding('x')}, Run: func() {
			if a.selected != "" {
				a.toggleComplete(a.selected)
			}
		}},
		{ID: ActionDelete, Label: l10n.Tr("action.delete"), Keys: []KeyBinding{{Key: tcell.KeyDelete}}, Run: func() {
			if id, ok := a.currentGroupID(); ok {
				a.ConfirmDeleteGroup(id)
				return
			}
			if a.selected != "" {
				a.ConfirmDelete(a.selected)
			}
		}},
		{ID: ActionTrash, Label: l10n.Tr("action.trash"), Keys: []KeyBinding{runeBinding('t')}, Run: func() { a.ShowTrash() }},
	}
	for _, action := range actions {
		if err := a.Actions.Register(action); err != nil {
			panic(err)
		}
	}
}

func (a *App) toggleComplete(id domain.ID) {
	_, err := a.Service.Get(id)
	if err != nil {
		a.setError(err)
		return
	}
	ctx := context.Background()
	version, _ := a.Service.Version(id)
	if domain.EntityState(a.Service.Entities(), id) == domain.StateDone {
		err = a.Service.ReopenWithVersion(ctx, id, &version)
	} else {
		err = a.Service.CompleteWithVersion(ctx, id, &version)
	}
	if err != nil {
		a.setError(err)
		return
	}
	a.Refresh()
	a.Select(id)
}

func (a *App) ConfirmDelete(id domain.ID) *tview.Modal {
	entity, err := a.Service.Get(id)
	if err != nil {
		a.setError(err)
		return nil
	}
	modal := a.newConfirmModal(l10n.Tr("tui.delete_confirm", entity.Title), func(confirmed bool) {
		a.finishDelete(entity, confirmed)
	})
	a.Pages.AddAndSwitchToPage("confirm-delete", modal, true)
	a.Application.SetFocus(modal)
	return modal
}

// newConfirmModal builds a destructive-action confirmation modal. Button
// labels are padded and both buttons keep a visible background, so Delete and
// Cancel read as separate targets; Cancel is focused by default.
func (a *App) newConfirmModal(text string, done func(confirmed bool)) *tview.Modal {
	modal := tview.NewModal().SetText(text).
		AddButtons([]string{
			" " + a.actionText(ActionDelete, l10n.Tr("tui.delete")) + " ",
			" " + a.iconText(iconCancel, l10n.Tr("tui.cancel")) + " ",
		})
	colors := a.ColorTheme
	modal.SetButtonStyle(tcell.StyleDefault.Foreground(colors.Highlight).Background(colors.Styles.ContrastBackgroundColor)).
		SetButtonActivatedStyle(tcell.StyleDefault.Foreground(colors.Styles.PrimitiveBackgroundColor).Background(colors.Highlight)).
		SetFocus(1)
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		done(buttonIndex == 0)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			done(false)
			return nil
		}
		return event
	})
	return modal
}

func (a *App) finishDelete(entity *domain.Entity, confirmed bool) {
	a.Pages.RemovePage("confirm-delete")
	a.Pages.SwitchToPage("main")
	if confirmed {
		version, _ := a.Service.Version(entity.ID)
		if err := a.Service.DeleteWithVersion(context.Background(), entity.ID, &version); err != nil {
			a.setError(err)
			return
		}
		a.Refresh()
		if entity.ParentID != "" {
			a.selectNode(entity.ParentID)
		}
	}
	a.Application.SetFocus(a.Tree)
}

// clampingList wraps a list whose items can shrink inside a selection
// callback (a trash restore rebuilds the list while tview handles the mouse
// event). tview assigns the clicked index to currentItem after the callback
// returns, which can leave the selection past the end of the rebuilt list
// and silently disable keyboard navigation and restore; the wrapper clamps
// the current item after every mouse event.
type clampingList struct {
	*tview.List
}

func (c *clampingList) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
	inner := c.List.MouseHandler()
	return func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (bool, tview.Primitive) {
		consumed, capture := inner(action, event, setFocus)
		if count := c.List.GetItemCount(); c.List.GetCurrentItem() >= count {
			c.List.SetCurrentItem(max(0, count-1))
		}
		return consumed, capture
	}
}

func (a *App) ShowTrash() *TrashView {
	trash := &TrashView{app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow), List: tview.NewList()}
	trash.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionTrash), l10n.Tr("tui.deleted_entities")))
	trash.Layout.AddItem(&clampingList{List: trash.List}, 0, 1, true).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.restore_footer")), 1, 0, false)
	trash.List.SetSelectedFunc(func(index int, _, _ string, _ rune) { _ = trash.RestoreAt(index) })
	trash.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			trash.Close()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'r' {
			_ = trash.RestoreSelected()
			return nil
		}
		return event
	})
	trash.Refresh()
	a.activeTrash = trash
	a.Pages.AddAndSwitchToPage("trash", trash.Layout, true)
	a.Application.SetFocus(trash.List)
	return trash
}

func (t *TrashView) Refresh() {
	t.List.Clear()
	t.ids = nil
	entities := t.app.Service.Entities()
	children := map[domain.ID][]domain.ID{}
	for id, entity := range entities {
		if entity.ParentID != "" {
			children[entity.ParentID] = append(children[entity.ParentID], id)
		}
	}
	var roots []domain.ID
	for id, entity := range entities {
		if entity.DeletedAt != nil {
			roots = append(roots, id)
		}
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i] < roots[j] })
	addEntry := func(id domain.ID, depth int) {
		t.ids = append(t.ids, id)
		t.List.AddItem(tview.Escape(fmt.Sprintf("%s%s %s [%s]", strings.Repeat("  ", depth), kindLabel(entities[id].Kind), entities[id].Title, stateLabel(domain.StateDeleted))), string(id), 0, nil)
	}
	for _, root := range roots {
		addEntry(root, 0)
		// Children stay DeletedAt=nil but are hidden through the deleted
		// parent, so list them under the root to keep them restorable and
		// visible. Nesting follows the parent chain.
		stack := []struct {
			id    domain.ID
			depth int
		}{{id: root, depth: 0}}
		for len(stack) > 0 {
			current := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			kids := children[current.id]
			sort.Slice(kids, func(i, j int) bool { return kids[i] < kids[j] })
			for i := len(kids) - 1; i >= 0; i-- {
				child := kids[i]
				childEntity := entities[child]
				if childEntity.DeletedAt != nil || !domain.IsHidden(child, entities) {
					continue
				}
				addEntry(child, current.depth+1)
				stack = append(stack, struct {
					id    domain.ID
					depth int
				}{id: child, depth: current.depth + 1})
			}
		}
	}
}

func (t *TrashView) RestoreSelected() error {
	index := t.List.GetCurrentItem()
	if index >= len(t.ids) {
		index = len(t.ids) - 1
	}
	if index < 0 {
		return nil
	}
	return t.RestoreAt(index)
}

// RestoreAt restores the entry at the given list index. Selection callbacks
// fire before tview moves the current item, so they must pass the index
// explicitly instead of reading GetCurrentItem.
func (t *TrashView) RestoreAt(index int) error {
	if index < 0 || index >= len(t.ids) {
		return nil
	}
	id := t.ids[index]
	// A hidden child has no DeletedAt of its own; restore the nearest
	// deleted ancestor so the entry becomes visible again.
	entities := t.app.Service.Entities()
	for current := entities[id]; current != nil && current.DeletedAt == nil; {
		current = entities[current.ParentID]
		if current == nil {
			break
		}
		if current.DeletedAt != nil {
			id = current.ID
			break
		}
	}
	version, _ := t.app.Service.Version(id)
	if err := t.app.Service.RestoreWithVersion(context.Background(), id, &version); err != nil {
		t.app.setError(err)
		return err
	}
	t.app.Refresh()
	t.app.selectNode(id)
	t.Refresh()
	return nil
}

func (t *TrashView) Close() {
	t.app.activeTrash = nil
	t.app.Pages.RemovePage("trash")
	t.app.Pages.SwitchToPage("main")
	t.app.Application.SetFocus(t.app.Tree)
}
