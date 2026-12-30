package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func underlinedCells(screen tcell.SimulationScreen, width, height int) (string, int) {
	var runes []rune
	count := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, _, style, _ := screen.GetContent(x, y)
			_, _, attrs := style.Decompose()
			if style.GetUnderlineStyle() != tcell.UnderlineStyleNone || attrs&tcell.AttrUnderline != 0 {
				count++
				if r != ' ' && r != '\t' {
					runes = append(runes, r)
				}
			}
		}
	}
	return string(runes), count
}

func renderMarkdownOnScreen(t *testing.T, markdown string, width, height int, colors theme.Theme) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Fini)
	screen.SetSize(width, height)
	tv := tview.NewTextView().SetWrap(true).SetDynamicColors(true)
	tv.SetRect(0, 0, width, height)
	tv.SetText(renderMarkdown(markdown, width, colors))
	tv.Draw(screen)
	screen.Show()
	return screen
}

func TestMarkdownLinkUnderlineDoesNotLeak(t *testing.T) {
	colors := theme.Default()
	screen := renderMarkdownOnScreen(t, "See [Tasking](https://example.com) for details.\n\nSecond paragraph without link.", 80, 24, colors)
	underlinedText, count := underlinedCells(screen, 80, 24)
	want := "https://example.com"
	if underlinedText != want || count != len([]rune(want)) {
		t.Fatalf("underlined text = %q (cells=%d), want only link URL %q (%d cells)", underlinedText, count, want, len(want))
	}
}

func TestMarkdownMultipleLinksKeepUnderlineWithinURLs(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme theme.Theme
	}{
		{"default", theme.Default()},
		{"light", func() theme.Theme { th, _ := theme.Builtins().Get("light"); return th }()},
		{"macchiato", func() theme.Theme { th, _ := theme.Builtins().Get("catppuccin-macchiato"); return th }()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			md := "[One](https://one.example) plain **bold** `code` and [Two](https://two.example) tail.\n\nFinal paragraph."
			screen := renderMarkdownOnScreen(t, md, 60, 24, tc.theme)
			underlined, _ := underlinedCells(screen, 60, 24)
			want := "https://one.examplehttps://two.example"
			if underlined != want {
				t.Fatalf("underlined text = %q, want %q", underlined, want)
			}
		})
	}
}

func TestCloseUnderlineTagsPreservesNonStyleBracketsAndTrailingOpen(t *testing.T) {
	rawWithBrackets := tview.TranslateANSI("\x1b[4mhttps://example.com\x1b[0m after [note] literal")
	gotBrackets := closeUnderlineTags(rawWithBrackets)
	if !strings.Contains(gotBrackets, "[note]") {
		t.Fatalf("closeUnderlineTags altered literal brackets: %q", gotBrackets)
	}

	got := closeUnderlineTags(tview.TranslateANSI("\x1b[4mhttps://example.com\x1b[0m after plain text"))
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 4)
	tv := tview.NewTextView().SetDynamicColors(true)
	tv.SetRect(0, 0, 80, 4)
	tv.SetText(got)
	tv.Draw(screen)
	screen.Show()
	underlined, _ := underlinedCells(screen, 80, 4)
	if underlined != "https://example.com" {
		t.Fatalf("underlined = %q, want URL only; screen text = %q", underlined, simulationText(screen, 80, 4))
	}
}
