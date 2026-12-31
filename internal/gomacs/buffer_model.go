package gomacs

import (
	"strings"
	"unicode/utf8"
)

// Buffer model helpers below are self-contained on *EditorBuffer and never
// read global editor state or touch files on disk.

// NewTextBuffer builds an in-memory EditorBuffer from text without file I/O.
func NewTextBuffer(name, content string) *EditorBuffer {
	buf := &EditorBuffer{Rendername: name}
	buf.MajorMode = detectSyntaxFileType(name)
	if buf.MajorMode == "" {
		buf.MajorMode = "Unknown"
	} else {
		buf.Highlighter = &syntaxHighlighter{Def: &syntaxDef{FileType: buf.MajorMode}}
	}
	buf.SetTextContent(content)
	buf.SetCursorPosition(0, 0)
	buf.Dirty = false
	return buf
}

// SetTextContent replaces the buffer rows from text so that TextContent
// returns text byte-for-byte for any input (including trailing newlines).
func (buf *EditorBuffer) SetTextContent(content string) {
	if buf == nil {
		return
	}
	lines := strings.Split(content, "\n")
	rows := make([]*EditorRow, len(lines))
	for i, line := range lines {
		row := &EditorRow{idx: i, Size: len(line), Data: line}
		rowUpdateRender(row)
		rows[i] = row
	}
	buf.Rows = rows
	buf.NumRows = len(rows)
	buf.SetCursorPosition(buf.cy, buf.cx)
	buf.Highlight()
}

// TextContent joins row data back into text without adding or stripping a
// trailing newline (the exact inverse of SetTextContent).
func (buf *EditorBuffer) TextContent() string {
	if buf == nil {
		return ""
	}
	n := buf.NumRows
	if n > len(buf.Rows) {
		n = len(buf.Rows)
	}
	if n == 0 {
		return ""
	}
	parts := make([]string, n)
	for i := 0; i < n; i++ {
		if buf.Rows[i] != nil {
			parts[i] = buf.Rows[i].Data
		}
	}
	return strings.Join(parts, "\n")
}

func (buf *EditorBuffer) LineCount() int {
	if buf == nil {
		return 0
	}
	if buf.NumRows > len(buf.Rows) {
		return len(buf.Rows)
	}
	return buf.NumRows
}

// CursorPosition returns the cursor as (zero-based line, byte column in line).
func (buf *EditorBuffer) CursorPosition() (line, byteColumn int) {
	if buf == nil || buf.LineCount() == 0 {
		return 0, 0
	}
	line = buf.cy
	if line < 0 {
		line = 0
	}
	if line >= buf.LineCount() {
		line = buf.LineCount() - 1
	}
	row := buf.Rows[line]
	if row == nil {
		return line, 0
	}
	byteColumn = buf.cx
	if byteColumn < 0 {
		byteColumn = 0
	}
	if byteColumn > len(row.Data) {
		byteColumn = len(row.Data)
	}
	return line, byteColumn
}

// SetCursorPosition sets cursor line (zero-based) and byte column clamped to
// a valid UTF-8 rune boundary within that line's text.
func (buf *EditorBuffer) SetCursorPosition(line, byteColumn int) {
	if buf == nil {
		return
	}
	if buf.LineCount() == 0 {
		buf.SetTextContent(buf.TextContent())
	}
	n := buf.LineCount()
	if n == 0 {
		return
	}
	if line < 0 {
		line = 0
	}
	if line >= n {
		line = n - 1
	}
	row := buf.Rows[line]
	data := ""
	if row != nil {
		data = row.Data
	}
	if byteColumn < 0 {
		byteColumn = 0
	}
	if byteColumn > len(data) {
		byteColumn = len(data)
	}
	for byteColumn > 0 && byteColumn < len(data) && !utf8.RuneStart(data[byteColumn]) {
		byteColumn--
	}
	buf.cy = line
	buf.cx = byteColumn
	buf.prefcx = byteColumn
}

// BufferHooks are host-provided get/set functions used to synchronize a
// gomacs EditorBuffer with a host buffer without any file I/O. Cursor values
// are (zero-based line, byte column within line). GetSavedContent is optional
// and supplies the saved baseline used to compute dirty state.
type BufferHooks struct {
	GetContent      func() string
	SetContent      func(string)
	GetCursor       func() (line, byteCol int)
	SetCursor       func(line, byteCol int)
	SetDirty        func(bool)
	GetSavedContent func() string
}

// BufferBridge keeps one gomacs EditorBuffer synchronized with host hooks.
type BufferBridge struct {
	key           string
	buf           *EditorBuffer
	hooks         BufferHooks
	fallbackSaved string
	dirty         bool
}

func NewBufferBridge(key string, buf *EditorBuffer, hooks BufferHooks) *BufferBridge {
	if buf == nil {
		buf = NewTextBuffer(key, "")
	}
	b := &BufferBridge{key: key, buf: buf, hooks: hooks}
	b.fallbackSaved = b.baseline()
	b.SyncFromTarget()
	b.fallbackSaved = b.baseline()
	b.dirty = b.buf.TextContent() != b.baseline()
	b.buf.Dirty = b.dirty
	return b
}

func (b *BufferBridge) Key() string { return b.key }

func (b *BufferBridge) Buffer() *EditorBuffer { return b.buf }

func (b *BufferBridge) Dirty() bool { return b.dirty }

func (b *BufferBridge) SetHooks(hooks BufferHooks) {
	b.hooks = hooks
}

func (b *BufferBridge) baseline() string {
	if b.hooks.GetSavedContent != nil {
		return b.hooks.GetSavedContent()
	}
	return b.fallbackSaved
}

// SetSavedBaseline records a new saved baseline and updates dirty state on
// both sides via SetDirty when it changed.
func (b *BufferBridge) SetSavedBaseline(saved string) {
	b.fallbackSaved = saved
	d := b.buf.TextContent() != b.baseline()
	changed := b.dirty != d
	b.dirty = d
	b.buf.Dirty = d
	if changed && b.hooks.SetDirty != nil {
		b.hooks.SetDirty(d)
	}
}

// SyncFromTarget pulls content and cursor from host hooks into the gomacs
// EditorBuffer. It never writes back to host hooks.
func (b *BufferBridge) SyncFromTarget() {
	if b.hooks.GetContent != nil {
		b.buf.SetTextContent(b.hooks.GetContent())
	}
	if b.hooks.GetCursor != nil {
		line, col := b.hooks.GetCursor()
		b.buf.SetCursorPosition(line, col)
	}
	b.dirty = b.buf.TextContent() != b.baseline()
	b.buf.Dirty = b.dirty
}

// SyncContentFromBuffer pushes only EditorBuffer text (and dirty flag) to
// host hooks without touching host cursor position.
func (b *BufferBridge) SyncContentFromBuffer() {
	content := b.buf.TextContent()
	if b.hooks.SetContent != nil {
		b.hooks.SetContent(content)
	}
	b.dirty = b.buf.TextContent() != b.baseline()
	b.buf.Dirty = b.dirty
	if b.hooks.SetDirty != nil {
		b.hooks.SetDirty(b.dirty)
	}
}

// SyncFromBuffer pushes gomacs EditorBuffer content and cursor to host hooks
// and propagates the resulting dirty flag through SetDirty.
func (b *BufferBridge) SyncFromBuffer() {
	b.SyncContentFromBuffer()
	line, col := b.buf.CursorPosition()
	if b.hooks.SetCursor != nil {
		b.hooks.SetCursor(line, col)
	}
}

// BufferManager manages open gomacs bridges in tab order with one active key.
// Each EditorBuffer owns its own content and cursor so switching active keys
// never overwrites another buffer's cursor.
type BufferManager struct {
	order     []*BufferBridge
	byKey     map[string]*BufferBridge
	activeKey string
}

func NewBufferManager() *BufferManager {
	return &BufferManager{byKey: make(map[string]*BufferBridge)}
}

// OpenBuffer returns the existing bridge for key (refreshing its hooks) or
// creates and registers a new one. Existing content and cursor are preserved.
func (m *BufferManager) OpenBuffer(key string, hooks BufferHooks) *BufferBridge {
	if m.byKey == nil {
		m.byKey = make(map[string]*BufferBridge)
	}
	if existing, ok := m.byKey[key]; ok {
		existing.SetHooks(hooks)
		return existing
	}
	br := NewBufferBridge(key, nil, hooks)
	m.byKey[key] = br
	m.order = append(m.order, br)
	if m.activeKey == "" {
		m.activeKey = key
	}
	return br
}

func (m *BufferManager) Bridge(key string) *BufferBridge {
	if m == nil || m.byKey == nil {
		return nil
	}
	return m.byKey[key]
}

func (m *BufferManager) Active() *BufferBridge {
	if m == nil {
		return nil
	}
	return m.Bridge(m.activeKey)
}

func (m *BufferManager) ActiveKey() string {
	if m == nil {
		return ""
	}
	return m.activeKey
}

func (m *BufferManager) Activate(key string) bool {
	if m == nil || m.Bridge(key) == nil {
		return false
	}
	m.activeKey = key
	return true
}

func (m *BufferManager) Keys() []string {
	if m == nil {
		return nil
	}
	keys := make([]string, 0, len(m.order))
	for _, br := range m.order {
		keys = append(keys, br.key)
	}
	return keys
}

func (m *BufferManager) Len() int {
	if m == nil {
		return 0
	}
	return len(m.order)
}

// Bridges returns bridges in current open order (a fresh slice).
func (m *BufferManager) Bridges() []*BufferBridge {
	if m == nil {
		return nil
	}
	out := make([]*BufferBridge, len(m.order))
	copy(out, m.order)
	return out
}

// ReconcileOrder drops bridges whose keys are absent from keys and reorders
// remaining bridges to match keys exactly, preserving retained bridge
// pointers, contents, and cursors.
func (m *BufferManager) ReconcileOrder(keys []string) {
	if m == nil {
		return
	}
	nextByKey := make(map[string]*BufferBridge, len(keys))
	for _, key := range keys {
		if br, ok := m.byKey[key]; ok {
			nextByKey[key] = br
		}
	}
	seen := make(map[string]bool, len(keys))
	nextOrder := make([]*BufferBridge, 0, len(nextByKey))
	for _, key := range keys {
		br, ok := nextByKey[key]
		if ok && !seen[key] {
			seen[key] = true
			nextOrder = append(nextOrder, br)
		}
	}
	m.byKey = nextByKey
	m.order = nextOrder
	if m.Bridge(m.activeKey) == nil {
		m.activeKey = ""
		if len(m.order) > 0 {
			m.activeKey = m.order[0].key
		}
	}
}
