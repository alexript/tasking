package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestFocusMarkersAcrossDialogs(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		for _, test := range []struct {
			name string
			open func(*App, domain.ID) (*focusedForm, tview.FormItem)
		}{
			{"entity", func(app *App, taskID domain.ID) (*focusedForm, tview.FormItem) {
				form := app.ShowCreate(domain.KindTask, taskID)
				app.Application.SetFocus(form.title)
				return form.Form.focusedForm, form.title
			}},
			{"settings", func(app *App, _ domain.ID) (*focusedForm, tview.FormItem) {
				form := app.ShowSettings()
				app.Application.SetFocus(form.GitAuthorName)
				return form.Form, form.GitAuthorName
			}},
			{"search", func(app *App, _ domain.ID) (*focusedForm, tview.FormItem) {
				form := app.ShowSearch()
				app.Application.SetFocus(form.kind)
				return form.Controls, form.kind
			}},
			{"resource", func(app *App, _ domain.ID) (*focusedForm, tview.FormItem) {
				form, err := app.ShowPersonaCreate()
				if err != nil {
					t.Fatal(err)
				}
				app.Application.SetFocus(form.name)
				return form.Form, form.name
			}},
		} {
			t.Run(fmt.Sprintf("%s/%dx%d", test.name, size.width, size.height), func(t *testing.T) {
				app, task := newTestApp(t)
				form, item := test.open(app, task.ID)
				screen := newDrawnSimulation(t, app, size.width, size.height)
				requireFocusMarkers(t, app, screen, form, item, false)
			})
		}
	}
}

func TestFocusMarkersMoveWithoutChangingFieldGeometry(t *testing.T) {
	app, task := newTestApp(t)
	form := app.ShowCreate(domain.KindTask, task.ParentID)
	app.Application.SetFocus(form.title)
	screen := newDrawnSimulation(t, app, 120, 40)
	beforeX, beforeY, beforeWidth, beforeHeight := form.title.GetRect()
	beforeText := form.title.GetText()
	requireFocusMarkers(t, app, screen, form.Form.focusedForm, form.title, false)

	pressFormKey(form.Form.focusedForm, tcell.KeyTab)
	screen = newDrawnSimulation(t, app, 120, 40)
	requireFocusMarkers(t, app, screen, form.Form.focusedForm, form.description, true)
	requireNoFocusMarkers(t, screen, form.Form.focusedForm, form.title)

	pressFormKey(form.Form.focusedForm, tcell.KeyBacktab)
	newDrawnSimulation(t, app, 120, 40)
	afterX, afterY, afterWidth, afterHeight := form.title.GetRect()
	if beforeX != afterX || beforeY != afterY || beforeWidth != afterWidth || beforeHeight != afterHeight || beforeText != form.title.GetText() {
		t.Fatalf("title geometry/content changed: before=%d/%d/%d/%d %q after=%d/%d/%d/%d %q", beforeX, beforeY, beforeWidth, beforeHeight, beforeText, afterX, afterY, afterWidth, afterHeight, form.title.GetText())
	}
}

func TestFocusMarkersAbsentForButtonAndNarrowField(t *testing.T) {
	app, task := newTestApp(t)
	form := app.ShowCreate(domain.KindTask, task.ParentID)
	newDrawnSimulation(t, app, 120, 40)
	app.Application.SetFocus(form.saveButton)
	screen := newDrawnSimulation(t, app, 120, 40)
	for index := 0; index < form.Form.GetFormItemCount(); index++ {
		requireNoFocusMarkers(t, screen, form.Form.focusedForm, form.Form.GetFormItem(index))
	}

	narrow := newFocusedForm(app)
	input := tview.NewInputField().SetLabel("A very long label")
	narrow.AddFormItem(input)
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(12, 3)
	narrow.SetRect(0, 0, 12, 3)
	narrow.Draw(simulation)
	simulation.Show()
	if strings.Contains(simulationText(simulation, 12, 3), "┃") {
		t.Fatal("narrow field shows markers instead of degrading")
	}
}

func requireFocusMarkers(t *testing.T, app *App, screen tcell.SimulationScreen, form *focusedForm, item tview.FormItem, everyRow bool) {
	t.Helper()
	left, right, top, bottom, ok := focusMarkerCoordinates(form, item)
	if !ok {
		if stretchField(item) || item.GetFieldWidth() <= 1 {
			return
		}
		x, y, width, height := item.GetRect()
		t.Fatalf("focused field has no valid marker positions: rect=%d/%d/%d/%d fieldWidth=%d auto=%v", x, y, width, height, item.GetFieldWidth(), form.autoFields[item])
	}
	dropDown := isDropDownItem(item)
	itemY, _, _, _ := item.GetRect()
	for row := top; row < bottom; row++ {
		char, _, style, _ := screen.GetContent(left, row)
		foreground, _, _ := style.Decompose()
		if char != '┃' || foreground != app.ColorTheme.Highlight {
			t.Fatalf("focus marker at %d/%d = %q/%v, want ┃/%v", left, row, char, foreground, app.ColorTheme.Highlight)
		}
		if right < 0 {
			break
		}
		char, _, style, _ = screen.GetContent(right, row)
		foreground, _, _ = style.Decompose()
		if dropDown {
			wanted := '▼'
			if app.nerdFontEnabled() {
				wanted = dropDownNerdFontIcon
			}
			if row != itemY {
				continue
			}
			if char != wanted || foreground != app.ColorTheme.Highlight {
				t.Fatalf("drop-down indicator at %d/%d = %q/%v, want %q/%v", right, row, char, foreground, wanted, app.ColorTheme.Highlight)
			}
			break
		}
		if char != '┃' || foreground != app.ColorTheme.Highlight {
			t.Fatalf("focus marker at %d/%d = %q/%v, want ┃/%v", right, row, char, foreground, app.ColorTheme.Highlight)
		}
		if !everyRow {
			break
		}
	}
}

func requireNoFocusMarkers(t *testing.T, screen tcell.SimulationScreen, form *focusedForm, item tview.FormItem) {
	t.Helper()
	left, right, top, _, ok := focusMarkerCoordinates(form, item)
	if !ok {
		return
	}
	for _, column := range []int{left, right} {
		if column < 0 {
			continue
		}
		if char, _, _, _ := screen.GetContent(column, top); char == '┃' {
			t.Fatalf("unfocused item retains a marker at %d/%d", column, top)
		}
	}
}

func isDropDownItem(item tview.FormItem) bool {
	_, isDropDown := baseFormPrimitive(item).(*tview.DropDown)
	return isDropDown
}

func focusMarkerCoordinates(form *focusedForm, item tview.FormItem) (int, int, int, int, bool) {
	x, y, width, height := item.GetRect()
	labelWidth := 0
	for index := 0; index < form.GetFormItemCount(); index++ {
		labelWidth = max(labelWidth, tview.TaggedStringWidth(form.GetFormItem(index).GetLabel()))
	}
	labelWidth++
	if width-labelWidth <= 1 {
		return 0, 0, 0, 0, false
	}
	left := x + labelWidth - 1
	right := x + width - 1
	if !form.autoFields[item] && item.GetFieldWidth() > 0 {
		right = x + labelWidth + item.GetFieldWidth()
	}
	if left < x || right <= left || right >= x+width {
		return 0, 0, 0, 0, false
	}
	if isDropDownItem(item) {
		right = -1
	}
	_, innerY, _, innerHeight := form.GetInnerRect()
	return left, right, max(y, innerY), min(y+height, innerY+innerHeight), true
}
