package tui

import (
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type StatusView struct {
	*tview.TextView
	text          string
	hints         bool
	hintsProvider func() string
}

func NewStatusView() *StatusView {
	return &StatusView{TextView: tview.NewTextView()}
}

func (s *StatusView) SetText(text string) *StatusView {
	s.text = text
	s.hints = false
	s.TextView.SetText(text)
	return s
}

func (s *StatusView) SetHints(hints string) {
	s.text = " " + hints + " "
	s.hints = true
	s.TextView.SetText(s.text)
}

func (s *StatusView) SetHintsProvider(provider func() string) {
	s.hintsProvider = provider
	s.SetHints(provider())
}

func (s *StatusView) Draw(screen tcell.Screen) {
	if s.hints {
		if s.hintsProvider != nil {
			s.text = " " + s.hintsProvider() + " "
		}
		_, _, width, _ := s.GetInnerRect()
		s.TextView.SetText(fitHints(s.text, width))
	}
	s.TextView.Draw(screen)
}

func fitHints(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if tview.TaggedStringWidth(text) <= width {
		return text
	}
	hint := l10n.Tr("tui.more_keys")
	suffixWidth := tview.TaggedStringWidth(hint)
	if suffixWidth >= width {
		return truncateText(hint, width)
	}
	return truncateText(text, width-suffixWidth) + hint
}

func truncateText(text string, width int) string {
	if width <= 0 {
		return ""
	}
	result := make([]rune, 0, len([]rune(text)))
	used := 0
	for _, char := range []rune(text) {
		charWidth := tview.TaggedStringWidth(string(char))
		if used+charWidth > width {
			break
		}
		result = append(result, char)
		used += charWidth
	}
	return string(result)
}
