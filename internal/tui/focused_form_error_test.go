package tui

import (
	"fmt"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func requireLabelColor(t *testing.T, screen tcell.SimulationScreen, form *focusedForm, item tview.FormItem, want tcell.Color) {
	t.Helper()
	labelWidth := formLabelWidth(form)
	x, y, _, height := item.GetRect()
	_, innerY, _, innerH := form.GetInnerRect()
	glyphs := 0
	for row := max(y, innerY); row < min(y+height, innerY+innerH); row++ {
		for col := x; col < x+labelWidth-1; col++ {
			ch, fg, bg := cellStyleAt(screen, col, row)
			if ch == 0 || ch == ' ' {
				continue
			}
			glyphs++
			if fg.Hex() != want.Hex() {
				t.Errorf("label %q glyph %q at (%d,%d) fg=%#x, want %#x", item.GetLabel(), ch, col, row, fg.Hex(), want.Hex())
			}
			if bg.Hex() != form.app.ColorTheme.Styles.PrimitiveBackgroundColor.Hex() {
				t.Errorf("label %q glyph %q bg=%#x, want form background %#x", item.GetLabel(), ch, bg.Hex(), form.app.ColorTheme.Styles.PrimitiveBackgroundColor.Hex())
			}
		}
	}
	if glyphs == 0 {
		t.Fatalf("no label glyphs found for item %q", item.GetLabel())
	}
	if ratio := renderedContrastRatio(want, form.app.ColorTheme.Styles.PrimitiveBackgroundColor); ratio < 4.5 {
		t.Fatalf("expected label color contrast ratio %.2f < 4.5", ratio)
	}
}

func TestFocusedFormKeepsErrorLabelColorAcrossDraws(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, _ := newTestApp(t)
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(size.width, size.height)
			colors := app.ColorTheme

			focusItem := func(form *focusedForm, target tview.FormItem) {
				for i := 0; i < form.GetFormItemCount(); i++ {
					if form.GetFormItem(i) == target {
						form.SetFocus(i)
						return
					}
				}
			}
			drawForm := func(form *focusedForm) {
				screen.Clear()
				form.SetRect(0, 0, size.width, size.height)
				form.Draw(screen)
				screen.Show()
			}

			// RegressionPlanForm validation via real save() on empty title.
			plan := app.newRegressionPlanForm(true)
			plan.title.SetText("")
			if err := plan.save(); err == nil {
				t.Fatal("plan save with empty title succeeded")
			}
			focusItem(plan.Form, plan.description)
			for draw := 0; draw < 3; draw++ {
				drawForm(plan.Form)
				requireLabelColor(t, screen, plan.Form, plan.title, colors.Error)
			}
			// Focused error label also stays Error (priority over Highlight).
			focusItem(plan.Form, plan.title)
			drawForm(plan.Form)
			requireLabelColor(t, screen, plan.Form, plan.title, colors.Error)
			plan.clearFieldErrors()
			focusItem(plan.Form, plan.description)
			drawForm(plan.Form)
			requireLabelColor(t, screen, plan.Form, plan.title, colors.Muted)
			focusItem(plan.Form, plan.title)
			drawForm(plan.Form)
			requireLabelColor(t, screen, plan.Form, plan.title, colors.Highlight)

			// RegressionCaseForm: InputField and scrollableTextArea label errors.
			plan.cases = []domain.RegressionCase{{ID: "RC-1", Title: "Old", Enabled: true}}
			cf := app.newRegressionCaseForm(plan, 0)
			cf.title.SetText("")
			cf.priority.SetText("0")
			cf.enabled.SetChecked(true)
			if err := cf.save(); err == nil {
				t.Fatal("case save with empty title succeeded")
			}
			focusItem(cf.Form, cf.preconditions)
			for draw := 0; draw < 3; draw++ {
				drawForm(cf.Form)
				requireLabelColor(t, screen, cf.Form, cf.title, colors.Error)
			}
			focusItem(cf.Form, cf.title)
			drawForm(cf.Form)
			requireLabelColor(t, screen, cf.Form, cf.title, colors.Error)

			cf.title.SetText("Valid title")
			cf.expected.SetText("", false)
			cf.steps.SetText("1. Open form", false)
			if err := cf.save(); err == nil {
				t.Fatal("case save without expected result succeeded")
			}
			focusItem(cf.Form, cf.steps)
			for draw := 0; draw < 3; draw++ {
				drawForm(cf.Form)
				requireLabelColor(t, screen, cf.Form, cf.expected, colors.Error)
			}
			cf.clearFieldErrors()
			drawForm(cf.Form)
			requireLabelColor(t, screen, cf.Form, cf.expected, colors.Muted)
		})
	}
}
