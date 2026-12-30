package tui

import (
	"regexp"
	"strings"

	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var (
	sgrSequence     = regexp.MustCompile(`\x1b\[([0-9;]*)m`)
	tviewStyleTagRE = regexp.MustCompile(`^\[[-#a-zA-Z0-9]*:[-#a-zA-Z0-9]*(?::[a-zA-Z\-]*)?\]$`)
)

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

// closeUnderlineTags bounds underline spans in tview.TranslateANSI output.
// tview v0.42's tag parser implements `u` via Style.Underline(true) (which sets
// tcell ulStyle=UnderlineStyleSolid), but its reset tags (`[-]` / `[-:-:-]`)
// only call Attributes(...), which overwrites AttrMask without clearing
// ulStyle. tcell draws underline from ulStyle, so the underline otherwise
// leaks onto all following text. Appending an explicit `[::U]` tag (the only
// tag path calling Style.Underline(false)) closes ulStyle at the exact tag
// where underline stops without touching colors or other attributes.
func closeUnderlineTags(translated string) string {
	if !strings.Contains(translated, "u") {
		return translated
	}
	var out strings.Builder
	out.Grow(len(translated))
	underlineOpen := false
	for i := 0; i < len(translated); {
		if translated[i] != '[' {
			out.WriteByte(translated[i])
			i++
			continue
		}
		end := strings.IndexByte(translated[i:], ']')
		if end < 0 {
			out.WriteString(translated[i:])
			break
		}
		tag := translated[i : i+end+1]
		i += end + 1
		out.WriteString(tag)
		if !tviewStyleTagRE.MatchString(tag) {
			continue
		}
		attrs := ""
		parts := strings.SplitN(tag[1:len(tag)-1], ":", 3)
		if len(parts) == 3 {
			attrs = parts[2]
		}
		switch {
		case strings.Contains(attrs, "u") && !strings.Contains(attrs, "-"):
			underlineOpen = true
		case strings.Contains(attrs, "U"):
			underlineOpen = false
		case underlineOpen:
			out.WriteString("[::U]")
			underlineOpen = false
		}
	}
	if underlineOpen {
		out.WriteString("[::U]")
	}
	return out.String()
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
