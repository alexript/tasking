package tui

import (
	"fmt"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestFormButtonsUseSemanticBackground(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, task := newTestApp(t)
			colors := app.ColorTheme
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
			backgroundAt := func(button *tview.Button) tcell.Color {
				x, y, width, _ := button.GetRect()
				if width == 0 {
					t.Fatalf("button %q has an empty rect", button.GetLabel())
				}
				_, _, background := cellStyleAt(screen, x+width/2, y)
				return background
			}

			storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
			form := app.ShowCreate(domain.KindTask, storyID)
			defer form.cancel()
			draw()
			for _, button := range []*tview.Button{form.saveButton, form.cancelButton} {
				if background := backgroundAt(button); background != colors.ButtonBackground {
					t.Fatalf("unselected button %q background = %v, want %v", button.GetLabel(), background, colors.ButtonBackground)
				}
				if colors.ButtonBackground == colors.Styles.ContrastBackgroundColor {
					t.Fatalf("button background %v equals the field background", colors.ButtonBackground)
				}
			}
			app.Application.SetFocus(form.saveButton)
			draw()
			if background := backgroundAt(form.saveButton); background != colors.Highlight {
				t.Fatalf("activated button background = %v, want %v", background, colors.Highlight)
			}
			if background := backgroundAt(form.cancelButton); background != colors.ButtonBackground {
				t.Fatalf("unselected cancel background = %v, want %v", background, colors.ButtonBackground)
			}
			if !clickFormButton(app, form.Form.focusedForm, 0) {
				t.Fatal("save button did not consume the mouse click")
			}

			settings := app.ShowSettings()
			defer settings.Close()
			settings.Layout.SetRect(0, 0, size.width, size.height)
			screen.Clear()
			settings.Layout.Draw(screen)
			screen.Show()
			for _, button := range settings.buttons() {
				if background := backgroundAt(button); background != colors.ButtonBackground {
					t.Fatalf("settings unselected button %q background = %v, want %v", button.GetLabel(), background, colors.ButtonBackground)
				}
			}
			app.Application.SetFocus(settings.saveButton)
			settings.Layout.Draw(screen)
			screen.Show()
			if background := backgroundAt(settings.saveButton); background != colors.Highlight {
				t.Fatalf("settings activated button background = %v, want %v", background, colors.Highlight)
			}
			if !settings.saveButton.HasFocus() {
				t.Fatal("settings save button did not take focus")
			}
		})
	}
}
