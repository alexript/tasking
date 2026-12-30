package tui

import (
	"math"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func renderedContrastRatio(foreground, background tcell.Color) float64 {
	channel := func(value int32, shift uint) float64 {
		component := float64((value>>shift)&0xff) / 255
		if component <= 0.04045 {
			return component / 12.92
		}
		return math.Pow((component+0.055)/1.055, 2.4)
	}
	luminance := func(value int32) float64 {
		return 0.2126*channel(value, 16) + 0.7152*channel(value, 8) + 0.0722*channel(value, 0)
	}
	left, right := luminance(foreground.Hex()), luminance(background.Hex())
	if left < right {
		left, right = right, left
	}
	return (left + 0.05) / (right + 0.05)
}

func TestRenderedSelectionContrastForBuiltinThemes(t *testing.T) {
	app, task := newTestApp(t)
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)

	for _, palette := range theme.Builtins().List() {
		t.Run(palette.Name, func(t *testing.T) {
			app.ColorTheme = palette
			tview.Styles = palette.Styles
			app.Tree.SetBackgroundColor(palette.Styles.PrimitiveBackgroundColor)
			app.Refresh()
			app.Select(task.ID)
			app.Layout().SetRect(0, 0, 120, 40)
			simulation.Clear()
			app.Layout().Draw(simulation)
			simulation.Show()

			ix, iy, iw, ih := app.Tree.GetInnerRect()
			selectedRow := -1
			for y := iy; y < iy+ih; y++ {
				_, _, style, _ := simulation.GetContent(ix, y)
				_, bg, _ := style.Decompose()
				if bg == palette.Styles.MoreContrastBackgroundColor {
					selectedRow = y
					break
				}
			}
			if selectedRow < 0 {
				t.Fatal("selected tree row with MoreContrast background not found")
			}
			checkedGlyphs := 0
			for x := ix; x < ix+iw; x++ {
				ch, _, style, _ := simulation.GetContent(x, selectedRow)
				if ch == 0 || ch == ' ' {
					continue
				}
				fg, bg, _ := style.Decompose()
				if fg != palette.Styles.PrimaryTextColor || bg != palette.Styles.MoreContrastBackgroundColor {
					t.Fatalf("selected tree glyph %q at (%d,%d) fg=%v bg=%v, want selected style", string(ch), x, selectedRow, fg, bg)
				}
				if ratio := renderedContrastRatio(fg, bg); ratio < 4.5 {
					t.Fatalf("selected tree glyph contrast = %.2f", ratio)
				}
				checkedGlyphs++
			}
			if checkedGlyphs == 0 {
				t.Fatal("no glyphs found on selected tree row")
			}

			planForm := app.newRegressionPlanForm(true)
			planForm.cases = []domain.RegressionCase{{ID: "RC-1", Title: "Login", Enabled: true}}
			planForm.refreshCases(0)
			planForm.Cases.SetRect(0, 0, 50, 8)
			app.Application.SetFocus(planForm.Cases)
			simulation.Clear()
			planForm.Cases.Draw(simulation)
			cx, cy, cw, _ := planForm.Cases.GetInnerRect()
			foundMain := false
			for x := cx; x < cx+cw; x++ {
				ch, _, style, _ := simulation.GetContent(x, cy)
				if ch == 0 || ch == ' ' {
					continue
				}
				fg, bg, _ := style.Decompose()
				if fg != palette.Styles.PrimitiveBackgroundColor || bg != palette.Styles.PrimaryTextColor || renderedContrastRatio(fg, bg) < 4.5 {
					t.Fatalf("Cases selected main glyph fg=%v bg=%v, want PrimitiveBg on PrimaryText", fg, bg)
				}
				foundMain = true
				break
			}
			if !foundMain {
				t.Fatal("Cases selected main text glyph not found")
			}

			editor := &LogicEditorScreen{app: app, Area: tview.NewTextArea(), pendingCursor: -1}
			editor.Area.SetWrap(false)
			editor.Area.SetText("(and t \"ok\")", false)
			editor.Area.SetRect(0, 0, 40, 3)
			field := &logicEditorField{TextArea: editor.Area, editor: editor}
			simulation.Clear()
			field.Draw(simulation)
			_, _, keyStyle, _ := simulation.GetContent(1, 0)
			keyFg, keyBg, _ := keyStyle.Decompose()
			if keyFg != palette.Accent || keyBg != palette.Styles.PrimitiveBackgroundColor || renderedContrastRatio(keyFg, keyBg) < 4.5 {
				t.Fatalf("unselected lisp keyword fg=%v bg=%v", keyFg, keyBg)
			}

			editor.Area.Select(7, 11)
			simulation.Clear()
			field.Draw(simulation)
			for _, offset := range []int{7, 8, 9} {
				ch, _, selStyle, _ := simulation.GetContent(offset, 0)
				fg, bg, _ := selStyle.Decompose()
				if fg != palette.Styles.PrimitiveBackgroundColor || bg != palette.Styles.PrimaryTextColor || renderedContrastRatio(fg, bg) < 4.5 {
					t.Fatalf("selected lisp cell at %d (%q) fg=%v bg=%v, want selection style", offset, string(ch), fg, bg)
				}
			}
		})
	}
}
