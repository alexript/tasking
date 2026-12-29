package tui

import (
	"regexp"
	"strings"

	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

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
