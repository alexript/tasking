package tui

import (
	"fmt"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	ActionGroupCreate ActionID = "group.create"
	ActionGroupRename ActionID = "group.rename"
	ActionGroupTrash  ActionID = "group.trash"
	ActionGroupAssign ActionID = "group.assign"
)

type GroupForm struct {
	app     *App
	Form    *tview.Form
	Name    *tview.InputField
	groupID state.GroupID
	create  bool
}

func (a *App) registerGroupActions() {
	actions := []Action{
		{ID: ActionGroupCreate, Label: l10n.Tr("action.group_create"), Icon: iconForAction(ActionCreate), Keys: []KeyBinding{runeBinding('G')}, Run: func() {
			a.ShowCreateGroup()
		}},
		{ID: ActionGroupRename, Label: l10n.Tr("action.group_rename"), Icon: iconForAction(ActionEdit), Keys: []KeyBinding{runeBinding('R')}, Available: func() bool {
			_, ok := a.currentGroupID()
			return ok
		}, Run: func() {
			if id, ok := a.currentGroupID(); ok {
				a.ShowRenameGroup(id)
			}
		}},
		{ID: ActionGroupTrash, Label: l10n.Tr("action.group_trash"), Icon: iconForAction(ActionTrash), Keys: []KeyBinding{runeBinding('T')}, Run: func() {
			a.ShowDeletedGroups()
		}},
		{ID: ActionGroupAssign, Label: l10n.Tr("action.group_assign"), Icon: iconForAction(ActionMove), Keys: []KeyBinding{runeBinding('M')}, Available: func() bool {
			_, ok := a.currentEpicID()
			return ok
		}, Run: func() {
			if id, ok := a.currentEpicID(); ok {
				a.ShowEpicGroupAssignment(id)
			}
		}},
	}
	for _, action := range actions {
		if err := a.Actions.Register(action); err != nil {
			panic(err)
		}
	}
}

func (a *App) currentGroupID() (state.GroupID, bool) {
	node := a.Tree.GetCurrentNode()
	if node == nil {
		return "", false
	}
	id, ok := node.GetReference().(state.GroupID)
	return id, ok
}

func (a *App) ShowCreateGroup() *GroupForm {
	form := newGroupForm(a, "", "", true)
	form.show()
	return form
}

func (a *App) ShowRenameGroup(id state.GroupID) *GroupForm {
	name := a.epicGroups.names[id]
	if name == "" {
		a.setError(fmt.Errorf("%w: %s", service.ErrGroupUnknown, id))
		return nil
	}
	form := newGroupForm(a, id, name, false)
	form.show()
	return form
}

func newGroupForm(app *App, id state.GroupID, name string, create bool) *GroupForm {
	form := &GroupForm{app: app, Form: tview.NewForm(), Name: tview.NewInputField(), groupID: id, create: create}
	form.Name.SetLabel(l10n.Tr("tui.group_name")).SetText(name)
	form.Form.AddFormItem(form.Name).
		AddButton(app.iconText(iconSave, l10n.Tr("tui.save")), func() {
			if err := form.save(); err != nil {
				app.setError(err)
			}
		}).
		AddButton(app.iconText(iconCancel, l10n.Tr("tui.cancel")), form.cancel)
	form.Form.SetButtonsAlign(tview.AlignCenter).SetBorder(true)
	form.Form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			form.cancel()
			return nil
		}
		return event
	})
	app.styleForm(form.Form)
	return form
}

func (f *GroupForm) save() error {
	name := f.Name.GetText()
	if f.create {
		group, err := f.app.Service.CreateGroup(name, nil)
		if err != nil {
			return err
		}
		f.groupID = group.ID
	} else if err := f.app.Service.RenameGroup(f.groupID, name); err != nil {
		return err
	}
	f.close()
	f.app.Refresh()
	if node := f.app.epicGroups.nodes[f.groupID]; node != nil {
		f.app.Tree.SetCurrentNode(node)
		f.app.showGroupNode(node)
	}
	return nil
}

func (f *GroupForm) cancel() {
	f.close()
}

func (f *GroupForm) close() {
	f.app.activeGroupForm = nil
	f.app.Pages.RemovePage("group-form")
	f.app.Pages.SwitchToPage("main")
	f.app.Application.SetFocus(f.app.Tree)
}

func (f *GroupForm) show() {
	f.localize()
	f.app.activeGroupForm = f
	f.app.Pages.AddAndSwitchToPage("group-form", f.Form, true)
	f.app.Application.SetFocus(f.Form)
}

func (f *GroupForm) localize() {
	f.Name.SetLabel(l10n.Tr("tui.group_name"))
	action := ActionGroupRename
	title := l10n.Tr("tui.rename_group")
	if f.create {
		action = ActionGroupCreate
		title = l10n.Tr("tui.create_group")
	}
	f.Form.SetTitle(f.app.symbolTitle(iconForAction(action), title))
}
