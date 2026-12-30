package tui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type zeroColorScreen struct {
	tcell.SimulationScreen
}

func (zeroColorScreen) Colors() int { return 0 }

func simulationRowBySubstring(screen tcell.SimulationScreen, width int, substr string) int {
	for y := 0; y < 40; y++ {
		var line strings.Builder
		for x := 0; x < width; x++ {
			r, _, _, _ := screen.GetContent(x, y)
			line.WriteRune(r)
		}
		if strings.Contains(line.String(), substr) {
			return y
		}
	}
	return -1
}

func rowAttrCounts(screen tcell.SimulationScreen, y, width int) (reverse, bold int) {
	if y < 0 {
		return 0, 0
	}
	for x := 0; x < width; x++ {
		_, _, style, _ := screen.GetContent(x, y)
		_, _, attrs := style.Decompose()
		if attrs&tcell.AttrReverse != 0 {
			reverse++
		}
		if attrs&tcell.AttrBold != 0 {
			bold++
		}
	}
	return reverse, bold
}

func TestMonochromeSelectionStyleHasReverseAndBoldOnDefaultFG(t *testing.T) {
	style := monochromeSelectionStyle()
	fg, _, attrs := style.Decompose()
	if fg != tcell.ColorDefault {
		t.Fatalf("monochrome selection fg = %v, want ColorDefault", fg)
	}
	if attrs&tcell.AttrReverse == 0 || attrs&tcell.AttrBold == 0 {
		t.Fatalf("monochrome selection attrs = %v, want AttrReverse|AttrBold", attrs)
	}
}

func TestTreeSelectionVisibleOnMonochromeScreenAndUnchangedOnColor(t *testing.T) {
	for _, size := range []struct{ w, h int }{{120, 40}, {80, 24}} {
		app, task := newTestApp(t)
		app.selectNode(task.ID)
		screen := tcell.NewSimulationScreen("UTF-8")
		if err := screen.Init(); err != nil {
			t.Fatal(err)
		}
		defer screen.Fini()
		screen.SetSize(size.w, size.h)

		mono := zeroColorScreen{screen}
		app.applyMonochromeStyles(mono)
		app.Layout().SetRect(0, 0, size.w, size.h)
		app.Layout().Draw(mono)
		mono.Show()
		selRow := simulationRowBySubstring(mono, size.w, task.Title)
		sibRow := simulationRowBySubstring(mono, size.w, "Story title")
		if selRow < 0 || sibRow < 0 || selRow == sibRow {
			t.Fatalf("rows not found on monochrome screen: sel=%d sib=%d", selRow, sibRow)
		}
		if rev, bold := rowAttrCounts(mono, selRow, size.w); rev == 0 || bold == 0 {
			t.Fatalf("selected tree row attrs on monochrome = rev %d, bold %d, want both > 0", rev, bold)
		}
		if rev, _ := rowAttrCounts(mono, sibRow, size.w); rev != 0 {
			t.Fatalf("sibling tree row has %d reverse cells on monochrome, want 0", rev)
		}
	}

	// Color SimulationScreen (Colors() == 256) must not receive monochrome overrides.
	app, task := newTestApp(t)
	app.selectNode(task.ID)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(120, 40)
	app.applyMonochromeStyles(screen)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(screen)
	screen.Show()
	selRow := simulationRowBySubstring(screen, 120, task.Title)
	if rev, _ := rowAttrCounts(screen, selRow, 120); rev != 0 {
		t.Fatalf("color SimulationScreen selected tree row got %d reverse cells, want 0 (colors untouched)", rev)
	}
}

func TestListsAndDropDownSelectionOnMonochromeScreen(t *testing.T) {
	app, _ := newTestApp(t)
	list := app.newList()
	list.AddItem("Alpha item", "", 0, nil)
	list.AddItem("Beta item", "", 0, nil)
	list.SetCurrentItem(1)
	// Simulate a form overriding selected text color afterwards: the monochrome
	// refresh must still win because it runs from the before-draw hook.
	list.SetSelectedTextColor(app.ColorTheme.Styles.PrimitiveBackgroundColor)

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(60, 10)
	mono := zeroColorScreen{screen}
	app.Application.SetFocus(list)
	app.applyMonochromeStyles(mono)
	list.SetRect(0, 0, 60, 10)
	list.Draw(mono)
	mono.Show()
	selRow := simulationRowBySubstring(mono, 60, "Beta item")
	sibRow := simulationRowBySubstring(mono, 60, "Alpha item")
	if rev, bold := rowAttrCounts(mono, selRow, 60); rev == 0 || bold == 0 {
		t.Fatalf("selected list item monochrome attrs rev=%d bold=%d (row=%d), want >0", rev, bold, selRow)
	}
	if rev, _ := rowAttrCounts(mono, sibRow, 60); rev != 0 {
		t.Fatalf("unselected list item row %d has %d reverse cells, want 0", sibRow, rev)
	}

	// Open drop-down option list uses the same selection style.
	dd := tview.NewDropDown().SetLabel("Kind: ").SetOptions([]string{"all", "task", "bug"}, nil).SetCurrentOption(1)
	item := app.formItem(dd)
	view, ok := item.(*dropDownView)
	if !ok {
		t.Fatalf("formItem did not return dropDownView")
	}
	view.SetRect(0, 0, 60, 8)
	view.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(p tview.Primitive) {
		app.Application.SetFocus(p)
	})
	view.Draw(mono)
	mono.Show()
	foundSelected := false
	for y := 1; y < 8; y++ {
		var line strings.Builder
		for x := 0; x < 60; x++ {
			r, _, _, _ := screen.GetContent(x, y)
			line.WriteRune(r)
		}
		if strings.Contains(line.String(), "task") {
			if rev, bold := rowAttrCounts(mono, y, 60); rev > 0 && bold > 0 {
				foundSelected = true
			}
		}
	}
	if !foundSelected {
		t.Fatalf("open drop-down selected option row below field not reverse+bold: %s", simulationText(screen, 60, 8))
	}
}
