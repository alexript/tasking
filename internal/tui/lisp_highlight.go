package tui

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func highlightLisp(content string, colors theme.Theme) string {
	tokens, err := chroma.Tokenise(chroma.Coalesce(lexers.CommonLisp), nil, content)
	if err != nil {
		return tview.Escape(content)
	}
	var highlighted strings.Builder
	for _, token := range tokens {
		highlighted.WriteString(semanticText(token.Value, lispTokenColor(token.Type, colors)))
	}
	return highlighted.String()
}

func lispTokenColor(tokenType chroma.TokenType, colors theme.Theme) tcell.Color {
	switch {
	case tokenType == chroma.Error:
		return colors.Error
	case tokenType.InCategory(chroma.Comment):
		return colors.Muted
	case tokenType.SubCategory() == chroma.LiteralNumber:
		return colors.Styles.SecondaryTextColor
	case tokenType.SubCategory() == chroma.LiteralString:
		return colors.Highlight
	case tokenType.InCategory(chroma.Keyword):
		return colors.Accent
	case tokenType.SubCategory() == chroma.NameBuiltin.SubCategory(),
		tokenType.SubCategory() == chroma.NameFunction.SubCategory():
		return colors.Accent
	case tokenType.InCategory(chroma.Operator), tokenType.InCategory(chroma.Punctuation):
		return colors.Styles.GraphicsColor
	default:
		return colors.Styles.PrimaryTextColor
	}
}
