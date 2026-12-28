package tui

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alexript/tasking/internal/logic"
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

	highlighted := highlightLisp("(defn readyRule [id] // explain\n  (and (entityExists id) \"ready\" 42))\n", colors)
	for name, fragment := range map[string]string{
		"comment": semanticText("// explain", colors.Muted),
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

func TestZygomysLexerComments(t *testing.T) {
	comment := `// the condition cond and every values reverse load list cons class "missing" 's ; —`
	tokens, err := tokeniseLisp("(defn f [] 1) " + comment + "\n")
	if err != nil {
		t.Fatal(err)
	}
	requireLispToken(t, tokens, comment, chroma.CommentSingle)
	for _, token := range tokens {
		if token.Type == chroma.Error {
			t.Fatalf("comment produced an error token: %#v", token)
		}
	}

	block := "/* comment with // cond \"quoted\" ; —\nsecond line */"
	tokens, err = tokeniseLisp(block + "\n(defn after [] 2)\n")
	if err != nil {
		t.Fatal(err)
	}
	requireLispToken(t, tokens, block, chroma.CommentMultiline)
	requireLispToken(t, tokens, "after", chroma.NameOther)
}

func TestZygomysLexerBuiltinSources(t *testing.T) {
	for _, source := range logic.BuiltinSources() {
		t.Run(source.Name, func(t *testing.T) {
			tokens, err := tokeniseLisp(source.Content)
			if err != nil {
				t.Fatal(err)
			}
			for _, token := range tokens {
				if token.Type == chroma.Error {
					t.Fatalf("built-in source produced an error token: %#v", token)
				}
			}
			for _, line := range strings.Split(source.Content, "\n") {
				if index := strings.Index(line, "//"); index >= 0 {
					requireLispToken(t, tokens, line[index:], chroma.CommentSingle)
				}
			}
		})
	}
}

func TestZygomysLexerUnterminatedStringEndsAtLine(t *testing.T) {
	content := "(defn f [] \"unterminated\n(defn g [] \"ok\")\n"
	tokens, err := tokeniseLisp(content)
	if err != nil {
		t.Fatal(err)
	}
	requireLispToken(t, tokens, "\"unterminated", chroma.LiteralString)
	requireLispToken(t, tokens, "defn", chroma.Keyword)
	requireLispToken(t, tokens, "\"ok\"", chroma.LiteralString)
	for _, token := range tokens {
		if token.Type.InCategory(chroma.LiteralString) && strings.Contains(token.Value, "\n") {
			t.Fatalf("ordinary string crosses a line boundary: %#v", token)
		}
	}
}

func TestZygomysLexerPunctuationAndBacktickStrings(t *testing.T) {
	tokens, err := tokeniseLisp("(defn f [childID parentID] {\"key\" `raw text`})\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, punctuation := range []string{"[", "]", "{", "}"} {
		requireLispToken(t, tokens, punctuation, chroma.Punctuation)
	}
	requireLispToken(t, tokens, "childID", chroma.NameOther)
	requireLispToken(t, tokens, "`raw text`", chroma.LiteralString)

	tokens, err = tokeniseLisp("`raw\ntext`")
	if err != nil {
		t.Fatal(err)
	}
	requireLispToken(t, tokens, "`raw\ntext`", chroma.LiteralString)
}

func TestZygomysLexerSemicolonAndQuoteAreNotCommentsOrStrings(t *testing.T) {
	tokens, err := tokeniseLisp("(quote 'x);")
	if err != nil {
		t.Fatal(err)
	}
	requireLispToken(t, tokens, "quote", chroma.Keyword)
	requireLispToken(t, tokens, "'", chroma.Operator)
	requireLispToken(t, tokens, ";", chroma.Operator)
	for _, token := range tokens {
		if token.Type.InCategory(chroma.Comment) || token.Type == chroma.LiteralStringSymbol || token.Type == chroma.Error {
			t.Fatalf("unexpected token for zygomys quote/semicolon: %#v", token)
		}
	}
}

func requireLispToken(t *testing.T, tokens []chroma.Token, fragment string, tokenType chroma.TokenType) {
	t.Helper()
	for _, token := range tokens {
		if token.Type == tokenType && strings.Contains(token.Value, fragment) {
			return
		}
	}
	t.Fatalf("no %v token containing %q in %#v", tokenType, fragment, tokens)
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
