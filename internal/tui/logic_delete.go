package tui

import (
	"errors"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type LogicDeleteConfirm struct {
	app    *App
	screen *LogicSourcesScreen
	file   service.LogicSourceFile
	Modal  *tview.Modal
}

func (s *LogicSourcesScreen) ShowDeleteConfirm() *LogicDeleteConfirm {
	file, ok := s.fileAt(s.List.GetCurrentItem())
	if !ok {
		return nil
	}
	if file.Layer == logic.LayerBuiltin {
		s.app.setError(errors.New(l10n.Tr("tui.logic_builtin_read_only")))
		return nil
	}
	dialog := &LogicDeleteConfirm{app: s.app, screen: s, file: file}
	modal := tview.NewModal().SetText(l10n.Tr("tui.logic_delete_confirm",
		tview.Escape(file.Name), logicLayerName(file.Layer))).
		AddButtons([]string{
			" " + s.app.iconText(iconForAction(ActionLogicDelete), l10n.Tr("tui.logic_delete_submit")) + " ",
			" " + s.app.iconText(iconCancel, l10n.Tr("tui.cancel")) + " ",
		})
	colors := s.app.ColorTheme
	modal.SetButtonStyle(tcell.StyleDefault.Foreground(colors.ButtonText).Background(colors.ButtonBackground)).
		SetButtonActivatedStyle(tcell.StyleDefault.Foreground(colors.Styles.PrimitiveBackgroundColor).Background(colors.Highlight)).
		SetFocus(1)
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		dialog.finish(buttonIndex == 0)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			dialog.cancel()
			return nil
		}
		return event
	})
	dialog.Modal = modal
	s.app.Pages.AddAndSwitchToPage("logic-delete-confirm", modal, true)
	s.app.Application.SetFocus(modal)
	return dialog
}

func (d *LogicDeleteConfirm) finish(confirmed bool) {
	if !confirmed {
		d.cancel()
		return
	}
	if err := d.app.Service.DeleteLogicSource(d.file.Layer, d.file.Name); err != nil {
		d.closeModal()
		d.screen.Refresh()
		d.app.setError(err)
		return
	}
	key := logicBufferKey(d.file.Layer, d.file.Name)
	if buffer := d.screen.buffers.byKey[key]; buffer != nil {
		d.screen.buffers.drop(buffer)
		if d.screen.active == buffer {
			d.screen.active = nil
		}
		if d.screen.editor != nil && d.screen.editor.buffer == buffer {
			d.screen.editor.buffer = nil
		}
	}
	previousIndex := d.screen.List.GetCurrentItem()
	d.closeModal()
	d.screen.Refresh()
	if len(d.screen.entries) > 0 {
		d.screen.List.SetCurrentItem(previousIndex)
		d.screen.keepSelectionOnFiles()
	}
	d.screen.renderTabs()
	d.screen.rememberSession()
	d.app.Pages.SwitchToPage("logic")
	d.app.Application.SetFocus(d.screen.List)
	d.app.Status.SetText(l10n.Tr("tui.logic_deleted", d.file.Name))
}

func (d *LogicDeleteConfirm) cancel() {
	d.closeModal()
}

func (d *LogicDeleteConfirm) closeModal() {
	d.app.Pages.RemovePage("logic-delete-confirm")
	d.app.Pages.SwitchToPage("logic")
	d.app.Application.SetFocus(d.screen.List)
}
