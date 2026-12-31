package tui

import (
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alexript/tasking/internal/gomacs"
	"github.com/gdamore/tcell/v2"
)

// Adapter between LogicEditorScreen/logicBuffer and gomacs EditorBuffers.
// All content exchange uses BufferHooks get/set functions over in-memory
// buffers; no adapter method reads or writes source files on disk.

func logicGomacsBufferKey(b *logicBuffer) string {
	return logicBufferKey(b.layer, b.name)
}

func (s *LogicEditorScreen) GomacsManager() *gomacs.BufferManager {
	if s.gomacsMgr == nil {
		s.gomacsMgr = gomacs.NewBufferManager()
	}
	return s.gomacsMgr
}

// GomacsBridge returns the gomacs buffer bridge for the buffer currently
// loaded in this editor (nil when no buffer is loaded or no bridge exists).
func (s *LogicEditorScreen) GomacsBridge() *gomacs.BufferBridge {
	if s == nil || s.buffer == nil || s.gomacsMgr == nil {
		return nil
	}
	return s.gomacsMgr.Bridge(logicGomacsBufferKey(s.buffer))
}

// SyncFromGomacs pushes edits and cursor position from the active gomacs
// buffer into logicBuffer and the editor view through hooks.
func (s *LogicEditorScreen) SyncFromGomacs() {
	if br := s.GomacsBridge(); br != nil {
		br.SyncFromBuffer()
	}
}

func (s *LogicEditorScreen) syncGomacsFromHost() {
	if s == nil || s.loading || s.buffer == nil {
		return
	}
	if br := s.GomacsBridge(); br != nil {
		br.SyncFromTarget()
	}
}

func (s *LogicEditorScreen) syncGomacsBaselineAndReload() {
	if s == nil || s.buffer == nil {
		return
	}
	if br := s.GomacsBridge(); br != nil {
		br.SyncFromTarget()
		br.SetSavedBaseline(s.buffer.savedContent)
	}
}

func (s *LogicEditorScreen) reconcileGomacsTabs() {
	if s == nil || s.sources == nil {
		return
	}
	mgr := s.GomacsManager()
	buffers := s.sources.buffers.order
	keys := make([]string, 0, len(buffers))
	for _, item := range buffers {
		b := item
		key := logicGomacsBufferKey(b)
		keys = append(keys, key)
		br := mgr.OpenBuffer(key, s.gomacsHooksFor(b))
		s.configureGomacsLispHighlight(br)
	}
	mgr.ReconcileOrder(keys)
	active := s.sources.active
	if active == nil {
		active = s.buffer
	}
	if active != nil {
		mgr.Activate(logicGomacsBufferKey(active))
	}
}

func (s *LogicSourcesScreen) reconcileGomacsTabs() {
	if s != nil && s.editor != nil {
		s.editor.reconcileGomacsTabs()
	}
}

func (s *LogicEditorScreen) gomacsHooksFor(b *logicBuffer) gomacs.BufferHooks {
	return gomacs.BufferHooks{
		GetContent: func() string {
			return b.content
		},
		SetContent: func(content string) {
			if content == b.content {
				return
			}
			b.content = content
			b.history.record(content, b.view.cursorLine)
			if b == s.buffer && s.Area != nil {
				s.loading = true
				s.Area.SetText(content, false)
				s.loading = false
			}
		},
		GetCursor: func() (int, int) {
			return b.view.cursorLine, b.view.cursorColumn
		},
		SetCursor: func(line, byteCol int) {
			if line < 0 {
				line = 0
			}
			text := b.content
			if b == s.buffer && s.Area != nil {
				text = s.Area.GetText()
			}
			lineStr := logicLineTextAt(text, line)
			col := clampLineByteColumn(lineStr, byteCol)
			b.view.cursorLine = line
			b.view.cursorColumn = col
			if b == s.buffer && s.Area != nil && !s.loading {
				offset := byteOffsetOfLine(text, line+1) + col
				s.Area.Select(offset, offset)
				s.pendingCursor = offset
			}
		},
		GetSavedContent: func() string {
			return b.savedContent
		},
		SetDirty: func(d bool) {
			changed := b.dirty != d
			b.dirty = d
			if changed {
				s.sources.renderTabs()
			}
		},
	}
}

// areaCursorLineAndByteColumn resolves the editor cursor position to
// (zero-based line, byte column in line), honoring a pending offset restore
// when the text area has not laid out its new content yet.
func (s *LogicEditorScreen) areaCursorLineAndByteColumn() (int, int) {
	if s.Area == nil || s.buffer == nil {
		return 0, 0
	}
	text := s.Area.GetText()
	row, runeCol, _, _ := s.Area.GetCursor()
	if row < 0 {
		return s.buffer.view.cursorLine, s.buffer.view.cursorColumn
	}
	if runeCol < 0 {
		runeCol = 0
	}
	lineStr := logicLineTextAt(text, row)
	runes := []rune(lineStr)
	if runeCol > len(runes) {
		runeCol = len(runes)
	}
	return row, len(string(runes[:runeCol]))
}

func (s *LogicEditorScreen) currentAreaByteColumn() int {
	_, col := s.areaCursorLineAndByteColumn()
	return col
}

func logicLineTextAt(content string, line int) string {
	if line < 0 {
		line = 0
	}
	start := byteOffsetOfLine(content, line+1)
	if start < 0 || start > len(content) {
		return ""
	}
	rest := content[start:]
	if idx := strings.IndexByte(rest, '\n'); idx >= 0 {
		return rest[:idx]
	}
	return rest
}

func clampLineByteColumn(line string, col int) int {
	if col < 0 {
		col = 0
	}
	if col > len(line) {
		col = len(line)
	}
	for col > 0 && col < len(line) && !utf8.RuneStart(line[col]) {
		col--
	}
	return col
}

func (s *LogicEditorScreen) syncSavedGomacsBridge(b *logicBuffer) {
	if s == nil || b == nil || s.gomacsMgr == nil {
		return
	}
	if br := s.gomacsMgr.Bridge(logicGomacsBufferKey(b)); br != nil {
		br.SyncFromTarget()
		br.SetSavedBaseline(b.savedContent)
	}
}

func (s *LogicEditorScreen) pullGomacsContentFromBuffer() {
	if s == nil || s.buffer == nil {
		return
	}
	if br := s.GomacsBridge(); br != nil {
		br.SyncContentFromBuffer()
	}
}

func (s *LogicEditorScreen) pullAllGomacsContentFromBridges() {
	if s == nil || s.gomacsMgr == nil {
		return
	}
	for _, br := range s.gomacsMgr.Bridges() {
		br.SyncContentFromBuffer()
	}
}

// cursorLineAndRuneColumn returns (zero-based line, rune column) for symbol
// lookup helpers like goToDefinition, and records it in the model view.
func (s *LogicEditorScreen) cursorLineAndRuneColumn() (int, int) {
	line, byteCol := s.areaCursorLineAndByteColumn()
	if s.Area == nil {
		return line, 0
	}
	lineStr := logicLineTextAt(s.Area.GetText(), line)
	col := clampLineByteColumn(lineStr, byteCol)
	runeCol := utf8.RuneCountInString(lineStr[:col])
	if s.buffer != nil {
		s.buffer.view.cursorLine = line
		s.buffer.view.cursorColumn = col
	}
	return line, runeCol
}

func (s *LogicEditorScreen) configureGomacsLispHighlight(br *gomacs.BufferBridge) {
	if s == nil || br == nil || br.Buffer() == nil {
		return
	}
	buf := br.Buffer()
	if s.gomacsColorized == nil {
		s.gomacsColorized = map[*gomacs.EditorBuffer]bool{}
	}
	if s.gomacsColorized[buf] {
		return
	}
	s.gomacsColorized[buf] = true
	buf.SetSyntaxColorizer("lisp", tokeniseLisp, func(tokenType chroma.TokenType) tcell.Color {
		return lispTokenColor(tokenType, s.app.ColorTheme)
	})
}
