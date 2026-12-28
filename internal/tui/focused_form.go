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
	app        *App
	autoFields map[tview.FormItem]bool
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
	f.reserveFocusMarkers()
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
		if i == focusedIndex {
			f.drawFocusMarkers(screen, item, labelWidth)
		}
	}
}

func (f *focusedForm) reserveFocusMarkers() {
	if f.autoFields == nil {
		f.autoFields = make(map[tview.FormItem]bool)
	}
	_, _, width, _ := f.GetInnerRect()
	labelWidth := 0
	for index := 0; index < f.GetFormItemCount(); index++ {
		labelWidth = max(labelWidth, tview.TaggedStringWidth(f.GetFormItem(index).GetLabel()))
	}
	labelWidth++
	for index := 0; index < f.GetFormItemCount(); index++ {
		item := f.GetFormItem(index)
		if _, known := f.autoFields[item]; !known && item.GetFieldWidth() == 0 {
			f.autoFields[item] = true
		}
		if !f.autoFields[item] {
			continue
		}
		fieldWidth := max(1, width-labelWidth-1)
		setFormItemFieldWidth(item, fieldWidth)
	}
}

func setFormItemFieldWidth(item tview.FormItem, width int) {
	switch field := item.(type) {
	case *scrollableTextArea:
		field.SetSize(field.GetFieldHeight(), width)
	case *tview.InputField:
		field.SetFieldWidth(width)
	case *tview.TextArea:
		field.SetSize(field.GetFieldHeight(), width)
	case *tview.DropDown:
		field.SetFieldWidth(width)
	case *dropDownView:
		field.DropDown.SetFieldWidth(width)
	}
}

func (f *focusedForm) drawFocusMarkers(screen tcell.Screen, item tview.FormItem, labelWidth int) {
	x, y, itemWidth, height := item.GetRect()
	_, innerY, _, innerHeight := f.GetInnerRect()
	fieldX := x + labelWidth
	if itemWidth-labelWidth <= 1 {
		return
	}
	left := fieldX - 1
	right := x + itemWidth - 1
	if !f.autoFields[item] && item.GetFieldWidth() > 0 {
		right = fieldX + item.GetFieldWidth()
	}
	if left < x || right <= left || right >= x+itemWidth {
		return
	}
	style := tcell.StyleDefault.Foreground(f.app.ColorTheme.Highlight).Background(f.app.ColorTheme.Styles.ContrastBackgroundColor)
	for row := max(y, innerY); row < min(y+height, innerY+innerHeight); row++ {
		screen.SetContent(left, row, '┃', nil, style)
		screen.SetContent(right, row, '┃', nil, style)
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
