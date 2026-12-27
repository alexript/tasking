package tui

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
)

func TestHighlightLispUsesThemeColors(t *testing.T) {
	colors := theme.Default()
	colors.Accent = tcell.GetColor("#110203")
	colors.Muted = tcell.GetColor("#040506")
	colors.Highlight = tcell.GetColor("#070809")
	colors.Styles.SecondaryTextColor = tcell.GetColor("#0a0b0c")
	colors.Styles.GraphicsColor = tcell.GetColor("#0d0e0f")
	colors.Styles.PrimaryTextColor = tcell.GetColor("#101112")

	highlighted := highlightLisp("(defn readyRule [id] ; explain\n  (and (entityExists id) \"ready\" 42))\n", colors)
	for name, fragment := range map[string]string{
		"comment": semanticText("; explain", colors.Muted),
		"string":  semanticText("\"ready\"", colors.Highlight),
		"number":  semanticText("42", colors.Styles.SecondaryTextColor),
		"keyword": "[" + theme.ColorTag(colors.Accent) + "]",
		"plain":   "[" + theme.ColorTag(colors.Styles.PrimaryTextColor) + "]",
	} {
		if !strings.Contains(highlighted, fragment) {
			t.Errorf("%s is not highlighted with its semantic color: %q", name, highlighted)
		}
	}
}

func TestHighlightLispEscapesSource(t *testing.T) {
	highlighted := highlightLisp("(defn brackets [] \"[red]\")", theme.Default())
	if !strings.Contains(highlighted, "\"[red[]\"") {
		t.Fatalf("source brackets were not escaped: %q", highlighted)
	}
}

func TestLispTokenColorMapping(t *testing.T) {
	colors := theme.Default()
	if got := lispTokenColor(chroma.CommentSingle, colors); got != colors.Muted {
		t.Fatalf("comment color = %v, want %v", got, colors.Muted)
	}
	if got := lispTokenColor(chroma.NameFunction, colors); got != colors.Accent {
		t.Fatalf("function color = %v, want %v", got, colors.Accent)
	}
	if got := lispTokenColor(chroma.Error, colors); got != colors.Error {
		t.Fatalf("error color = %v, want %v", got, colors.Error)
	}
}
