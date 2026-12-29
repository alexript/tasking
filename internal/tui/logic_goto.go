package tui

import (
	"errors"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type logicGotoForm struct {
	app     *App
	editor  *LogicEditorScreen
	form    *focusedForm
	input   *tview.InputField
	maxLine int
}

func (s *LogicEditorScreen) ShowGoto() *logicGotoForm {
	if s.buffer == nil {
		return nil
	}
	content := s.Area.GetText()
	maxLine := strings.Count(content, "\n")
	if !strings.HasSuffix(content, "\n") {
		maxLine++
	}
	if maxLine < 1 {
		maxLine = 1
	}
	gotoForm := &logicGotoForm{app: s.app, editor: s, maxLine: maxLine}
	gotoForm.input = tview.NewInputField().SetLabel(l10n.Tr("tui.logic_goto_label", maxLine))
	gotoForm.form = newFocusedForm(s.app)
	gotoForm.form.AddFormItem(gotoForm.input).
		AddButton(l10n.Tr("tui.logic_goto_submit"), gotoForm.submit).
		AddButton(l10n.Tr("tui.cancel"), gotoForm.close)
	gotoForm.form.SetBorder(true).SetTitle(l10n.Tr("tui.logic_goto_title"))
	gotoForm.form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			gotoForm.close()
			return nil
		}
		if event.Key() == tcell.KeyEnter && gotoForm.input.HasFocus() {
			gotoForm.submit()
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("logic-goto", gotoForm.form, true)
	s.app.Application.SetFocus(gotoForm.input)
	return gotoForm
}

func (f *logicGotoForm) submit() {
	line, err := strconv.Atoi(strings.TrimSpace(f.input.GetText()))
	if err != nil || line < 1 || line > f.maxLine {
		f.app.setError(errors.New(l10n.Tr("tui.logic_goto_invalid", f.maxLine)))
		return
	}
	f.close()
	f.editor.jumpToLine(line)
}

func (f *logicGotoForm) close() {
	f.app.Pages.RemovePage("logic-goto")
	f.app.Pages.SwitchToPage("logic-editor")
	f.app.Application.SetFocus(f.editor.Area)
}
