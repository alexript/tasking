package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// focusedForm wraps tview.Form and paints every item row as a continuous
// label+field band so adjacent fields stay visually separated in a text
// terminal without spending blank lines between them. The focused item's band
// uses the highlight color for its label, marking where input lands.
type focusedForm struct {
	*tview.Form
	app *App
}

// newFocusedForm creates the form, applies the shared dialog styling, and
// returns the wrapper ready to be used as a tview.Primitive.
func newFocusedForm(app *App) *focusedForm {
	form := &focusedForm{Form: tview.NewForm(), app: app}
	app.styleForm(form)
	return form
}

// Draw renders the form and then repaints each item row as a band: the row
// background becomes the field background color and the label is redrawn in
// the highlight color for the focused item, in the muted color otherwise.
func (f *focusedForm) Draw(screen tcell.Screen) {
	f.Form.Draw(screen)
	colors := f.app.ColorTheme
	itemCount := f.Form.GetFormItemCount()
	if itemCount == 0 {
		return
	}
	innerX, innerY, innerW, innerH := f.Form.GetInnerRect()
	if innerW <= 0 || innerH <= 0 {
		return
	}
	labelWidth := 0
	for i := 0; i < itemCount; i++ {
		if width := tview.TaggedStringWidth(f.Form.GetFormItem(i).GetLabel()); width > labelWidth {
			labelWidth = width
		}
	}
	labelWidth++ // Add one space, mirroring tview.Form layout.
	focusedIndex, _ := f.Form.GetFocusedItemIndex()
	band := tcell.StyleDefault.Background(colors.Styles.ContrastBackgroundColor)
	// Paint and redraw in reverse order: an open drop-down list spills over
	// the rows of the items below it and must stay on top, so it is redrawn
	// after their bands have been painted.
	for i := itemCount - 1; i >= 0; i-- {
		item := f.Form.GetFormItem(i)
		_, y, _, height := item.GetRect()
		if y+height <= innerY || y >= innerY+innerH {
			continue
		}
		top := max(y, innerY)
		bottom := min(y+height, innerY+innerH)
		// Paint the whole inner row: items with a limited field width report
		// only their field area from GetRect, but the band must span the
		// entire label+field row to keep adjacent fields separated.
		for row := top; row < bottom; row++ {
			for col := innerX; col < innerX+innerW; col++ {
				screen.SetContent(col, row, ' ', nil, band)
			}
		}
		labelColor := colors.Muted
		if i == focusedIndex {
			labelColor = colors.Highlight
		}
		item.SetFormAttributes(
			labelWidth,
			labelColor,
			colors.Styles.ContrastBackgroundColor,
			colors.Styles.PrimaryTextColor,
			colors.Styles.ContrastBackgroundColor,
		)
		// Each item is a Box that fills its whole rect with its own
		// background before drawing; without this the fill would erase the
		// band on the columns the field does not cover.
		setItemBandBackground(item, colors.Styles.ContrastBackgroundColor)
		item.Draw(screen)
	}
}

func setItemBandBackground(item tview.FormItem, color tcell.Color) {
	switch widget := item.(type) {
	case *scrollableTextArea:
		widget.SetBackgroundColor(color)
	case *tview.InputField:
		widget.SetBackgroundColor(color)
	case *tview.TextArea:
		widget.SetBackgroundColor(color)
	case *tview.DropDown:
		widget.SetBackgroundColor(color)
	case *tview.Checkbox:
		widget.SetBackgroundColor(color)
	}
}
