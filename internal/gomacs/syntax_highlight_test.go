package gomacs

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alexript/tasking/internal/gomacs/term"
	"github.com/gdamore/tcell/v2"
)

func TestTermRGBAttributeRoundTripAndTCellStyle(t *testing.T) {
	attr := term.RGBAttribute(0x12, 0x34, 0x56)
	r, g, b, ok := term.RGBFromAttribute(attr)
	if !ok || r != 0x12 || g != 0x34 || b != 0x56 {
		t.Fatalf("RGB round trip = (%x,%x,%x,%v)", r, g, b, ok)
	}
	if _, _, _, ok := term.RGBFromAttribute(term.ColorBlue); ok {
		t.Fatal("palette attribute reported as RGB")
	}
	if got := tcellColor(attr); got != tcell.NewRGBColor(0x12, 0x34, 0x56) {
		t.Fatalf("tcellColor(attr) = %v, want %v", got, tcell.NewRGBColor(0x12, 0x34, 0x56))
	}
	_, _, attrs := tcellStyle(term.AttrReverse|attr, term.ColorDefault).Decompose()
	if attrs&tcell.AttrReverse == 0 {
		t.Fatal("AttrReverse flag lost on RGB attribute")
	}
}

func testChromaLexerForSyntax() chroma.Lexer {
	return chroma.MustNewLexer(&chroma.Config{Name: "test-zig"}, func() chroma.Rules {
		return chroma.Rules{
			"root": {
				{Pattern: `\s+`, Type: chroma.Text},
				{Pattern: `#[^\n]*`, Type: chroma.CommentSingle},
				{Pattern: `/\*[\s\S]*?\*/`, Type: chroma.CommentMultiline},
				{Pattern: `"[^"\n]*"`, Type: chroma.LiteralString},
				{Pattern: `defn\b`, Type: chroma.Keyword},
				{Pattern: `[()\[\]{}]`, Type: chroma.Punctuation},
				{Pattern: `!`, Type: chroma.Error},
				{Pattern: `[^\s()\[\]{}"#!]+`, Type: chroma.NameOther},
				{Pattern: `.`, Type: chroma.Text},
			},
		}
	})
}

func TestSyntaxHighlighterRendersChromaColorsWithErrorAndUTF8(t *testing.T) {
	colors := map[chroma.TokenType]int32{
		chroma.Keyword:          0x110203,
		chroma.LiteralString:    0x070809,
		chroma.CommentSingle:    0x040506,
		chroma.CommentMultiline: 0x050607,
		chroma.Punctuation:      0x0d0e0f,
		chroma.Error:            0xee0000,
	}
	wantAttr := func(hex int32) term.Attribute {
		return term.RGBAttribute(uint8((hex>>16)&0xff), uint8((hex>>8)&0xff), uint8(hex&0xff))
	}
	tokenize := func(content string) ([]chroma.Token, error) {
		return chroma.Tokenise(chroma.Coalesce(testChromaLexerForSyntax()), nil, content)
	}
	mapper := func(tt chroma.TokenType) tcell.Color {
		if hex, ok := colors[tt]; ok {
			return tcell.NewHexColor(hex)
		}
		return tcell.NewHexColor(0x101112)
	}

	content := "(defn \"привет\" ! foo)\n/* start\nline end */ after\n"
	buf := NewTextBuffer("sample.lisp", content)
	buf.SetSyntaxColorizer("lisp", tokenize, mapper)

	mem := term.NewMemoryScreen(80, 24)
	prev := CurrentScreen()
	SetScreen(mem)
	t.Cleanup(func() { SetScreen(prev) })

	drawAll := func() {
		mem.Clear(term.ColorDefault, term.ColorDefault)
		for i, row := range buf.Rows {
			if row.Render != "" {
				row.Print(0, i, 0, 0, 80, row.Render, buf)
			}
		}
	}
	drawAll()

	plain := wantAttr(0x101112)
	// Row 0: ( d e f n space " п р и в е т " space ! )
	assertFgAt := func(x, y int, want term.Attribute) {
		t.Helper()
		if got := mem.CellAt(x, y).Fg; got != want {
			t.Fatalf("cell (%d,%d) fg = %v, want %v", x, y, got, want)
		}
	}
	assertFgAt(0, 0, wantAttr(0x0d0e0f))
	assertFgAt(1, 0, wantAttr(0x110203))
	line0 := contentLine(t, buf, 0)
	runeColOf := func(needle string) int {
		b := strings.Index(line0, needle)
		if b < 0 {
			t.Fatalf("%q missing in %q", needle, line0)
		}
		return utf8.RuneCountInString(line0[:b])
	}
	quoteCol := runeColOf("\"")
	assertFgAt(quoteCol, 0, wantAttr(0x070809))
	// Cyrillic runes occupy one column each; byte-offset lookups would misplace them.
	assertFgAt(quoteCol+3, 0, wantAttr(0x070809))
	assertFgAt(runeColOf("!"), 0, wantAttr(0xee0000))
	assertFgAt(runeColOf("foo")+1, 0, plain)

	// Multi-line comment context continues onto line 2.
	assertFgAt(0, 1, wantAttr(0x050607))
	assertFgAt(3, 2, wantAttr(0x050607))
	line2 := buf.Rows[2].Data
	assertFgAt(strings.Index(line2, "*/")+1, 2, wantAttr(0x050607))
	assertFgAt(utf8.RuneCountInString(line2[:strings.Index(line2, "after")])+1, 2, plain)

	// Horizontally trimmed suffix of Render uses the right rune offset.
	mem.Clear(term.ColorDefault, term.ColorDefault)
	ts := buf.Rows[0].Render
	cutByte := strings.Index(ts, "defn")
	trimmed := ts[cutByte:]
	buf.Rows[0].Print(2, 0, 0, 0, 40, trimmed, buf)
	assertFgAt(2, 0, wantAttr(0x110203))

	// NoSyntax disables token colors.
	origNoSyntax := Global.NoSyntax
	Global.NoSyntax = true
	t.Cleanup(func() { Global.NoSyntax = origNoSyntax })
	drawAll()
	assertFgAt(1, 0, term.ColorDefault)
	Global.NoSyntax = origNoSyntax

	// Active region selection keeps reverse-video rendering over syntax colors.
	buf.regionActive = true
	buf.region = NewRegion(0, 4, 0, 0)
	row0 := buf.Rows[0]
	row0.PrintWCursor(0, 0, 0, 0, 80, row0.Render, buf)
	if got := mem.CellAt(1, 0).Fg; got != term.AttrReverse {
		t.Fatalf("selected rune fg = %v, want AttrReverse", got)
	}
	buf.regionActive = false
}

func contentLine(t *testing.T, buf *EditorBuffer, idx int) string {
	t.Helper()
	if idx >= len(buf.Rows) {
		t.Fatalf("row %d missing", idx)
	}
	return buf.Rows[idx].Data
}
