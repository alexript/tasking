package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// focusedForm wraps tview.Form and keeps the field background color confined
// to the actual input area of every item, while the label and the space to
// the right of width-limited fields stay on the form background. The focused
// item's label uses the highlight color, marking where input lands.
type focusedForm struct {
	*tview.Form
	app         *App
	autoFields  map[tview.FormItem]bool
	fieldErrors map[tview.FormItem]bool
}

// newFocusedForm creates the form, applies the shared dialog styling, and
// returns the wrapper ready to be used as a tview.Primitive.
func newFocusedForm(app *App) *focusedForm {
	form := &focusedForm{Form: tview.NewForm(), app: app}
	app.styleForm(form)
	return form
}

// SetFieldError marks or clears the validation error state of a form item.
// Marked items keep their label in the Error color on every Draw, taking
// precedence over both the Muted label color and the focused Highlight color.
func (f *focusedForm) SetFieldError(item tview.FormItem, hasError bool) {
	if f.fieldErrors == nil {
		f.fieldErrors = make(map[tview.FormItem]bool)
	}
	if hasError {
		f.fieldErrors[item] = true
	} else {
		delete(f.fieldErrors, item)
	}
}

// ClearFieldErrors clears all validation error label marks.
func (f *focusedForm) ClearFieldErrors() {
	clear(f.fieldErrors)
}

// Draw renders the form and then redraws each item so the field background
// color covers only the input area: the item box (label plus the space right
// of width-limited fields) is filled with the form background, and the label
// is drawn in the highlight color for the focused item, in the muted color
// otherwise, or in the Error color for an item marked with SetFieldError.
func (f *focusedForm) Draw(screen tcell.Screen) {
	f.reserveFocusMarkers()
	f.Form.Draw(screen)
	colors := f.app.ColorTheme
	itemCount := f.Form.GetFormItemCount()
	if itemCount == 0 {
		return
	}
	_, innerY, innerW, innerH := f.Form.GetInnerRect()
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
	// Redraw in reverse order: an open drop-down list spills over the rows of
	// the items below it and must stay on top, so it is redrawn after them.
	for i := itemCount - 1; i >= 0; i-- {
		item := f.Form.GetFormItem(i)
		_, y, _, height := item.GetRect()
		if y+height <= innerY || y >= innerY+innerH {
			continue
		}
		labelColor := colors.Muted
		if i == focusedIndex {
			labelColor = colors.Highlight
		}
		if f.fieldErrors[item] {
			labelColor = colors.Error
		}
		item.SetFormAttributes(
			labelWidth,
			labelColor,
			colors.Styles.PrimitiveBackgroundColor,
			colors.Styles.PrimaryTextColor,
			colors.Styles.ContrastBackgroundColor,
		)
		item.Draw(screen)
		if i == focusedIndex {
			f.drawFocusMarkers(screen, item, labelWidth)
		} else {
			f.drawFieldSeparator(screen, item, labelWidth)
		}
	}
}

// drawFieldSeparator paints a narrow vertical rule in the gap between the
// label and the input area of an unfocused item. It marks where the editable
// area begins without filling the row with the field background color; the
// focused item shows heavy highlight markers in the same column instead.
func (f *focusedForm) drawFieldSeparator(screen tcell.Screen, item tview.FormItem, labelWidth int) {
	x, y, itemWidth, height := item.GetRect()
	_, innerY, _, innerHeight := f.GetInnerRect()
	fieldX := x + labelWidth
	if itemWidth-labelWidth <= 1 || fieldX-1 < x {
		return
	}
	style := tcell.StyleDefault.Foreground(f.app.ColorTheme.Muted).Background(f.app.ColorTheme.Styles.PrimitiveBackgroundColor)
	for row := max(y, innerY); row < min(y+height, innerY+innerHeight); row++ {
		screen.SetContent(fieldX-1, row, '│', nil, style)
	}
}

// stretchField reports whether the form stretches the item's input area to
// the full row width, leaving one reserved cell for the focus marker.
// Width-limited fields keep their explicit size; drop-downs always stretch
// because their tview fallback width is derived from the longest option and
// never reports 0.
func stretchField(item tview.FormItem) bool {
	if _, isDropDown := baseFormPrimitive(item).(*tview.DropDown); isDropDown {
		return true
	}
	return item.GetFieldWidth() == 0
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
		if _, known := f.autoFields[item]; !known && stretchField(item) {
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

// drawFocusMarkers paints the heavy highlight markers of the focused item:
// one in the gap before the input area and one in the reserved cell at the
// row's right edge. Drop-down items skip the right marker because the
// drop-down indicator drawn by dropDownView in that cell already carries the
// highlight color and doubles as the right marker.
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
	_, isDropDown := baseFormPrimitive(item).(*tview.DropDown)
	style := tcell.StyleDefault.Foreground(f.app.ColorTheme.Highlight).Background(f.app.ColorTheme.Styles.ContrastBackgroundColor)
	for row := max(y, innerY); row < min(y+height, innerY+innerHeight); row++ {
		screen.SetContent(left, row, '┃', nil, style)
		if !isDropDown {
			screen.SetContent(right, row, '┃', nil, style)
		}
	}
}
