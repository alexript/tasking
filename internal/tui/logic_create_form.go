package tui

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// LogicCreateForm creates a new logic source file: the layer (personal or
// project), the file name, and the starter template (empty or hook stubs
// generated from the reference). The new file opens in the editor as soon
// as it is created.
type LogicCreateForm struct {
	app      *App
	screen   *LogicSourcesScreen
	Form     *focusedForm
	layer    *tview.DropDown
	name     *tview.InputField
	template *tview.DropDown
}

// logicCreateLayers is the selectable layer order of the form.
var logicCreateLayers = []logic.Layer{logic.LayerPersonal, logic.LayerProject}

// ShowCreateForm opens the creation form over the logic sources screen.
func (s *LogicSourcesScreen) ShowCreateForm() *LogicCreateForm {
	form := &LogicCreateForm{
		app: s.app, screen: s, Form: newFocusedForm(s.app),
		layer: tview.NewDropDown(), name: tview.NewInputField(), template: tview.NewDropDown(),
	}
	layerOptions := make([]string, len(logicCreateLayers))
	for index, layer := range logicCreateLayers {
		layerOptions[index] = logicLayerName(layer)
	}
	templateOptions := []string{l10n.Tr("tui.logic_template_empty"), l10n.Tr("tui.logic_template_hooks")}
	form.layer.SetLabel(selectorLabel(l10n.Tr("tui.logic_create_layer"))).SetOptions(layerOptions, nil).SetCurrentOption(0)
	form.name.SetLabel(l10n.Tr("tui.logic_create_name")).SetChangedFunc(func(string) {
		form.Form.SetFieldError(form.name, false)
	})
	form.template.SetLabel(selectorLabel(l10n.Tr("tui.logic_create_template"))).SetOptions(templateOptions, nil).SetCurrentOption(0)
	form.Form.AddFormItem(s.app.formItem(form.layer)).
		AddFormItem(form.name).
		AddFormItem(s.app.formItem(form.template))
	form.Form.AddButton(s.app.iconText(iconSave, l10n.Tr("tui.logic_create_submit")), func() {
		if err := form.create(); err != nil {
			s.app.setError(err)
		}
	}).
		AddButton(s.app.iconText(iconCancel, l10n.Tr("tui.cancel")), form.cancel)
	form.Form.SetButtonsAlign(tview.AlignCenter)
	form.Form.SetBorder(true)
	form.Form.SetTitle(s.app.symbolTitle(iconForAction(ActionLogicNew), l10n.Tr("tui.logic_create_title")))
	form.Form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape && !anyDropDownOpen(form.Form) {
			form.cancel()
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("logic-create", form.Form, true)
	s.app.Application.SetFocus(form.Form)
	return form
}

// create validates the input, writes the new source through the service,
// and opens it. The .lisp extension follows the fixed file convention: a
// name without it gets the extension appended.
func (f *LogicCreateForm) create() error {
	name := strings.TrimSpace(f.name.GetText())
	if name == "" {
		f.Form.SetFieldError(f.name, true)
		return fmt.Errorf("%s", l10n.Tr("tui.logic_create_name_required"))
	}
	if !strings.HasSuffix(name, ".lisp") {
		name += ".lisp"
	}
	layerIndex, _ := f.layer.GetCurrentOption()
	layer := logicCreateLayers[layerIndex]
	templateIndex, _ := f.template.GetCurrentOption()
	content := ""
	if templateIndex == 1 {
		content = logic.HookTemplate()
	}
	if _, err := f.app.Service.CreateLogicSource(layer, name, content); err != nil {
		f.Form.SetFieldError(f.name, true)
		return err
	}
	f.app.Pages.RemovePage("logic-create")
	f.screen.Refresh()
	f.app.Status.SetText(l10n.Tr("tui.logic_created", name))
	for index, entry := range f.screen.entries {
		if entry.header || entry.file.Layer != layer || entry.file.Name != name {
			continue
		}
		f.screen.OpenEditorAt(index)
		return nil
	}
	return nil
}

func (f *LogicCreateForm) cancel() {
	f.app.Pages.RemovePage("logic-create")
	f.app.Pages.SwitchToPage("logic")
	f.app.Application.SetFocus(f.screen.List)
}
