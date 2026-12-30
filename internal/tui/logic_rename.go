package tui

import (
	"errors"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type LogicRenameForm struct {
	app     *App
	screen  *LogicSourcesScreen
	Form    *focusedForm
	name    *tview.InputField
	file    service.LogicSourceFile
	newName string
}

func (s *LogicSourcesScreen) ShowRenameForm() *LogicRenameForm {
	file, ok := s.fileAt(s.List.GetCurrentItem())
	if !ok {
		return nil
	}
	if file.Layer == logic.LayerBuiltin {
		s.app.setError(errors.New(l10n.Tr("tui.logic_builtin_read_only")))
		return nil
	}
	form := &LogicRenameForm{
		app: s.app, screen: s, Form: newFocusedForm(s.app), name: tview.NewInputField(), file: file,
	}
	form.name.SetLabel(l10n.Tr("tui.logic_create_name")).SetText(file.Name)
	form.name.SetChangedFunc(func(string) {
		form.Form.SetFieldError(form.name, false)
	})
	form.Form.AddFormItem(form.name).
		AddButton(s.app.iconText(iconSave, l10n.Tr("tui.logic_rename_submit")), form.submit).
		AddButton(s.app.iconText(iconCancel, l10n.Tr("tui.cancel")), form.cancel)
	form.Form.SetButtonsAlign(tview.AlignCenter).SetBorder(true)
	form.Form.SetTitle(s.app.symbolTitle(iconForAction(ActionLogicRename), l10n.Tr("tui.logic_rename_title", tview.Escape(file.Name))))
	form.Form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			form.cancel()
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("logic-rename", form.Form, true)
	s.app.Application.SetFocus(form.Form)
	return form
}

func (f *LogicRenameForm) submit() {
	name := strings.TrimSpace(f.name.GetText())
	if name == "" {
		f.Form.SetFieldError(f.name, true)
		f.app.setError(errors.New(l10n.Tr("tui.logic_create_name_required")))
		return
	}
	if !strings.HasSuffix(name, ".lisp") {
		name += ".lisp"
	}
	f.newName = name
	modal := tview.NewModal().SetText(l10n.Tr("tui.logic_rename_confirm",
		tview.Escape(f.file.Name), tview.Escape(name), logicLayerName(f.file.Layer))).
		AddButtons([]string{
			" " + f.app.iconText(iconSave, l10n.Tr("tui.logic_rename_submit")) + " ",
			" " + f.app.iconText(iconCancel, l10n.Tr("tui.cancel")) + " ",
		})
	colors := f.app.ColorTheme
	modal.SetButtonStyle(tcell.StyleDefault.Foreground(colors.ButtonText).Background(colors.ButtonBackground)).
		SetButtonActivatedStyle(tcell.StyleDefault.Foreground(colors.Styles.PrimitiveBackgroundColor).Background(colors.Highlight)).
		SetFocus(1)
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		f.finish(buttonIndex == 0)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			f.closeConfirmation()
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("logic-rename-confirm", modal, true)
	f.app.Application.SetFocus(modal)
}

func (f *LogicRenameForm) finish(confirmed bool) {
	if !confirmed {
		f.closeConfirmation()
		return
	}
	if _, err := f.app.Service.RenameLogicSource(f.file.Layer, f.file.Name, f.newName); err != nil {
		f.Form.SetFieldError(f.name, true)
		f.closeConfirmation()
		f.app.setError(err)
		return
	}
	f.app.Pages.RemovePage("logic-rename-confirm")
	f.app.Pages.RemovePage("logic-rename")
	f.screen.buffers.rename(f.file.Layer, f.file.Name, f.newName)
	f.screen.Refresh()
	f.screen.renderTabs()
	f.screen.rememberSession()
	f.screen.selectLogicFile(f.file.Layer, f.newName)
	f.app.Pages.SwitchToPage("logic")
	f.app.Application.SetFocus(f.screen.List)
	f.app.Status.SetText(l10n.Tr("tui.logic_renamed", f.file.Name, f.newName))
}

func (f *LogicRenameForm) closeConfirmation() {
	f.app.Pages.RemovePage("logic-rename-confirm")
	f.app.Pages.SwitchToPage("logic-rename")
	f.app.Application.SetFocus(f.Form)
}

func (f *LogicRenameForm) cancel() {
	f.app.Pages.RemovePage("logic-rename")
	f.app.Pages.SwitchToPage("logic")
	f.app.Application.SetFocus(f.screen.List)
}

func (s *LogicSourcesScreen) selectLogicFile(layer logic.Layer, name string) {
	for index, entry := range s.entries {
		if !entry.header && entry.file.Layer == layer && entry.file.Name == name {
			s.List.SetCurrentItem(index)
			return
		}
	}
}
