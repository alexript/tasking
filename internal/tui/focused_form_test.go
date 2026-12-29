package tui

import (
	"fmt"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// drawnFieldExtent returns the inclusive column interval of an item's drawn
// input area, or ok=false when the extent cannot be derived (drop-downs with
// no options). Stretched drop-downs carry an explicit field width set by
// focusedForm.reserveFocusMarkers, so tview draws the selection area exactly
// that wide; the following cell is the reserved marker/indicator cell.
func drawnFieldExtent(item tview.FormItem, labelWidth, innerX, innerW int) (int, int, bool) {
	fieldX := itemRectX(item) + labelWidth
	fallBackWidth := item.GetFieldWidth()
	switch field := baseFormPrimitive(item).(type) {
	case *tview.DropDown:
		if fallBackWidth <= 0 {
			return 0, 0, false
		}
		return fieldX, fieldX + fallBackWidth - 1, true
	case *tview.InputField:
		if fallBackWidth <= 0 {
			return fieldX, innerX + innerW - 2, true
		}
		return fieldX, fieldX + fallBackWidth - 1, true
	default:
		_ = field
		if fallBackWidth <= 0 {
			return fieldX, innerX + innerW - 2, true
		}
		return fieldX, fieldX + fallBackWidth - 1, true
	}
}

func itemRectX(item tview.FormItem) int {
	x, _, _, _ := item.GetRect()
	return x
}

// requireFormFieldZones asserts the background zoning of every visible form
// item row: the label and the space right of the input area stay on the form
// background, the input area uses the field background, and the gap between
// label and field carries a narrow separator for unfocused items or heavy
// highlight markers for the focused one.
func requireFormFieldZones(t *testing.T, app *App, screen tcell.SimulationScreen, form *focusedForm) {
	t.Helper()
	colors := app.ColorTheme
	_, innerY, innerW, innerH := form.GetInnerRect()
	count := form.GetFormItemCount()
	if count == 0 {
		t.Fatal("form has no items")
	}
	focused, _ := form.GetFocusedItemIndex()
	checked := 0
	for i := 0; i < count; i++ {
		item := form.GetFormItem(i)
		x, y, width, height := item.GetRect()
		if y+height <= innerY || y >= innerY+innerH {
			continue
		}
		checked++
		labelWidth := formLabelWidth(form)
		fieldX := x + labelWidth
		start, end, ok := drawnFieldExtent(item, labelWidth, x, innerW)
		if ok && end >= x+width {
			end = x + width - 1
		}
		markerLeft, markerRight := -1, -1
		if i == focused {
			if width-labelWidth > 1 {
				requireFocusMarkers(t, app, screen, form, item, true)
				if left, right, _, _, markerOK := focusMarkerCoordinates(form, item); markerOK {
					markerLeft, markerRight = left, right
				}
			}
		} else {
			requireFieldSeparators(t, app, screen, form, item)
		}
		if !ok {
			continue
		}
		for row := max(y, innerY); row < min(y+height, innerY+innerH); row++ {
			for column := x; column < x+width; column++ {
				if column == markerLeft || column == markerRight {
					continue
				}
				_, _, background := cellStyleAt(screen, column, row)
				wantField := colors.Styles.ContrastBackgroundColor
				if i == focused {
					if _, isDropDown := baseFormPrimitive(item).(*tview.DropDown); isDropDown {
						wantField = colors.Styles.MoreContrastBackgroundColor
					}
				}
				switch {
				case column >= start && column <= end:
					if background != wantField {
						t.Fatalf("item %d (%q) field cell %d/%d background = %v, want field background %v", i, item.GetLabel(), column, row, background, wantField)
					}
				case column == fieldX-1 && i != focused:
					continue
				default:
					if background != colors.Styles.PrimitiveBackgroundColor {
						t.Fatalf("item %d (%q) label/right cell %d/%d background = %v, want form background %v", i, item.GetLabel(), column, row, background, colors.Styles.PrimitiveBackgroundColor)
					}
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no form item rows are visible")
	}
}

func requireFieldSeparators(t *testing.T, app *App, screen tcell.SimulationScreen, form *focusedForm, item tview.FormItem) {
	t.Helper()
	x, y, width, height := item.GetRect()
	_, innerY, _, innerH := form.GetInnerRect()
	fieldX := x + formLabelWidth(form)
	if width-formLabelWidth(form) <= 1 || fieldX-1 < x {
		return
	}
	for row := max(y, innerY); row < min(y+height, innerY+innerH); row++ {
		char, _, style, _ := screen.GetContent(fieldX-1, row)
		foreground, background, _ := style.Decompose()
		if char != '│' || foreground != app.ColorTheme.Muted || background != app.ColorTheme.Styles.PrimitiveBackgroundColor {
			t.Fatalf("field separator at %d/%d = %q/%v/%v, want │/%v/%v", fieldX-1, row, char, foreground, background, app.ColorTheme.Muted, app.ColorTheme.Styles.PrimitiveBackgroundColor)
		}
	}
}

func formLabelWidth(form *focusedForm) int {
	labelWidth := 0
	for index := 0; index < form.GetFormItemCount(); index++ {
		labelWidth = max(labelWidth, tview.TaggedStringWidth(form.GetFormItem(index).GetLabel()))
	}
	return labelWidth + 1
}

func cellStyleAt(screen tcell.SimulationScreen, column, row int) (rune, tcell.Color, tcell.Color) {
	char, _, style, _ := screen.GetContent(column, row)
	foreground, background, _ := style.Decompose()
	return char, foreground, background
}

func pressFormKey(form *focusedForm, key tcell.Key) {
	handler := form.InputHandler()
	handler(tcell.NewEventKey(key, 0, tcell.ModNone), func(tview.Primitive) {})
}

func TestFormFieldZonesDistinguishFieldsAndFollowFocus(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, task := newTestApp(t)
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(size.width, size.height)
			draw := func() {
				app.Layout().SetRect(0, 0, size.width, size.height)
				screen.Clear()
				app.Layout().Draw(screen)
				screen.Show()
			}
			storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
			form := app.ShowCreate(domain.KindTask, storyID)
			defer form.cancel()
			draw()
			if focused, _ := form.Form.GetFocusedItemIndex(); focused != 0 {
				t.Fatalf("initial focus = %d, want 0", focused)
			}
			requireFormFieldZones(t, app, screen, form.Form.focusedForm)
			for step := 1; step < form.Form.GetFormItemCount(); step++ {
				pressFormKey(form.Form.focusedForm, tcell.KeyTab)
				draw()
				focused, _ := form.Form.GetFocusedItemIndex()
				if focused != step {
					t.Fatalf("focus after %d tabs = %d, want %d", step, focused, step)
				}
				requireFormFieldZones(t, app, screen, form.Form.focusedForm)
			}
			for step := form.Form.GetFormItemCount() - 2; step >= 0; step-- {
				pressFormKey(form.Form.focusedForm, tcell.KeyBacktab)
				draw()
				focused, _ := form.Form.GetFocusedItemIndex()
				if focused != step {
					t.Fatalf("focus after backtab = %d, want %d", focused, step)
				}
				requireFormFieldZones(t, app, screen, form.Form.focusedForm)
			}
		})
	}
}

func TestFormFieldZonesConsistentAcrossDialogs(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, _ := newTestApp(t)
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(size.width, size.height)
			draw := func() {
				app.Layout().SetRect(0, 0, size.width, size.height)
				screen.Clear()
				app.Layout().Draw(screen)
				screen.Show()
			}
			settings := app.ShowSettings()
			defer settings.Close()
			draw()
			requireFormFieldZones(t, app, screen, settings.Form)
			pressFormKey(settings.Form, tcell.KeyTab)
			draw()
			requireFormFieldZones(t, app, screen, settings.Form)

			search := app.ShowSearch()
			defer search.Close()
			app.Application.SetFocus(search.Controls)
			draw()
			requireFormFieldZones(t, app, screen, search.Controls)
			pressFormKey(search.Controls, tcell.KeyTab)
			draw()
			requireFormFieldZones(t, app, screen, search.Controls)
		})
	}
}
