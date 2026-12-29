package tui

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/state"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type EpicGroupForm struct {
	app      *App
	Form     *focusedForm
	Group    *tview.DropDown
	epicID   domain.ID
	groupIDs []state.GroupID
}

func (a *App) currentEpicID() (domain.ID, bool) {
	node := a.Tree.GetCurrentNode()
	if node == nil {
		return "", false
	}
	id, ok := node.GetReference().(domain.ID)
	if !ok {
		return "", false
	}
	entity, err := a.Service.Get(id)
	return id, err == nil && entity.Kind == domain.KindEpic && entity.DeletedAt == nil
}

func (a *App) ShowEpicGroupAssignment(id domain.ID) *EpicGroupForm {
	entity, err := a.Service.Get(id)
	if err != nil || entity.Kind != domain.KindEpic || entity.DeletedAt != nil {
		return nil
	}
	form := &EpicGroupForm{app: a, Form: newFocusedForm(a), Group: tview.NewDropDown(), epicID: id}
	form.groupIDs = append(form.groupIDs, "")
	options := []string{l10n.Tr("tui.tree_ungrouped")}
	for _, groupID := range a.epicGroups.order {
		form.groupIDs = append(form.groupIDs, groupID)
		options = append(options, a.epicGroups.names[groupID])
	}
	form.Group.SetLabel(selectorLabel(l10n.Tr("tui.group"))).SetOptions(options, nil)
	selected := 0
	if current, ok := a.epicGroups.groupOf(id); ok {
		for index, groupID := range form.groupIDs {
			if groupID == current {
				selected = index
				break
			}
		}
	}
	form.Group.SetCurrentOption(selected)
	form.Form.AddFormItem(a.formItem(form.Group)).
		AddButton(a.iconText(iconSave, l10n.Tr("tui.save")), func() {
			if err := form.save(); err != nil {
				a.setError(err)
			}
		}).
		AddButton(a.iconText(iconCancel, l10n.Tr("tui.cancel")), form.cancel)
	form.Form.SetButtonsAlign(tview.AlignCenter).SetBorder(true)
	form.Form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape && !anyDropDownOpen(form.Form) {
			form.cancel()
			return nil
		}
		return event
	})
	form.localize()
	a.activeEpicGroupForm = form
	a.Pages.AddAndSwitchToPage("epic-group-form", form.Form, true)
	a.Application.SetFocus(form.Form)
	return form
}

func (f *EpicGroupForm) save() error {
	index, _ := f.Group.GetCurrentOption()
	if index < 0 || index >= len(f.groupIDs) {
		return nil
	}
	target := f.groupIDs[index]
	current, grouped := f.app.epicGroups.groupOf(f.epicID)
	if (!grouped && target == "") || (grouped && current == target) {
		f.close()
		return nil
	}
	var err error
	if target == "" {
		err = f.app.Service.UnassignEpic(f.epicID)
	} else {
		err = f.app.Service.MoveEpic(f.epicID, target)
	}
	if err != nil {
		return err
	}
	f.close()
	f.app.Refresh()
	f.app.selectNode(f.epicID)
	return nil
}

func (f *EpicGroupForm) cancel() {
	f.close()
}

func (f *EpicGroupForm) close() {
	f.app.activeEpicGroupForm = nil
	f.app.Pages.RemovePage("epic-group-form")
	f.app.Pages.SwitchToPage("main")
	f.app.Application.SetFocus(f.app.Tree)
}

func (f *EpicGroupForm) localize() {
	f.Group.SetLabel(selectorLabel(l10n.Tr("tui.group")))
	f.Form.SetTitle(f.app.symbolTitle(iconForAction(ActionMove), l10n.Tr("tui.assign_epic_group")))
}
