package tui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestTextAreaLineCountMatchesTViewWrapping(t *testing.T) {
	texts := []string{
		"",
		"a\n",
		"short line\nanother short line\nthird",
		strings.Repeat("0123456789", 40),
		"word " + strings.Repeat("wrapped words with spaces ", 40) + "end",
		"long-unbroken-token-with-some-hyphens-and_underscores_" + strings.Repeat("abc def ", 30),
		"[red] styled-looking [yellow] tags " + strings.Repeat("[tag] value ", 30),
		"tabs\there\tand\tthere\n" + strings.Repeat("\tindent ", 25),
		"unicode привет мир " + strings.Repeat("японский текст и пробелы ", 30),
	}
	for _, width := range []int{7, 19, 37, 64, 101} {
		for index, text := range texts {
			area := tview.NewTextArea()
			area.SetWrap(true)
			area.SetRect(0, 0, width, 5000)
			area.SetText(text, false)
			sim := tcell.NewSimulationScreen("UTF-8")
			if err := sim.Init(); err != nil {
				t.Fatal(err)
			}
			sim.SetSize(width, 5000)
			area.Focus(func(p tview.Primitive) {})
			area.Draw(sim)
			want := reflect.ValueOf(area).Elem().FieldByName("lineStarts").Len()
			if got := textAreaLineCount(text, width); got != want {
				t.Fatalf("width %d text #%d: line count = %d, tview wrapped lines = %d", width, index, got, want)
			}
			sim.Fini()
		}
	}
}

func TestScrollableTextAreaScrollbarAtRightEdgeWithoutOverlappingText(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, task := newTestApp(t)
			digits := strings.Repeat("0123456789", 600)
			description := digits
			if err := app.Service.Update(t.Context(), task.ID, service.UpdateInput{Description: &description}); err != nil {
				t.Fatal(err)
			}
			form := app.ShowEdit(task.ID)
			app.Application.SetFocus(form.description)

			simulation := newDrawnSimulation(t, app, size.width, size.height)
			area := form.description
			innerX, _, _, _ := area.GetInnerRect()
			labelWidth := area.GetLabelWidth()
			x, y, width, height := area.textViewport()
			if x != innerX+labelWidth {
				t.Fatalf("text viewport x = %d, want innerX+labelWidth = %d", x, innerX+labelWidth)
			}
			barX := x + width - 1
			textWidth := width - 1

			thumbOffset, thumbHeight, visible := area.verticalScrollbar()
			if !visible || thumbHeight <= 0 {
				t.Fatalf("scrollbar not visible on overflowing text: %v", visible)
			}
			for row := 0; row < height; row++ {
				char, _, _, _ := simulation.GetContent(barX, y+row)
				wantThumb := row >= thumbOffset && row < thumbOffset+thumbHeight
				if (char == '┃') != wantThumb {
					t.Fatalf("scrollbar column %d row %d rune = %q, want thumb=%v", barX, y+row, char, wantThumb)
				}
			}
			rightMarker, _, _, _ := simulation.GetContent(barX+1, y)
			if rightMarker != '┃' {
				t.Fatalf("right focus marker at %d = %q, want ┃", barX+1, rightMarker)
			}

			// Digit runs wrap at exactly textWidth columns: every text cell left of
			// the scrollbar must retain its source digit (none overwritten by ┃).
			for row := 0; row < height; row++ {
				for col := 0; col < textWidth; col++ {
					want := rune(digits[row*textWidth+col])
					got, _, _, _ := simulation.GetContent(x+col, y+row)
					if got != want {
						t.Fatalf("text cell (%d,%d) = %q, want %q (scrollbar must not overwrite text)", x+col, y+row, got, want)
					}
				}
			}

			for range 10 {
				pressKey(t, area, tcell.KeyPgDn, 0)
			}
			simulation = newDrawnSimulation(t, app, size.width, size.height)
			scrolledThumb, _, _ := area.verticalScrollbar()
			if scrolledThumb <= thumbOffset {
				t.Fatalf("thumb offset after PgDn = %d, want > %d", scrolledThumb, thumbOffset)
			}
			charAtBar, _, _, _ := simulation.GetContent(barX, y+scrolledThumb)
			if charAtBar != '┃' {
				t.Fatalf("scrolled thumb at barX = %q, want ┃", charAtBar)
			}

			app.Config.Values["scrollbars"] = false
			simulation = newDrawnSimulation(t, app, size.width, size.height)
			if _, _, visible := area.verticalScrollbar(); visible {
				t.Fatal("scrollbar visible with scrollbars=false")
			}
			rowOffset, _ := area.GetOffset()
			for row := 0; row < height; row++ {
				for col := 0; col < width; col++ {
					pos := (rowOffset+row)*width + col
					want := rune(' ')
					if pos < len(digits) {
						want = rune(digits[pos])
					}
					got, _, _, _ := simulation.GetContent(x+col, y+row)
					if got != want {
						t.Fatalf("scrollbars=false cell (%d,%d) = %q, want full-width text %q", x+col, y+row, got, want)
					}
				}
			}

			app.Config.Values["scrollbars"] = true
			mixedLines := []string{"L01 short"}
			for index := 2; index <= 40; index++ {
				mixedLines = append(mixedLines, fmt.Sprintf("L%02d %s", index, strings.Repeat("word wrapped description segment ", 5)))
			}
			mixed := strings.Join(mixedLines, "\n")
			area.SetText(mixed, false)
			area.SetOffset(0, 0)
			simulation = newDrawnSimulation(t, app, size.width, size.height)
			if _, _, visible := area.verticalScrollbar(); !visible {
				t.Fatal("mixed long and short lines should overflow and show a scrollbar")
			}
			for row := 0; row < height; row++ {
				for col := 0; col < textWidth; col++ {
					if ch, _, _, _ := simulation.GetContent(x+col, y+row); ch == '┃' {
						t.Fatalf("unexpected scrollbar rune inside text columns at (%d,%d)", x+col, y+row)
					}
				}
			}
			firstLine := ""
			for col := 0; col < len("L01 short"); col++ {
				ch, _, _, _ := simulation.GetContent(x+col, y)
				firstLine += string(ch)
			}
			if firstLine != "L01 short" {
				t.Fatalf("short first line = %q, want %q", firstLine, "L01 short")
			}
		})
	}
}
