package tui

import (
	"regexp"
	"strings"

	"github.com/alexript/tasking/internal/theme"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/ansi"
	"github.com/gdamore/tcell/v2"
	"github.com/muesli/termenv"
	"github.com/rivo/tview"
)

func renderMarkdown(content string, width int, colors theme.Theme) string {
	if content == "" {
		return ""
	}
	if width <= 0 {
		width = 80
	}
	chromaTheme := "monokai"
	if backgroundIsLight(colors.Styles.PrimitiveBackgroundColor) {
		chromaTheme = "pygments"
	}
	bold, italic, underline := true, true, true
	styles := ansi.StyleConfig{
		Document:       ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: markdownColor(colors.Styles.PrimaryTextColor)}},
		Heading:        ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: markdownColor(colors.Accent), Bold: &bold}},
		Text:           ansi.StylePrimitive{Color: markdownColor(colors.Styles.PrimaryTextColor)},
		Emph:           ansi.StylePrimitive{Color: markdownColor(colors.Styles.SecondaryTextColor), Italic: &italic},
		Strong:         ansi.StylePrimitive{Color: markdownColor(colors.Highlight), Bold: &bold},
		Strikethrough:  ansi.StylePrimitive{Color: markdownColor(colors.Muted)},
		HorizontalRule: ansi.StylePrimitive{Color: markdownColor(colors.Muted)},
		BlockQuote:     ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: markdownColor(colors.Muted), Italic: &italic}},
		Link:           ansi.StylePrimitive{Color: markdownColor(colors.Accent), Underline: &underline},
		LinkText:       ansi.StylePrimitive{Color: markdownColor(colors.Highlight), Bold: &bold},
		Code: ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{
			Color: markdownColor(colors.Highlight), BackgroundColor: markdownColor(colors.Styles.ContrastBackgroundColor),
		}},
		CodeBlock: ansi.StyleCodeBlock{StyleBlock: ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{
			Color: markdownColor(colors.Styles.PrimaryTextColor), BackgroundColor: markdownColor(colors.Styles.ContrastBackgroundColor),
		}}, Theme: chromaTheme},
	}
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(styles), glamour.WithWordWrap(width), glamour.WithColorProfile(termenv.TrueColor),
		glamour.WithTableWrap(true),
	)
	if err != nil {
		return tview.Escape(content)
	}
	rendered, err := renderer.Render(content)
	if err != nil {
		return tview.Escape(content)
	}
	return tview.TranslateANSI(normalizeANSIAttributes(rendered))
}

var sgrSequence = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

func normalizeANSIAttributes(input string) string {
	return sgrSequence.ReplaceAllStringFunc(input, func(sequence string) string {
		matches := sgrSequence.FindStringSubmatch(sequence)
		fields := strings.Split(matches[1], ";")
		attributes := []string{}
		colors := []string{}
		for index := 0; index < len(fields); index++ {
			field := fields[index]
			if field != "38" && field != "48" {
				attributes = append(attributes, field)
				continue
			}
			group := []string{field}
			if index+1 < len(fields) {
				group = append(group, fields[index+1])
				index++
			}
			count := 0
			if len(group) == 2 && group[1] == "2" {
				count = 3
			} else if len(group) == 2 && group[1] == "5" {
				count = 1
			}
			for range count {
				if index+1 < len(fields) {
					group = append(group, fields[index+1])
					index++
				}
			}
			colors = append(colors, strings.Join(group, ";"))
		}
		if len(colors) == 0 {
			return sequence
		}
		first := append([]string(nil), attributes...)
		first = append(first, colors[0])
		var output strings.Builder
		output.WriteString("\x1b[" + strings.Join(first, ";") + "m")
		for _, color := range colors[1:] {
			output.WriteString("\x1b[" + color + "m")
		}
		return output.String()
	})
}

func textViewWidth(view *tview.TextView) int {
	_, _, width, _ := view.GetInnerRect()
	return width
}

func markdownColor(color tcell.Color) *string {
	if color.Hex() < 0 {
		return nil
	}
	value := theme.ColorTag(color)
	return &value
}

func backgroundIsLight(color tcell.Color) bool {
	if color.Hex() < 0 {
		return false
	}
	red, green, blue := color.RGB()
	return 299*red+587*green+114*blue >= 128000
}
