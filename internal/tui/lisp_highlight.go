package tui

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/rivo/uniseg"
)

func highlightLisp(content string, colors theme.Theme) string {
	tokens, err := tokeniseLisp(content)
	if err != nil {
		return tview.Escape(content)
	}
	var highlighted strings.Builder
	for _, token := range tokens {
		highlighted.WriteString(semanticText(token.Value, lispTokenColor(token.Type, colors)))
	}
	return highlighted.String()
}

func tokeniseLisp(content string) ([]chroma.Token, error) {
	return chroma.Tokenise(chroma.Coalesce(zygomysLexer), nil, content)
}

func (f *logicEditorField) highlightLisp(screen tcell.Screen) {
	x, y, width, height := f.GetInnerRect()
	if width <= 0 || height <= 0 {
		return
	}
	tokens, err := tokeniseLisp(f.GetText())
	if err != nil {
		return
	}
	rowOffset, columnOffset := f.GetOffset()
	line, column := 0, 0
	tokenIndex, tokenStart := 0, 0
	hasSelection := f.editor.Area.HasSelection()
	fromRow, fromColumn, toRow, toColumn := 0, 0, 0, 0
	if hasSelection {
		fromRow, fromColumn, toRow, toColumn = f.editor.Area.GetCursor()
	}
	graphemes := uniseg.NewGraphemes(f.GetText())
	for graphemes.Next() {
		start, _ := graphemes.Positions()
		for tokenIndex < len(tokens) && start >= tokenStart+len(tokens[tokenIndex].Value) {
			tokenStart += len(tokens[tokenIndex].Value)
			tokenIndex++
		}
		cluster := graphemes.Str()
		if strings.Contains(cluster, "\n") {
			line++
			column = 0
			if line >= rowOffset+height {
				return
			}
			continue
		}
		clusterWidth := graphemes.Width()
		if cluster == "\t" {
			clusterWidth = tview.TabSize
		}
		if tokenIndex < len(tokens) && line >= rowOffset && column-columnOffset >= 0 && column+clusterWidth-columnOffset <= width && clusterWidth > 0 {
			cellX, cellY := x+column-columnOffset, y+line-rowOffset
			beforeStart := line < fromRow || (line == fromRow && column < fromColumn)
			beforeEnd := line < toRow || (line == toRow && column < toColumn)
			inSelection := hasSelection && !beforeStart && beforeEnd
			if !inSelection {
				primary, combining, style, _ := screen.GetContent(cellX, cellY)
				style = style.Foreground(lispTokenColor(tokens[tokenIndex].Type, f.editor.app.ColorTheme))
				screen.SetContent(cellX, cellY, primary, combining, style)
			}
		}
		column += clusterWidth
	}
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
