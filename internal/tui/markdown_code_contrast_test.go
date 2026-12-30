package tui

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const markdownCodeFixture = "Intro paragraph.\n\n" +
	"```go\n" +
	"package main\n\n" +
	"import \"fmt\" // comment text\n\n" +
	"func main() {\n" +
	"\tx := 42 + 3.14\n" +
	"\ts := \"hello\\n\" + `raw`\n" +
	"\tif x > 10 && x != 0 {\n" +
	"\t\tfmt.Println(s, 'a', nil, true)\n" +
	"\t}\n" +
	"}\n" +
	"```\n\n" +
	"After paragraph.\n"

func TestMarkdownCodeBlockContrastAllBuiltinThemes(t *testing.T) {
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()

	for _, palette := range theme.Builtins().List() {
		t.Run(palette.Name, func(t *testing.T) {
			simulation.Clear()
			simulation.SetSize(100, 32)
			view := tview.NewTextView().SetDynamicColors(true).SetWrap(false)
			view.SetText(renderMarkdown(markdownCodeFixture, 90, palette))
			view.SetRect(0, 0, 100, 32)
			view.SetBackgroundColor(palette.Styles.PrimitiveBackgroundColor)
			view.Draw(simulation)
			simulation.Show()

			// Code block occupies lines between Intro paragraph and After paragraph, excluding surrounding prose.
			codeBg := palette.Styles.ContrastBackgroundColor
			checked := 0
			foregrounds := map[int32]bool{}
			minRatio := 100.0
			for y := 0; y < 32; y++ {
				rowText := ""
				for x := 0; x < 100; x++ {
					ch, _, _, _ := simulation.GetContent(x, y)
					if ch != 0 {
						rowText += string(ch)
					}
				}
				if strings.Contains(rowText, "Intro paragraph") || strings.Contains(rowText, "After paragraph") {
					continue
				}
				for x := 0; x < 100; x++ {
					ch, _, style, _ := simulation.GetContent(x, y)
					if ch == 0 || ch == ' ' || ch == '\t' {
						continue
					}
					fg, bg, _ := style.Decompose()
					if bg.Hex() != codeBg.Hex() {
						continue
					}
					ratio := renderedContrastRatio(fg, bg)
					if ratio < minRatio {
						minRatio = ratio
					}
					if ratio < 4.5 {
						t.Errorf("code glyph %q at (%d,%d) fg=%v bg=%v ratio=%.3f < 4.5", ch, x, y, fg, bg, ratio)
					}
					foregrounds[fg.Hex()] = true
					checked++
				}
			}
			if checked == 0 {
				t.Fatal("no code block cells rendered on ContrastBackgroundColor")
			}
			if len(foregrounds) < 2 {
				t.Fatalf("expected syntax highlighting to use multiple token colors, got %d (min ratio %.2f, cells %d)", len(foregrounds), minRatio, checked)
			}
			t.Logf("checked %d code glyphs, %d distinct foregrounds, min contrast %.2f", checked, len(foregrounds), minRatio)
		})
	}
}

func TestMarkdownChromaPaletteEveryTokenPassesContrast(t *testing.T) {
	weakCustom := theme.Default()
	weakCustom.Styles.ContrastBackgroundColor = tcell.GetColor("#0000ff")
	weakCustom.Styles.PrimaryTextColor = tcell.GetColor("#ffffff")
	weakCustom.Accent = tcell.GetColor("#1010ff")
	weakCustom.Muted = tcell.GetColor("#2020ff")
	weakCustom.Highlight = tcell.GetColor("#3030ff")
	weakCustom.Error = tcell.GetColor("#4040ff")
	weakCustom.Styles.GraphicsColor = tcell.GetColor("#5050ff")
	weakCustom.Styles.SecondaryTextColor = tcell.GetColor("#6060ff")

	palettes := append(theme.Builtins().List(), weakCustom)
	for _, palette := range palettes {
		t.Run(palette.Name, func(t *testing.T) {
			_, entries := markdownChromaPalette(palette)
			bg := palette.Styles.ContrastBackgroundColor
			for tokenType, raw := range entries {
				entry, err := chroma.ParseStyleEntry(raw)
				if err != nil {
					t.Fatalf("token %v entry %q parse: %v", tokenType, raw, err)
				}
				if tokenType == chroma.Background {
					continue
				}
				if !entry.Colour.IsSet() {
					t.Fatalf("token %v entry %q has no foreground color", tokenType, raw)
				}
				fg := tcell.GetColor(entry.Colour.String())
				if ratio := renderedContrastRatio(fg, bg); ratio < 4.5 {
					t.Errorf("palette token %v fg=%s on bg=#%06x ratio=%.3f < 4.5", tokenType, entry.Colour.String(), bg.Hex(), ratio)
				}
			}
		})
	}
	nameA, entriesA := markdownChromaPalette(palettes[0])
	nameA2, entriesA2 := markdownChromaPalette(palettes[0])
	if nameA != nameA2 || len(entriesA) != len(entriesA2) {
		t.Fatal("style name or entries not deterministic")
	}
	if nameB, _ := markdownChromaPalette(palettes[1]); nameB == nameA {
		t.Fatal("distinct palettes share a chroma style name")
	}
}

func TestMarkdownCodeBlockCustomThemeAndSwitching(t *testing.T) {
	custom := theme.Default()
	custom.Name = "custom-dark-contrast"
	custom.Styles.ContrastBackgroundColor = tcell.NewRGBColor(0x20, 0x24, 0x30)
	custom.Styles.PrimaryTextColor = tcell.NewRGBColor(0xe8, 0xea, 0xf0)
	// Force candidates with weak contrast on the custom code background so fallbacks are exercised.
	custom.Accent = tcell.NewRGBColor(0x28, 0x2c, 0x38)
	custom.Muted = tcell.NewRGBColor(0x30, 0x34, 0x40)
	custom.Highlight = tcell.NewRGBColor(0x38, 0x3c, 0x48)
	custom.Error = tcell.NewRGBColor(0x40, 0x44, 0x50)
	custom.Styles.GraphicsColor = tcell.NewRGBColor(0x26, 0x2a, 0x36)
	custom.Styles.SecondaryTextColor = tcell.NewRGBColor(0x2a, 0x2e, 0x3a)

	out1 := renderMarkdown(markdownCodeFixture, 90, custom)
	out2 := renderMarkdown(markdownCodeFixture, 90, theme.Builtins().List()[0])
	if out1 == out2 {
		t.Fatal("different themes produced identical markdown output")
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()

	for _, palette := range []theme.Theme{custom, theme.Default(), theme.Builtins().List()[1], custom} {
		simulation.Clear()
		simulation.SetSize(100, 32)
		view := tview.NewTextView().SetDynamicColors(true).SetWrap(false)
		view.SetText(renderMarkdown(markdownCodeFixture, 90, palette))
		view.SetRect(0, 0, 100, 32)
		view.SetBackgroundColor(palette.Styles.PrimitiveBackgroundColor)
		view.Draw(simulation)
		simulation.Show()
		checked := 0
		for y := 0; y < 32; y++ {
			rowText := ""
			for x := 0; x < 100; x++ {
				ch, _, _, _ := simulation.GetContent(x, y)
				if ch != 0 {
					rowText += string(ch)
				}
			}
			if strings.Contains(rowText, "Intro paragraph") || strings.Contains(rowText, "After paragraph") {
				continue
			}
			for x := 0; x < 100; x++ {
				ch, _, style, _ := simulation.GetContent(x, y)
				if ch == 0 || ch == ' ' {
					continue
				}
				fg, bg, _ := style.Decompose()
				if bg.Hex() != palette.Styles.ContrastBackgroundColor.Hex() {
					continue
				}
				if ratio := renderedContrastRatio(fg, bg); ratio < 4.5 {
					t.Fatalf("theme %s glyph %q contrast %.3f < 4.5 (fg=%v bg=%v)", palette.Name, ch, ratio, fg, bg)
				}
				checked++
			}
		}
		if checked < 80 {
			t.Fatalf("theme %s checked too few code cells: %d", palette.Name, checked)
		}
	}
}
