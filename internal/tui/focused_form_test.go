package tui

import (
	"fmt"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// requireFormFieldBands asserts that every visible form item row is painted as
// a continuous band with the field background color and that each label uses
// the highlight color when its item is focused and the muted color otherwise.
func requireFormFieldBands(t *testing.T, app *App, screen tcell.SimulationScreen, form *focusedForm) {
	t.Helper()
	colors := app.ColorTheme
	innerX, innerY, innerW, innerH := form.GetInnerRect()
	count := form.GetFormItemCount()
	if count == 0 {
		t.Fatal("form has no items")
	}
	focused, _ := form.GetFocusedItemIndex()
	checked := 0
	for i := 0; i < count; i++ {
		item := form.GetFormItem(i)
		_, y, _, height := item.GetRect()
		if y+height <= innerY || y >= innerY+innerH {
			continue
		}
		checked++
		top := max(y, innerY)
		bottom := min(y+height, innerY+innerH)
		// The band spans the whole inner row for both edge columns.
		for row := top; row < bottom; row++ {
			for _, column := range []int{innerX, innerX + innerW - 1} {
				_, _, style, _ := screen.GetContent(column, row)
				_, background, _ := style.Decompose()
				if background.Hex() != colors.Styles.ContrastBackgroundColor.Hex() {
					t.Fatalf("item %d row %d column %d background = %v, want %v", i, row, column, background.Hex(), colors.Styles.ContrastBackgroundColor.Hex())
				}
			}
		}
		if label := item.GetLabel(); label != "" {
			_, _, style, _ := screen.GetContent(innerX, top)
			foreground, _, _ := style.Decompose()
			want := colors.Muted
			if i == focused {
				want = colors.Highlight
			}
			if foreground.Hex() != want.Hex() {
				t.Fatalf("item %d (%q) label color = %v, want %v", i, label, foreground.Hex(), want.Hex())
			}
		}
	}
	if checked == 0 {
		t.Fatal("no form item rows are visible")
	}
}

func pressFormKey(form *focusedForm, key tcell.Key) {
	handler := form.InputHandler()
	handler(tcell.NewEventKey(key, 0, tcell.ModNone), func(tview.Primitive) {})
}

func TestFormFieldBandsDistinguishFieldsAndFollowFocus(t *testing.T) {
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
			requireFormFieldBands(t, app, screen, form.Form.focusedForm)
			for step := 1; step < form.Form.GetFormItemCount(); step++ {
				pressFormKey(form.Form.focusedForm, tcell.KeyTab)
				draw()
				focused, _ := form.Form.GetFocusedItemIndex()
				if focused != step {
					t.Fatalf("focus after %d tabs = %d, want %d", step, focused, step)
				}
				requireFormFieldBands(t, app, screen, form.Form.focusedForm)
			}
			for step := form.Form.GetFormItemCount() - 2; step >= 0; step-- {
				pressFormKey(form.Form.focusedForm, tcell.KeyBacktab)
				draw()
				focused, _ := form.Form.GetFocusedItemIndex()
				if focused != step {
					t.Fatalf("focus after backtab = %d, want %d", focused, step)
				}
				requireFormFieldBands(t, app, screen, form.Form.focusedForm)
			}
		})
	}
}

func TestFormFieldBandsConsistentAcrossDialogs(t *testing.T) {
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
			requireFormFieldBands(t, app, screen, settings.Form)
			pressFormKey(settings.Form, tcell.KeyTab)
			draw()
			requireFormFieldBands(t, app, screen, settings.Form)

			search := app.ShowSearch()
			defer search.Close()
			app.Application.SetFocus(search.Controls)
			draw()
			requireFormFieldBands(t, app, screen, search.Controls)
			pressFormKey(search.Controls, tcell.KeyTab)
			draw()
			requireFormFieldBands(t, app, screen, search.Controls)
		})
	}
}
