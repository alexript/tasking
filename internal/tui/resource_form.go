package tui

import (
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// resourceFormBase is the shared skeleton of the structured UX resource forms:
// the bordered tview.Form inside a row-flex layout, the centered Save/Cancel
// button pair, and the page show/close helpers. Concrete forms embed it and
// add their own fields, panels, and validation.
type resourceFormBase struct {
	app    *App
	Form   *tview.Form
	Layout *tview.Flex

	saveButton   *tview.Button
	cancelButton *tview.Button
}

func newResourceFormBase(app *App) resourceFormBase {
	base := resourceFormBase{
		app:    app,
		Form:   tview.NewForm(),
		Layout: tview.NewFlex().SetDirection(tview.FlexRow),
	}
	base.Form.SetBorder(true)
	app.styleForm(base.Form)
	return base
}

// addSaveCancelButtons wires the centered Save/Cancel pair; a save error is
// reported through the app status like in every other resource form.
func (b *resourceFormBase) addSaveCancelButtons(save func() error, cancel func()) {
	b.Form.AddButton(b.app.iconText(iconSave, l10n.Tr("tui.save")), func() {
		if err := save(); err != nil {
			b.app.setError(err)
		}
	}).
		AddButton(b.app.iconText(iconCancel, l10n.Tr("tui.cancel")), cancel)
	b.Form.SetButtonsAlign(tview.AlignCenter)
	b.saveButton = b.Form.GetButton(0)
	b.cancelButton = b.Form.GetButton(1)
}

// setTitle decorates the form border with the symbol title.
func (b *resourceFormBase) setTitle(action ActionID, title string) {
	b.Form.SetTitle(b.app.symbolTitle(iconForAction(action), title))
}

// show registers the layout under its page and focuses the given primitive.
func (b *resourceFormBase) show(page string, focus tview.Primitive) {
	b.app.Pages.AddAndSwitchToPage(page, b.Layout, true)
	b.app.Application.SetFocus(focus)
}

// closeToMain removes the page and returns focus to the main tree, the shared
// fallback every resource form closes through when its origin screen is gone.
func (b *resourceFormBase) closeToMain(page string) {
	b.app.Pages.RemovePage(page)
	b.app.Pages.SwitchToPage("main")
	b.app.Application.SetFocus(b.app.Tree)
}

// readonlyInput blocks editing of a form input field while keeping form
// navigation keys working.
func readonlyInput(field *tview.InputField) {
	field.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyBacktab, tcell.KeyEnter, tcell.KeyEscape:
			return event
		}
		return nil
	})
}
