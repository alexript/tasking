package gomacs

import (
	"path/filepath"
	"strings"

	termbox "github.com/alexript/tasking/internal/gomacs/term"
	termutil "github.com/alexript/tasking/internal/gomacs/termutil"

	glisp "github.com/glycerine/zygomys/zygo"
)

// hlState and lineMatch are local syntax highlight state types. lineMatch maps
// byte offset to a local highlight group identifier.
type hlState = *int
type lineMatch map[int]int

type syntaxDef struct {
	FileType string
}

// syntaxHighlighter is a local bridge for buffer highlight state. Match
// computation is a no-op until the chroma-based highlighting pass is wired in.
type syntaxHighlighter struct {
	Def *syntaxDef
}

func (h *syntaxHighlighter) HighlightStates(*EditorBuffer)            {}
func (h *syntaxHighlighter) HighlightMatches(*EditorBuffer, int, int) {}
func (h *syntaxHighlighter) ReHighlightStates(*EditorBuffer, int)     {}
func (h *syntaxHighlighter) ReHighlightLine(*EditorBuffer, int)       {}

// LineStates-style accessors retained on EditorBuffer for highlight state.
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

func (buf *EditorBuffer) SetMatch(n int, m lineMatch) {
	buf.Rows[n].HlMatches = m
}

func (buf *EditorBuffer) Highlight() {
	if buf.Highlighter == nil {
		return
	}
	buf.Highlighter.HighlightStates(buf)
	buf.Highlighter.HighlightMatches(buf, 0, buf.NumRows)
}

func getColorForGroup(group int) termbox.Attribute {
	if group == 255 {
		return termbox.AttrReverse
	}
	return termbox.ColorDefault
}

func (row *EditorRow) PrintWCursor(x, y, offset, runeoff, sx int, ts string, buf *EditorBuffer) {
	if buf.regionActive && buf.region.startl <= row.idx && row.idx < buf.region.endl {
		for i := x; i <= sx; i++ {
			termbox.SetCell(i, y, ' ', termbox.AttrReverse, termbox.ColorDefault)
		}
		if buf.region.startl < row.idx {
			termutil.PrintstringColored(termbox.AttrReverse, ts, x, y)
			return
		}
	}
	color := termbox.ColorDefault
	os := 0
	ri := 0
	for in, ru := range ts {
		if x+os >= sx {
			termutil.PrintRune(x+os-1, y, '→', termbox.ColorDefault)
			return
		}
		if offset+os == buf.rx {
			termbox.SetCursor(x+os, y)
		}
		if Global.NoSyntax || buf.Highlighter == nil {
			color = termbox.ColorDefault
		} else if group, ok := row.HlMatches[ri+offset]; ok {
			color = getColorForGroup(group)
		} else if in == 0 && runeoff != 0 {
			groupi, oki := row.HlMatches[offset]
			for i := 1; !oki && i <= offset; i++ {
				groupi, oki = row.HlMatches[offset-i]
			}
			color = getColorForGroup(groupi)
		}
		if buf.regionActive &&
			((row.idx == buf.region.startl && buf.region.startl == buf.region.endl && offset+os < buf.region.endc && offset+os >= buf.region.startc) ||
				(buf.region.startl != buf.region.endl && ((row.idx == buf.region.startl && offset+os >= buf.region.startc) || (row.idx == buf.region.endl && offset+os < buf.region.endc)))) {
			termutil.PrintRune(x+os, y, ru, termbox.AttrReverse)
		} else {
			termutil.PrintRune(x+os, y, ru, color)
		}
		os += termutil.Runewidth(ru)
		ri++
	}
	if buf.cx == row.Size {
		termbox.SetCursor(x+os, y)
	}
}

func (row *EditorRow) Print(x, y, offset, runeoff, sx int, ts string, buf *EditorBuffer) {
	if buf.regionActive && buf.region.startl <= row.idx && row.idx < buf.region.endl {
		for i := x; i <= sx; i++ {
			termbox.SetCell(i, y, ' ', termbox.AttrReverse, termbox.ColorDefault)
		}
		if buf.region.startl < row.idx {
			termutil.PrintstringColored(termbox.AttrReverse, ts, x, y)
			return
		}
	}
	color := termbox.ColorDefault
	os := 0
	ri := 0
	for in, ru := range ts {
		if x+os >= sx {
			termutil.PrintRune(x+os-1, y, '→', termbox.ColorDefault)
			return
		}
		if Global.NoSyntax || buf.Highlighter == nil {
			color = termbox.ColorDefault
		} else if group, ok := row.HlMatches[ri+offset]; ok {
			color = getColorForGroup(group)
		} else if in == 0 && runeoff != 0 {
			groupi, oki := row.HlMatches[offset]
			for i := 1; !oki && i <= offset; i++ {
				groupi, oki = row.HlMatches[offset-i]
			}
			color = getColorForGroup(groupi)
		}
		if buf.regionActive &&
			((row.idx == buf.region.startl && buf.region.startl == buf.region.endl && offset+os < buf.region.endc && offset+os >= buf.region.startc) ||
				(buf.region.startl != buf.region.endl && ((row.idx == buf.region.startl && offset+os >= buf.region.startc) || (row.idx == buf.region.endl && offset+os < buf.region.endc)))) {
			termutil.PrintRune(x+os, y, ru, termbox.AttrReverse)
		} else {
			termutil.PrintRune(x+os, y, ru, color)
		}
		os += termutil.Runewidth(ru)
		ri++
	}
}

// LoadSyntaxDefs is a no-op bridge: embedded YAML syntax files and the
// third-party highlight parser are not part of the Tasking integration.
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
		buf.Highlighter = &syntaxHighlighter{Def: &syntaxDef{FileType: ft}}
		buf.MajorMode = ft
		ExecHooksForMode(env, buf.MajorMode)
	} else {
		buf.Highlighter = nil
		buf.MajorMode = "Unknown"
	}
	buf.Highlight()
}
