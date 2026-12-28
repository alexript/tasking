package tui

import (
	"strings"

	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type logicTabBar struct {
	*tview.TextView
	sources *LogicSourcesScreen
}

func (b *logicTabBar) Draw(screen tcell.Screen) {
	_, _, width, _ := b.GetInnerRect()
	b.SetText(b.sources.logicTabsText(width))
	b.TextView.Draw(screen)
}

func (s *LogicSourcesScreen) logicTabsText(width int) string {
	buffers := s.buffers.list()
	s.tabStarts = s.tabStarts[:0]
	s.tabEnds = s.tabEnds[:0]
	labels := make([]string, len(buffers))
	for index, buffer := range buffers {
		label := " " + buffer.label() + " "
		if buffer == s.active {
			label = "[" + strings.TrimSpace(label) + "]"
		}
		labels[index] = label
	}
	available := width
	overflow := width > 0 && labelsWidth(labels) > width
	if overflow {
		available--
	}
	var text strings.Builder
	offset := 0
	for index, label := range labels {
		labelWidth := tview.TaggedStringWidth(label)
		if width > 0 && offset+labelWidth > available {
			break
		}
		s.tabStarts = append(s.tabStarts, offset)
		offset += labelWidth
		s.tabEnds = append(s.tabEnds, offset)
		text.WriteString(logicTabStyle(label, buffers[index] == s.active, s.app.ColorTheme))
	}
	if overflow {
		text.WriteString(logicTabStyle("…", false, s.app.ColorTheme))
	}
	return text.String()
}

func labelsWidth(labels []string) int {
	width := 0
	for _, label := range labels {
		width += tview.TaggedStringWidth(label)
	}
	return width
}

func logicTabStyle(text string, active bool, colors theme.Theme) string {
	foreground, background := colors.Muted, colors.Styles.PrimitiveBackgroundColor
	if active {
		foreground, background = colors.Highlight, colors.Styles.ContrastBackgroundColor
	}
	return "[" + theme.ColorTag(foreground) + ":" + theme.ColorTag(background) + "]" + tview.Escape(text) + "[-:-]"
}
