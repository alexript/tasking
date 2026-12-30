package tui

import (
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type StatusView struct {
	*tview.TextView
	text            string
	hints           bool
	hintsProvider   func() string
	helpKeyProvider func() bool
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

// SetHelpKeyProvider sets a draw-lock-safe predicate reporting whether the
// `?` key is active on the current page. The narrow-width overflow suffix
// mentions `?` only when that key really works in the current context.
func (s *StatusView) SetHelpKeyProvider(provider func() bool) {
	s.helpKeyProvider = provider
}

func (s *StatusView) Draw(screen tcell.Screen) {
	if s.hints {
		if s.hintsProvider != nil {
			s.text = " " + s.hintsProvider() + " "
		}
		helpKey := s.helpKeyProvider == nil || s.helpKeyProvider()
		_, _, width, _ := s.GetInnerRect()
		s.TextView.SetText(fitHintsMode(s.text, width, helpKey))
	}
	s.TextView.Draw(screen)
}

func fitHints(text string, width int) string {
	return fitHintsMode(text, width, true)
}

func fitHintsMode(text string, width int, helpKey bool) string {
	if width <= 0 {
		return ""
	}
	if tview.TaggedStringWidth(text) <= width {
		return text
	}
	hint := " … "
	if helpKey {
		hint = l10n.Tr("tui.more_keys")
	}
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
