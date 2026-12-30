package tui

import (
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	chromaFormatters "github.com/alecthomas/chroma/v2/formatters"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
)

// markdownChromaFormatterName is a true-color formatter that keeps token
// backgrounds (chroma's terminal16m clears them, which left code blocks on the
// panel background instead of ContrastBackgroundColor). Registered once so
// chroma's global formatter map is never mutated during rendering.
const markdownChromaFormatterName = "tasking-truecolor-bg"

var markdownChromaFormatterOnce sync.Once

func registerMarkdownChromaFormatter() {
	markdownChromaFormatterOnce.Do(func() {
		chromaFormatters.Register(markdownChromaFormatterName, chroma.FormatterFunc(func(w io.Writer, style *chroma.Style, it chroma.Iterator) error {
			for token := it(); token != chroma.EOF; token = it() {
				entry := style.Get(token.Type)
				var sgr strings.Builder
				if entry.Bold == chroma.Yes {
					sgr.WriteString("\033[1m")
				}
				if entry.Italic == chroma.Yes {
					sgr.WriteString("\033[3m")
				}
				if entry.Underline == chroma.Yes {
					sgr.WriteString("\033[4m")
				}
				if entry.Colour.IsSet() {
					fmt.Fprintf(&sgr, "\033[38;2;%d;%d;%dm", entry.Colour.Red(), entry.Colour.Green(), entry.Colour.Blue())
				}
				if entry.Background.IsSet() {
					fmt.Fprintf(&sgr, "\033[48;2;%d;%d;%dm", entry.Background.Red(), entry.Background.Green(), entry.Background.Blue())
				}
				if _, err := io.WriteString(w, sgr.String()+token.Value+"\033[0m"); err != nil {
					return err
				}
			}
			return nil
		}))
	})
}

// markdownTokenColor picks the first semantic color with WCAG AA contrast on
// the code block background; the last candidate is PrimaryTextColor, which is
// guaranteed to meet that contrast by theme validation (field/display pair).
func markdownTokenColor(background tcell.Color, candidates ...tcell.Color) tcell.Color {
	for _, candidate := range candidates {
		if theme.ContrastRatio(candidate, background) >= 4.5 {
			return candidate
		}
	}
	return candidates[len(candidates)-1]
}

// markdownChromaPalette builds a chroma style from Tasking semantic theme
// colors instead of external monokai/pygments hex palettes. The style name is
// derived from its resolved entries so each palette is registered once under
// its own name and glamour never confuses two themes in one process.
func markdownChromaPalette(colors theme.Theme) (string, chroma.StyleEntries) {
	s := colors.Styles
	bg := s.ContrastBackgroundColor
	text := s.PrimaryTextColor
	hex := func(c tcell.Color) string { return fmt.Sprintf("#%06x", c.Hex()) }
	pick := func(candidates ...tcell.Color) string { return hex(markdownTokenColor(bg, candidates...)) }

	comment := pick(colors.Muted, s.SecondaryTextColor, text) + " italic"
	keyword := pick(colors.Accent, colors.Highlight, text)
	builtin := pick(colors.Accent, colors.Highlight, text)
	literalNumber := pick(s.SecondaryTextColor, colors.Highlight, text)
	literalString := pick(colors.Highlight, colors.Accent, text)
	operator := pick(s.GraphicsColor, s.SecondaryTextColor, text)
	errColor := pick(colors.Error, colors.Highlight, text)

	entries := chroma.StyleEntries{
		chroma.Background:          "bg:" + hex(bg),
		chroma.Text:                hex(text),
		chroma.Error:               errColor,
		chroma.Comment:             comment,
		chroma.CommentPreproc:      comment,
		chroma.Keyword:             keyword,
		chroma.KeywordReserved:     keyword,
		chroma.KeywordNamespace:    keyword,
		chroma.KeywordType:         keyword,
		chroma.Operator:            operator,
		chroma.Punctuation:         operator,
		chroma.Name:                hex(text),
		chroma.NameBuiltin:         builtin,
		chroma.NameTag:             hex(text),
		chroma.NameAttribute:       hex(text),
		chroma.NameClass:           keyword,
		chroma.NameConstant:        literalNumber,
		chroma.NameDecorator:       builtin,
		chroma.NameException:       keyword,
		chroma.NameFunction:        builtin,
		chroma.NameOther:           hex(text),
		chroma.Literal:             hex(text),
		chroma.LiteralNumber:       literalNumber,
		chroma.LiteralDate:         literalNumber,
		chroma.LiteralString:       literalString,
		chroma.LiteralStringEscape: literalString,
		chroma.GenericDeleted:      errColor,
		chroma.GenericEmph:         hex(text),
		chroma.GenericInserted:     pick(colors.Accent, text),
		chroma.GenericStrong:       hex(text),
		chroma.GenericSubheading:   hex(text),
	}

	ordered := []chroma.TokenType{
		chroma.Background, chroma.Text, chroma.Error, chroma.Comment, chroma.CommentPreproc,
		chroma.Keyword, chroma.KeywordReserved, chroma.KeywordNamespace, chroma.KeywordType,
		chroma.Operator, chroma.Punctuation, chroma.Name, chroma.NameBuiltin, chroma.NameTag,
		chroma.NameAttribute, chroma.NameClass, chroma.NameConstant, chroma.NameDecorator,
		chroma.NameException, chroma.NameFunction, chroma.NameOther, chroma.Literal,
		chroma.LiteralNumber, chroma.LiteralDate, chroma.LiteralString, chroma.LiteralStringEscape,
		chroma.GenericDeleted, chroma.GenericEmph, chroma.GenericInserted, chroma.GenericStrong,
		chroma.GenericSubheading,
	}
	h := sha256.New()
	for _, tokenType := range ordered {
		fmt.Fprintf(h, "%d=%s;", int(tokenType), entries[tokenType])
	}
	name := fmt.Sprintf("tasking-md-%x", h.Sum(nil)[:8])
	return name, entries
}
