package gomacs

import (
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alexript/tasking/internal/gomacs/term"
	termutil "github.com/alexript/tasking/internal/gomacs/termutil"
	"github.com/gdamore/tcell/v2"
	glisp "github.com/glycerine/zygomys/v9/zygo"
)

type hlState = *int

type syntaxDef struct {
	FileType string
}

// LineTokenizer tokenises a whole buffer so multi-line comments and strings
// keep context across line boundaries.
type LineTokenizer func(content string) ([]chroma.Token, error)

// TokenColorFunc maps a token type to a theme-derived tcell color.
type TokenColorFunc func(tokenType chroma.TokenType) tcell.Color

// syntaxHighlighter computes per-rune render colors from tokens through the
// host-supplied tokenizer and color mapper. No external highlight library is
// involved; nil Tokenize or Color leaves rows at ColorDefault.
type syntaxHighlighter struct {
	Def      *syntaxDef
	Tokenize LineTokenizer
	Color    TokenColorFunc
}

func (h *syntaxHighlighter) HighlightStates(buf *EditorBuffer) {
	h.highlightBuffer(buf)
}

func (h *syntaxHighlighter) HighlightMatches(buf *EditorBuffer, _, _ int) {
	h.highlightBuffer(buf)
}

func (h *syntaxHighlighter) ReHighlightStates(*EditorBuffer, int) {}

func (h *syntaxHighlighter) ReHighlightLine(buf *EditorBuffer, _ int) {
	h.highlightBuffer(buf)
}

// SetSyntaxColorizer attaches a tokenizer and token-color mapper to this
// buffer and immediately computes SyntaxColors for every row.
func (buf *EditorBuffer) SetSyntaxColorizer(fileType string, tokenize LineTokenizer, color TokenColorFunc) {
	if buf == nil {
		return
	}
	if fileType == "" {
		buf.Highlighter = nil
		return
	}
	buf.Highlighter = &syntaxHighlighter{
		Def:      &syntaxDef{FileType: fileType},
		Tokenize: tokenize,
		Color:    color,
	}
	buf.Highlight()
}

func (buf *EditorBuffer) Line(n int) string {
	return buf.Rows[n].Render
}

func (buf *EditorBuffer) LinesNum() int {
	return buf.NumRows
}

func (buf *EditorBuffer) State(n int) hlState {
	return buf.Rows[n].HlState
}

func (buf *EditorBuffer) SetState(n int, s hlState) {
	buf.Rows[n].HlState = s
}

func (buf *EditorBuffer) Highlight() {
	if buf == nil || buf.Highlighter == nil {
		return
	}
	buf.Highlighter.highlightBuffer(buf)
}

func tcellToTermColor(color tcell.Color) term.Attribute {
	if hex := color.Hex(); hex >= 0 {
		return term.RGBAttribute(uint8((hex>>16)&0xff), uint8((hex>>8)&0xff), uint8(hex&0xff))
	}
	return term.ColorDefault
}

func (h *syntaxHighlighter) highlightBuffer(buf *EditorBuffer) {
	if buf == nil {
		return
	}
	numRows := buf.NumRows
	if numRows > len(buf.Rows) {
		numRows = len(buf.Rows)
	}
	if numRows < 0 {
		numRows = 0
	}
	if h == nil || h.Tokenize == nil || h.Color == nil {
		for i := 0; i < numRows; i++ {
			if buf.Rows[i] != nil {
				buf.Rows[i].SyntaxColors = nil
			}
		}
		return
	}

	lines := make([]string, numRows)
	dataColors := make([][]term.Attribute, numRows)
	var parts []string
	for i := 0; i < numRows; i++ {
		row := buf.Rows[i]
		if row == nil {
			lines[i] = ""
		} else {
			lines[i] = row.Data
		}
		parts = append(parts, lines[i])
		dataColors[i] = make([]term.Attribute, len([]rune(lines[i])))
		for j := range dataColors[i] {
			dataColors[i][j] = term.ColorDefault
		}
	}

	tokens, err := h.Tokenize(strings.Join(parts, "\n"))
	if err != nil {
		for i := 0; i < numRows; i++ {
			if buf.Rows[i] != nil {
				buf.Rows[i].SyntaxColors = nil
			}
		}
		return
	}

	lineIdx, colIdx := 0, 0
	for _, token := range tokens {
		attr := tcellToTermColor(h.Color(token.Type))
		for _, r := range token.Value {
			if r == '\n' {
				lineIdx++
				colIdx = 0
				continue
			}
			if lineIdx >= 0 && lineIdx < numRows && colIdx < len(dataColors[lineIdx]) {
				dataColors[lineIdx][colIdx] = attr
			}
			colIdx++
		}
	}

	for i := 0; i < numRows; i++ {
		row := buf.Rows[i]
		if row == nil {
			continue
		}
		colors := make([]term.Attribute, 0, len(dataColors[i]))
		runeIdx := 0
		rx := 0
		for _, r := range row.Data {
			c := term.ColorDefault
			if runeIdx < len(dataColors[i]) {
				c = dataColors[i][runeIdx]
			}
			runeIdx++
			if r == '\t' {
				width := nextTabStop(rx)
				for k := 0; k < width; k++ {
					colors = append(colors, c)
				}
				rx += width
			} else {
				colors = append(colors, c)
				rx += termutil.Runewidth(r)
			}
		}
		row.SyntaxColors = colors
	}
}

func (row *EditorRow) syntaxColorAt(startRune, ri int, buf *EditorBuffer) term.Attribute {
	if Global.NoSyntax || buf == nil || buf.Highlighter == nil || row.SyntaxColors == nil {
		return term.ColorDefault
	}
	idx := startRune + ri
	if idx < 0 || idx >= len(row.SyntaxColors) {
		return term.ColorDefault
	}
	return row.SyntaxColors[idx]
}

func renderSuffixStartRune(render, ts string) int {
	if len(ts) <= len(render) {
		base := len(render) - len(ts)
		if render[base:] == ts {
			return utf8.RuneCountInString(render[:base])
		}
	}
	return 0
}

func (row *EditorRow) PrintWCursor(x, y, offset, runeoff, sx int, ts string, buf *EditorBuffer) {
	if buf.regionActive && buf.region.startl <= row.idx && row.idx < buf.region.endl {
		for i := x; i <= sx; i++ {
			CurrentScreen().SetCell(i, y, ' ', term.AttrReverse, term.ColorDefault)
		}
		if buf.region.startl < row.idx {
			termutil.PrintstringColored(term.AttrReverse, ts, x, y)
			return
		}
	}
	startRune := renderSuffixStartRune(row.Render, ts)
	os := 0
	ri := 0
	for _, ru := range ts {
		if x+os >= sx {
			termutil.PrintRune(x+os-1, y, '→', term.ColorDefault)
			return
		}
		if offset+os == buf.rx {
			CurrentScreen().SetCursor(x+os, y)
		}
		color := row.syntaxColorAt(startRune, ri, buf)
		if buf.regionActive &&
			((row.idx == buf.region.startl && buf.region.startl == buf.region.endl && offset+os < buf.region.endc && offset+os >= buf.region.startc) ||
				(buf.region.startl != buf.region.endl && ((row.idx == buf.region.startl && offset+os >= buf.region.startc) || (row.idx == buf.region.endl && offset+os < buf.region.endc)))) {
			termutil.PrintRune(x+os, y, ru, term.AttrReverse)
		} else {
			termutil.PrintRune(x+os, y, ru, color)
		}
		os += termutil.Runewidth(ru)
		ri++
	}
	if buf.cx == row.Size {
		CurrentScreen().SetCursor(x+os, y)
	}
}

func (row *EditorRow) Print(x, y, offset, runeoff, sx int, ts string, buf *EditorBuffer) {
	if buf.regionActive && buf.region.startl <= row.idx && row.idx < buf.region.endl {
		for i := x; i <= sx; i++ {
			CurrentScreen().SetCell(i, y, ' ', term.AttrReverse, term.ColorDefault)
		}
		if buf.region.startl < row.idx {
			termutil.PrintstringColored(term.AttrReverse, ts, x, y)
			return
		}
	}
	startRune := renderSuffixStartRune(row.Render, ts)
	os := 0
	ri := 0
	for _, ru := range ts {
		if x+os >= sx {
			termutil.PrintRune(x+os-1, y, '→', term.ColorDefault)
			return
		}
		color := row.syntaxColorAt(startRune, ri, buf)
		if buf.regionActive &&
			((row.idx == buf.region.startl && buf.region.startl == buf.region.endl && offset+os < buf.region.endc && offset+os >= buf.region.startc) ||
				(buf.region.startl != buf.region.endl && ((row.idx == buf.region.startl && offset+os >= buf.region.startc) || (row.idx == buf.region.endl && offset+os < buf.region.endc)))) {
			termutil.PrintRune(x+os, y, ru, term.AttrReverse)
		} else {
			termutil.PrintRune(x+os, y, ru, color)
		}
		os += termutil.Runewidth(ru)
		ri++
	}
}

func LoadSyntaxDefs() {}

func detectSyntaxFileType(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".lisp", ".lsp", ".el", ".scm", ".ss":
		return "lisp"
	case ".zy":
		return "zygomys"
	default:
		return ""
	}
}

func editorSelectSyntaxHighlight(buf *EditorBuffer, env *glisp.Zlisp) {
	ft := detectSyntaxFileType(buf.Filename)
	if ft != "" {
		if buf.Highlighter != nil && buf.Highlighter.Tokenize != nil {
			buf.Highlighter.Def = &syntaxDef{FileType: ft}
		} else {
			buf.Highlighter = &syntaxHighlighter{Def: &syntaxDef{FileType: ft}}
		}
		buf.MajorMode = ft
		ExecHooksForMode(env, buf.MajorMode)
	} else {
		buf.Highlighter = nil
		buf.MajorMode = "Unknown"
	}
	buf.Highlight()
}
